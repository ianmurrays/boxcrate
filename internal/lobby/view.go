package lobby

import (
	"context"
	"errors"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// vmView is a VM as new and ls print it. Its JSON form is part of the Lobby's contract.
type vmView struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// viewVM reads a VM's current state from the backend.
func (c *Call) viewVM(ctx context.Context, name string) (vmView, error) {
	st, err := c.VMs.State(ctx, name)
	if errors.Is(err, vm.ErrNotFound) {
		st = "missing" // in the store but gone from the backend
	} else if err != nil {
		return vmView{}, err
	}
	return vmView{Name: name, State: st}, nil
}
