package vmfake

import (
	"context"
	"errors"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// Creates returns how many VMs Create has made.
func (b *Backend) Creates() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.creates
}

// Restarts returns how many times the VM was restarted.
func (b *Backend) Restarts(name string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.restarts[name]
}

// setState moves a VM from state from to state to, failing like Incus when it is not in from.
func (b *Backend) setState(name, from, to string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	st, ok := b.vms[name]
	switch {
	case !ok:
		return vm.ErrNotFound
	case st != from && from == vm.Running:
		return errors.New("The instance is already stopped")
	case st != from:
		return errors.New("The instance is already running")
	}
	b.vms[name] = to
	return nil
}

func (b *Backend) Start(_ context.Context, name string) error {
	return b.setState(name, vm.Stopped, vm.Running)
}

// Stop stops a VM in any state but stopped, as Incus stops a frozen or ready VM too.
func (b *Backend) Stop(_ context.Context, name string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch st, ok := b.vms[name]; {
	case !ok:
		return vm.ErrNotFound
	case st == vm.Stopped:
		return errors.New("The instance is already stopped")
	}
	b.vms[name] = vm.Stopped
	return nil
}

func (b *Backend) Restart(_ context.Context, name string) error {
	if err := b.setState(name, vm.Running, vm.Running); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.restarts == nil {
		b.restarts = map[string]int{}
	}
	b.restarts[name]++
	return nil
}

func (b *Backend) Resize(_ context.Context, name string, cpu, memoryGiB, diskGiB int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch st, ok := b.vms[name]; {
	case !ok:
		return vm.ErrNotFound
	case st != vm.Stopped:
		return errors.New("fake: resize needs a stopped VM") // boxcrate's contract, stricter than Incus
	case b.FailResize != nil:
		return b.FailResize
	}
	s := b.specs[name]
	if diskGiB < s.DiskGiB {
		return errors.New("fake: a disk can't shrink") // as Incus refuses for a VM's block volume
	}
	s.CPU, s.MemoryGiB, s.DiskGiB = cpu, memoryGiB, diskGiB
	b.specs[name] = s
	return nil
}
