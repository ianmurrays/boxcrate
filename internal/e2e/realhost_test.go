//go:build realhost

// The real-Host check: the only test of the Incus, Tailscale and NetBird adapters. Run it by hand on the
// Host (myhost). It creates and deletes one real Incus VM; later tickets add steps.
//
// Before running:
//
//  0. Prepare the Host with setup (ticket #16), as root, and check its plan by eye before each yes:
//
//     go build -o /tmp/boxcrate ./cmd/boxcrate && sudo install /tmp/boxcrate /usr/local/bin/boxcrate
//     sudo boxcrate setup
//
//     It must refuse on a machine without /dev/kvm, pick a 10.x.y.0/24 that `ip route` and
//     `docker network inspect` don't already use, and end with "The Host is set up". Then:
//     - `sudo boxcrate setup` again prints "nothing to change"; TestRealHostSetup checks the same.
//     - Setup enables the boxcrate unit. Once the config from step 1 exists, start it with
//     `sudo systemctl start boxcrate` instead of running the daemon by hand in step 1.
//     - Reboot the Host, start the daemon, and from a VM (`incus exec <vm> -- bash`): it has an
//     address on incusbr0, `curl -sI https://example.com` works, and these all fail: the Host's
//     sshd on the bridge address, `curl 172.17.0.1:3000` (a published Docker port), and ping to
//     a second VM. `sudo iptables -S DOCKER-USER` shows the -i incusbr0 rule. Private ranges fail
//     too: a machine on the Host's LAN (192.168.x or 10.x), the Host's Tailscale address
//     (100.64/10), and `curl -m 3 169.254.169.254`. `sudo ufw show added` lists five
//     "ufw route deny in on incusbr0 to ..." rules, and a second setup adds none.
//     - Stop the daemon's Meshes (a wrong secret for every Mesh) and start it: after five failed
//     starts `systemctl status boxcrate` shows the unit failed, not restarting.
//
//  1. Build and start the daemon on the Host as root, with a hand-written config:
//
//     go build -o /tmp/boxcrate ./cmd/boxcrate
//     sudo install -d -m 700 /etc/boxcrate
//     # /etc/boxcrate/config.json (see internal/config for every field):
//     #   {"owner_keys": ["<your public key>"], "tailscale": {"enabled": true, "tag": "tag:boxcrate"},
//     #    "netbird": {"enabled": true}, "publisher": "tailscale-funnel"}
//     # /etc/boxcrate/secrets.json, mode 600:
//     #   {"tailscale_oauth_client_secret": "tskey-client-...",
//     #    "netbird_setup_key": "<reusable, ephemeral, auto-group boxcrate>",
//     #    "netbird_admin_token": "nbp_...", "netbird_pre_shared_key": "<yours, or leave out>"}
//     sudo /tmp/boxcrate daemon -config /etc/boxcrate/config.json
//
//     The tailnet policy needs tag:boxcrate in tagOwners and a grant from your devices to
//     tag:boxcrate on ports 22, 443 and 3000-9999, and the tailnet needs MagicDNS and HTTPS
//     certificates. For the Public URL step, the policy also needs nodeAttrs
//     {"target": ["tag:boxcrate"], "attr": ["funnel"]}. Wait for "Lobby is up".
//
//     For NetBird (until setup does it, ticket #17): turn on the account setting
//     peer_hostname_collision_rejected (Settings > Peers; it is account-wide: a duplicate
//     hostname on any of your devices is then refused instead of suffixed), and a policy from
//     your devices to the group boxcrate on ports 22 and 80. Without the setting every device
//     fails to join with "NetBird named the device ...". Then also check by hand:
//     - Degraded start: stop the daemon, put a wrong netbird_setup_key in secrets.json, start it;
//     it logs "netbird: ...; its URLs are down; will retry", and `ssh boxcrate ls` shows netbird:down.
//     With a wrong Tailscale secret as well, it refuses to start with "no Mesh works".
//     - Enabling later: with a VM made while "netbird" was off, turn it on and restart; the VM
//     gets an http://<vm>.netbird.cloud URL.
//     - HTTPS on NetBird: set "proxy_domain" in the netbird config to your proxy domain (such as
//     prx.example.com); NetBird adds the policy from its proxy cluster to the target itself
//     (docs/research/public-urls.md). The "netbird https" step checks the login redirect. Then by hand, during the test (put a t.Log pause or run
//     `ssh boxcrate new vm-check` yourself): open https://<vm>.<proxy domain> in a browser, log
//     in to NetBird, and see the VM's proxied port (`python3 -m http.server 8000` in the VM);
//     its headers show X-Forwarded-Proto https. `ssh boxcrate share port <vm> 3000` switches it.
//     Restart the daemon: the dashboard's Reverse Proxy page still has one service for the VM.
//     After `rm`, the service is gone from that page. With a VM that has a service, set
//     "netbird": {"enabled": false} and restart: the service is gone from that page too.
//     - Funnel X-Forwarded-For: with a public VM serving its headers on port 8000, fetch its
//     Public URL from a phone off the tailnet: X-Forwarded-For is the phone's public address,
//     not a Tailscale relay's.
//     - Mesh state: rm a VM while NetBird is down, restart with NetBird working: no
//     /var/lib/boxcrate/nb/<vm>.json or ts/<vm> is left for it.
//
//  2. From a machine on the tailnet with your key in ssh-agent (the Host itself works too):
//
//     go test -tags realhost -count=1 -v -run RealHost ./internal/e2e
//
//     With NetBird enabled, set BOXCRATE_NETBIRD=1 to check both Meshes at once; the NetBird steps
//     reach the Lobby at BOXCRATE_NETBIRD_LOBBY (default boxcrate.netbird.cloud).
//
//     BOXCRATE_LOBBY overrides the SSH destination (default "boxcrate"). The test also needs the
//     Incus socket to check the VM exists: run it as root or in group incus-admin
//     (sg incus-admin -c 'go test ...'). Set BOXCRATE_NO_INCUS=1 to skip those checks when running
//     from another machine.
//
//     The VM steps need BOXCRATE_LOBBY to be a host name only (no user@), and scp and rsync on
//     the PATH. Also check by hand once: `ssh -L 8080:localhost:8000 <vm>@boxcrate` reaches a
//     server in the VM, `rsync -a dir <vm>@boxcrate:` works, and window resizing in `ssh <vm>@boxcrate`.
//     The power steps write a file in the VM with the incus CLI, so they also need the Incus socket.
//     The Host-reboot step restarts incus-startup.service with sudo -n, which stops and restarts
//     every instance on the Host, like a reboot: it runs only with BOXCRATE_RESTART_INCUS=1.
//     The loopback step starts python3 http.server in the VM on 127.0.0.1:8000, 127.0.0.1:3000 and
//     0.0.0.0:9999 and fetches each through the Private URL.
//
//  3. Check by eye: `ssh <host>` still reaches the Host's own sshd, and `tailscale status` shows
//     the device boxcrate. Stop the daemon with Ctrl-C; the Lobby device is ephemeral.
//
// If the test is killed, remove the VM by hand: ssh boxcrate rm <name> (the name is logged).
package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/config"
	"github.com/ianmurrays/boxcrate/internal/setup"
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

	t.Run("key add, ls, rm", func(t *testing.T) {
		key := filepath.Join(t.TempDir(), "id")
		if err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "realhost", "-f", key).Run(); err != nil {
			t.Fatal(err)
		}
		pub, err := os.ReadFile(key + ".pub")
		if err != nil {
			t.Fatal(err)
		}
		pk, _, _, _, err := gossh.ParseAuthorizedKey(pub)
		if err != nil {
			t.Fatal(err)
		}
		fp := gossh.FingerprintSHA256(pk)
		only := []string{"-o", "IdentitiesOnly=yes", "-o", "IdentityAgent=none", "-i", key}
		t.Cleanup(func() { realSSH(t, nil, "key", "rm", fp) }) // no-op if rm below succeeded

		if _, _, err := realSSH(t, nil, append([]string{"key", "add"}, strings.Fields(string(pub))...)...); err != nil {
			t.Fatal(err)
		}
		if _, _, err := realSSH(t, only, "ls"); err != nil {
			t.Fatalf("added key refused: %v", err)
		}
		if out, _, err := realSSH(t, nil, "key", "ls"); err != nil || !strings.Contains(out, fp) {
			t.Fatalf("key ls is missing %s: %v", fp, err)
		}
		if _, _, err := realSSH(t, nil, "key", "rm", fp); err != nil {
			t.Fatal(err)
		}
		if _, stderr, err := realSSH(t, only, "ls"); err == nil || !strings.Contains(stderr, "Permission denied") {
			t.Fatalf("want Permission denied for the removed key, got %v", err)
		}
	})

	var privateURL, netbirdURL, netbirdHTTPS string   // from new
	t.Cleanup(func() { realSSH(t, nil, "rm", name) }) // no-op if rm below succeeded

	t.Run("new", func(t *testing.T) {
		// A small VM with Docker and a setup script that records each run, so a second run would show.
		out, _, err := realSSH(t, nil, "new", name, "--json", "--cpu", "1", "--memory", "2", "--disk", "12GiB", "--docker",
			"--setup-script", "'#!/bin/sh\necho ran >> /root/setup-ran\n'")
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Name, State string
			PrivateURLs []struct{ Mesh, URL string } `json:"private_urls"`
			HTTPS       string                       `json:"netbird_https_url"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Name != name || got.State != vm.Running {
			t.Fatalf("new --json: %+v, %v", got, err)
		}
		if len(got.PrivateURLs) == 0 || !strings.HasPrefix(got.PrivateURLs[0].URL, "https://"+name+".") {
			t.Fatalf("new --json private_urls: %+v", got.PrivateURLs)
		}
		privateURL = got.PrivateURLs[0].URL
		netbirdHTTPS = got.HTTPS
		for _, u := range got.PrivateURLs {
			if u.Mesh == "netbird" {
				netbirdURL = u.URL
			}
		}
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
		// "connection refused" shows the proxy reached the VM's address; until the VM has one
		// (about 20 s after new) the 502 says so instead, so retry for a while.
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.TLSHandshakeTimeout = 0 // the first certificate took 38 s on myhost; the default limit is 10 s
		c := &http.Client{Timeout: 2 * time.Minute, Transport: tr}
		for _, u := range []string{privateURL, privateURL + ":3000"} {
			var status int
			var body string
			for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); time.Sleep(5 * time.Second) {
				resp, err := c.Get(u + "/")
				if err != nil {
					t.Fatalf("%s: %v", u, err)
				}
				b, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				status, body = resp.StatusCode, string(b)
				// Lower case from the bridge dial before the VM's sshd is up, capitalised from sshd.
				if strings.Contains(strings.ToLower(body), "connection refused") {
					break
				}
			}
			if status != http.StatusBadGateway || !strings.Contains(strings.ToLower(body), "connection refused") {
				t.Fatalf("%s: %d %q", u, status, body)
			}
		}
	})

	t.Run("netbird", func(t *testing.T) {
		if os.Getenv("BOXCRATE_NETBIRD") == "" {
			t.Skip("set BOXCRATE_NETBIRD=1 when NetBird is enabled too")
		}
		if !strings.HasPrefix(netbirdURL, "http://"+name+".") {
			t.Fatalf("netbird Private URL %q, want http://%s.<domain>", netbirdURL, name)
		}
		// The Lobby over NetBird, by its NetBird name: `ssh boxcrate` may resolve to Tailscale.
		nbLobby := os.Getenv("BOXCRATE_NETBIRD_LOBBY")
		if nbLobby == "" {
			nbLobby = "boxcrate.netbird.cloud"
		}
		t.Setenv("BOXCRATE_LOBBY", nbLobby)
		if out, _, err := realSSH(t, nil, "ls", "--json"); err != nil || !strings.Contains(out, name) {
			t.Fatalf("ls over NetBird: %v", err)
		}
		// As for the Tailscale URL: the proxy's 502 with "connection refused" shows the plain-HTTP
		// NetBird device reached the VM. A WireGuard pre-shared key mismatch shows as a timeout.
		c := &http.Client{Timeout: 30 * time.Second}
		var status int
		var body string
		for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); time.Sleep(5 * time.Second) {
			resp, err := c.Get(netbirdURL + "/")
			if err != nil {
				t.Fatalf("%s: %v (a timeout here often means a pre-shared key mismatch)", netbirdURL, err)
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			status, body = resp.StatusCode, string(b)
			if strings.Contains(strings.ToLower(body), "connection refused") {
				break
			}
		}
		if status != http.StatusBadGateway || !strings.Contains(strings.ToLower(body), "connection refused") {
			t.Fatalf("%s: %d %q", netbirdURL, status, body)
		}
	})

	t.Run("netbird https", func(t *testing.T) {
		if os.Getenv("BOXCRATE_NETBIRD") == "" || netbirdHTTPS == "" {
			t.Skip("set BOXCRATE_NETBIRD=1 and netbird.proxy_domain in the config")
		}
		// From anywhere, without a NetBird login: NetBird's proxy redirects to its login. The
		// first request may wait for the certificate, so retry for a while.
		c := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		var status int
		var lastErr error
		for deadline := time.Now().Add(3 * time.Minute); time.Now().Before(deadline); time.Sleep(10 * time.Second) {
			resp, err := c.Get(netbirdHTTPS + "/")
			if lastErr = err; err != nil {
				continue
			}
			resp.Body.Close()
			if status = resp.StatusCode; status >= 300 && status < 400 && resp.Header.Get("Location") != "" {
				return
			}
		}
		t.Fatalf("%s: want a redirect to the NetBird login, got %d, %v", netbirdHTTPS, status, lastErr)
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
			t.Skip("needs the Incus socket")
		}
		incusExec(t, name, "sh", "-c", "cloud-init status --wait; true") // exit 2 means warnings
		if got := incusExec(t, name, "cat", "/root/setup-ran"); got != "ran\n" {
			t.Fatalf("want the setup script to have run once, /root/setup-ran is %q", got)
		}
		if got := incusExec(t, name, "nproc"); strings.TrimSpace(got) != "1" {
			t.Errorf("nproc %q", got)
		}
		// The Owner's keys are ubuntu's, and ubuntu has passwordless sudo. Logging in over SSH
		// itself is checked with ssh <vm>@boxcrate (#8).
		if got := incusExec(t, name, "cat", "/home/ubuntu/.ssh/authorized_keys"); !strings.Contains(got, "ssh-") {
			t.Errorf("ubuntu's authorized_keys: %q", got)
		}
		incusExec(t, name, "su", "-", "ubuntu", "-c", "sudo -n true")
		// --docker: the daemon runs and ubuntu reaches it without sudo.
		incusExec(t, name, "su", "-", "ubuntu", "-c", "docker info")

		// The setup script runs only at first boot.
		if out, err := exec.Command("incus", "restart", name).CombinedOutput(); err != nil {
			t.Fatalf("incus restart: %v\n%s", err, out)
		}
		incusExec(t, name, "sh", "-c", "cloud-init status --wait; true") // also waits for the agent
		if got := incusExec(t, name, "cat", "/root/setup-ran"); got != "ran\n" {
			t.Fatalf("after a restart /root/setup-ran is %q, want one run", got)
		}
	})

	t.Run("ssh into the vm", func(t *testing.T) {
		dest := name + "@" + lobby()
		run := func(name string, argv ...string) (string, string, error) {
			var out, errb bytes.Buffer
			cmd := exec.Command(name, argv...)
			cmd.Stdout, cmd.Stderr = &out, &errb
			err := cmd.Run()
			t.Logf("%s %s: exit %v\nstdout: %s\nstderr: %s", name, strings.Join(argv, " "), err, out.String(), errb.String())
			return out.String(), errb.String(), err
		}
		opts := []string{"-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new"}
		// cloud-init installs sshd on first boot; give it a few minutes.
		deadline := time.Now().Add(5 * time.Minute)
		for {
			if _, _, err := run("ssh", append(opts, dest, "true")...); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the vm's sshd never came up")
			}
			time.Sleep(10 * time.Second)
		}

		out, errOut, err := run("ssh", append(opts, dest, "echo out; echo err >&2; exit 3")...)
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 3 || out != "out\n" || !strings.Contains(errOut, "err") {
			t.Errorf("command: %v", err)
		}

		// A shell with a PTY: ssh -tt allocates one even though stdin is not a terminal.
		cmd := exec.Command("ssh", append(opts, "-tt", dest)...)
		cmd.Stdin = strings.NewReader("tty; whoami; exit\n")
		b, err := cmd.CombinedOutput()
		t.Logf("shell: %v\n%s", err, b)
		if err != nil || !strings.Contains(string(b), "/dev/pts/") || !strings.Contains(string(b), "ubuntu") {
			t.Errorf("shell: %v", err)
		}

		dir := t.TempDir()
		src, back := filepath.Join(dir, "up"), filepath.Join(dir, "down")
		if err := os.WriteFile(src, []byte("boxcrate scp\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := run("scp", append(opts, src, dest+":/tmp/up")...); err != nil {
			t.Fatalf("scp up: %v", err)
		}
		if _, _, err := run("scp", append(opts, dest+":/tmp/up", back)...); err != nil {
			t.Fatalf("scp down: %v", err)
		}
		if b, _ := os.ReadFile(back); string(b) != "boxcrate scp\n" {
			t.Errorf("scp round trip: %q", b)
		}
	})

	t.Run("loopback-only dev servers", func(t *testing.T) {
		if privateURL == "" {
			t.Skip("needs the Private URL from new")
		}
		// Runs after "ssh into the vm", so the VM's sshd is up and the In-VM dialer goes through it.
		start := `mkdir -p /tmp/bc && cd /tmp/bc && echo boxcrate-dialer > marker && ` +
			`for a in 127.0.0.1:8000 127.0.0.1:3000 0.0.0.0:9999; do ` +
			`setsid nohup python3 -m http.server ${a##*:} --bind ${a%:*} </dev/null >/dev/null 2>&1 & done`
		cmd := exec.Command("ssh", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new", name+"@"+lobby(), start)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("start servers: %v\n%s", err, out)
		}
		c := &http.Client{Timeout: 30 * time.Second}
		for _, u := range []string{privateURL, privateURL + ":3000", privateURL + ":9999"} {
			var body string
			for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
				resp, err := c.Get(u + "/marker")
				if err != nil {
					t.Fatalf("%s: %v", u, err)
				}
				b, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if body = string(b); resp.StatusCode == http.StatusOK {
					break
				}
			}
			if body != "boxcrate-dialer\n" {
				t.Errorf("%s/marker: %q", u, body)
			}
		}
		// Check by hand once: a server on ::1 only (python3 -m http.server 4000 --bind ::1) answers too.
	})

	t.Run("power", func(t *testing.T) {
		if incus == nil {
			t.Skip("needs the Incus socket")
		}
		power := func(cmd, want string) {
			t.Helper()
			out, _, err := realSSH(t, nil, cmd, name, "--json")
			var got struct{ Name, State string }
			if err != nil || json.Unmarshal([]byte(out), &got) != nil || got.State != want {
				t.Fatalf("%s --json: %q, %v", cmd, out, err)
			}
			if st, err := incus.State(t.Context(), name); err != nil || st != want {
				t.Fatalf("after %s: incus state %q, %v", cmd, st, err)
			}
		}
		incusExec(t, name, "sh", "-c", "echo kept > /root/boxcrate-power")
		power("stop", vm.Stopped)
		power("stop", vm.Stopped) // stopping a stopped VM is not an error
		power("start", vm.Running)
		if out := incusExec(t, name, "cat", "/root/boxcrate-power"); strings.TrimSpace(out) != "kept" {
			t.Fatalf("file after stop and start: %q", out)
		}
		power("restart", vm.Running)
		_, stderr, err := realSSH(t, nil, "stop", "no-such-vm-"+name)
		if err == nil || !strings.Contains(stderr, "no vm") {
			t.Fatalf("stop on an unknown VM: %v, %q", err, stderr)
		}
	})

	t.Run("host reboot", func(t *testing.T) {
		if incus == nil || os.Getenv("BOXCRATE_RESTART_INCUS") != "1" {
			t.Skip("set BOXCRATE_RESTART_INCUS=1 to restart every Incus instance on the Host (uses sudo -n)")
		}
		// A second VM, stopped by the Owner, must stay stopped while the running one comes back.
		stopped := name + "-b"
		t.Cleanup(func() { realSSH(t, nil, "rm", stopped) })
		if _, _, err := realSSH(t, nil, "new", stopped); err != nil {
			t.Fatal(err)
		}
		if _, _, err := realSSH(t, nil, "stop", stopped); err != nil {
			t.Fatal(err)
		}
		bootID := func() string { return strings.TrimSpace(incusExec(t, name, "cat", "/proc/sys/kernel/random/boot_id")) }
		before := bootID()
		// incus-startup's stop runs `incusd shutdown`, which stops every instance but records a running
		// one as running, as a Host shutdown does. Its start (`incusd activateifneeded`) brings Incus
		// back, which starts the instances whose last state was running and boot.autostart is unset.
		if out, err := exec.Command("sudo", "-n", "systemctl", "restart", "incus-startup.service").CombinedOutput(); err != nil {
			t.Fatalf("sudo -n systemctl restart incus-startup: %v\n%s", err, out)
		}
		if after := bootID(); after == before { // incusExec waits until the VM's agent is back
			t.Fatalf("%s did not reboot: boot_id %s unchanged", name, after)
		}
		out, _, err := realSSH(t, nil, "ls", "--json")
		var list []struct{ Name, State string }
		if err != nil || json.Unmarshal([]byte(out), &list) != nil {
			t.Fatalf("ls --json: %q, %v", out, err)
		}
		want := map[string]string{name: vm.Running, stopped: vm.Stopped}
		for _, v := range list {
			if w, ok := want[v.Name]; ok && v.State != w {
				t.Errorf("after the Incus restart %s is %s, want %s", v.Name, v.State, w)
			}
			delete(want, v.Name)
		}
		if len(want) != 0 {
			t.Errorf("not in ls: %v", want)
		}
	})

	t.Run("public URL", func(t *testing.T) {
		// Needs "publisher": "tailscale-funnel" in the config and the "funnel" node attribute for
		// tag:boxcrate in the tailnet policy. Skipped with BOXCRATE_NO_PUBLISHER=1.
		if os.Getenv("BOXCRATE_NO_PUBLISHER") != "" || os.Getenv("BOXCRATE_NETBIRD_PUBLISHER") != "" {
			t.Skip("BOXCRATE_NO_PUBLISHER or BOXCRATE_NETBIRD_PUBLISHER is set")
		}
		if privateURL == "" {
			t.Skip("new did not give a Private URL")
		}
		out, stderr, err := realSSH(t, nil, "share", "set-public", name, "--json")
		if err != nil {
			t.Fatalf("set-public: %v: %s", err, stderr)
		}
		var got struct {
			Visibility string `json:"visibility"`
			PublicURL  string `json:"public_url"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Visibility != "public" || got.PublicURL != privateURL {
			t.Fatalf("set-public --json: %+v, %v", got, err)
		}
		// The proxy's own 502 from outside the tailnet shows Funnel reaches the VM's proxy. Public
		// DNS can take a minute to serve the name.
		var status int
		var body string
		for deadline := time.Now().Add(3 * time.Minute); time.Now().Before(deadline); time.Sleep(10 * time.Second) {
			status, body, err = getOutsideTailnet(got.PublicURL + "/")
			if err == nil && strings.Contains(body, "boxcrate: nothing answered") {
				break
			}
			t.Logf("outside: %d %q %v", status, body, err)
		}
		if status != http.StatusBadGateway || !strings.Contains(body, "boxcrate: nothing answered") {
			t.Fatalf("outside after set-public: %d %q %v", status, body, err)
		}

		if _, stderr, err := realSSH(t, nil, "share", "set-private", name); err != nil {
			t.Fatalf("set-private: %v: %s", err, stderr)
		}
		if _, body, err := getOutsideTailnet(got.PublicURL + "/"); err == nil && strings.Contains(body, "boxcrate:") {
			t.Fatalf("outside after set-private still reaches the proxy: %q", body)
		}
		// Check by hand once: set-public, restart the daemon, and the Public URL answers again.
	})

	t.Run("netbird public URL", func(t *testing.T) {
		// Needs "publisher": "netbird" and netbird.proxy_domain in the config, and
		// BOXCRATE_NETBIRD_PUBLISHER=1. Runs from anywhere: the proxy domain is on the internet.
		if os.Getenv("BOXCRATE_NETBIRD_PUBLISHER") == "" || netbirdHTTPS == "" {
			t.Skip("set BOXCRATE_NETBIRD_PUBLISHER=1 with publisher netbird and netbird.proxy_domain")
		}
		out, stderr, err := realSSH(t, nil, "share", "set-public", name, "--json")
		if err != nil {
			t.Fatalf("set-public: %v: %s", err, stderr)
		}
		var got struct {
			Visibility string `json:"visibility"`
			PublicURL  string `json:"public_url"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Visibility != "public" || got.PublicURL != netbirdHTTPS {
			t.Fatalf("set-public --json: %+v, %v; want public_url %s", got, err, netbirdHTTPS)
		}
		c := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		fetch := func() (int, string) {
			resp, err := c.Get(got.PublicURL + "/")
			if err != nil {
				return 0, err.Error()
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			return resp.StatusCode, string(b)
		}
		// Without a login, the proxy's own 502 shows the request reached the VM's proxy. NetBird
		// may take a while to apply the change, so retry.
		var status int
		var body string
		for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); time.Sleep(5 * time.Second) {
			if status, body = fetch(); strings.Contains(body, "boxcrate: nothing answered") {
				break
			}
			t.Logf("after set-public: %d %q", status, body)
		}
		if status != http.StatusBadGateway || !strings.Contains(body, "boxcrate: nothing answered") {
			t.Fatalf("after set-public without login: %d %q", status, body)
		}

		if _, stderr, err := realSSH(t, nil, "share", "set-private", name); err != nil {
			t.Fatalf("set-private: %v: %s", err, stderr)
		}
		for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); time.Sleep(5 * time.Second) {
			if status, body = fetch(); status >= 300 && status < 400 {
				return
			}
			t.Logf("after set-private: %d %q", status, body)
		}
		t.Fatalf("after set-private: want a redirect to the NetBird login, got %d %q", status, body)
	})

	t.Run("cp", func(t *testing.T) {
		if incus == nil {
			t.Skip("needs the Incus socket")
		}
		cp := name + "-cp"
		t.Cleanup(func() { realSSH(t, nil, "rm", cp) })
		bootID := func(vm string) string {
			return strings.TrimSpace(incusExec(t, vm, "cat", "/proc/sys/kernel/random/boot_id"))
		}
		before := bootID(name)
		start := time.Now()
		out, _, err := realSSH(t, nil, "cp", name, cp, "--json")
		t.Logf("cp took %s (the spike's storage copy took 0.11 s)", time.Since(start))
		var got struct{ Name, State string }
		if err != nil || json.Unmarshal([]byte(out), &got) != nil || got.Name != cp || got.State != vm.Running {
			t.Fatalf("cp --json: %q, %v", out, err)
		}
		if after := bootID(name); after != before {
			t.Errorf("cp restarted the source: boot_id %s, was %s", after, before)
		}
		// cloud-init resets the copy's identity at its first boot; wait for it to finish.
		incusExec(t, cp, "sh", "-c", "cloud-init status --wait; true") // exits 2 on warnings
		// The setup script must not run again on the copy (check by eye with a --setup-script source):
		// `incus exec <copy> -- cloud-init query userdata` shows only the bootcmd.
		identity := func(vm string) (ip, machineID, hostKey string) {
			ip = strings.Fields(incusExec(t, vm, "hostname", "-I") + " -")[0]
			return ip, incusExec(t, vm, "cat", "/etc/machine-id"), incusExec(t, vm, "cat", "/etc/ssh/ssh_host_ed25519_key.pub")
		}
		sIP, sMID, sKey := identity(name)
		cIP, cMID, cKey := identity(cp)
		t.Logf("source %s, copy %s", sIP, cIP)
		if cIP == "-" || cIP == sIP {
			t.Errorf("IP address: source %q, copy %q", sIP, cIP)
		}
		if cMID == sMID {
			t.Errorf("same machine-id %q", cMID)
		}
		if cKey == sKey {
			t.Errorf("same SSH host key %q", cKey)
		}
		// The Lobby reads the copy's new host key through the agent, so passthrough works.
		if _, _, err := realSSH(t, []string{"-l", cp}, "true"); err != nil {
			t.Errorf("ssh %s@lobby: %v", cp, err)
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
		// Check by eye too: `tailscale status` and the NetBird dashboard's Peers page no longer show
		// the VM's device.
		for _, u := range []string{privateURL, netbirdURL} {
			if u == "" {
				continue
			}
			if _, err := (&http.Client{Timeout: 10 * time.Second}).Get(u + "/"); err == nil {
				t.Errorf("%s still answers after rm", u)
			}
		}
		if incus != nil {
			if _, err := incus.State(t.Context(), name); !errors.Is(err, vm.ErrNotFound) {
				t.Fatalf("incus still has %s: %v", name, err)
			}
		}
	})
}

