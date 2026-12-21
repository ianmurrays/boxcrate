package netbird

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// NetBird Cloud returns the full DNS name in dns_label, and its name filter is not exact.
func TestPeerIDMatchesTheFirstLabelOfTheDNSName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `[{"id":"p2","name":"vm1-b","dns_label":"vm1-b.netbird.cloud"},{"id":"p1","name":"vm1","dns_label":"vm1.netbird.cloud"}]`)
	}))
	defer srv.Close()
	s := NewServices(srv.URL, "nbp_x")
	if id, err := s.PeerID(t.Context(), "vm1"); err != nil || id != "p1" {
		t.Errorf("vm1: %q, %v; want p1", id, err)
	}
	if id, err := s.PeerID(t.Context(), "vm"); err == nil {
		t.Errorf("vm: got %q, want an error", id)
	}
}
