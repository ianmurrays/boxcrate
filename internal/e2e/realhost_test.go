//go:build realhost

// The real-Host check: the only test of the Incus and Tailscale adapters. Run it by hand on the
// Host (myhost). It creates and deletes one real Incus VM; later tickets add steps.
//
// Before running:
//
//  1. Build and start the daemon on the Host as root, with a hand-written config:
//
//     go build -o /tmp/boxcrate ./cmd/boxcrate
//     sudo install -d -m 700 /etc/boxcrate
//     # /etc/boxcrate/config.json (see internal/config for every field):
//     #   {"owner_keys": ["<your public key>"], "tailscale": {"enabled": true, "tag": "tag:boxcrate"}}
//     # /etc/boxcrate/secrets.json, mode 600:
//     #   {"tailscale_oauth_client_secret": "tskey-client-..."}
//     sudo /tmp/boxcrate daemon -config /etc/boxcrate/config.json
//
//     The tailnet policy needs tag:boxcrate in tagOwners and a grant from your devices to
//     tag:boxcrate on port 22. Wait for "Lobby is up".
//
//  2. From a machine on the tailnet with your key in ssh-agent (the Host itself works too):
//
//     go test -tags realhost -count=1 -v -run RealHost ./internal/e2e
//
//     BOXCRATE_LOBBY overrides the SSH destination (default "boxcrate"). The test also needs the
//     Incus socket to check the VM exists: run it as root or in group incus-admin
//     (sg incus-admin -c 'go test ...'). Set BOXCRATE_NO_INCUS=1 to skip those checks when running
//     from another machine.
//
//  3. Check by eye: `ssh <host>` still reaches the Host's own sshd, and `tailscale status` shows
//     the device boxcrate. Stop the daemon with Ctrl-C; the Lobby device is ephemeral.
//
// If the test is killed, remove the VM by hand: ssh boxcrate rm <name> (the name is logged).
package e2e

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ianmurrays/boxcrate/internal/vm"
	"github.com/ianmurrays/boxcrate/internal/vm/incusvm"
)

func lobby() string {
	if l := os.Getenv("BOXCRATE_LOBBY"); l != "" {
		return l
	}
	return "boxcrate"
}

// realSSH runs `ssh [opts] <lobby> args...` with the Owner's own ssh setup.
func realSSH(t *testing.T, opts []string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	argv := append(append([]string{"-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new"}, opts...), append([]string{lobby()}, args...)...)
	var out, errb bytes.Buffer
	cmd := exec.Command("ssh", argv...)
	cmd.Stdout, cmd.Stderr = &out, &errb
	err = cmd.Run()
	t.Logf("ssh %s: exit %v\nstdout: %s\nstderr: %s", strings.Join(args, " "), err, out.String(), errb.String())
	return out.String(), errb.String(), err
}

