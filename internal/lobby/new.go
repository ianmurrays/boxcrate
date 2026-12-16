package lobby

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

var newCmd = Command{
	Name:    "new",
	Args:    "[name] [--cpu N] [--memory GiB] [--disk GiB] [--image IMAGE] [--setup-script SCRIPT|/dev/stdin]",
	Summary: "create and start a VM",
}

func init() {
	newCmd.Run = runNew
	register(newCmd)
}

// A VM name is a lowercase DNS label, at most 58 characters so NetBird can use it too. It starts
// with a letter because Incus refuses all-digit names.
var validName = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,56}[a-z0-9])?$`)

// newOptions are new's flags.
type newOptions struct {
	cpu, memoryGiB, diskGiB int
	image, setupScript      string
}

func runNew(c *Call) error {
	o, args, err := parseNew(c.Args)
	if err != nil {
		return err
	}
	if len(args) > 1 {
		return usageError(newCmd)
	}
	script, keys, err := c.setupScriptAndKeys(o.setupScript)
	if err != nil {
		return err
	}
	sv := store.VM{CPU: o.cpu, MemoryGiB: o.memoryGiB, DiskGiB: o.diskGiB}
	if sv.Name, err = c.reserveName(sv, args); err != nil {
		return err
	}
	name := sv.Name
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
	spec := vm.Spec{
		Name: name, CPU: o.cpu, MemoryGiB: o.memoryGiB, DiskGiB: o.diskGiB, Image: o.image,
		AuthorizedKeys: keys, SetupScript: script,
	}
	if err := c.VMs.Create(ctx, spec); err != nil {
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
		printHTTPSURL(w, v)
	})
}

// parseNew parses new's flags, which may come before or after the name, and returns the
// positional arguments.
func parseNew(argv []string) (newOptions, []string, error) {
	o := newOptions{cpu: 2, memoryGiB: 4, diskGiB: 20}
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Var(count{&o.cpu}, "cpu", "")
	fs.Var(gib{&o.memoryGiB}, "memory", "")
	fs.Var(gib{&o.diskGiB}, "disk", "")
	fs.StringVar(&o.image, "image", "", "")
	fs.StringVar(&o.setupScript, "setup-script", "", "")
	var args []string
	for {
		if err := fs.Parse(argv); err != nil {
			return o, nil, err
		}
		if fs.NArg() == 0 {
			return o, args, nil
		}
		args = append(args, fs.Arg(0))
		argv = fs.Args()[1:]
	}
}

// count is a flag holding a positive integer.
type count struct{ p *int }

func (c count) String() string {
	if c.p == nil {
		return ""
	}
	return strconv.Itoa(*c.p)
}

func (c count) Set(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return fmt.Errorf("want a positive whole number, got %q", s)
	}
	*c.p = n
	return nil
}

// gib is a flag holding a positive whole number of GiB: "8", "8G", "8GB" or "8GiB".
type gib struct{ p *int }

func (g gib) String() string { return count(g).String() }

func (g gib) Set(s string) error {
	n := s
	for _, unit := range []string{"GiB", "GB", "G"} {
		if t, ok := strings.CutSuffix(s, unit); ok {
			n = t
			break
		}
	}
	if err := (count{g.p}).Set(n); err != nil {
		return fmt.Errorf("want a whole number of GiB such as 8 or 8GiB, got %q", s)
	}
	return nil
}

// reserveName records v in the store under the name in args, or a generated one when args is
// empty, and returns the name. Reserving first means two concurrent `new`s can't both create it.
func (c *Call) reserveName(v store.VM, args []string) (string, error) {
	if len(args) == 1 {
		v.Name = args[0]
		if !validName.MatchString(v.Name) {
			return "", fmt.Errorf("invalid name %q: use 1 to 58 lowercase letters, digits and hyphens, starting with a letter and not ending with a hyphen", v.Name)
		}
		if err := c.Store.AddVM(c.Ctx, v); errors.Is(err, store.ErrExists) {
			return "", fmt.Errorf("vm %q already exists", v.Name)
		} else if err != nil {
			return "", err
		}
		return v.Name, nil
	}
	for range 20 {
		v.Name = generateName()
		if err := c.Store.AddVM(c.Ctx, v); errors.Is(err, store.ErrExists) {
			continue
		} else if err != nil {
			return "", err
		}
		return v.Name, nil
	}
	return "", errors.New("could not generate a free name; give one: new <name>")
}
