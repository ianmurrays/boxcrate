package lobby

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/ianmurrays/boxcrate/internal/store"
)

var rmCmd = Command{Name: "rm", Args: "<name> [name...]", Summary: "delete VMs"}

func init() {
	rmCmd.Run = runRm
	register(rmCmd)
}

func runRm(c *Call) error {
	if len(c.Args) == 0 {
		return usageError(rmCmd)
	}
	removed := []string{}
	var errs []error
	for _, name := range c.Args {
		if err := c.rm(name); err != nil {
			errs = append(errs, err)
			continue
		}
		removed = append(removed, name)
	}
	if err := c.Print(map[string][]string{"removed": removed}, func(w io.Writer) {
		for _, n := range removed {
			fmt.Fprintf(w, "removed %s\n", n)
		}
	}); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// rm deletes one VM, holding it against other changes.
func (c *Call) rm(name string) error {
	defer c.Devices.Lock(name)()
	// Finish even if the Owner disconnects: a VM deleted from Incus must not keep its devices.
	ctx := context.WithoutCancel(c.Ctx)
	// Only VMs in the store are boxcrate's; never delete another Incus instance.
	if _, err := c.Store.VM(ctx, name); errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", name)
	} else if err != nil {
		return err
	}
	if err := c.VMs.Delete(ctx, name); err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	// Keep the VM in the store until its Mesh Devices and NetBird proxy service are gone, so
	// running rm again retries what failed.
	if err := c.Devices.Remove(ctx, name); err != nil {
		return fmt.Errorf("remove the Mesh Devices of %s: %w; run rm %s again", name, err, name)
	}
	return c.Store.DeleteVM(ctx, name)
}
