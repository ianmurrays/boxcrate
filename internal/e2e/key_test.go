package e2e

import (
	"path/filepath"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/store"
)

type keyView struct {
	Fingerprint string `json:"fingerprint"`
	Comment     string `json:"comment"`
}

func (h *H) keys(t *testing.T) []keyView {
	t.Helper()
	var got []keyView
	h.SSH("key", "ls", "--json").JSON(t, &got)
	return got
}

func TestKeyLsShowsTheConfigKeys(t *testing.T) {
	h := Start(t)

	got := h.keys(t)

	want := keyView{gossh.FingerprintSHA256(h.OwnerKey.PublicKey()), "owner@test"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, want [%+v]", got, want)
	}
	text := h.SSH("key", "ls").Stdout
	for _, s := range []string{"FINGERPRINT", "COMMENT", want.Fingerprint, "owner@test"} {
		if !strings.Contains(text, s) {
			t.Errorf("text is missing %q:\n%s", s, text)
		}
	}
}

func TestKeyAddLetsTheKeyInStraightAway(t *testing.T) {
	h := Start(t)
	laptop := NewKey(t)

	r := h.SSH(append([]string{"key", "add"}, strings.Fields(AuthorizedLine(laptop, "me@laptop"))...)...)

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if r, err := h.SSHWith(laptop, "", "ls"); err != nil || r.Exit != 0 {
		t.Fatalf("new key: err %v, result %+v", err, r)
	}
	want := keyView{gossh.FingerprintSHA256(laptop.PublicKey()), "me@laptop"}
	if got := h.keys(t); len(got) != 2 || got[1] != want {
		t.Errorf("key ls %+v, want %+v second", got, want)
	}
}

func TestKeyAddReadsStdin(t *testing.T) {
	h := Start(t)
	laptop := NewKey(t)

	var got keyView
	r, err := h.SSHWith(h.OwnerKey, AuthorizedLine(laptop, "me@laptop")+"\n", "key", "add", "--json")
	if err != nil {
		t.Fatal(err)
	}
	r.JSON(t, &got)

	if want := (keyView{gossh.FingerprintSHA256(laptop.PublicKey()), "me@laptop"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := h.SSHWith(laptop, "", "ls"); err != nil {
		t.Errorf("new key refused: %v", err)
	}
}

func TestKeyAddRefusesGarbageAndDuplicates(t *testing.T) {
	h := Start(t)

	if r := h.SSH("key", "add", "not-a-key"); r.Exit == 0 || !strings.Contains(r.Stderr, "not an SSH public key") {
		t.Errorf("garbage: exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if r := h.SSH(append([]string{"key", "add"}, strings.Fields(AuthorizedLine(h.OwnerKey, "again"))...)...); r.Exit == 0 || !strings.Contains(r.Stderr, "already added") {
		t.Errorf("duplicate: exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.keys(t); len(got) != 1 {
		t.Errorf("key ls %+v", got)
	}
}

func TestKeyRmRefusesTheKeyFromThenOn(t *testing.T) {
	h := Start(t)
	laptop := NewKey(t)
	h.SSH(append([]string{"key", "add"}, strings.Fields(AuthorizedLine(laptop, "me@laptop"))...)...)
	fp := gossh.FingerprintSHA256(laptop.PublicKey())

	var got struct {
		Removed []string `json:"removed"`
	}
	h.SSH("key", "rm", fp, "--json").JSON(t, &got)

	if len(got.Removed) != 1 || got.Removed[0] != fp {
		t.Errorf("got %+v", got)
	}
	if _, err := h.SSHWith(laptop, "", "ls"); err == nil || !strings.Contains(err.Error(), "unable to authenticate") {
		t.Errorf("removed key: want auth failure, got %v", err)
	}
	if keys := h.keys(t); len(keys) != 1 || keys[0].Comment != "owner@test" {
		t.Errorf("key ls %+v", keys)
	}
}

func TestKeyRmRefusesTheLastKey(t *testing.T) {
	h := Start(t)
	fp := gossh.FingerprintSHA256(h.OwnerKey.PublicKey())

	r := h.SSH("key", "rm", fp)

	if r.Exit == 0 || !strings.Contains(r.Stderr, "last key") {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if r := h.SSH("ls"); r.Exit != 0 {
		t.Errorf("owner locked out: %+v", r)
	}
}

func TestKeyRmUnknownFingerprint(t *testing.T) {
	h := Start(t)

	r := h.SSH("key", "rm", "SHA256:nope")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `no key "SHA256:nope"`) {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
}

func TestKeyNeedsASubcommand(t *testing.T) {
	h := Start(t)

	for _, args := range [][]string{{"key"}, {"key", "frob"}, {"key", "rm"}} {
		if r := h.SSH(args...); r.Exit == 0 || !strings.Contains(r.Stderr, "usage: key add <public key> | rm <fingerprint> | ls") {
			t.Errorf("%v: exit %d, stderr %q", args, r.Exit, r.Stderr)
		}
	}
}

func TestKeyAddRefusesSeveralKeysAtOnce(t *testing.T) {
	h := Start(t)

	r, err := h.SSHWith(h.OwnerKey, AuthorizedLine(NewKey(t), "a")+"\n"+AuthorizedLine(NewKey(t), "b")+"\n", "key", "add")

	if err != nil || r.Exit == 0 || !strings.Contains(r.Stderr, "one key at a time") {
		t.Errorf("err %v, result %+v", err, r)
	}
}

func TestConfigKeysSeedOnlyTheFirstStart(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "boxcrate.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	useStore := func(_ *H, o *daemon.Options) { o.Store = st }
	first := Start(t, useStore)
	laptop := NewKey(t)
	first.SSH(append([]string{"key", "add"}, strings.Fields(AuthorizedLine(laptop, "me@laptop"))...)...)
	first.SSH("key", "rm", gossh.FingerprintSHA256(first.OwnerKey.PublicKey()))

	// A restart with a config that still lists the first key and a new one.
	newcomer := NewKey(t)
	second := Start(t, useStore, func(_ *H, o *daemon.Options) {
		o.OwnerKeys = append(o.OwnerKeys, AuthorizedLine(first.OwnerKey, "owner@test"), AuthorizedLine(newcomer, "new"))
	})

	if r, err := second.SSHWith(laptop, "", "ls"); err != nil || r.Exit != 0 {
		t.Errorf("stored key: err %v, result %+v", err, r)
	}
	for name, k := range map[string]gossh.Signer{"removed": first.OwnerKey, "config": second.OwnerKey, "newcomer": newcomer} {
		if _, err := second.SSHWith(k, "", "ls"); err == nil {
			t.Errorf("%s key was let in", name)
		}
	}
}
