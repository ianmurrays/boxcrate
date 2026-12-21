package incusvm

import (
	"context"
	"fmt"
	"maps"
	"strconv"

	"github.com/lxc/incus/v6/shared/api"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

func (b *Backend) setState(ctx context.Context, name string, req api.InstanceStatePut) error {
	op, err := b.c.UpdateInstanceState(name, req, "")
	if api.StatusErrorCheck(err, 404) {
		return vm.ErrNotFound
	}
	if err != nil {
		return err
	}
	return op.WaitContext(ctx)
}

func (b *Backend) Start(ctx context.Context, name string) error {
	return b.setState(ctx, name, api.InstanceStatePut{Action: "start"})
}

// Stop asks the guest to shut down and forces it off if it has not after 30 s.
// A user stop records the VM as stopped, so Incus leaves it stopped after a Host reboot.
func (b *Backend) Stop(ctx context.Context, name string) error {
	err := b.setState(ctx, name, api.InstanceStatePut{Action: "stop", Timeout: 30})
	if err == nil || err == vm.ErrNotFound || ctx.Err() != nil { // never force off a VM because the Owner hung up
		return err
	}
	if st, serr := b.State(ctx, name); serr == nil && st == vm.Stopped {
		return nil // stopped after all, such as when the shutdown finished as the timeout hit
	}
	return b.setState(ctx, name, api.InstanceStatePut{Action: "stop", Force: true})
}

// Restart forces the VM off and starts it again: restart is for a stuck VM, which ignores ACPI.
func (b *Backend) Restart(ctx context.Context, name string) error {
	return b.setState(ctx, name, api.InstanceStatePut{Action: "restart", Force: true})
}

func (b *Backend) Resize(ctx context.Context, name string, cpu, memoryGiB, diskGiB int) error {
	inst, etag, err := b.c.GetInstance(name)
	if api.StatusErrorCheck(err, 404) {
		return vm.ErrNotFound
	}
	if err != nil {
		return err
	}
	root := inst.Devices["root"]
	if root == nil { // inherited from the profile: give the instance its own, as Create does
		root = maps.Clone(inst.ExpandedDevices["root"])
		if root == nil {
			return fmt.Errorf("instance %q has no root disk", name)
		}
		inst.Devices["root"] = root
	}
	root["size"] = fmt.Sprintf("%dGiB", diskGiB)
	inst.Config["limits.cpu"] = strconv.Itoa(cpu)
	inst.Config["limits.memory"] = fmt.Sprintf("%dGiB", memoryGiB)
	op, err := b.c.UpdateInstance(name, inst.Writable(), etag)
	if err != nil {
		return err
	}
	return op.WaitContext(ctx)
}
