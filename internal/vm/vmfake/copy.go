package vmfake

import (
	"context"
	"fmt"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// Copy makes dst, running, and leaves src as it was. The copy has none of src's dev servers.
func (b *Backend) Copy(_ context.Context, src, dst string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.vms[src]; !ok {
		return vm.ErrNotFound
	}
	if _, ok := b.vms[dst]; ok {
		return fmt.Errorf("instance %q already exists", dst) // as Incus does
	}
	b.vms[dst] = vm.Running
	return b.FailAfterCopy
}
