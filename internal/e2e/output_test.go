package e2e

import (
	"errors"
	"strings"
	"testing"
)

func TestEveryVMViewGivesTheSSHDestination(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	for _, c := range []struct {
		vm   string
		args []string
	}{
		{"vm2", []string{"new", "vm2"}},
		{"vm3", []string{"cp", "vm1", "vm3"}},
		{"vm4", []string{"new", "vm4", "--json"}},
		{"vm5", []string{"cp", "vm1", "vm5", "--json"}},
		{"vm1", []string{"share", "show", "vm1"}},
		{"vm1", []string{"share", "show", "vm1", "--json"}},
		{"vm1", []string{"ls"}},
		{"vm1", []string{"ls", "--json"}},
	} {
		want := c.vm + "@boxcrate"
		if c.args[len(c.args)-1] == "--json" {
			want = `"ssh": "` + want + `"`
		}
		if out := h.SSH(c.args...).Stdout; !strings.Contains(out, want) {
			t.Errorf("%v lacks %s:\n%s", c.args, want, out)
		}
	}
}

func TestNetBirdURLPromisesNoOtherPorts(t *testing.T) {
	h := Start(t, WithNetBird())
	h.SSH("new", "vm1")

	for _, args := range [][]string{{"new", "vm2"}, {"cp", "vm1", "vm3"}, {"share", "show", "vm1"}} {
		out := h.SSH(args...).Stdout
		if strings.Contains(out, "netbird.test:<3000-9999>") {
			t.Errorf("%v promises other ports on NetBird:\n%s", args, out)
		}
		if !strings.Contains(out, "tailscale.test:<3000-9999>") {
			t.Errorf("%v lost the port range on Tailscale:\n%s", args, out)
		}
	}
}

func TestCpPrintsLikeNew(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")

	out := h.SSH("cp", "vm1", "vm2").Stdout

	if !strings.Contains(out, "https://vm2.prx.test") {
		t.Errorf("cp lacks the NetBird HTTPS URL:\n%s", out)
	}
}

func TestCpMarksADownMeshDown(t *testing.T) {
	h := Start(t, WithNetBird())
	h.SSH("new", "vm1")
	h.NetBird.Fail = errors.New("netbird is down")
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}

	out := h.SSH("cp", "vm1", "vm2").Stdout

	if !strings.Contains(out, "netbird\tdown") || strings.Contains(out, "\t (port") {
		t.Errorf("cp output:\n%s", out)
	}
}

func TestTheNameBoxcrateIsReservedForTheLobby(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	for _, args := range [][]string{{"new", "boxcrate"}, {"cp", "vm1", "boxcrate"}} {
		r := h.SSH(args...)
		if r.Exit == 0 || !strings.Contains(r.Stderr, `"boxcrate" is the Lobby's name`) {
			t.Errorf("%v: exit %d, stderr %q", args, r.Exit, r.Stderr)
		}
	}
	if help := h.SSH("help").Stdout; !strings.Contains(help, "ssh boxcrate@boxcrate") {
		t.Errorf("help does not say how to reach the Lobby always:\n%s", help)
	}
}
