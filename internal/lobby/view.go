package lobby

import (
	"context"
	"errors"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// vmView is a VM as new and ls print it. Its JSON form is part of the Lobby's contract.
type vmView struct {
	Name        string       `json:"name"`
	State       string       `json:"state"`
	Port        int          `json:"port"` // the port the Private URLs proxy to
	PrivateURLs []PrivateURL `json:"private_urls"`
	Visibility  string       `json:"visibility"`           // "private" or "public"
	PublicURL   string       `json:"public_url,omitempty"` // empty when private, or when publishing failed
}

// viewVM reads a VM's current state from the backend.
func (c *Call) viewVM(ctx context.Context, name string) (vmView, error) {
	st, err := c.VMs.State(ctx, name)
	if errors.Is(err, vm.ErrNotFound) {
		st = "missing" // in the store but gone from the backend
	} else if err != nil {
		return vmView{}, err
	}
	port, err := c.Store.Port(ctx, name)
	if err != nil {
		return vmView{}, err
	}
	v := vmView{Name: name, State: st, Port: port, PrivateURLs: c.Devices.URLs(name), Visibility: "private"}
	if public, err := c.Store.Public(ctx, name); err != nil {
		return vmView{}, err
	} else if public {
		v.Visibility = "public"
		if c.Publisher != nil {
			v.PublicURL = c.Publisher.PublicURL(name)
		}
	}
	return v, nil
}
