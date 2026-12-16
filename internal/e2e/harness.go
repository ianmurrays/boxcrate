// Package e2e drives boxcrate the way the Owner does: the daemon runs in-process with a fake
// VM backend, a fake Mesh and a temporary store, and tests talk to it over SSH.
//
// To extend the harness, add an Option or a helper method in a new file of this package.
package e2e

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/mesh/meshfake"
	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm/vmfake"
)

// H is one running daemon under test.
type H struct {
	t       *testing.T
	VMs     *vmfake.Backend
	Mesh    *meshfake.Mesh
	NetBird *meshfake.Mesh // nil unless started WithNetBird
	// NetBirdAPI is the fake NetBird API and proxy cluster; nil unless started WithNetBirdProxy.
	NetBirdAPI *meshfake.ProxyServices
	OwnerKey   gossh.Signer
	VMKey      gossh.Signer // the key boxcrate logs in to VMs with

	opts   daemon.Options // as last started, for Restart
	daemon *daemon.Daemon
}

// Option changes the daemon's options before it starts.
type Option func(h *H, o *daemon.Options)

// Start runs a daemon with fakes and stops it when the test ends.
func Start(t *testing.T, opts ...Option) *H {
	t.Helper()
	h, err := TryStart(t, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// TryStart is Start for tests of start-up failures: it returns the daemon's error.
func TryStart(t *testing.T, opts ...Option) (*H, error) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "boxcrate.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h := &H{t: t, VMs: vmfake.New(), Mesh: meshfake.New("tailscale"), OwnerKey: NewKey(t), VMKey: NewKey(t)}
	o := daemon.Options{
		Store:     st,
		VMs:       h.VMs,
		Meshes:    []mesh.Mesh{h.Mesh},
		OwnerKeys: []string{AuthorizedLine(h.OwnerKey, "owner@test")},
		HostKey:   NewKey(t),
		VMKey:     h.VMKey,
	}
	for _, opt := range opts {
		opt(h, &o)
	}
	h.opts = o
	d, err := daemon.Start(context.Background(), o)
	if err != nil {
		return h, err
	}
	h.daemon = d
	t.Cleanup(func() {
		if h.daemon != nil {
			h.daemon.Close()
		}
	})
	return h, nil
}

// NewKey returns a fresh ed25519 SSH key.
func NewKey(t *testing.T) gossh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := gossh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Result is what the Owner sees from one SSH command.
type Result struct {
	Stdout, Stderr string
	Exit           int
}

// JSON decodes Stdout into v or fails the test.
func (r Result) JSON(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.Stdout), v); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, r.Stdout)
	}
}

// SSH runs a Lobby command as the Owner, like `ssh boxcrate <args...>`.
func (h *H) SSH(args ...string) Result {
	h.t.Helper()
	r, err := h.Dial(h.OwnerKey, "boxcrate", strings.Join(args, " "))
	if err != nil {
		h.t.Fatal(err)
	}
	return r
}

// Dial connects to the Lobby's Mesh Device as user with key and runs cmd ("" opens a shell).
func (h *H) Dial(key gossh.Signer, user, cmd string) (Result, error) {
	return h.dial(key, user, cmd, nil)
}

func (h *H) dial(key gossh.Signer, user, cmd string, stdin io.Reader) (Result, error) {
	return h.dialOn(h.Mesh, key, user, cmd, stdin)
}

func (h *H) dialOn(m *meshfake.Mesh, key gossh.Signer, user, cmd string, stdin io.Reader) (Result, error) {
	c, err := gossh.Dial("tcp", m.Addr("boxcrate", ":22"), &gossh.ClientConfig{
		User:            user,
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(key)},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		return Result{}, err
	}
	defer c.Close()
	s, err := c.NewSession()
	if err != nil {
		return Result{}, err
	}
	defer s.Close()
	var out, errb strings.Builder
	s.Stdin, s.Stdout, s.Stderr = stdin, &out, &errb
	if cmd == "" {
		err = s.Shell()
		if err == nil {
			err = s.Wait()
		}
	} else {
		err = s.Run(cmd)
	}
	r := Result{Stdout: out.String(), Stderr: errb.String()}
	var ee *gossh.ExitError
	if errors.As(err, &ee) {
		r.Exit = ee.ExitStatus()
	} else if err != nil {
		return r, err
	}
	return r, nil
}
