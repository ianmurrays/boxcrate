package tailscale

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPruneStateDropsOnlyDevicesNotKept(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"boxcrate", "vm1", "gone"} {
		os.MkdirAll(filepath.Join(dir, "ts", n), 0o700)
	}

	if err := PruneState(dir, func(n string) bool { return n == "boxcrate" || n == "vm1" }); err != nil {
		t.Fatal(err)
	}

	es, _ := os.ReadDir(filepath.Join(dir, "ts"))
	var got []string
	for _, e := range es {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, []string{"boxcrate", "vm1"}) {
		t.Errorf("left %v", got)
	}
	if err := PruneState(t.TempDir(), func(string) bool { return false }); err != nil {
		t.Errorf("no state dir: %v", err)
	}
}
