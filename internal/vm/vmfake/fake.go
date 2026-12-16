// Package vmfake is an in-memory vm.Backend for tests.
package vmfake

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// Backend is an in-memory vm.Backend.
type Backend struct {
	mu      sync.Mutex
	vms     map[string]string // name -> state
	servers map[string]string // "<vm>:<port>" -> address of a dev server, from Serve

	creates  int
	restarts map[string]int

	// FailCreate, when set, makes Create return it without creating the VM.
	FailCreate error
	// FailAfterCreate, when set, makes Create create the VM and then return it, like a failed start.
	FailAfterCreate error
}

func New() *Backend { return &Backend{vms: map[string]string{}} }

// Put adds a VM directly, as if something other than boxcrate made it.
func (b *Backend) Put(name, state string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.vms[name] = state
}

// Names returns the names of every VM in the backend.
func (b *Backend) Names() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for n := range b.vms {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func (b *Backend) Create(_ context.Context, s vm.Spec) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.FailCreate != nil {
		return b.FailCreate
	}
	if _, ok := b.vms[s.Name]; ok {
		return fmt.Errorf("instance %q already exists", s.Name) // as Incus does
	}
	b.vms[s.Name] = vm.Running
	b.creates++
	return b.FailAfterCreate
}

func (b *Backend) State(_ context.Context, name string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	st, ok := b.vms[name]
	if !ok {
		return "", vm.ErrNotFound
	}
	return st, nil
}

func (b *Backend) Delete(_ context.Context, name string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.vms, name)
	return nil
}