func TestRealHost(t *testing.T) {
	b := make([]byte, 3)
	rand.Read(b)
	name := "rh-" + hex.EncodeToString(b)
	t.Logf("VM name: %s", name)

	var incus *incusvm.Backend
	if os.Getenv("BOXCRATE_NO_INCUS") == "" {
		var err error
		if incus, err = incusvm.Connect(); err != nil {
			t.Fatalf("incus: %v (run as root or in incus-admin, or set BOXCRATE_NO_INCUS=1)", err)
		}
	}

	t.Run("help", func(t *testing.T) {
		out, _, err := realSSH(t, nil)
		if err != nil || !strings.Contains(out, "new [name]") {
			t.Fatalf("help: %v", err)
		}
	})

	t.Run("stranger key refused", func(t *testing.T) {
		key := filepath.Join(t.TempDir(), "id")
		if err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).Run(); err != nil {
			t.Fatal(err)
		}
		_, stderr, err := realSSH(t, []string{"-o", "IdentitiesOnly=yes", "-o", "IdentityAgent=none", "-i", key}, "ls")
		if err == nil || !strings.Contains(stderr, "Permission denied") {
			t.Fatalf("want Permission denied for a stranger's key, got %v", err)
		}
	})

	t.Cleanup(func() { realSSH(t, nil, "rm", name) }) // no-op if rm below succeeded

	t.Run("new", func(t *testing.T) {
		// A small VM with a setup script that records each run, so a second run would show.
		out, _, err := realSSH(t, nil, "new", name, "--json", "--cpu", "1", "--memory", "2", "--disk", "12GiB",
			"--setup-script", "'#!/bin/sh\necho ran >> /root/setup-ran\n'")
		if err != nil {
			t.Fatal(err)
		}
		var got struct{ Name, State string }
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Name != name || got.State != vm.Running {
			t.Fatalf("new --json: %+v, %v", got, err)
		}
		if incus != nil {
			if st, err := incus.State(t.Context(), name); err != nil || st != vm.Running {
				t.Fatalf("incus state %q, %v", st, err)
			}
		}
	})

	t.Run("ls", func(t *testing.T) {
		out, _, err := realSSH(t, nil, "ls", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var got []struct {
			Name, State string
			CPU         int
			M           int `json:"memory_gib"`
			D           int `json:"disk_gib"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		for _, v := range got {
			if v.Name == name && v.State == vm.Running {
				if v.CPU != 1 || v.M != 2 || v.D != 12 {
					t.Fatalf("size in ls: %+v", v)
				}
				return
			}
		}
		t.Fatalf("%s not running in ls: %+v", name, got)
	})

	t.Run("unknown image", func(t *testing.T) {
		bad := name + "-img"
		_, stderr, err := realSSH(t, nil, "new", bad, "--image", "images:nope/1")
		if err == nil || !strings.Contains(stderr, "unknown image") {
			t.Fatalf("want unknown image, got %v", err)
		}
		if out, _, _ := realSSH(t, nil, "ls", "--json"); strings.Contains(out, bad) {
			t.Fatalf("%s listed after a failed new", bad)
		}
	})

	t.Run("inside the VM", func(t *testing.T) {
		if incus == nil {
			t.Skip("BOXCRATE_NO_INCUS")
		}
		// incusExec runs argv in the VM, retrying while the Incus agent is still starting.
		incusExec := func(argv ...string) string {
			t.Helper()
			var out []byte
			var err error
			for range 60 {
				out, err = exec.Command("incus", append([]string{"exec", name, "--"}, argv...)...).CombinedOutput()
				if err == nil || !strings.Contains(string(out), "agent") {
					break
				}
				time.Sleep(2 * time.Second)
			}
			if err != nil {
				t.Fatalf("incus exec %v: %v\n%s", argv, err, out)
			}
			return string(out)
		}
		incusExec("cloud-init", "status", "--wait")
		if got := incusExec("cat", "/root/setup-ran"); got != "ran\n" {
			t.Fatalf("want the setup script to have run once, /root/setup-ran is %q", got)
		}
		if got := incusExec("nproc"); strings.TrimSpace(got) != "1" {
			t.Errorf("nproc %q", got)
		}
		// The Owner's keys log in as ubuntu, who has passwordless sudo. Logging in over SSH
		// itself is checked with ssh <vm>@boxcrate (#8).
		if got := incusExec("cat", "/home/ubuntu/.ssh/authorized_keys"); !strings.Contains(got, "ssh-") {
			t.Errorf("ubuntu's authorized_keys: %q", got)
		}
		incusExec("su", "-", "ubuntu", "-c", "sudo -n true")

		// The setup script runs only at first boot.
		if out, err := exec.Command("incus", "restart", name).CombinedOutput(); err != nil {
			t.Fatalf("incus restart: %v\n%s", err, out)
		}
		time.Sleep(5 * time.Second)
		incusExec("cloud-init", "status", "--wait")
		if got := incusExec("cat", "/root/setup-ran"); got != "ran\n" {
			t.Fatalf("after a restart the setup script has run: %q", got)
		}
	})

	t.Run("rm", func(t *testing.T) {
		if _, _, err := realSSH(t, nil, "rm", name); err != nil {
			t.Fatal(err)
		}
		out, _, _ := realSSH(t, nil, "ls", "--json")
		if strings.Contains(out, name) {
			t.Fatalf("%s still listed", name)
		}
		if incus != nil {
			if _, err := incus.State(t.Context(), name); !errors.Is(err, vm.ErrNotFound) {
				t.Fatalf("incus still has %s: %v", name, err)
			}
		}
	})
}
