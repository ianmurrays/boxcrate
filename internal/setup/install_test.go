package setup

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/config"
)

func install() *Install {
	return &Install{
		Config:  config.Config{StateDir: "/var/lib/boxcrate", SecretsFile: "/etc/boxcrate/secrets.json", OwnerKeys: []string{ownerKey}, Tailscale: config.Tailscale{Enabled: true, Tag: "tag:boxcrate"}, Publisher: "tailscale-funnel"},
		Secrets: config.Secrets{TailscaleOAuthClientSecret: "tskey-client-x"},
	}
}

func TestPlanWritesTheConfigAndSecretsThenStartsTheDaemon(t *testing.T) {
	f := freshHost()
	f.Config = false
	o := opts
	o.Install = install()
	steps, notes, err := Plan(f, o)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(notes, "\n"), "not started") {
		t.Errorf("notes say the daemon won't start: %q", notes)
	}
	// First, so a declined Host step doesn't lose the credentials the Owner just entered.
	w, d := steps[0], steps[len(steps)-1]
	if w.Title != "Write the config and the secrets" || len(w.Files) != 2 || w.Files[0].Path != "/etc/boxcrate/config.json" || w.Files[0].Secret || w.Files[1].Path != "/etc/boxcrate/secrets.json" || !w.Files[1].Secret {
		t.Fatalf("write step %+v", w)
	}
	if got := args(d.Commands); !reflect.DeepEqual(got, []string{"systemctl daemon-reload", "systemctl enable boxcrate.service", "sh -c systemctl reset-failed boxcrate.service 2>/dev/null || true", "systemctl restart boxcrate.service"}) {
		t.Fatalf("daemon step %q", got)
	}

	// The daemon reads what setup writes.
	dir := t.TempDir()
	cp, sp := filepath.Join(dir, "config.json"), filepath.Join(dir, "secrets.json")
	os.WriteFile(cp, []byte(w.Files[0].Content), 0o644)
	if err := Apply(Step{Files: []File{{Path: sp, Content: w.Files[1].Content, Secret: true}}}); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(cp)
	if err != nil {
		t.Fatal(err)
	}
	c.SecretsFile = sp
	s, err := c.LoadSecrets()
	if err != nil || c.Publisher != "tailscale-funnel" || s.TailscaleOAuthClientSecret != "tskey-client-x" {
		t.Fatalf("read back %+v %+v, %v", c, s, err)
	}
}

func written(t *testing.T, i *Install) map[string]string {
	f := freshHost()
	o := opts
	o.Install = i
	steps, _, _ := Plan(f, o)
	files := map[string]string{}
	for _, s := range steps {
		for _, file := range s.Files {
			files[file.Path] = file.Content
		}
	}
	return files
}

func TestPlanLeavesAnUnchangedConfigAndRunningDaemonAlone(t *testing.T) {
	f := setUpHost()
	for p, c := range written(t, install()) {
		if strings.HasPrefix(p, "/etc/boxcrate/") {
			f.Files[p] = c
		}
	}
	o := opts
	o.Install = install()
	if steps, _, _ := Plan(f, o); len(steps) != 0 {
		t.Fatalf("want no steps, got %q", titles(steps))
	}

	// A new secret rewrites the secrets and restarts the daemon, whose unit is unchanged.
	o.Install.Secrets.TailscaleOAuthClientSecret = "tskey-client-y"
	steps, _, _ := Plan(f, o)
	if got := titles(steps); !reflect.DeepEqual(got, []string{"Write the config and the secrets", "Install and start the boxcrate daemon"}) {
		t.Fatalf("got %q", got)
	}
	if got := args(steps[1].Commands); got[len(got)-1] != "systemctl restart boxcrate.service" {
		t.Fatalf("got %q", got)
	}
}
