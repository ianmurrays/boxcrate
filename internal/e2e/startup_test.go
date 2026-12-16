package e2e

import (
	"slices"
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/daemon"
)

func TestLobbyJoinsMeshAsBoxcrate(t *testing.T) {
	h := Start(t)

	if got := h.Mesh.Devices(); !slices.Equal(got, []string{"boxcrate"}) {
		t.Errorf("mesh devices %v", got)
	}
}

func TestStartFailsWhenLobbyNameIsTaken(t *testing.T) {
	h, err := TryStart(t, func(h *H, _ *daemon.Options) { h.Mesh.Taken("boxcrate") })

	if err == nil || !strings.Contains(err.Error(), `"boxcrate-1"`) {
		t.Fatalf("want a taken-name error, got %v", err)
	}
	if got := h.Mesh.Devices(); len(got) != 0 {
		t.Errorf("devices left on the mesh: %v", got)
	}
}
