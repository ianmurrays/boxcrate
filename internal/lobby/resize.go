package lobby

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

var resizeCmd = Command{
	Name:    "resize",
	Args:    "<name> [--cpu N] [--memory GiB] [--disk GiB]",
	Summary: "change a VM's size; restarts a running VM, and the disk only grows",
}

func init() {
	resizeCmd.Run = runResize
	register(resizeCmd)
}

func runResize(c *Call) error {
	name, want, err := parseResize(c.Args)
	if err != nil {
		return err
	}
	defer c.Devices.Lock(name)()
	// Finish even if the Owner disconnects: a VM stopped for the resize must start again.
	ctx := context.WithoutCancel(c.Ctx)
	// Only VMs in the store are boxcrate's; never touch another Incus instance.
	cur, err := c.Store.VM(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", name)
	} else if err != nil {
		return err
	}
	want.Name = name
	if want.CPU == 0 {
		want.CPU = cur.CPU
	}
	if want.MemoryGiB == 0 {
		want.MemoryGiB = cur.MemoryGiB
	}
	if want.DiskGiB == 0 {
		want.DiskGiB = cur.DiskGiB
	}
	if want.DiskGiB < cur.DiskGiB {
		return fmt.Errorf("the disk of %s is %dGiB and can only grow", name, cur.DiskGiB)
	}
	v, err := c.viewVM(ctx, name)
	if err != nil {
		return err
	}
	if v.State == "missing" {
		return fmt.Errorf("vm %q is missing from the VM backend; remove it with: rm %s", name, name)
	}
	if want != cur {
		if err := c.resize(ctx, want, v.State != vm.Stopped); err != nil {
			return fmt.Errorf("resize %s: %w", name, err)
		}
		if v, err = c.viewVM(ctx, name); err != nil {
			return err
		}
	}
	return c.Print(v, func(w io.Writer) {
		fmt.Fprintf(w, "%s\t%s\t%d vCPU\t%dGiB memory\t%dGiB disk\n", v.Name, v.State, v.CPU, v.MemoryGiB, v.DiskGiB)
	})
}

// resize stops the VM unless it is stopped already, resizes it, records the new size and starts it again.
func (c *Call) resize(ctx context.Context, v store.VM, running bool) error {
	if running { // Incus counts frozen and ready VMs as running too
		if err := c.VMs.Stop(ctx, v.Name); err != nil {
			return err
		}
	}
	err := c.VMs.Resize(ctx, v.Name, v.CPU, v.MemoryGiB, v.DiskGiB)
	if err == nil {
		err = c.Store.ResizeVM(ctx, v)
	}
	if running { // start it again even when the resize failed; a size the Host can't boot leaves it stopped
		err = errors.Join(err, c.VMs.Start(ctx, v.Name))
	}
	return err
}

// parseResize parses resize's arguments; a size left out is 0.
func parseResize(argv []string) (string, store.VM, error) {
	var v store.VM
	fs := flag.NewFlagSet("resize", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Var(count{&v.CPU}, "cpu", "")
	fs.Var(gib{&v.MemoryGiB}, "memory", "")
	fs.Var(gib{&v.DiskGiB}, "disk", "")
	var args []string
	for { // flags may come before or after the name
		if err := fs.Parse(argv); err != nil {
			return "", v, err
		}
		if fs.NArg() == 0 {
			break
		}
		args = append(args, fs.Arg(0))
		argv = fs.Args()[1:]
	}
	if len(args) != 1 || v == (store.VM{}) {
		return "", v, usageError(resizeCmd)
	}
	return args[0], v, nil
}
