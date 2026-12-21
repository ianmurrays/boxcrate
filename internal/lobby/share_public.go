package lobby

import (
	"context"
	"errors"
	"fmt"

	"github.com/ianmurrays/boxcrate/internal/store"
)

// Publisher publishes VMs through the install's Publisher.
type Publisher interface {
	// Publish gives the VM its Public URL, serving its proxied port, and returns the URL.
	Publish(ctx context.Context, vm string) (string, error)
	// Unpublish takes the VM's Public URL off the internet at once.
	Unpublish(ctx context.Context, vm string) error
	// PublicURL is the VM's Public URL, or "" when it is not published.
	PublicURL(vm string) string
}

func init() {
	shareCommands["set-public"] = struct {
		nargs int
		run   func(c *Call) error
	}{1, runSetPublic}
	shareCommands["set-private"] = struct {
		nargs int
		run   func(c *Call) error
	}{1, runSetPrivate}
}

func runSetPublic(c *Call) error {
	name := c.Args[0]
	if c.Publisher == nil {
		return errors.New("this install has no Publisher, so no VM can be public; choose one in boxcrate setup")
	}
	// One change of visibility at a time, so the store and what is published can't diverge.
	defer c.Devices.Lock(name)()
	if _, err := c.Store.VM(c.Ctx, name); errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", name)
	} else if err != nil {
		return err
	}
	// Finish even if the Owner disconnects, so the store matches what is published.
	ctx := context.WithoutCancel(c.Ctx)
	if _, err := c.Publisher.Publish(ctx, name); err != nil {
		return fmt.Errorf("publish %s: %w", name, err)
	}
	if err := c.Store.SetPublic(ctx, name, true); err != nil {
		return errors.Join(err, c.Publisher.Unpublish(ctx, name))
	}
	return runShareShow(c)
}

func runSetPrivate(c *Call) error {
	name := c.Args[0]
	defer c.Devices.Lock(name)()
	if _, err := c.Store.VM(c.Ctx, name); errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no vm %q", name)
	} else if err != nil {
		return err
	}
	ctx := context.WithoutCancel(c.Ctx)
	// Record private first: if unpublishing fails, a restart still leaves the VM private.
	if err := c.Store.SetPublic(ctx, name, false); err != nil {
		return err
	}
	if c.Publisher != nil {
		if err := c.Publisher.Unpublish(ctx, name); err != nil {
			return fmt.Errorf("unpublish %s: %w", name, err)
		}
	}
	return runShareShow(c)
}
