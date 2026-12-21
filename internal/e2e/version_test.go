package e2e

import (
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/release"
)

func withLatest(tag string) Option {
	return func(_ *H, o *daemon.Options) { o.LatestVersion = func() string { return tag } }
}

func setVersion(t *testing.T, v string) {
	old := release.Version
	release.Version = v
	t.Cleanup(func() { release.Version = old })
}

func TestVersionSaysWhenANewerReleaseExists(t *testing.T) {
	setVersion(t, "v0.9.0")
	h := Start(t, withLatest("v0.10.0"))

	var v struct {
		Running, Latest string
		UpdateAvailable bool `json:"update_available"`
	}
	r := h.SSH("version", "--json")
	r.JSON(t, &v)
	if v.Running != "v0.9.0" || v.Latest != "v0.10.0" || !v.UpdateAvailable {
		t.Errorf("version --json = %+v", v)
	}
	if r.Stderr != "" {
		t.Errorf("--json wrote to stderr: %q", r.Stderr)
	}
	for _, args := range [][]string{{"help"}, {"ls"}, {"version"}} {
		r := h.SSH(args...)
		if !strings.Contains(r.Stderr, "boxcrate v0.10.0 is available (running v0.9.0). On the Host: sudo boxcrate upgrade") {
			t.Errorf("%v stderr lacks the notice: %q", args, r.Stderr)
		}
		if strings.Contains(r.Stdout, "available") {
			t.Errorf("%v put the notice on stdout", args)
		}
	}
	if r := h.SSH("ls", "--json"); r.Stderr != "" {
		t.Errorf("ls --json wrote to stderr: %q", r.Stderr)
	}
}

func TestNoNoticeWhenUpToDateOrUnknown(t *testing.T) {
	setVersion(t, "v0.9.0")
	for _, latest := range []string{"v0.9.0", ""} {
		h := Start(t, withLatest(latest))
		if r := h.SSH("help"); strings.Contains(r.Stderr, "available") {
			t.Errorf("latest %q: help shows a notice: %q", latest, r.Stderr)
		}
	}
	h := Start(t) // update_check off: no LatestVersion at all
	var v struct{ Latest string }
	h.SSH("version", "--json").JSON(t, &v)
	if v.Latest != "" {
		t.Errorf("latest = %q with no check", v.Latest)
	}
}
