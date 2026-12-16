package e2e

import (
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// copyView is the part of cp --json these tests read.
type copyView struct {
	Name        string `json:"name"`
	State       string `json:"state"`
	CPU         int    `json:"cpu"`
	DiskGiB     int    `json:"disk_gib"`
	Port        int    `json:"port"`
	PrivateURLs []struct {
		Mesh string `json:"mesh"`
		URL  string `json:"url"`
	} `json:"private_urls"`
}

func TestCpCopiesARunningVMWithoutStoppingIt(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	r := h.SSH("cp", "vm1", "vm2")

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "vm2\trunning") || !strings.Contains(r.Stdout, "https://vm2.tailscale.test") {
		t.Errorf("stdout %q", r.Stdout)
	}
	if got := h.VMs.Names(); !slices.Equal(got, []string{"vm1", "vm2"}) {
		t.Errorf("backend VMs %v", got)
	}
	if h.VMs.Restarts("vm1") != 0 {
		t.Errorf("source restarted")
	}
	var ls []copyView
	h.SSH("ls", "--json").JSON(t, &ls)
	if len(ls) != 2 || ls[0].State != "running" || ls[1].State != "running" {
		t.Errorf("ls %+v", ls)
	}
}

func TestCpGivesTheCopyItsOwnPrivateURL(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	var got copyView
	h.SSH("cp", "vm1", "vm2", "--json").JSON(t, &got)
	s := h.VMs.Serve("vm2", 8000, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "copy") }))
	t.Cleanup(s.Close)

	if devs := h.Mesh.Devices(); !slices.Equal(devs, []string{"boxcrate", "vm1", "vm2"}) {
		t.Errorf("mesh devices %v", devs)
	}
	if len(got.PrivateURLs) != 1 || got.PrivateURLs[0].URL != "https://vm2.tailscale.test" {
		t.Errorf("cp --json %+v", got)
	}
	if status, body := h.Get("https://vm2.tailscale.test/x"); status != 200 || body != "copy" {
		t.Errorf("copy's URL: %d %q", status, body)
	}
}

func TestCpKeepsTheSourcesPortAndSize(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1", "--cpu", "3", "--disk", "30")
	h.SSH("share", "port", "vm1", "3000")

	var got copyView
	h.SSH("cp", "vm1", "vm2", "--json").JSON(t, &got)
	h.SSH("share", "port", "vm1", "4000") // the copy's port is its own afterwards

	var show copyView
	h.SSH("share", "show", "vm2", "--json").JSON(t, &show)
	if got.Port != 3000 || show.Port != 3000 {
		t.Errorf("cp port %d, share show port %d", got.Port, show.Port)
	}
	if got.CPU != 3 || got.DiskGiB != 30 {
		t.Errorf("cp --json %+v", got)
	}
}

func TestCpOfAStoppedVM(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	h.SSH("stop", "vm1")

	var got copyView
	h.SSH("cp", "vm1", "vm2", "--json").JSON(t, &got)

	// The copy starts, like a new VM; the source stays stopped.
	if got.State != "running" {
		t.Errorf("copy state %q", got.State)
	}
	if st, _ := h.VMs.State(t.Context(), "vm1"); st != "stopped" {
		t.Errorf("source state %q", st)
	}
}

func TestCpGeneratesANameWhenNoneIsGiven(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	var got copyView
	h.SSH("cp", "vm1", "--json").JSON(t, &got)

	if !regexp.MustCompile(`^[a-z]+-[a-z]+$`).MatchString(got.Name) || got.State != "running" {
		t.Errorf("cp --json %+v", got)
	}
	if got := h.VMs.Names(); len(got) != 2 {
		t.Errorf("backend VMs %v", got)
	}
}

func TestCpRefusals(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	h.SSH("new", "vm2")
	h.VMs.Put("foreign", "running") // an Incus instance boxcrate did not make

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"cp"}, "usage: cp <vm> [name]"},
		{[]string{"cp", "a", "b", "c"}, "usage: cp <vm> [name]"},
		{[]string{"cp", "nope", "vm3"}, `no vm "nope"`},
		{[]string{"cp", "foreign", "vm3"}, `no vm "foreign"`},
		{[]string{"cp", "vm1", "vm2"}, `"vm2" already exists`},
		{[]string{"cp", "vm1", "foreign"}, "not created by boxcrate"},
		{[]string{"cp", "vm1", "Bad_Name"}, "invalid name"},
	} {
		r := h.SSH(tc.args...)
		if r.Exit == 0 || !strings.Contains(r.Stderr, tc.want) {
			t.Errorf("%v: exit %d, stderr %q", tc.args, r.Exit, r.Stderr)
		}
	}
	if got := h.VMs.Names(); !slices.Equal(got, []string{"foreign", "vm1", "vm2"}) {
		t.Errorf("backend VMs %v", got)
	}
	var ls []copyView
	h.SSH("ls", "--json").JSON(t, &ls)
	if len(ls) != 2 {
		t.Errorf("ls %+v", ls)
	}
}

func TestCpRefusesNameTakenOnTheMesh(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	h.Mesh.Taken("vm2")

	r := h.SSH("cp", "vm1", "vm2")

	if r.Exit == 0 || !strings.Contains(r.Stderr, `"vm2" is taken on tailscale`) {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.VMs.Names(); !slices.Equal(got, []string{"vm1"}) {
		t.Errorf("backend VMs %v", got)
	}
}

func TestCpBackendFailureLeavesNoCopy(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	h.VMs.FailAfterCopy = errors.New("start failed")

	r := h.SSH("cp", "vm1", "vm2")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "start failed") {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.VMs.Names(); !slices.Equal(got, []string{"vm1"}) {
		t.Errorf("backend VMs %v", got)
	}
	if devs := h.Mesh.Devices(); !slices.Equal(devs, []string{"boxcrate", "vm1"}) {
		t.Errorf("mesh devices %v", devs)
	}
	var ls []copyView
	h.SSH("ls", "--json").JSON(t, &ls)
	if len(ls) != 1 {
		t.Errorf("ls %+v", ls)
	}
}
