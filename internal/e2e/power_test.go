package e2e

import (
	"slices"
	"strings"
	"testing"
)

func lsState(t *testing.T, h *H, name string) string {
	t.Helper()
	var list []lsVM
	h.SSH("ls", "--json").JSON(t, &list)
	for _, v := range list {
		if v.Name == name {
			return v.State
		}
	}
	t.Fatalf("%s not in ls: %v", name, list)
	return ""
}

func TestStopAndStartKeepTheVM(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")

	var got lsVM
	h.SSH("stop", "a", "--json").JSON(t, &got)
	if got != (lsVM{"a", "stopped"}) {
		t.Errorf("stop --json %+v", got)
	}
	if st := lsState(t, h, "a"); st != "stopped" {
		t.Errorf("ls after stop: %s", st)
	}
	if !slices.Equal(h.VMs.Names(), []string{"a"}) {
		t.Errorf("backend VMs %v; a stopped VM keeps its disk", h.VMs.Names())
	}

	h.SSH("start", "a", "--json").JSON(t, &got)
	if got != (lsVM{"a", "running"}) {
		t.Errorf("start --json %+v", got)
	}
	if st := lsState(t, h, "a"); st != "running" {
		t.Errorf("ls after start: %s", st)
	}
	if h.VMs.Creates() != 1 {
		t.Errorf("backend created %d VMs; start must not recreate the VM", h.VMs.Creates())
	}
}

func TestRestart(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")

	r := h.SSH("restart", "a")

	if r.Exit != 0 || !strings.Contains(r.Stdout, "a") || !strings.Contains(r.Stdout, "running") {
		t.Errorf("exit %d, stdout %q, stderr %q", r.Exit, r.Stdout, r.Stderr)
	}
	if h.VMs.Restarts("a") != 1 {
		t.Errorf("restarts %d", h.VMs.Restarts("a"))
	}
}

func TestRestartStartsAStoppedVM(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")
	h.SSH("stop", "a")

	if r := h.SSH("restart", "a"); r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if st := lsState(t, h, "a"); st != "running" {
		t.Errorf("state %s", st)
	}
}

func TestStopAndStartAreIdempotent(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")

	if r := h.SSH("start", "a"); r.Exit != 0 || !strings.Contains(r.Stdout, "running") {
		t.Errorf("start running VM: exit %d, stdout %q, stderr %q", r.Exit, r.Stdout, r.Stderr)
	}
	h.SSH("stop", "a")
	if r := h.SSH("stop", "a"); r.Exit != 0 || !strings.Contains(r.Stdout, "stopped") {
		t.Errorf("stop stopped VM: exit %d, stdout %q, stderr %q", r.Exit, r.Stdout, r.Stderr)
	}
}

func TestPowerCommandsOnUnknownVMFail(t *testing.T) {
	for _, cmd := range []string{"stop", "start", "restart"} {
		t.Run(cmd, func(t *testing.T) {
			h := Start(t)

			r := h.SSH(cmd, "nope")

			if r.Exit == 0 || !strings.Contains(r.Stderr, `no vm "nope"`) {
				t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
			}
		})
	}
}

func TestPowerCommandsLeaveOtherInstancesAlone(t *testing.T) {
	h := Start(t)
	h.VMs.Put("not-ours", "running")

	r := h.SSH("stop", "not-ours")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `no vm "not-ours"`) {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if st, _ := h.VMs.State(t.Context(), "not-ours"); st != "running" {
		t.Errorf("not-ours is %s", st)
	}
}

func TestPowerCommandOnVMGoneFromBackendFails(t *testing.T) {
	h := Start(t)
	h.SSH("new", "a")
	h.VMs.Delete(t.Context(), "a") // removed outside boxcrate

	r := h.SSH("start", "a")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `vm "a" is missing`) {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
}

func TestPowerCommandsNeedOneName(t *testing.T) {
	h := Start(t)

	for _, args := range [][]string{{"stop"}, {"start", "a", "b"}, {"restart"}} {
		r := h.SSH(args...)
		if r.Exit == 0 || !strings.Contains(r.Stderr, "usage: "+args[0]+" <name>") {
			t.Errorf("%v: exit %d, stderr %q", args, r.Exit, r.Stderr)
		}
	}
}
