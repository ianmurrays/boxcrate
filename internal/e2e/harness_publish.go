package e2e

import (
	"crypto/tls"
	"io"
	"net/http"

	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/publish"
)

// WithFunnel makes Tailscale Funnel the install's Publisher, on the fake Mesh.
func WithFunnel() Option {
	return func(_ *H, o *daemon.Options) { o.Publisher = publish.NewFunnel() }
}

// Outside returns a client on the internet, off every Mesh: it reaches only what is published.
func (h *H) Outside() *http.Client {
	return &http.Client{Transport: &http.Transport{
		DialContext:     h.Mesh.FunnelDialContext,
		TLSClientConfig: &tls.Config{RootCAs: h.Mesh.CertPool()},
	}}
}

// GetOutside fetches url from the internet and returns the status and body, or fails the test.
func (h *H) GetOutside(url string) (int, string) {
	h.t.Helper()
	return h.get(h.Outside(), url)
}

func (h *H) get(c *http.Client, url string) (int, string) {
	h.t.Helper()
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

// WithNetBirdPublisher makes NetBird the install's Publisher, with NetBird proxy services as in
// WithNetBirdProxy.
func WithNetBirdPublisher() Option {
	return func(h *H, o *daemon.Options) {
		WithNetBirdProxy()(h, o)
		o.Publisher = publish.NewNetBird(h.NetBirdAPI, o.Store.NetBirdService)
	}
}
