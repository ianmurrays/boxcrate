package e2e

import (
	"strings"
	"testing"
)

type lsVM struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

func TestLsEmptyJSONIsArray(t *testing.T) {
	h := Start(t)

	r := h.SSH("ls", "--json")

	if strings.TrimSpace(r.Stdout) != "[]" {
		t.Errorf("stdout %q", r.Stdout)
	}
}

func TestLsListsEveryVMWithState(t *testing.T) {
	h := Start(t)
	h.SSH("new", "b")
	h.SSH("new", "a")
	h.VMs.Put("b", "stopped") // stopped outside the Lobby

	var got []lsVM
	h.SSH("ls", "--json").JSON(t, &got)
	want := []lsVM{{"a", "running"}, {"b", "stopped"}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %v, want %v", got, want)
	}

	text := h.SSH("ls").Stdout
	for _, s := range []string{"NAME", "STATE", "a", "running", "b", "stopped"} {
		if !strings.Contains(text, s) {
			t.Errorf("text is missing %q:\n%s", s, text)
		}
	}
}

func TestLsShowsOnlyBoxcrateVMs(t *testing.T) {
	h := Start(t)
	h.VMs.Put("not-ours", "running")

	var got []lsVM
	h.SSH("ls", "--json").JSON(t, &got)

	if len(got) != 0 {
		t.Errorf("got %v", got)
	}
}
