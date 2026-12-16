package e2e

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/mesh/meshfake"
)

// WithNetBird enables a second fake Mesh, h.NetBird, which serves plain-HTTP Private URLs as
// NetBird does.
func WithNetBird() Option {
	return func(h *H, o *daemon.Options) {
		h.NetBird = meshfake.NewPlain("netbird")
		o.Meshes = append(o.Meshes, h.NetBird)
	}
}

// SSHOn runs a Lobby command as the Owner, reaching the Lobby's Mesh Device on m.
func (h *H) SSHOn(m *meshfake.Mesh, args ...string) Result {
	h.t.Helper()
	r, err := h.dialOn(m, h.OwnerKey, "boxcrate", strings.Join(args, " "), nil)
	if err != nil {
		h.t.Fatal(err)
	}
	return r
}

// GetOn fetches url from one of the Owner's devices on m, or fails the test if nothing answers.
func (h *H) GetOn(m *meshfake.Mesh, url string) (int, string) {
	h.t.Helper()
	c := &http.Client{Transport: &http.Transport{DialContext: m.DialContext}}
	resp, err := c.Get(url)
	if err != nil {
		h.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

// RestartWith stops the daemon and starts it again with the same store and VMs, and with the
// Meshes given, such as after the Owner turns a Mesh on or off.
func (h *H) RestartWith(t *testing.T, meshes ...mesh.Mesh) error {
	t.Helper()
	if h.daemon != nil {
		if err := h.daemon.Close(); err != nil {
			t.Fatal(err)
		}
		h.daemon = nil
	}
	h.opts.Meshes = meshes
	d, err := daemon.Start(context.Background(), h.opts)
	if err != nil {
		return err
	}
	h.daemon = d
	return nil
}
