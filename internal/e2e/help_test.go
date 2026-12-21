package e2e

import (
	"strings"
	"testing"
)

func TestNoCommandPrintsHelp(t *testing.T) {
	h := Start(t)

	r := h.SSH()

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	for _, cmd := range []string{"new [name]", "ls", "rm <name> [name...]", "--json"} {
		if !strings.Contains(r.Stdout, cmd) {
			t.Errorf("help is missing %q:\n%s", cmd, r.Stdout)
		}
	}
}

func TestUnknownCommandFails(t *testing.T) {
	h := Start(t)

	r := h.SSH("frobnicate")

	if r.Exit == 0 {
		t.Fatalf("exit 0, stdout %q", r.Stdout)
	}
	if !strings.Contains(r.Stderr, `unknown command "frobnicate"`) {
		t.Errorf("stderr %q", r.Stderr)
	}
}
