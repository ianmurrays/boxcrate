package netbird

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// PruneState deletes the config of every device under stateDir that keep rejects, such as a VM
// removed while NetBird was down or turned off. It never contacts NetBird: the peers are
// ephemeral, so NetBird drops them on its own.
func PruneState(stateDir string, keep func(device string) bool) error {
	es, err := os.ReadDir(filepath.Join(stateDir, "nb"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, e := range es {
		if name, ok := strings.CutSuffix(e.Name(), ".json"); ok && !keep(name) {
			err = errors.Join(err, os.Remove(filepath.Join(stateDir, "nb", e.Name())))
		}
	}
	return err
}
