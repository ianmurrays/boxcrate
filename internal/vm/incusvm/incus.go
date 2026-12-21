// Package incusvm is the VM backend on Incus.
//
// It is tested by the real-Host check (internal/e2e, build tag realhost); only its In-VM dialer
// has unit tests.
package incusvm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"

	incus "github.com/lxc/incus/v6/client"
	"github.com/lxc/incus/v6/shared/api"
	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// DefaultImage is the image of a new VM.
const DefaultImage = "images:ubuntu/24.04/cloud"

// Backend creates VMs on the local Incus server.
type Backend struct {
	c incus.InstanceServer
	// SSHKey logs in to every new VM as ubuntu, for `<vm>@boxcrate` and the In-VM dialer: its
	// public key is put in ubuntu's authorized_keys.
	SSHKey gossh.Signer

	tunnelOnce sync.Once
	tunnel     *sshDialer
}

// Connect connects to the local Incus socket ($INCUS_SOCKET or the default path).
func Connect() (*Backend, error) {
	c, err := incus.ConnectIncusUnix("", nil)
	if err != nil {
		return nil, err
	}
	return &Backend{c: c}, nil
}

// imageServer returns the server that holds image and the alias on it. "images:<alias>" is the
// public image server; anything else is an alias on the local server.
func (b *Backend) imageServer(image string) (incus.ImageServer, api.InstanceSource, error) {
	if remote, alias, ok := strings.Cut(image, ":"); ok && remote == "images" {
		const url = "https://images.linuxcontainers.org"
		srv, err := incus.ConnectSimpleStreams(url, nil)
		return srv, api.InstanceSource{Type: "image", Alias: alias, Server: url, Protocol: "simplestreams"}, err
	}
	return b.c, api.InstanceSource{Type: "image", Alias: image}, nil
}

// checkImage returns vm.ErrUnknownImage unless image names a VM image.
func (b *Backend) checkImage(image string) (api.InstanceSource, error) {
	srv, src, err := b.imageServer(image)
	if err != nil {
		return src, err
	}
	// Listing first tells an unreachable image server apart from a missing alias: the alias
	// lookup returns a plain error for both.
	if _, err := srv.GetImageAliasNames(); err != nil {
		return src, fmt.Errorf("list images: %w", err)
	}
	// Only a VM image: the alias may also name a container image.
	if _, _, err := srv.GetImageAliasType(string(api.InstanceTypeVM), src.Alias); err != nil {
		return src, fmt.Errorf("%w %q", vm.ErrUnknownImage, image)
	}
	return src, nil
}

func (b *Backend) Create(ctx context.Context, s vm.Spec) error {
	var src api.InstanceSource
	var err error
	if s.Image == "" {
		// The default is known to exist; skip fetching the image server's index.
		_, src, err = b.imageServer(DefaultImage)
	} else {
		src, err = b.checkImage(s.Image)
	}
	if err != nil {
		return err
	}
	// The root disk is the default profile's, with the VM's size.
	profile, _, err := b.c.GetProfile("default")
	if err != nil {
		return err
	}
	root := maps.Clone(profile.Devices["root"])
	if root == nil {
		return errors.New(`the Incus profile "default" has no root disk`)
	}
	root["size"] = fmt.Sprintf("%dGiB", s.DiskGiB)
	op, err := b.c.CreateInstance(api.InstancesPost{
		Name:   s.Name,
		Type:   api.InstanceTypeVM, // the image alias also matches a container image
		Source: src,
		Start:  true,
		InstancePut: api.InstancePut{
			Profiles: []string{"default"},
			// boot.autostart stays unset: Incus then restores each VM's last power state.
			// No reservations: Incus overcommits CPU and memory.
			Config: map[string]string{
				"limits.cpu":                strconv.Itoa(s.CPU),
				"limits.memory":             fmt.Sprintf("%dGiB", s.MemoryGiB),
				"cloud-init.user-data":      vm.UserData(b.authorizedKeys(s), s.SetupScript, s.Docker),
				"cloud-init.network-config": networkConfig, // so a copy gets its own IP address
			},
			Devices: map[string]map[string]string{"root": root},
		},
	})
	if err != nil {
		return err
	}
	return op.WaitContext(ctx)
}

// authorizedKeys are ubuntu's keys in a new VM: the Owner's, and boxcrate's for `<vm>@boxcrate`.
func (b *Backend) authorizedKeys(s vm.Spec) []string {
	keys := s.AuthorizedKeys
	if b.SSHKey != nil {
		keys = append(slices.Clone(keys), strings.TrimSpace(string(gossh.MarshalAuthorizedKey(b.SSHKey.PublicKey()))))
	}
	return keys
}

// SSH reads the VM's address on the bridge and its ed25519 host key through the Incus agent, which
// is trusted, so the Lobby can pin the key instead of trusting it on first use. A copy's new host
// keys are picked up the same way.
func (b *Backend) SSH(_ context.Context, name string) (string, gossh.PublicKey, error) {
	ip, err := b.ip(name)
	if err != nil {
		return "", nil, err
	}
	f, _, err := b.c.GetInstanceFile(name, "/etc/ssh/ssh_host_ed25519_key.pub")
	if err != nil {
		return "", nil, fmt.Errorf("read host key: %w", err)
	}
	defer f.Close()
	line, err := io.ReadAll(f)
	if err != nil {
		return "", nil, fmt.Errorf("read host key: %w", err)
	}
	key, _, _, _, err := gossh.ParseAuthorizedKey(line)
	if err != nil {
		return "", nil, fmt.Errorf("parse host key: %w", err)
	}
	return net.JoinHostPort(ip, "22"), key, nil
}

func (b *Backend) State(_ context.Context, name string) (string, error) {
	st, _, err := b.c.GetInstanceState(name)
	if api.StatusErrorCheck(err, 404) {
		return "", vm.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return strings.ToLower(st.Status), nil
}

func (b *Backend) Delete(ctx context.Context, name string) error {
	// DELETE refuses a running instance. A stop error is fine here: the VM may already be stopped.
	if op, err := b.c.UpdateInstanceState(name, api.InstanceStatePut{Action: "stop", Timeout: 30, Force: true}, ""); err == nil {
		_ = op.WaitContext(ctx)
	}
	op, err := b.c.DeleteInstance(name)
	if api.StatusErrorCheck(err, 404) {
		return nil
	}
	if err != nil {
		return err
	}
	return op.WaitContext(ctx)
}

// ip returns the VM's IPv4 address on the Incus bridge.
func (b *Backend) ip(name string) (string, error) {
	inst, _, err := b.c.GetInstanceFull(name)
	if api.StatusErrorCheck(err, 404) {
		return "", vm.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	// Match the NIC by MAC: Docker in the VM adds other interfaces with global addresses.
	if inst.State != nil {
		for _, n := range inst.State.Network {
			if n.Hwaddr != inst.Config["volatile.eth0.hwaddr"] {
				continue
			}
			for _, a := range n.Addresses {
				if a.Family == "inet" && a.Scope == "global" {
					return a.Address, nil
				}
			}
		}
	}
	return "", fmt.Errorf("vm %q has no IPv4 address yet", name)
}
