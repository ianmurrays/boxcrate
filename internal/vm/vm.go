// Package vm defines the VM backend: what the daemon needs from a hypervisor.
package vm

import (
	"context"
	"errors"

	gossh "golang.org/x/crypto/ssh"
)

// ErrNotFound means the backend has no VM of that name.
var ErrNotFound = errors.New("vm not found")

// States reported by a Backend.
const (
	Running = "running"
	Stopped = "stopped"
)

// Spec describes a VM to create. Later options (size, image, setup script) are added as fields.
type Spec struct {
	Name string
}

// Backend creates and manages VMs.
type Backend interface {
	// Create creates the VM and starts it.
	Create(ctx context.Context, s Spec) error
	// State returns the VM's state, such as Running, or ErrNotFound.
	State(ctx context.Context, name string) (string, error)
	// Delete stops and deletes the VM. A missing VM is not an error.
	Delete(ctx context.Context, name string) error
	// SSH returns the host:port of a running VM's sshd and the sshd's host key, so the Lobby can
	// pass `<vm>@boxcrate` sessions through as the user ubuntu.
	SSH(ctx context.Context, name string) (addr string, hostKey gossh.PublicKey, err error)
}
