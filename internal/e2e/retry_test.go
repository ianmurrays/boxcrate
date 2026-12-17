package e2e

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ianmurrays/boxcrate/internal/daemon"
)

func withRetry(_ *H, o *daemon.Options) { o.RetryAfter = 5 * time.Millisecond }

// eventually waits for ok, which the daemon's retry makes true.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never: %s", what)
		}
	}
}

func TestAMeshThatWasDownAtStartComesBackWithoutARestart(t *testing.T) {
	h := Start(t, WithNetBirdProxy(), withRetry, func(h *H, _ *daemon.Options) { h.NetBird.Fail = errors.New("overflow") })
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	h.NetBird.Recover()

	eventually(t, "vm1's NetBird URLs in ls", func() bool {
		out := h.SSH("ls").Stdout
		return strings.Contains(out, "http://vm1.netbird.test") && strings.Contains(out, "https://vm1."+ProxyDomain)
	})
	if devs := h.NetBird.Devices(); !slices.Equal(devs, []string{"boxcrate", "vm1"}) {
		t.Errorf("netbird devices %v", devs)
	}
	if _, body := h.GetOn(h.NetBird, "http://vm1.netbird.test/"); body != "port 8000 /" {
		t.Errorf("NetBird URL: %q", body)
	}
	if h.NetBird.Addr("boxcrate", ":22") == "" {
		t.Error("the Lobby does not listen on NetBird")
	}
	if r := h.SSH("rm", "vm1"); r.Exit != 0 {
		t.Fatalf("rm: %+v", r)
	}
	if devs := h.NetBird.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
		t.Errorf("netbird devices after rm %v", devs)
	}
}

func TestAPublicVMWhoseMeshWasDownAtStartIsPublishedAgain(t *testing.T) {
	h := Start(t, WithNetBird(), WithFunnel(), withRetry)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	if r := h.SSH("share", "set-public", "vm1"); r.Exit != 0 {
		t.Fatalf("set-public: %+v", r)
	}
	h.Mesh.Fail = errors.New("tailscale is down")
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}

	h.Mesh.Recover()

	eventually(t, "vm1's Public URL", func() bool {
		resp, err := h.Outside().Get("https://vm1.tailscale.test/")
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
}

func TestAVMsDeviceThatFailedAtStartIsJoinedLater(t *testing.T) {
	h := Start(t, WithNetBird(), withRetry)
	h.SSH("new", "vm1")
	h.NetBird.Taken("vm1")
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}

	h.NetBird.Recover()

	eventually(t, "vm1 on NetBird", func() bool { return slices.Contains(h.NetBird.Devices(), "vm1") })
}

func TestCloseWaitsForARetryInProgress(t *testing.T) {
	h := Start(t, WithNetBird(), withRetry, func(h *H, _ *daemon.Options) { h.NetBird.Fail = errors.New("overflow") })
	reached, release := h.NetBird.Hold("boxcrate")
	h.NetBird.Recover()
	<-reached

	closed := make(chan error)
	go func() { closed <- h.daemon.Close() }()
	release()
	if err := <-closed; err != nil {
		t.Error(err)
	}
	h.daemon = nil
	if devs := h.NetBird.Devices(); len(devs) != 0 {
		t.Errorf("left on NetBird: %v", devs)
	}
}
