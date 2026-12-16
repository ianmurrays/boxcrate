package lobby

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"

	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

var newCmd = Command{Name: "new", Args: "<name>", Summary: "create and start a VM"}

func init() {
	newCmd.Run = runNew
	register(newCmd)
}

// A VM name is a lowercase DNS label, at most 58 characters so NetBird can use it too. It starts
// with a letter because Incus refuses all-digit names.
var validName = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,56}[a-z0-9])?$`)

func runNew(c *Call) error {
	if len(c.Args) != 1 {
		return usageError(newCmd)
	}
	name := c.Args[0]
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid name %q: use 1 to 58 lowercase letters, digits and hyphens, starting with a letter and not ending with a hyphen", name)
	}
	// Reserve the name first, so two concurrent `new`s can't both create it.
	if err := c.Store.AddVM(c.Ctx, store.VM{Name: name}); errors.Is(err, store.ErrExists) {
		return fmt.Errorf("vm %q already exists", name)
	} else if err != nil {
		return err
	}
	// Finish even if the Owner disconnects: Incus keeps creating, and the store must match it.
	ctx := context.WithoutCancel(c.Ctx)
	// Never touch an instance that something other than boxcrate made.
	if _, err := c.VMs.State(ctx, name); !errors.Is(err, vm.ErrNotFound) {
		if err == nil {
			err = fmt.Errorf("an instance named %q exists but was not created by boxcrate; pick another name", name)
		}
		return errors.Join(err, c.Store.DeleteVM(ctx, name))
	}
	// Join the Mesh Devices first: it is the name check on every Mesh, and cheap to undo.
	if err := c.Devices.Add(ctx, name); err != nil {
		return errors.Join(err, c.Store.DeleteVM(ctx, name))
	}
	if err := c.VMs.Create(ctx, vm.Spec{Name: name}); err != nil {
		// The VM may exist but have failed to start; remove it so no half-made VM is left behind.
		err = errors.Join(err, c.VMs.Delete(ctx, name), c.Devices.Remove(ctx, name), c.Store.DeleteVM(ctx, name))
		return fmt.Errorf("create %s: %w", name, err)
	}
	v, err := c.viewVM(ctx, name)
	if err != nil {
		return err
	}
	return c.Print(v, func(w io.Writer) {
		fmt.Fprintf(w, "%s\t%s\n", v.Name, v.State)
		for _, u := range v.PrivateURLs {
			if !u.Up {
				fmt.Fprintf(w, "%s\tdown until boxcrate restarts with it working\n", u.Mesh)
				continue
			}
			fmt.Fprintf(w, "%s\t%s (port %d; other ports at %s:<3000-9999>)\n", u.Mesh, u.URL, v.Port, u.URL)
		}
	})
}
