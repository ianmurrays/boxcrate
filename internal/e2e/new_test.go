package e2e

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestNewCreatesAndStartsVM(t *testing.T) {
	h := Start(t)

	r := h.SSH("new", "vm1")

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "vm1") || !strings.Contains(r.Stdout, "running") {
		t.Errorf("stdout %q", r.Stdout)
	}
	if got := h.VMs.Names(); !slices.Equal(got, []string{"vm1"}) {
		t.Errorf("backend VMs %v", got)
	}
}

func TestNewJSON(t *testing.T) {
	h := Start(t)

	r := h.SSH("new", "vm1", "--json")

	var got map[string]any
	r.JSON(t, &got)
	if got["name"] != "vm1" || got["state"] != "running" {
		t.Errorf("got %v", got)
	}
}

func TestNewRefusesTakenName(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	r := h.SSH("new", "vm1")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `"vm1" already exists`) {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
}

func TestNewRefusesBadNames(t *testing.T) {
	h := Start(t)

	for _, name := range []string{"Vm1", "-vm", "vm_1", "a.b", "123", "1vm", strings.Repeat("a", 59)} {
		r := h.SSH("new", name)
		if r.Exit == 0 || !strings.Contains(r.Stderr, "invalid name") {
			t.Errorf("%q: exit %d, stderr %q", name, r.Exit, r.Stderr)
		}
	}
	if got := h.VMs.Names(); len(got) != 0 {
		t.Errorf("backend VMs %v", got)
	}
}

func TestNewNeedsExactlyOneName(t *testing.T) {
	h := Start(t)

	for _, args := range [][]string{{"new"}, {"new", "a", "b"}} {
		r := h.SSH(args...)
		if r.Exit == 0 || !strings.Contains(r.Stderr, "usage: new <name>") {
			t.Errorf("%v: exit %d, stderr %q", args, r.Exit, r.Stderr)
		}
	}
}

func TestNewBackendFailureLeavesNoVM(t *testing.T) {
	h := Start(t)
	h.VMs.FailCreate = errors.New("incus is down")

	r := h.SSH("new", "vm1")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "incus is down") {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	h.VMs.FailCreate = nil
	var list []any
	h.SSH("ls", "--json").JSON(t, &list)
	if len(list) != 0 {
		t.Errorf("ls after failed new: %v", list)
	}
}

func TestNewRefusesInstanceBoxcrateDidNotCreate(t *testing.T) {
	h := Start(t)
	h.VMs.Put("not-ours", "stopped")

	r := h.SSH("new", "not-ours")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "not created by boxcrate") {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if st, _ := h.VMs.State(t.Context(), "not-ours"); st != "stopped" {
		t.Errorf("instance state changed to %q", st)
	}
	var list []lsVM
	h.SSH("ls", "--json").JSON(t, &list)
	if len(list) != 0 {
		t.Errorf("ls %v", list)
	}
}

func TestNewCleansUpWhenStartFailsAfterCreate(t *testing.T) {
	h := Start(t)
	h.VMs.FailAfterCreate = errors.New("start failed")

	r := h.SSH("new", "vm1")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "start failed") {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.VMs.Names(); len(got) != 0 {
		t.Errorf("backend VMs %v", got)
	}
}
