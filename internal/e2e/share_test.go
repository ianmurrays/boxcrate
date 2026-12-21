package e2e

import (
	"strings"
	"testing"
)

func TestSharePortChangesTargetAndSurvivesRestart(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	serve(h, "vm1", 5173)

	r := h.SSH("share", "port", "vm1", "5173")

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if _, body := h.Get("https://vm1.tailscale.test/"); body != "port 5173 /" {
		t.Errorf("after share port: %q", body)
	}
	h.Restart(t)
	if _, body := h.Get("https://vm1.tailscale.test/"); body != "port 5173 /" {
		t.Errorf("after restart: %q", body)
	}
	var show struct {
		Port int `json:"port"`
	}
	h.SSH("share", "show", "vm1", "--json").JSON(t, &show)
	if show.Port != 5173 {
		t.Errorf("share show port %d", show.Port)
	}
}

func TestShareShowText(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	out := h.SSH("share", "show", "vm1").Stdout

	for _, s := range []string{"8000", "https://vm1.tailscale.test", "https://vm1.tailscale.test:<3000-9999>"} {
		if !strings.Contains(out, s) {
			t.Errorf("missing %q in:\n%s", s, out)
		}
	}
}

func TestSharePortRefusesBadInput(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"share", "port", "vm1", "0"}, "invalid port"},
		{[]string{"share", "port", "vm1", "65536"}, "invalid port"},
		{[]string{"share", "port", "vm1", "http"}, "invalid port"},
		{[]string{"share", "port", "nope", "3000"}, `no vm "nope"`},
		{[]string{"share", "show", "nope"}, `no vm "nope"`},
		{[]string{"share", "port", "vm1"}, "usage: share"},
		{[]string{"share", "frob"}, "usage: share"},
		{[]string{"share"}, "usage: share"},
	} {
		r := h.SSH(c.args...)
		if r.Exit == 0 || !strings.Contains(r.Stderr, c.want) {
			t.Errorf("%v: exit %d, stderr %q", c.args, r.Exit, r.Stderr)
		}
	}
}
