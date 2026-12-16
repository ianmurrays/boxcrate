package e2e

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/daemon"
)

// HTTP returns a client that reaches Mesh Devices as one of the Owner's devices does, and trusts
// their certificates.
func (h *H) HTTP() *http.Client {
	return &http.Client{Transport: &http.Transport{
		DialContext:     h.Mesh.DialContext,
		TLSClientConfig: &tls.Config{RootCAs: h.Mesh.CertPool()},
	}}
}

// Get fetches url and returns the status and body, or fails the test if nothing answers.
func (h *H) Get(url string) (int, string) {
	h.t.Helper()
	resp, err := h.HTTP().Get(url)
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

// Restart stops the daemon and starts it again with the same store, VMs and Mesh.
func (h *H) Restart(t *testing.T) {
	t.Helper()
	if err := h.daemon.Close(); err != nil {
		t.Fatal(err)
	}
	d, err := daemon.Start(context.Background(), h.opts)
	if err != nil {
		t.Fatal(err)
	}
	h.daemon = d
}
