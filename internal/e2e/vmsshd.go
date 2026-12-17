package e2e

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"strconv"
	"testing"

	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// NewVMWithSSHD creates a VM through the Lobby and gives it a fake sshd that accepts only
// boxcrate's VM key. The fake echoes its user and command; `fail N MSG` prints MSG to stderr and
// exits N; a PTY session prints the PTY and the next window size; subsystem "echo" echoes stdin.
// It allows local port forwarding.
func (h *H) NewVMWithSSHD(name string) {
	h.t.Helper()
	if r := h.SSH("new", name); r.Exit != 0 {
		h.t.Fatalf("new %s: %+v", name, r)
	}
	h.ServeVMSSHD(name, h.VMKey.PublicKey())
}

// ServeVMSSHD starts the fake sshd for an existing VM, accepting only key.
func (h *H) ServeVMSSHD(name string, key ssh.PublicKey) {
	h.t.Helper()
	hostKey := NewKey(h.t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		h.t.Fatal(err)
	}
	srv := &ssh.Server{
		Handler:          fakeVMSession,
		PublicKeyHandler: func(_ ssh.Context, k ssh.PublicKey) bool { return ssh.KeysEqual(k, key) },
		SubsystemHandlers: map[string]ssh.SubsystemHandler{
			"echo": func(s ssh.Session) { io.Copy(s, s); s.Exit(0) },
		},
		LocalPortForwardingCallback: func(ssh.Context, string, uint32) bool { return true },
		ChannelHandlers: map[string]ssh.ChannelHandler{
			"session":      ssh.DefaultSessionHandler,
			"direct-tcpip": ssh.DirectTCPIPHandler,
		},
	}
	srv.AddHostKey(hostKey)
	srv.AddHostKey(ecdsaHostKey(h.t)) // like Ubuntu's sshd, which offers more than the pinned ed25519 key
	go srv.Serve(ln)
	h.t.Cleanup(func() { srv.Close() })
	h.VMs.ServeSSH(name, ln.Addr().String(), hostKey.PublicKey())
}

func fakeVMSession(s ssh.Session) {
	if pty, win, ok := s.Pty(); ok {
		w := <-win // the initial size; pty.Window may already hold a later one
		fmt.Fprintf(s, "pty %s %dx%d\n", pty.Term, w.Width, w.Height)
		w = <-win
		fmt.Fprintf(s, "resize %dx%d\n", w.Width, w.Height)
		s.Exit(0)
		return
	}
	fmt.Fprintf(s, "user=%s cmd=%q\n", s.User(), s.RawCommand())
	if argv := s.Command(); len(argv) == 3 && argv[0] == "fail" {
		code, _ := strconv.Atoi(argv[1])
		fmt.Fprintln(s.Stderr(), argv[2])
		s.Exit(code)
		return
	}
	s.Exit(0)
}

func ecdsaHostKey(t testing.TB) ssh.Signer {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := gossh.NewSignerFromKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
