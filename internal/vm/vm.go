// Package vm defines the VM backend: what the daemon needs from a hypervisor.
package vm

import (
	"context"
	"errors"
)

// ErrNotFound means the backend has no VM of that name.
var ErrNotFound = errors.New("vm not found")

// States reported by a Backend.
const (
	Running = "running"
	Stopped = "stopped"
)

// ErrUnknownImage means the backend has no VM image of that name.
var ErrUnknownImage = errors.New("unknown image")

// Spec describes a VM to create.
type Spec struct {
	Name               string
	CPU                int // vCPUs
	MemoryGiB, DiskGiB int
	Image              string // "" is the backend's default image
	UserData           string // cloud-init user-data, see UserData
}

// Backend creates and manages VMs.
type Backend interface {
	// Create creates the VM and starts it.
	Create(ctx context.Context, s Spec) error
	// State returns the VM's state, such as Running, or ErrNotFound.
	State(ctx context.Context, name string) (string, error)
	// Start starts a stopped VM. Stop shuts a running VM down, keeping its disk. Restart reboots a
	// running VM, by force so it recovers a stuck one. Each returns ErrNotFound for a missing VM and
	// an error when the VM is not in the state it acts on.
	Start(ctx context.Context, name string) error
	Stop(ctx context.Context, name string) error
	Restart(ctx context.Context, name string) error
	// Delete stops and deletes the VM. A missing VM is not an error.
	Delete(ctx context.Context, name string) error
}
