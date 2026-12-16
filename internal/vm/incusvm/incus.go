// Package incusvm is the VM backend on Incus.
//
// It is tested only by the real-Host check (internal/e2e, build tag realhost).
package incusvm

import (
	"context"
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
			// boot.autostart stays unset: Incus then restores each VM's last power state.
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
