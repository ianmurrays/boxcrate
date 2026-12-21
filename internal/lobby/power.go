package lobby

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

func init() {
	for _, p := range []struct {
		cmd Command
		// act changes a VM in state st; nil means it is already where the Owner wants it.
		act func(b vm.Backend, st string) func(context.Context, string) error
	}{
		{Command{Name: "stop", Args: "<name>", Summary: "stop a VM, keeping its disk"}, func(b vm.Backend, st string) func(context.Context, string) error {
			if st != vm.Stopped {
				return b.Stop // Incus's own error reaches the Owner for states such as frozen
			}
			return nil
		}},
		{Command{Name: "start", Args: "<name>", Summary: "start a stopped VM"}, func(b vm.Backend, st string) func(context.Context, string) error {
			if st != vm.Running {
				return b.Start
			}
			return nil
		}},
		{Command{Name: "restart", Args: "<name>", Summary: "restart a VM, by force"}, func(b vm.Backend, st string) func(context.Context, string) error {
			if st == vm.Running {
				return b.Restart
			}
			return b.Start
		}},
	} {
		cmd, act := p.cmd, p.act
		cmd.Run = func(c *Call) error { return runPower(c, cmd, act) }
		register(cmd)
	}
}

func runPower(c *Call, cmd Command, act func(vm.Backend, string) func(context.Context, string) error) error {
	if len(c.Args) != 1 {
		return usageError(cmd)
	}
	name := c.Args[0]
	defer c.Devices.Lock(name)() // so a stop can't land inside a resize, which would start the VM again
	// Only VMs in the store are boxcrate's; never touch another Incus instance.
	if _, err := c.Store.VM(c.Ctx, name); errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", name)
	} else if err != nil {
		return err
	}
	v, err := c.viewVM(c.Ctx, name)
	if err != nil {
		return err
	}
	if v.State == "missing" {
		return fmt.Errorf("vm %q is missing from the VM backend; remove it with: rm %s", name, name)
	}
	if f := act(c.VMs, v.State); f != nil {
		if err := f(c.Ctx, name); err != nil {
			return fmt.Errorf("%s %s: %w", cmd.Name, name, err)
		}
		if v, err = c.viewVM(c.Ctx, name); err != nil {
			return err
		}
	}
	return c.Print(v, func(w io.Writer) { fmt.Fprintf(w, "%s\t%s\n", v.Name, v.State) })
}
