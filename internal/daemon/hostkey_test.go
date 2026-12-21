package daemon

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestHostKeySurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lobby_host_key")
	a, err := LoadOrCreateHostKey(path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadOrCreateHostKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.PublicKey().Marshal(), b.PublicKey().Marshal()) {
		t.Error("host key changed between starts")
	}
}
