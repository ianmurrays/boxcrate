package e2e

import (
	"slices"
	"strings"
	"testing"
)

func TestRmDeletesVMs(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")
	h.SSH("new", "b")
	h.SSH("new", "c")

	r := h.SSH("rm", "a", "c")

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.VMs.Names(); !slices.Equal(got, []string{"b"}) {
		t.Errorf("backend VMs %v", got)
	}
	var list []lsVM
	h.SSH("ls", "--json").JSON(t, &list)
	if len(list) != 1 || list[0].Name != "b" {
		t.Errorf("ls %v", list)
	}
}

func TestRmJSON(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")

	var got struct {
		Removed []string `json:"removed"`
	}
	h.SSH("rm", "a", "--json").JSON(t, &got)

	if !slices.Equal(got.Removed, []string{"a"}) {
		t.Errorf("got %+v", got)
	}
}

func TestRmRefusesVMsBoxcrateDidNotCreate(t *testing.T) {
	h := Start(t)
	h.VMs.Put("not-ours", "running")
	h.SSH("new", "a")

	r := h.SSH("rm", "not-ours", "a")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `no vm "not-ours"`) {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.VMs.Names(); !slices.Equal(got, []string{"not-ours"}) {
		t.Errorf("backend VMs %v; want only not-ours left", got)
	}
}

func TestRmNeedsAName(t *testing.T) {
	h := Start(t)

	r := h.SSH("rm")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "usage: rm <name> [name...]") {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
}
