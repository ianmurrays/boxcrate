// Package incusvm is the VM backend on Incus.
//
// It is tested only by the real-Host check (internal/e2e, build tag realhost).
package incusvm

import (
	"context"
	"fmt"
	"io"
	"net"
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

func imageSource(image string) api.InstanceSource {
	if remote, alias, ok := strings.Cut(image, ":"); ok && remote == "images" {
		return api.InstanceSource{Type: "image", Alias: alias, Server: "https://images.linuxcontainers.org", Protocol: "simplestreams"}
	}
	return api.InstanceSource{Type: "image", Alias: image}
}

func (b *Backend) Create(ctx context.Context, s vm.Spec) error {
	op, err := b.c.CreateInstance(api.InstancesPost{
		Name:   s.Name,
		Type:   api.InstanceTypeVM, // the image alias also matches a container image
		Source: imageSource(DefaultImage),
		Start:  true,
		InstancePut: api.InstancePut{
			Profiles: []string{"default"},
			Config:   map[string]string{"cloud-init.user-data": b.userData()},
			// boot.autostart stays unset: Incus then restores each VM's last power state.
		},
	})
	if err != nil {
		return err
	}
	return op.WaitContext(ctx)
}

// userData installs sshd, which the image lacks, and lets boxcrate log in as ubuntu.
func (b *Backend) userData() string {
	s := "#cloud-config\npackage_update: true\npackages: [openssh-server]\n"
	if b.SSHKey != nil {
		s += fmt.Sprintf("ssh_authorized_keys:\n  - %q\n", strings.TrimSpace(string(gossh.MarshalAuthorizedKey(b.SSHKey.PublicKey()))))
	}
	return s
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
