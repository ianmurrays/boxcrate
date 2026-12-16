package e2e

import (
	"net/http"
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/mesh/meshfake"
)

func TestSetPublicOnNetBirdOpensTheHTTPSURLWithoutLogin(t *testing.T) {
	h := Start(t, WithNetBirdPublisher())
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	r := h.SSH("share", "set-public", "vm1")

	if r.Exit != 0 || !strings.Contains(r.Stdout, "https://vm1.prx.test") {
		t.Fatalf("exit %d, stdout %q, stderr %q", r.Exit, r.Stdout, r.Stderr)
	}
	if status, _, body := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", false); status != 200 || body != "port 8000 /" {
		t.Errorf("without login: %d %q", status, body)
	}
}

func TestSetPrivateOnNetBirdBringsTheLoginBack(t *testing.T) {
	h := Start(t, WithNetBirdPublisher())
	h.SSH("new", "vm1")
	h.SSH("share", "set-public", "vm1")

	if r := h.SSH("share", "set-private", "vm1"); r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}

	if status, loc, _ := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", false); status != http.StatusFound || !strings.HasPrefix(loc, meshfake.LoginURL) {
		t.Errorf("without login: %d, Location %q", status, loc)
	}
}

func TestPublicOnNetBirdSurvivesARecreatedService(t *testing.T) {
	h := Start(t, WithNetBirdPublisher())
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	h.SSH("share", "set-public", "vm1")
	h.NetBirdAPI.Delete(t.Context(), h.NetBirdAPI.Services()[0].ID)

	h.Restart(t)

	if status, _, body := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", false); status != 200 || body != "port 8000 /" {
		t.Errorf("without login after restart: %d %q", status, body)
	}
}

func TestPrivateOnNetBirdStaysBehindLoginWhenTheServiceIsRepointed(t *testing.T) {
	h := Start(t, WithNetBirdPublisher())
	h.SSH("new", "vm1")
	h.SSH("share", "set-public", "vm1")
	h.SSH("share", "set-private", "vm1")
	h.NetBirdAPI.Repeer("vm1")

	h.Restart(t)

	if status, loc, _ := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", false); status != http.StatusFound || !strings.HasPrefix(loc, meshfake.LoginURL) {
		t.Errorf("without login: %d, Location %q", status, loc)
	}
}

func TestFunnelPublisherKeepsTheNetBirdHTTPSURLBehindLogin(t *testing.T) {
	h := Start(t, WithFunnel(), WithNetBirdProxy())
	h.SSH("new", "vm1")
	h.SSH("share", "set-public", "vm1")
	h.NetBirdAPI.Repeer("vm1")

	h.Restart(t)

	if s := h.NetBirdAPI.Services(); len(s) != 1 || !s[0].SSO {
		t.Errorf("services %+v, want one with SSO", s)
	}
}
