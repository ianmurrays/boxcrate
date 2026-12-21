package e2e

import (
	"strings"
	"testing"
)

func TestStrangerKeyIsRefused(t *testing.T) {
	h := Start(t)

	_, err := h.Dial(NewKey(t), "boxcrate", "ls")

	if err == nil || !strings.Contains(err.Error(), "unable to authenticate") {
		t.Fatalf("want auth failure, got %v", err)
	}
}

func TestLobbyIgnoresSSHUser(t *testing.T) {
	h := Start(t)

	// `ssh boxcrate ls` sends the Owner's local user name.
	r, err := h.Dial(h.OwnerKey, "ian", "ls --json")

	if err != nil || r.Exit != 0 {
		t.Fatalf("err %v, exit %d, stderr %q", err, r.Exit, r.Stderr)
	}
}
