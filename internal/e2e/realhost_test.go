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
//     The VM steps need BOXCRATE_LOBBY to be a host name only (no user@), and scp and rsync on
//     the PATH. Also check by hand once: `ssh -L 8080:localhost:8000 <vm>@boxcrate` reaches a
//     server in the VM, `rsync -a dir <vm>@boxcrate:` works, and window resizing in `ssh <vm>@boxcrate`.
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

	gossh "golang.org/x/crypto/ssh"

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

	t.Cleanup(func() { realSSH(t, nil, "rm", name) }) // no-op if rm below succeeded

	t.Run("new", func(t *testing.T) {
		out, _, err := realSSH(t, nil, "new", name, "--json")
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
