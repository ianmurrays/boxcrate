package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunNeverPrintsASecretFile(t *testing.T) {
	var out bytes.Buffer
	step := Step{Title: "Write the secrets", Files: []File{{Path: "/etc/boxcrate/secrets.json", Content: `{"netbird_admin_token":"nbp_secret"}`, Secret: true}}}
	if err := Run([]Step{step}, nil, strings.NewReader("y\n"), &out, func(Step) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "nbp_secret") || !strings.Contains(out.String(), "write /etc/boxcrate/secrets.json (root only, content not shown)") {
		t.Fatalf("got:\n%s", out.String())
	}
}

func TestApplyMakesASecretFileRootOnlyEvenIfItWasReadable(t *testing.T) {
	p := filepath.Join(t.TempDir(), "secrets.json")
	if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Apply(Step{Files: []File{{Path: p, Content: "new", Secret: true}}}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, %v", fi.Mode().Perm(), err)
	}
	if b, _ := os.ReadFile(p); string(b) != "new" {
		t.Fatalf("content %q", b)
	}
}

func TestApplyLeavesNoTempFileWhenTheRenameFails(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.json")
	if err := os.Mkdir(p, 0o755); err != nil { // a directory can't be replaced by a file
		t.Fatal(err)
	}

	if err := Apply(Step{Files: []File{{Path: p, Content: "x"}}}); err == nil {
		t.Fatal("want an error")
	}

	if _, err := os.Stat(p + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temp file left: %v", err)
	}
}
