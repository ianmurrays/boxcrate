// Package vmfake is an in-memory vm.Backend for tests.
package vmfake

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"sync"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// Backend is an in-memory vm.Backend.
type Backend struct {
	mu      sync.Mutex
	vms     map[string]string // name -> state
	ssh     map[string]sshd   // name -> the VM's fake sshd
	specs   map[string]vm.Spec
	servers map[string]string // "<vm>:<port>" -> address of a dev server, from Serve

	// Images are the images Create accepts besides "" (the default image).
	Images   []string
	creates  int
	restarts map[string]int

	// FailCreate, when set, makes Create return it without creating the VM.
	FailCreate error
	// FailAfterCreate, when set, makes Create create the VM and then return it, like a failed start.
	FailAfterCreate error
	// FailAfterCopy, when set, makes Copy create the copy and then return it, like a failed start.
	FailAfterCopy error
	// FailResize, when set, makes Resize return it without resizing the VM.
	FailResize error
}

type sshd struct {
	addr    string
	hostKey gossh.PublicKey
}

func New() *Backend {
	return &Backend{
		vms:    map[string]string{},
		ssh:    map[string]sshd{},
		specs:  map[string]vm.Spec{},
		Images: []string{"images:ubuntu/24.04/cloud", "images:debian/12/cloud"},
	}
}

// ServeSSH makes SSH report addr and hostKey as the VM's sshd.
func (b *Backend) ServeSSH(name, addr string, hostKey gossh.PublicKey) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ssh[name] = sshd{addr, hostKey}
}

func (b *Backend) SSH(_ context.Context, name string) (string, gossh.PublicKey, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.vms[name]; !ok {
		return "", nil, vm.ErrNotFound
	}
	d, ok := b.ssh[name]
	if !ok {
		return "", nil, fmt.Errorf("vm %q has no sshd", name)
	}
	return d.addr, d.hostKey, nil
}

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

// Spec returns the Spec a VM was created with.
func (b *Backend) Spec(name string) vm.Spec {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.specs[name]
}

func (b *Backend) Create(_ context.Context, s vm.Spec) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.FailCreate != nil {
		return b.FailCreate
	}
	if s.Image != "" && !slices.Contains(b.Images, s.Image) {
		return fmt.Errorf("%w %q", vm.ErrUnknownImage, s.Image)
	}
	if _, ok := b.vms[s.Name]; ok {
		return fmt.Errorf("instance %q already exists", s.Name) // as Incus does
	}
	b.vms[s.Name] = vm.Running
	b.specs[s.Name] = s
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
	delete(b.specs, name)
	return nil
}
