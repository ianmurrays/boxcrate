package incusvm

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

func newSigner(t *testing.T) gossh.Signer {
	_, k, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := gossh.NewSignerFromKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// guestSSHD stands in for the VM's sshd: it accepts only key and forwards direct-tcpip channels
// from this machine, which plays the guest. It returns the sshd's address and host key, and
// counts the SSH connections made to it.
func guestSSHD(t *testing.T, key gossh.PublicKey) (string, gossh.PublicKey, *atomic.Int32) {
	hostKey := newSigner(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var conns atomic.Int32
	srv := &ssh.Server{
		PublicKeyHandler:            func(_ ssh.Context, k ssh.PublicKey) bool { return ssh.KeysEqual(k, key) },
		LocalPortForwardingCallback: func(ssh.Context, string, uint32) bool { return true },
		ConnCallback:                func(_ ssh.Context, c net.Conn) net.Conn { conns.Add(1); return c },
		ChannelHandlers:             map[string]ssh.ChannelHandler{"direct-tcpip": ssh.DirectTCPIPHandler},
	}
	srv.AddHostKey(hostKey)
	srv.AddHostKey(ecdsaHostKey(t)) // like Ubuntu's sshd, which offers more than the pinned ed25519 key
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return ln.Addr().String(), hostKey.PublicKey(), &conns
}

// devServer runs an HTTP server on bind:0 in the "guest" and returns its port.
func devServer(t *testing.T, bind string) int {
	ln, err := net.Listen("tcp", net.JoinHostPort(bind, "0"))
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "hello from "+bind) })}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return ln.Addr().(*net.TCPAddr).Port
}

func newDialer(t *testing.T) (*sshDialer, *atomic.Int32) {
	key := newSigner(t)
	addr, hostKey, conns := guestSSHD(t, key.PublicKey())
	return &sshDialer{key: key, sshd: func(context.Context, string) (string, gossh.PublicKey, error) { return addr, hostKey, nil }}, conns
}

// get fetches / from port in vm through d, as the Private URL's proxy does.
func get(t *testing.T, d *sshDialer, port int) (string, error) {
	c := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return d.dial(ctx, "vm1", port)
	}}}
	defer c.CloseIdleConnections()
	resp, err := c.Get("http://vm1/")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

func TestDialReachesLoopbackOnlyServer(t *testing.T) {
	d, _ := newDialer(t)
	port := devServer(t, "127.0.0.1")

	if body, err := get(t, d, port); err != nil || body != "hello from 127.0.0.1" {
		t.Fatalf("got %q, %v", body, err)
	}
}

func TestDialReachesServerOnAllAddresses(t *testing.T) {
	d, _ := newDialer(t)
	port := devServer(t, "0.0.0.0")

	if body, err := get(t, d, port); err != nil || body != "hello from 0.0.0.0" {
		t.Fatalf("got %q, %v", body, err)
	}
}

func TestDialToClosedPortSaysConnectionRefused(t *testing.T) {
	d, _ := newDialer(t)
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	_, err := d.dial(t.Context(), "vm1", port)

	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "connection refused") {
		t.Fatalf("got %v", err)
	}
}

func TestDialReusesOneSSHConnectionPerVM(t *testing.T) {
	d, conns := newDialer(t)
	a, b := devServer(t, "127.0.0.1"), devServer(t, "127.0.0.1")

	for _, port := range []int{a, b, a} {
		if _, err := get(t, d, port); err != nil {
			t.Fatal(err)
		}
	}

	if n := conns.Load(); n != 1 {
		t.Errorf("%d SSH connections, want 1", n)
	}
}

func TestDialReconnectsAfterTheVMDroppedTheConnection(t *testing.T) {
	d, conns := newDialer(t)
	port := devServer(t, "127.0.0.1")
	if _, err := get(t, d, port); err != nil {
		t.Fatal(err)
	}

	d.clients["vm1"].Close() // as a VM restart does

	if body, err := get(t, d, port); err != nil || body != "hello from 127.0.0.1" {
		t.Fatalf("after the drop: %q, %v", body, err)
	}
	if n := conns.Load(); n != 2 {
		t.Errorf("%d SSH connections, want 2", n)
	}
}

func ecdsaHostKey(t *testing.T) ssh.Signer {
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
