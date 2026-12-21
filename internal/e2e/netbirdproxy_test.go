package e2e

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/mesh/meshfake"
)

// serveHeaders serves, on port in vm, the X-Forwarded-* headers the app sees.
func serveHeaders(h *H, vm string, port int) {
	s := h.VMs.Serve(vm, port, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "port %d %s proto=%s host=%s for=%s", port, r.URL.Path,
			r.Header.Get("X-Forwarded-Proto"), r.Header.Get("X-Forwarded-Host"), r.Header.Get("X-Forwarded-For"))
	}))
	h.t.Cleanup(s.Close)
}

func TestNewGivesANetBirdHTTPSURLBehindLogin(t *testing.T) {
	h := Start(t, WithNetBirdProxy())

	var got struct {
		NetBirdHTTPSURL string `json:"netbird_https_url"`
	}
	h.SSH("new", "vm1", "--json").JSON(t, &got)
	serveHeaders(h, "vm1", 8000)

	if got.NetBirdHTTPSURL != "https://vm1.prx.test" {
		t.Fatalf("netbird_https_url %q", got.NetBirdHTTPSURL)
	}
	if status, loc, _ := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/hi", false); status != http.StatusFound || !strings.HasPrefix(loc, meshfake.LoginURL) {
		t.Errorf("without login: %d, Location %q", status, loc)
	}
	status, _, body := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/hi", true)
	if want := "port 8000 /hi proto=https host=vm1.prx.test for=203.0.113.7, 127.0.0.1"; status != 200 || body != want {
		t.Errorf("after login: %d %q, want %q", status, body, want)
	}
	if s := h.NetBirdAPI.Services(); len(s) != 1 || s[0].Port != 80 || !s[0].SSO {
		t.Errorf("services %+v, want one on port 80 with SSO", s)
	}
}

func TestSharePortChangesWhatTheNetBirdHTTPSURLServes(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")
	serve(h, "vm1", 5173)

	h.SSH("share", "port", "vm1", "5173")

	if _, _, body := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", true); body != "port 5173 /" {
		t.Errorf("after share port: %q", body)
	}
}

func TestRmDeletesTheNetBirdProxyService(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")

	if r := h.SSH("rm", "vm1"); r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}

	if s := h.NetBirdAPI.Services(); len(s) != 0 {
		t.Errorf("services left: %+v", s)
	}
}

func TestNewThatFailsLeavesNoNetBirdProxyService(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.VMs.FailCreate = errors.New("out of disk")

	if r := h.SSH("new", "vm1"); r.Exit == 0 {
		t.Fatal("new succeeded")
	}

	if s := h.NetBirdAPI.Services(); len(s) != 0 {
		t.Errorf("services left: %+v", s)
	}
}

func TestNewFailsWhenTheNetBirdAPIDoes(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.NetBirdAPI.Fail = errors.New("api down")

	r := h.SSH("new", "vm1")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "api down") {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if devs := h.NetBird.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
		t.Errorf("netbird devices %v", devs)
	}
	if vms := h.VMs.Names(); len(vms) != 0 {
		t.Errorf("backend VMs %v", vms)
	}
}

func TestRestartKeepsTheOneNetBirdProxyService(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")
	before := h.NetBirdAPI.Services()

	h.Restart(t)

	if after := h.NetBirdAPI.Services(); !slices.Equal(after, before) || h.NetBirdAPI.Updates() != 0 {
		t.Errorf("before %+v, after %+v, %d updates", before, after, h.NetBirdAPI.Updates())
	}
}

func TestRestartRecreatesAServiceDeletedOutsideBoxcrate(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	h.NetBirdAPI.Delete(t.Context(), h.NetBirdAPI.Services()[0].ID)

	h.Restart(t)

	if s := h.NetBirdAPI.Services(); len(s) != 1 {
		t.Fatalf("services %+v", s)
	}
	if _, _, body := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", true); body != "port 8000 /" {
		t.Errorf("after restart: %q", body)
	}
}

func TestRestartRepointsTheServiceAtANewPeer(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	h.NetBirdAPI.Repeer("vm1") // the daemon was down long enough for NetBird to drop the peer

	h.Restart(t)

	if s := h.NetBirdAPI.Services(); len(s) != 1 || h.NetBirdAPI.Updates() != 1 {
		t.Fatalf("services %+v, %d updates", s, h.NetBirdAPI.Updates())
	}
	if _, _, body := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", true); body != "port 8000 /" {
		t.Errorf("after restart: %q", body)
	}
}

func TestLsAndShareShowPrintTheNetBirdHTTPSURL(t *testing.T) {
	h := Start(t, WithNetBirdProxy())

	out := h.SSH("new", "vm1").Stdout

	for _, args := range [][]string{{"ls"}, {"share", "show", "vm1"}} {
		out += h.SSH(args...).Stdout
	}
	if n := strings.Count(out, "https://vm1.prx.test"); n != 3 {
		t.Errorf("want the URL in new, ls and share show, got it %d times:\n%s", n, out)
	}
}

func TestNoNetBirdHTTPSURLWithoutAProxyDomain(t *testing.T) {
	h := Start(t, WithNetBird())

	var got map[string]any
	h.SSH("new", "vm1", "--json").JSON(t, &got)

	if _, ok := got["netbird_https_url"]; ok {
		t.Errorf("new --json %v", got)
	}
}

func TestTailscaleURLIgnoresForwardedHeadersFromTheClient(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")
	serveHeaders(h, "vm1", 8000)
	req, _ := http.NewRequest("GET", "https://vm1.tailscale.test/", nil)
	req.Header.Set("X-Forwarded-Proto", "gopher")
	req.Header.Set("X-Forwarded-Host", "evil.test")

	resp, err := h.HTTP().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	if !strings.Contains(string(b), "proto=https host=vm1.tailscale.test ") {
		t.Errorf("app saw %q", b)
	}
}

func TestCpGivesTheCopyItsOwnNetBirdProxyService(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")

	if r := h.SSH("cp", "vm1", "vm2"); r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}

	var domains []string
	for _, s := range h.NetBirdAPI.Services() {
		domains = append(domains, s.Domain)
	}
	if slices.Sort(domains); !slices.Equal(domains, []string{"vm1.prx.test", "vm2.prx.test"}) {
		t.Errorf("service domains %v", domains)
	}
}

func TestDisablingNetBirdDeletesTheProxyServices(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")

	if err := h.RestartWith(t, h.Mesh); err != nil {
		t.Fatal(err)
	}

	if s := h.NetBirdAPI.Services(); len(s) != 0 {
		t.Errorf("services left after NetBird was turned off: %+v", s)
	}
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}
	serve(h, "vm1", 8000)
	if _, _, body := h.NetBirdAPI.Fetch(t, "https://vm1.prx.test/", true); body != "port 8000 /" {
		t.Errorf("after turning NetBird on again: %q", body)
	}
}

func TestRmKeepsTheVMUntilItsServiceIsDeleted(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")
	h.NetBirdAPI.FailDelete = errors.New("api down")

	if r := h.SSH("rm", "vm1"); r.Exit == 0 || !strings.Contains(r.Stderr, "api down") {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if out := h.SSH("ls").Stdout; !strings.Contains(out, "vm1") {
		t.Fatalf("rm forgot vm1 with its service left:\n%s", out)
	}

	h.NetBirdAPI.FailDelete = nil
	if r := h.SSH("rm", "vm1"); r.Exit != 0 {
		t.Fatalf("second rm: exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if s := h.NetBirdAPI.Services(); len(s) != 0 {
		t.Errorf("services left: %+v", s)
	}
}
