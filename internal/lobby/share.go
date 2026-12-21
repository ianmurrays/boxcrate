package lobby

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/ianmurrays/boxcrate/internal/store"
)

var shareCmd = Command{Name: "share", Args: "port <vm> <port> | show <vm> | set-public <vm> | set-private <vm>", Summary: "set or show what a VM's URLs serve, and who can reach them"}

// shareCommands are the subcommands of share, each with its number of arguments.
// Later subcommands, such as set-public, add themselves from init in their own file.
var shareCommands = map[string]struct {
	nargs int
	run   func(c *Call) error
}{
	"port": {2, runSharePort},
	"show": {1, runShareShow},
}

func init() {
	shareCmd.Run = runShare
	register(shareCmd)
}

func runShare(c *Call) error {
	if len(c.Args) == 0 {
		return usageError(shareCmd)
	}
	sub, ok := shareCommands[c.Args[0]]
	if !ok || len(c.Args)-1 != sub.nargs {
		return usageError(shareCmd)
	}
	c.Args = c.Args[1:]
	return sub.run(c)
}

func runSharePort(c *Call) error {
	name := c.Args[0]
	port, err := strconv.Atoi(c.Args[1])
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %q: use 1 to 65535", c.Args[1])
	}
	if err := c.Store.SetPort(c.Ctx, name, port); errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", name)
	} else if err != nil {
		return err
	}
	return runShareShow(c)
}

func runShareShow(c *Call) error {
	name := c.Args[0]
	if _, err := c.Store.VM(c.Ctx, name); errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", name)
	} else if err != nil {
		return err
	}
	v, err := c.viewVM(c.Ctx, name)
	if err != nil {
		return err
	}
	return c.Print(v, func(w io.Writer) {
		fmt.Fprintf(w, "%s proxies to port %d and is %s\n", v.Name, v.Port, v.Visibility)
		if v.PublicURL != "" {
			fmt.Fprintf(w, "public\t%s\n", v.PublicURL)
		}
		fmt.Fprintf(w, "ssh\t%s\n", v.SSH)
		for _, u := range v.PrivateURLs {
			if !u.Up {
				fmt.Fprintf(w, "%s\tdown\n", u.Mesh)
				continue
			}
			fmt.Fprintf(w, "%s\t%s\n", u.Mesh, u.URL)
			if o := otherPorts(u, ""); o != "" {
				fmt.Fprintf(w, "%s\t%s\n", u.Mesh, o)
			}
		}
		printHTTPSURL(w, v)
	})
}
