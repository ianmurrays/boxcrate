package lobby

import (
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
		// Only VMs in the store are boxcrate's; never delete another Incus instance.
		if _, err := c.Store.VM(c.Ctx, name); errors.Is(err, store.ErrNotFound) {
			errs = append(errs, fmt.Errorf("no vm %q", name))
			continue
		} else if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := c.VMs.Delete(c.Ctx, name); err != nil {
			errs = append(errs, fmt.Errorf("delete %s: %w", name, err))
			continue
		}
		// Keep the VM in the store until its Mesh Devices and NetBird proxy service are gone, so
		// running rm again retries what failed.
		if err := c.Devices.Remove(c.Ctx, name); err != nil {
			errs = append(errs, fmt.Errorf("remove the Mesh Devices of %s: %w; run rm %s again", name, err, name))
			continue
		}
		if err := c.Store.DeleteVM(c.Ctx, name); err != nil {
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
