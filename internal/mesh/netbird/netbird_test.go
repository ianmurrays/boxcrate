package netbird

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/netbirdio/netbird/shared/management/client/rest"
)

// NetBird's IP filter matches part of an address, and no filter at all for "".
func TestDeletePeerDeletesOnlyTheExactAddress(t *testing.T) {
	peers := map[string]string{"vm": "100.64.0.16", "laptop": "100.64.0.167", "phone": "100.64.0.105"}
	var deleted []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodDelete {
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/api/peers/"))
			fmt.Fprint(w, "{}")
			return
		}
		var out []string
		for id, ip := range peers {
			if strings.Contains(ip, r.URL.Query().Get("ip")) {
				out = append(out, fmt.Sprintf(`{"id":%q,"ip":%q}`, id, ip))
			}
		}
		fmt.Fprintf(w, "[%s]", strings.Join(out, ","))
	}))
	defer srv.Close()
	c := rest.New(srv.URL, "nbp_x")

	if err := deletePeer(t.Context(), c, "100.64.0.16"); err != nil || !slices.Equal(deleted, []string{"vm"}) {
		t.Errorf("deleted %v, %v; want only vm", deleted, err)
	}
	deleted = nil
	if err := deletePeer(t.Context(), c, ""); err == nil || len(deleted) != 0 {
		t.Errorf("no address: deleted %v, %v; want an error and nothing deleted", deleted, err)
	}
}

func TestStartOverOnlyWhenTheJoinItselfTimedOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		err := startOver(t.Context(), func(ctx context.Context) error { calls++; <-ctx.Done(); return ctx.Err() })
		if calls != 3 || err != context.DeadlineExceeded {
			t.Errorf("hanging join: %d tries, %v; want 3", calls, err)
		}
		// NetBird's own 30 s dial timeout, when its management server is unreachable.
		calls = 0
		err = startOver(t.Context(), func(context.Context) error {
			calls++
			return fmt.Errorf("dial context: %w", context.DeadlineExceeded)
		})
		if calls != 1 || err == nil {
			t.Errorf("unreachable server: %d tries, %v; want 1", calls, err)
		}
	})
}
