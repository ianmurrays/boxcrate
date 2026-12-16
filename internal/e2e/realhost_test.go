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
//     tag:boxcrate on ports 22, 443 and 3000-9999, and the tailnet needs MagicDNS and HTTPS
//     certificates. Wait for "Lobby is up".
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
	"io"
	"net/http"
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
		if err != nil || !strings.Contains(out, "new <name>") {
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

	var privateURL string                             // from new
	t.Cleanup(func() { realSSH(t, nil, "rm", name) }) // no-op if rm below succeeded

	t.Run("new", func(t *testing.T) {
		out, _, err := realSSH(t, nil, "new", name, "--json")
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Name, State string
			PrivateURLs []struct{ Mesh, URL string } `json:"private_urls"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Name != name || got.State != vm.Running {
			t.Fatalf("new --json: %+v, %v", got, err)
		}
		if len(got.PrivateURLs) == 0 || !strings.HasPrefix(got.PrivateURLs[0].URL, "https://"+name+".") {
			t.Fatalf("new --json private_urls: %+v", got.PrivateURLs)
		}
		privateURL = got.PrivateURLs[0].URL
		if incus != nil {
			if st, err := incus.State(t.Context(), name); err != nil || st != vm.Running {
				t.Fatalf("incus state %q, %v", st, err)
			}
		}
	})

	t.Run("private URL", func(t *testing.T) {
		// A fresh VM serves nothing on port 8000, so the proxy's own 502 over a certificate the
		// default trust store accepts shows trusted HTTPS, the Mesh Device and the proxy. The first
		// request on a new device waits for Let's Encrypt.
		c := &http.Client{Timeout: 2 * time.Minute}
		for _, u := range []string{privateURL, privateURL + ":3000"} {
			resp, err := c.Get(u + "/")
			if err != nil {
				t.Fatalf("%s: %v", u, err)
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadGateway || !strings.Contains(string(b), "nothing answered on port") {
				t.Fatalf("%s: %d %q", u, resp.StatusCode, b)
			}
		}
	})

	t.Run("ls", func(t *testing.T) {
		out, _, err := realSSH(t, nil, "ls", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var got []struct{ Name, State string }
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		for _, v := range got {
			if v.Name == name && v.State == vm.Running {
				return
			}
		}
		t.Fatalf("%s not running in ls: %+v", name, got)
	})

	t.Run("rm", func(t *testing.T) {
		if _, _, err := realSSH(t, nil, "rm", name); err != nil {
			t.Fatal(err)
		}
		out, _, _ := realSSH(t, nil, "ls", "--json")
		if strings.Contains(out, name) {
			t.Fatalf("%s still listed", name)
		}
		// Check by eye too: `tailscale status` no longer shows the VM's device.
		if privateURL != "" {
			if _, err := (&http.Client{Timeout: 10 * time.Second}).Get(privateURL + "/"); err == nil {
				t.Errorf("%s still answers after rm", privateURL)
			}
		}
		if incus != nil {
			if _, err := incus.State(t.Context(), name); !errors.Is(err, vm.ErrNotFound) {
				t.Fatalf("incus still has %s: %v", name, err)
			}
		}
	})
}
