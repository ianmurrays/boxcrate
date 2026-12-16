package tailscale

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// PruneState deletes the state of every device under stateDir that keep rejects, such as a VM
// removed while Tailscale was down or turned off. It never contacts Tailscale: the nodes are
// ephemeral, so Tailscale drops them on its own.
func PruneState(stateDir string, keep func(device string) bool) error {
	es, err := os.ReadDir(filepath.Join(stateDir, "ts"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, e := range es {
		if !keep(e.Name()) {
			err = errors.Join(err, os.RemoveAll(filepath.Join(stateDir, "ts", e.Name())))
		}
	}
	return err
}
