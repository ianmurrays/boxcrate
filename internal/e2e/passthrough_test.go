package e2e

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPassthroughRunsCommandInVM(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")

	r, err := h.Dial(h.OwnerKey, "vm1", "fail 7 oops")

	if err != nil {
		t.Fatal(err)
	}
	if r.Exit != 7 || r.Stdout != "user=ubuntu cmd=\"fail 7 oops\"\n" || r.Stderr != "oops\n" {
		t.Fatalf("got %+v", r)
	}
}

func TestPassthroughZeroExit(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")

	r, err := h.Dial(h.OwnerKey, "vm1", "uname -a")

	if err != nil || r.Exit != 0 || !strings.Contains(r.Stdout, `cmd="uname -a"`) {
		t.Fatalf("err %v, got %+v", err, r)
	}
}

func TestPassthroughStoppedVM(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")
	h.VMs.Put("vm1", "stopped")

	for _, cmd := range []string{"", "uname"} {
		r, err := h.Dial(h.OwnerKey, "vm1", cmd)
		if err != nil || r.Exit != 1 || !strings.Contains(r.Stderr, `vm "vm1" is stopped; run: ssh boxcrate start vm1`) {
			t.Errorf("%q: err %v, got %+v", cmd, err, r)
		}
	}
}

func TestPassthroughVMMissingFromBackend(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")
	h.VMs.Delete(t.Context(), "vm1")

	r, err := h.Dial(h.OwnerKey, "vm1", "uname")

	if err != nil || r.Exit != 1 || !strings.Contains(r.Stderr, `vm "vm1" is missing`) {
		t.Fatalf("err %v, got %+v", err, r)
	}
}

func TestPassthroughUnknownVM(t *testing.T) {
	h := Start(t)

	r, err := h.Dial(h.OwnerKey, "nope", "uname")

	if err != nil || r.Exit != 1 || !strings.Contains(r.Stderr, `no vm is named "nope"`) {
		t.Fatalf("err %v, got %+v", err, r)
	}
}

func TestPassthroughRefusesStrangerKey(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")

	_, err := h.Dial(NewKey(t), "vm1", "uname")

	if err == nil || !strings.Contains(err.Error(), "unable to authenticate") {
		t.Fatalf("want auth failure, got %v", err)
	}
}

func TestPassthroughRefusesWrongVMHostKey(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")
	addr, _, _ := h.VMs.SSH(t.Context(), "vm1")
	h.VMs.ServeSSH("vm1", addr, NewKey(t).PublicKey()) // the backend reports another host key

	r, err := h.Dial(h.OwnerKey, "vm1", "uname")

	if err != nil || r.Exit != 1 || !strings.Contains(r.Stderr, "not reachable over SSH") || strings.Contains(r.Stdout, "user=") {
		t.Fatalf("err %v, got %+v", err, r)
	}
}

func TestPassthroughPTYAndResize(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")
	c := h.Client(h.OwnerKey, "vm1")
	s, err := c.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	stdout, _ := s.StdoutPipe()
	if err := s.RequestPty("xterm-256color", 24, 80, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Shell(); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(stdout)
	// Resize only after the fake VM printed its PTY: gliderlabs/ssh's Pty() races a window-change.
	first, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if err := s.WindowChange(50, 120); err != nil {
		t.Fatal(err)
	}

	rest, _ := io.ReadAll(r)
	err = s.Wait()

	if out := first + string(rest); err != nil || out != "pty xterm-256color 80x24\r\nresize 120x50\r\n" {
		t.Fatalf("err %v, stdout %q", err, out)
	}
}

func TestPassthroughSubsystem(t *testing.T) {
	// scp uses the sftp subsystem; the fake VM offers "echo" instead.
	h := Start(t)
	h.NewVMWithSSHD("vm1")
	c := h.Client(h.OwnerKey, "vm1")
	s, err := c.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	stdin, _ := s.StdinPipe()
	stdout, _ := s.StdoutPipe()
	if err := s.RequestSubsystem("echo"); err != nil {
		t.Fatal(err)
	}
	io.WriteString(stdin, "file bytes")
	stdin.Close()

	out, err := io.ReadAll(stdout)

	if err != nil || string(out) != "file bytes" {
		t.Fatalf("err %v, stdout %q", err, out)
	}
}

func TestPassthroughLocalPortForwarding(t *testing.T) {
	h := Start(t)
	h.NewVMWithSSHD("vm1")
	// Stands in for a server listening inside the VM.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "from the vm") }))
	defer srv.Close()
	c := h.Client(h.OwnerKey, "vm1")
	hc := &http.Client{Transport: &http.Transport{DialContext: func(_ context.Context, network, _ string) (net.Conn, error) {
		return c.Dial(network, srv.Listener.Addr().String())
	}}}

	resp, err := hc.Get("http://vm/")

	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(resp.Body); string(b) != "from the vm" {
		t.Fatalf("body %q", b)
	}
}

func TestLobbyRefusesPortForwarding(t *testing.T) {
	h := Start(t)
	c := h.Client(h.OwnerKey, "boxcrate")

	_, err := c.Dial("tcp", "127.0.0.1:80")

	if err == nil || !strings.Contains(err.Error(), "only through <vm>@boxcrate") {
		t.Fatalf("got %v", err)
	}
}

func TestPassthroughSubsystemOnStoppedVM(t *testing.T) {
	// What scp to a stopped VM sees.
	h := Start(t)
	h.NewVMWithSSHD("vm1")
	h.VMs.Put("vm1", "stopped")
	s, err := h.Client(h.OwnerKey, "vm1").NewSession()
	if err != nil {
		t.Fatal(err)
	}
	stderrPipe, _ := s.StderrPipe()
	if err := s.RequestSubsystem("sftp"); err != nil {
		t.Fatal(err)
	}

	stderr, err := io.ReadAll(stderrPipe)

	if err != nil || !strings.Contains(string(stderr), `vm "vm1" is stopped; run: ssh boxcrate start vm1`) {
		t.Fatalf("err %v, stderr %q", err, stderr)
	}
}

func TestUnknownUserWithNoCommandGetsLobbyHelp(t *testing.T) {
	// By design: any user that is not a VM is the Lobby, since `ssh boxcrate` sends the local user.
	h := Start(t)

	r, err := h.Dial(h.OwnerKey, "nope", "")

	if err != nil || r.Exit != 0 || !strings.Contains(r.Stdout, "Usage: ssh boxcrate") {
		t.Fatalf("err %v, got %+v", err, r)
	}
}

func TestLobbyRefusesSubsystems(t *testing.T) {
	h := Start(t)
	s, err := h.Client(h.OwnerKey, "boxcrate").NewSession()
	if err != nil {
		t.Fatal(err)
	}
	stderrPipe, _ := s.StderrPipe()
	if err := s.RequestSubsystem("sftp"); err != nil {
		t.Fatal(err)
	}

	stderr, err := io.ReadAll(stderrPipe)

	if err != nil || !strings.Contains(string(stderr), "only through <vm>@boxcrate") {
		t.Fatalf("err %v, stderr %q", err, stderr)
	}
}
