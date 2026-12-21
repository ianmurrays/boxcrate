package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUpgradeAndRollback(t *testing.T) {
	dir := t.TempDir()
	u := &upgrader{exe: filepath.Join(dir, "boxcrate"), db: filepath.Join(dir, "boxcrate.db")}
	var calls []string
	u.systemctl = func(args ...string) error { calls = append(calls, strings.Join(args, " ")); return nil }
	os.WriteFile(u.exe, []byte("old"), 0o755)
	os.WriteFile(u.db, []byte("db v1"), 0o600)
	os.WriteFile(u.db+"-wal.prev", []byte("stale wal"), 0o600) // left by an earlier upgrade

	if err := u.install([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(calls, ", "); got != "stop boxcrate.service, start boxcrate.service, is-active --quiet boxcrate.service" {
		t.Errorf("systemctl calls = %s", got)
	}
	if read(t, u.exe) != "new" || read(t, u.exe+".prev") != "old" || read(t, u.db+".prev") != "db v1" {
		t.Fatal("install did not swap the binary and keep .prev copies")
	}
	if fi, _ := os.Stat(u.exe); fi.Mode().Perm() != 0o755 {
		t.Errorf("new binary mode = %v", fi.Mode().Perm())
	}

	// The new daemon migrated the database and left a WAL file the backup doesn't have.
	os.WriteFile(u.db, []byte("db v2"), 0o600)
	os.WriteFile(u.db+"-wal", []byte("wal v2"), 0o600)
	if err := u.restore(); err != nil {
		t.Fatal(err)
	}
	if read(t, u.exe) != "old" || read(t, u.db) != "db v1" {
		t.Fatal("restore did not bring back the old binary and database")
	}
	if _, err := os.Stat(u.db + "-wal"); !errors.Is(err, os.ErrNotExist) {
		t.Error("restore kept the newer database's WAL file (or brought back a stale one)")
	}
	if _, err := os.Stat(u.exe + ".prev"); !errors.Is(err, os.ErrNotExist) {
		t.Error("restore kept the spent backup")
	}
}

func TestRestoreRefusesWithoutDatabaseBackup(t *testing.T) {
	dir := t.TempDir()
	u := &upgrader{exe: filepath.Join(dir, "boxcrate"), db: filepath.Join(dir, "boxcrate.db")}
	u.systemctl = func(args ...string) error { t.Errorf("systemctl %v called", args); return nil }
	os.WriteFile(u.exe, []byte("new"), 0o755)
	os.WriteFile(u.exe+".prev", []byte("old"), 0o755) // the database copy failed partway through install
	os.WriteFile(u.db, []byte("live db"), 0o600)

	if err := u.restore(); err == nil {
		t.Fatal("restore without boxcrate.db.prev succeeded")
	}
	if read(t, u.db) != "live db" || read(t, u.exe) != "new" {
		t.Fatal("refused restore changed files")
	}
}

func TestInstallStartsDaemonAgainWhenSwapFails(t *testing.T) {
	dir := t.TempDir()
	u := &upgrader{exe: filepath.Join(dir, "missing"), db: filepath.Join(dir, "boxcrate.db")}
	var calls []string
	u.systemctl = func(args ...string) error { calls = append(calls, args[0]); return nil }
	if err := u.install([]byte("new")); err == nil {
		t.Fatal("install of a missing binary succeeded")
	}
	if got := strings.Join(calls, ","); got != "stop,start" {
		t.Errorf("systemctl calls = %s, want stop,start", got)
	}
}

func TestUnitBinary(t *testing.T) {
	p := filepath.Join(t.TempDir(), "boxcrate.service")
	os.WriteFile(p, []byte("[Service]\nExecStart=/usr/local/bin/boxcrate daemon -config /etc/boxcrate/config.json\n"), 0o644)
	if got, err := unitBinary(p); err != nil || got != "/usr/local/bin/boxcrate" {
		t.Fatalf("unitBinary = %q, %v", got, err)
	}
}
