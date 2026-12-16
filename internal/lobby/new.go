package lobby

import (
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

// A VM name is a lowercase DNS label, at most 58 characters so NetBird can use it too.
var validName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,56}[a-z0-9])?$`)

func runNew(c *Call) error {
	if len(c.Args) != 1 {
		return usageError(newCmd)
	}
	name := c.Args[0]
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid name %q: use 1 to 58 lowercase letters, digits and hyphens, not starting or ending with a hyphen", name)
	}
	// Reserve the name first, so two concurrent `new`s can't both create it.
	if err := c.Store.AddVM(c.Ctx, store.VM{Name: name}); errors.Is(err, store.ErrExists) {
		return fmt.Errorf("vm %q already exists", name)
	} else if err != nil {
		return err
	}
	if err := c.VMs.Create(c.Ctx, vm.Spec{Name: name}); err != nil {
		if derr := c.Store.DeleteVM(c.Ctx, name); derr != nil {
			err = errors.Join(err, derr)
		}
		return fmt.Errorf("create %s: %w", name, err)
	}
	v, err := c.viewVM(c.Ctx, name)
	if err != nil {
		return err
	}
	return c.Print(v, func(w io.Writer) { fmt.Fprintf(w, "%s\t%s\n", v.Name, v.State) })
}
