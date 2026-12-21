package e2e

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRmWhileTheDaemonRejoinsLeavesNoDevice(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	reached, release := h.Mesh.Hold("vm1")
	started := make(chan error)
	go func() { started <- h.RestartWith(t, h.Mesh) }()
	<-reached // the Lobby serves; vm1's device is still joining

	rmDone := make(chan Result)
	go func() { rmDone <- h.SSH("rm", "vm1") }()
	var r Result
	select {
	case r = <-rmDone: // rm did not wait for the join
	case <-time.After(100 * time.Millisecond):
	}
	release()
	if err := <-started; err != nil {
		t.Fatal(err)
	}
	if r.Stdout == "" && r.Stderr == "" {
		r = <-rmDone
	}

	if r.Exit != 0 {
		t.Fatalf("rm: exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if devs := h.Mesh.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
		t.Errorf("devices %v after rm", devs)
	}
	if out := h.SSH("ls").Stdout; strings.Contains(out, "vm1") {
		t.Errorf("ls:\n%s", out)
	}
}
