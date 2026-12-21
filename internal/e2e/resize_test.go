package e2e

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

type resized struct {
	Name      string `json:"name"`
	State     string `json:"state"`
	CPU       int    `json:"cpu"`
	MemoryGiB int    `json:"memory_gib"`
	DiskGiB   int    `json:"disk_gib"`
}

func TestResizeRunningVMRestartsItWithTheNewSize(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")

	var got resized
	h.SSH("resize", "--memory", "8G", "a", "--disk=40", "--json").JSON(t, &got)

	if want := (resized{"a", "running", 2, 8, 40}); got != want {
		t.Errorf("resize --json %+v, want %+v", got, want)
	}
	if s := h.VMs.Spec("a"); s.CPU != 2 || s.MemoryGiB != 8 || s.DiskGiB != 40 {
		t.Errorf("backend spec %+v", s)
	}
}

// Incus counts a guest that reported ready, or a frozen one, as running: resize must stop it too.
func TestResizeStopsAVMThatIsNeitherRunningNorStopped(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")
	h.VMs.Put("a", "ready")

	if r := h.SSH("resize", "a", "--cpu", "4"); r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if s := h.VMs.Spec("a"); s.CPU != 4 {
		t.Errorf("backend spec %+v", s)
	}
	if st := lsState(t, h, "a"); st != "running" {
		t.Errorf("state %s; resize must start the VM again", st)
	}
}

func TestResizeShrinksCPUAndMemoryAndLeavesAStoppedVMStopped(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a", "--cpu", "4", "--memory", "8")
	h.SSH("stop", "a")

	var got resized
	h.SSH("resize", "a", "--cpu", "1", "--memory", "2", "--json").JSON(t, &got)

	if want := (resized{"a", "stopped", 1, 2, 20}); got != want {
		t.Errorf("resize --json %+v, want %+v", got, want)
	}
	if s := h.VMs.Spec("a"); s.CPU != 1 || s.MemoryGiB != 2 {
		t.Errorf("backend spec %+v", s)
	}
}

func TestResizeRefusesToShrinkTheDisk(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")

	r := h.SSH("resize", "a", "--disk", "10", "--cpu", "4")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "can only grow") {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if s := h.VMs.Spec("a"); s.CPU != 2 || s.DiskGiB != 20 {
		t.Errorf("backend spec %+v; a refused resize changes nothing", s)
	}
	if st := lsState(t, h, "a"); st != "running" {
		t.Errorf("state %s; a refused resize must not stop the VM", st)
	}
}

func TestResizeFailureStartsTheVMAgainAndKeepsTheOldSize(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")
	h.VMs.FailResize = errors.New("boom")

	r := h.SSH("resize", "a", "--cpu", "4")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "boom") {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if st := lsState(t, h, "a"); st != "running" {
		t.Errorf("state %s", st)
	}
	var list []sized
	h.SSH("ls", "--json").JSON(t, &list)
	if want := []sized{{"a", 2, 4, 20}}; !slices.Equal(list, want) {
		t.Errorf("ls %+v, want %+v", list, want)
	}
}

func TestResizeArgumentErrors(t *testing.T) {
	h := Start(t)
	h.VMs.Put("not-ours", "running")

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"resize", "a"}, "usage: resize <name>"}, // no size given
		{[]string{"resize", "a", "b", "--cpu", "2"}, "usage: resize <name>"},
		{[]string{"resize", "nope", "--cpu", "2"}, `no vm "nope"`},
		{[]string{"resize", "not-ours", "--cpu", "2"}, `no vm "not-ours"`},
	} {
		if r := h.SSH(c.args...); r.Exit == 0 || !strings.Contains(r.Stderr, c.want) {
			t.Errorf("%v: exit %d, stderr %q", c.args, r.Exit, r.Stderr)
		}
	}
}