// getOutsideTailnet fetches url as a machine on the internet would: the name is resolved by a
// public DNS server, not MagicDNS, so the request goes through Funnel even from the tailnet.
func getOutsideTailnet(url string) (int, string, error) {
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, "1.1.1.1:53")
	}}
	c := &http.Client{Timeout: time.Minute, Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := r.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return nil, fmt.Errorf("public DNS for %s: %v", host, err)
			}
			return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	}}
	resp, err := c.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), err
}

// TestRealHostSetup checks that setup has nothing left to do on a Host it prepared. Run as root:
// sudo go test -tags realhost -count=1 -v -run RealHostSetup ./internal/e2e
func TestRealHostSetup(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to read UFW rules")
	}
	f, err := setup.Gather()
	if err != nil {
		t.Fatal(err)
	}
	f.Binary = "/usr/local/bin/boxcrate" // the test binary is not the installed one
	// Re-running setup with Enter for every question keeps the config and secrets as they are.
	cfg, sec, err := setup.Current()
	if err != nil {
		t.Fatal(err)
	}
	steps, notes, err := setup.Plan(f, setup.Options{PoolGiB: 100, Install: &setup.Install{Config: cfg, Secrets: sec}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("notes: %q", notes)
	for _, s := range steps {
		t.Errorf("setup would still: %s", s.Title)
	}

	// The daemon can read what setup wrote, and the secrets are root-only (LoadSecrets checks).
	c, err := config.Load(config.DefaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.LoadSecrets(); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(c.SecretsFile); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("%s: mode %v, %v; want 0600", c.SecretsFile, fi.Mode().Perm(), err)
	}

	// NetBird: the group exists, names are exact, and some policy reaches the group. Check by eye
	// too: the dashboard's Setup Keys page shows one reusable, ephemeral key "boxcrate" with
	// auto-group boxcrate, and the Peers page shows VM devices in the group boxcrate.
	if c.NetBird.Enabled {
		nb := setup.NewNetBird(c.NetBird.ManagementURL, sec.NetBirdAdminToken)
		group, err := nb.GroupID(t.Context(), setup.NetBirdGroup)
		if err != nil || group == "" {
			t.Fatalf("NetBird group %s: %q, %v", setup.NetBirdGroup, group, err)
		}
		if on, err := nb.RejectsNameCollisions(t.Context()); err != nil || !on {
			t.Errorf("peer_hostname_collision_rejected: %v, %v; new fails on NetBird without it", on, err)
		}
		if p, err := nb.PolicyReaching(t.Context(), group); err != nil || p == "" {
			t.Errorf("no NetBird policy reaches %s: %v", setup.NetBirdGroup, err)
		}
	}
}

// incusExec runs argv in the VM with the incus CLI, retrying until the VM's agent answers.
func incusExec(t *testing.T, name string, argv ...string) string {
	t.Helper()
	var out []byte
	var err error
	for deadline := time.Now().Add(3 * time.Minute); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
		if out, err = exec.Command("incus", append([]string{"exec", name, "--"}, argv...)...).CombinedOutput(); err == nil {
			return string(out)
		}
	}
	t.Fatalf("incus exec %s %v: %v\n%s", name, argv, err, out)
	return ""
}
