package lobby

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

var cpCmd = Command{Name: "cp", Args: "<vm> [name]", Summary: "copy a VM, running or stopped; the copy starts private"}

func init() {
	cpCmd.Run = runCp
	register(cpCmd)
}

func runCp(c *Call) error {
	if len(c.Args) < 1 || len(c.Args) > 2 {
		return usageError(cpCmd)
	}
	src := c.Args[0]
	// Only VMs in the store are boxcrate's; never copy another Incus instance.
	sv, err := c.Store.VM(c.Ctx, src)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", src)
	} else if err != nil {
		return err
	}
	port, err := c.Store.Port(c.Ctx, src)
	if err != nil {
		return err
	}
	// The copy keeps its source's size and port, and nothing else, so it starts private.
	name, err := c.reserveName(store.VM{CPU: sv.CPU, MemoryGiB: sv.MemoryGiB, DiskGiB: sv.DiskGiB}, c.Args[1:])
	if err != nil {
		return err
	}
	// Finish even if the Owner disconnects: Incus keeps copying, and the store must match it.
	ctx := context.WithoutCancel(c.Ctx)
	undo := func(err error, more ...error) error {
		return errors.Join(append(append([]error{err}, more...), c.Store.DeleteVM(ctx, name))...)
	}
	if err := c.Store.SetPort(ctx, name, port); err != nil {
		return undo(err)
	}
	// Never touch an instance that something other than boxcrate made.
	if _, err := c.VMs.State(ctx, name); !errors.Is(err, vm.ErrNotFound) {
		if err == nil {
			err = fmt.Errorf("an instance named %q exists but was not created by boxcrate; pick another name", name)
		}
		return undo(err)
	}
	// Join the Mesh Devices first: it is the name check on every Mesh, and cheap to undo.
	if err := c.Devices.Add(ctx, name); err != nil {
		return undo(err)
	}
	if err := c.VMs.Copy(ctx, src, name); err != nil {
		// The copy may exist but have failed to start; remove it so no half-made VM is left behind.
		return fmt.Errorf("copy %s to %s: %w", src, name, undo(err, c.VMs.Delete(ctx, name), c.Devices.Remove(ctx, name)))
	}
	v, err := c.viewVM(ctx, name)
	if err != nil {
		return err
	}
	return c.Print(v, func(w io.Writer) {
		fmt.Fprintf(w, "%s\t%s\n", v.Name, v.State)
		for _, u := range v.PrivateURLs {
			fmt.Fprintf(w, "%s\t%s (port %d; other ports at %s:<3000-9999>)\n", u.Mesh, u.URL, v.Port, u.URL)
		}
	})
}
