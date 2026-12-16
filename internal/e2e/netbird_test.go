package e2e

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/mesh/meshfake"
)

type urlView struct {
	Mesh string `json:"mesh"`
	URL  string `json:"url"`
	Up   bool   `json:"up"`
}

type vmURLs struct {
	Name        string    `json:"name"`
	PrivateURLs []urlView `json:"private_urls"`
}

func TestLobbyAnswersOnNetBird(t *testing.T) {
	h := Start(t, WithNetBird())

	if r := h.SSHOn(h.NetBird, "ls", "--json"); r.Exit != 0 || strings.TrimSpace(r.Stdout) != "[]" {
		t.Errorf("exit %d, stdout %q, stderr %q", r.Exit, r.Stdout, r.Stderr)
	}
}

func TestNewGivesAPlainHTTPURLOnNetBird(t *testing.T) {
	h := Start(t, WithNetBird())

	var got vmURLs
	h.SSH("new", "vm1", "--json").JSON(t, &got)
	serve(h, "vm1", 8000)

	want := []urlView{{"tailscale", "https://vm1.tailscale.test", true}, {"netbird", "http://vm1.netbird.test", true}}
	if !slices.Equal(got.PrivateURLs, want) {
		t.Errorf("private_urls %+v", got.PrivateURLs)
	}
	if status, body := h.GetOn(h.NetBird, "http://vm1.netbird.test/hi"); status != 200 || body != "port 8000 /hi" {
		t.Errorf("NetBird URL: %d %q", status, body)
	}
	if _, body := h.Get("https://vm1.tailscale.test/"); body != "port 8000 /" {
		t.Errorf("Tailscale URL: %q", body)
	}
}

func TestNewRefusesNameTakenOnNetBird(t *testing.T) {
	h := Start(t, WithNetBird())
	h.NetBird.Taken("vm1")

	r := h.SSH("new", "vm1")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `"vm1" is taken on netbird`) {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	for _, m := range []*meshfake.Mesh{h.Mesh, h.NetBird} {
		if devs := m.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
			t.Errorf("%s devices %v", m.Name(), devs)
		}
	}
	if vms := h.VMs.Names(); len(vms) != 0 {
		t.Errorf("backend VMs %v", vms)
	}
}

func TestStartsWhenOneMeshFailsAndMarksItsURLsDown(t *testing.T) {
	h := Start(t, WithNetBird(), func(h *H, _ *daemon.Options) { h.NetBird.Fail = errors.New("management unreachable") })

	var got vmURLs
	h.SSH("new", "vm1", "--json").JSON(t, &got)
	serve(h, "vm1", 8000)

	want := []urlView{{"tailscale", "https://vm1.tailscale.test", true}, {"netbird", "", false}}
	if !slices.Equal(got.PrivateURLs, want) {
		t.Errorf("new --json private_urls %+v", got.PrivateURLs)
	}
	var ls []vmURLs
	h.SSH("ls", "--json").JSON(t, &ls)
	if len(ls) != 1 || !slices.Equal(ls[0].PrivateURLs, want) {
		t.Errorf("ls --json %+v", ls)
	}
	if out := h.SSH("ls").Stdout; !strings.Contains(out, "netbird:down") {
		t.Errorf("ls does not mark netbird down:\n%s", out)
	}
	if _, body := h.Get("https://vm1.tailscale.test/"); body != "port 8000 /" {
		t.Errorf("Tailscale URL: %q", body)
	}
}

func TestRefusesToStartWhenNoMeshWorks(t *testing.T) {
	h, err := TryStart(t, WithNetBird(), func(h *H, _ *daemon.Options) {
		h.Mesh.Fail = errors.New("tailscale is down")
		h.NetBird.Fail = errors.New("netbird is down")
	})

	if err == nil || !strings.Contains(err.Error(), "tailscale is down") || !strings.Contains(err.Error(), "netbird is down") {
		t.Fatalf("want both Meshes' errors, got %v", err)
	}
	if devs := h.Mesh.Devices(); len(devs) != 0 {
		t.Errorf("tailscale devices %v", devs)
	}
}

func TestEnablingNetBirdLaterGivesExistingVMsADevice(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	nb := meshfake.NewPlain("netbird")
	if err := h.RestartWith(t, h.Mesh, nb); err != nil {
		t.Fatal(err)
	}

	if devs := nb.Devices(); !slices.Equal(devs, []string{"boxcrate", "vm1"}) {
		t.Errorf("netbird devices %v", devs)
	}
	if _, body := h.GetOn(nb, "http://vm1.netbird.test/"); body != "port 8000 /" {
		t.Errorf("NetBird URL: %q", body)
	}
}

func TestDisablingNetBirdRemovesItsURLs(t *testing.T) {
	h := Start(t, WithNetBird())
	h.SSH("new", "vm1")

	if err := h.RestartWith(t, h.Mesh); err != nil {
		t.Fatal(err)
	}

	if devs := h.NetBird.Devices(); len(devs) != 0 {
		t.Errorf("netbird devices %v", devs)
	}
	var ls []vmURLs
	h.SSH("ls", "--json").JSON(t, &ls)
	if want := []urlView{{"tailscale", "https://vm1.tailscale.test", true}}; len(ls) != 1 || !slices.Equal(ls[0].PrivateURLs, want) {
		t.Errorf("ls --json %+v", ls)
	}
}

func TestMeshThatRecoversGetsItsDevicesBack(t *testing.T) {
	h := Start(t, WithNetBird())
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	h.NetBird.Fail = errors.New("management unreachable")
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}

	h.NetBird.Fail = nil
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}

	if _, body := h.GetOn(h.NetBird, "http://vm1.netbird.test/"); body != "port 8000 /" {
		t.Errorf("NetBird URL: %q", body)
	}
}
