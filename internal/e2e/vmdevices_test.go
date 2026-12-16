package e2e

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestNewGivesEachVMAMeshDevice(t *testing.T) {
	h := Start(t)

	var got struct {
		Port        int `json:"port"`
		PrivateURLs []struct {
			Mesh string `json:"mesh"`
			URL  string `json:"url"`
		} `json:"private_urls"`
	}
	h.SSH("new", "vm1", "--json").JSON(t, &got)

	if devs := h.Mesh.Devices(); !slices.Equal(devs, []string{"boxcrate", "vm1"}) {
		t.Errorf("mesh devices %v", devs)
	}
	if got.Port != 8000 || len(got.PrivateURLs) != 1 || got.PrivateURLs[0].URL != "https://vm1.tailscale.test" || got.PrivateURLs[0].Mesh != "tailscale" {
		t.Errorf("new --json %+v", got)
	}
}

func TestNewRefusesNameTakenOnTheMesh(t *testing.T) {
	h := Start(t)
	h.Mesh.Taken("vm1")

	r := h.SSH("new", "vm1")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `"vm1" is taken on tailscale`) {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if devs := h.Mesh.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
		t.Errorf("mesh devices %v", devs)
	}
	if vms := h.VMs.Names(); len(vms) != 0 {
		t.Errorf("backend VMs %v", vms)
	}
	if ls := h.SSH("ls", "--json").Stdout; strings.TrimSpace(ls) != "[]" {
		t.Errorf("ls %s", ls)
	}
}

func TestNewBackendFailureLeavesNoDevice(t *testing.T) {
	h := Start(t)
	h.VMs.FailAfterCreate = errors.New("start failed")

	h.SSH("new", "vm1")

	if devs := h.Mesh.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
		t.Errorf("mesh devices %v", devs)
	}
}

func TestRmRemovesMeshDevice(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	h.SSH("new", "vm2")

	h.SSH("rm", "vm1")

	if devs := h.Mesh.Devices(); !slices.Equal(devs, []string{"boxcrate", "vm2"}) {
		t.Errorf("mesh devices %v", devs)
	}
	if _, err := h.HTTP().Get("https://vm1.tailscale.test/"); err == nil {
		t.Error("vm1's Private URL still answers")
	}
}

func TestLsShowsPrivateURLs(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	if out := h.SSH("ls").Stdout; !strings.Contains(out, "https://vm1.tailscale.test") {
		t.Errorf("ls:\n%s", out)
	}
}

func TestRestartRejoinsVMDevices(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	h.Restart(t)

	if _, body := h.Get("https://vm1.tailscale.test/"); body != "port 8000 /" {
		t.Errorf("after restart: %q", body)
	}
}
