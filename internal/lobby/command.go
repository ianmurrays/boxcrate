package lobby

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

// Command is one Lobby command. Each lives in its own file and calls register from init.
type Command struct {
	Name    string
	Args    string // usage after the name, such as "<name>"
	Summary string
	Run     func(c *Call) error
}

var commands = map[string]Command{}

func register(c Command) {
	if _, dup := commands[c.Name]; dup {
		panic("lobby: command registered twice: " + c.Name)
	}
	commands[c.Name] = c
}

func sortedCommands() []Command {
	out := make([]Command, 0, len(commands))
	for _, c := range commands {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Deps is what commands work with.
type Deps struct {
	Store   *store.Store
	VMs     vm.Backend
	VMKey   gossh.Signer // logs in to VMs for `<vm>@boxcrate`
	Devices Devices
	// Publisher gives VMs their Public URL; nil when the install has none.
	Publisher Publisher
	// HTTPSURL returns the VM's NetBird HTTPS URL, or "" if it has none. Nil means none.
	HTTPSURL func(vm string) string
	// LatestVersion returns the newest release's tag, or "" when unknown. Nil means unknown.
	LatestVersion func() string
}

// Call is one run of a command.
type Call struct {
	Deps
	Ctx  context.Context
	Args []string  // positional arguments; --json is already removed
	JSON bool      // --json was given
	In   io.Reader // the session's stdin
	Out  io.Writer
	Err  io.Writer
}

// Print writes v as JSON with --json, and calls text otherwise.
func (c *Call) Print(v any, text func(w io.Writer)) error {
	if c.JSON {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(c.Out, "%s\n", b)
		return err
	}
	text(c.Out)
	return nil
}

// usageError is returned for wrong arguments.
func usageError(cmd Command) error {
	return fmt.Errorf("usage: %s %s", cmd.Name, cmd.Args)
}
