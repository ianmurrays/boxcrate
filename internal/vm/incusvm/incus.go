// Package incusvm is the VM backend on Incus.
//
// It is tested only by the real-Host check (internal/e2e, build tag realhost).
package incusvm

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"

	incus "github.com/lxc/incus/v6/client"
	"github.com/lxc/incus/v6/shared/api"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// DefaultImage is the image of a new VM.
const DefaultImage = "images:ubuntu/24.04/cloud"

// Backend creates VMs on the local Incus server.
type Backend struct {
	c incus.InstanceServer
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
				"limits.cpu":           strconv.Itoa(s.CPU),
				"limits.memory":        fmt.Sprintf("%dGiB", s.MemoryGiB),
				"cloud-init.user-data": s.UserData,
			},
			Devices: map[string]map[string]string{"root": root},
		},
	})
	if err != nil {
		return err
	}
	return op.WaitContext(ctx)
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
