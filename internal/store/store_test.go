package store

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMigrationNumbersMustBeContiguous(t *testing.T) {
	sql := &fstest.MapFile{Data: []byte("SELECT 1;")}
	for name, fsys := range map[string]fstest.MapFS{
		"duplicate": {"migrations/0001_a.sql": sql, "migrations/0002_b.sql": sql, "migrations/0002_c.sql": sql},
		"gap":       {"migrations/0001_a.sql": sql, "migrations/0003_b.sql": sql},
		"no number": {"migrations/init.sql": sql},
	} {
		if _, err := loadMigrations(fsys); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestShippedMigrationsLoad(t *testing.T) {
	if _, err := loadMigrations(migrationFiles); err != nil {
		t.Fatal(err)
	}
}

func TestReopenKeepsDataAndRefusesNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddVM(t.Context(), VM{Name: "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("PRAGMA user_version = 999"); err != nil {
		t.Fatal(err)
	}
	s.Close()

	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "newer than this binary") {
		t.Fatalf("want newer-schema error, got %v", err)
	}
}

func TestReopenKeepsVMs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddVM(t.Context(), VM{Name: "a"}); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	vms, err := s.VMs(t.Context())
	if err != nil || len(vms) != 1 || vms[0].Name != "a" {
		t.Errorf("vms %v, %v", vms, err)
	}
}
