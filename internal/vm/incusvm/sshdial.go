package incusvm

import (
	"context"
	"errors"
	"net"
	"strconv"
	"sync"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

// sshDialer is the In-VM dialer. It reaches a port inside a VM through the VM's own sshd: a
// direct-tcpip channel makes sshd dial the target from inside the guest, so servers bound to
// 127.0.0.1 answer too. This is devcrate's agent dial (its ADR 0003) with sshd as the agent; a
// KVM guest's namespaces can't be entered from the Host. It keeps one SSH connection per VM and
// opens one channel per TCP connection.
type sshDialer struct {
	key  gossh.Signer
	sshd func(ctx context.Context, name string) (addr string, hostKey gossh.PublicKey, err error)

	mu      sync.Mutex
	clients map[string]*gossh.Client
}

// dial connects to localhost:port in the VM. sshd resolves "localhost" in the guest and tries
// each address, so a server bound only to ::1 answers too.
func (d *sshDialer) dial(ctx context.Context, name string, port int) (net.Conn, error) {
	for retry := true; ; retry = false {
		c, err := d.client(ctx, name)
		if err != nil {
			return nil, err
		}
		octx, cancel := context.WithTimeout(ctx, 10*time.Second) // a VM forced off sends no FIN
		conn, err := c.DialContext(octx, "tcp", net.JoinHostPort("localhost", strconv.Itoa(port)))
		cancel()
		var oce *gossh.OpenChannelError
		if err == nil || errors.As(err, &oce) || ctx.Err() != nil {
			return conn, err // sshd answered: nothing listens there, or forwarding is off
		}
		d.drop(name, c) // the connection is dead, such as after a VM restart
		if !retry {
			return nil, err
		}
	}
}

func (d *sshDialer) client(ctx context.Context, name string) (*gossh.Client, error) {
	d.mu.Lock()
	c := d.clients[name]
	d.mu.Unlock()
	if c != nil {
		return c, nil
	}
	// Not under d.mu: a VM that hangs the handshake must not block other VMs' URLs.
	c, err := d.connect(ctx, name)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if old := d.clients[name]; old != nil { // another request connected first
		c.Close()
		return old, nil
	}
	if d.clients == nil {
		d.clients = map[string]*gossh.Client{}
	}
	d.clients[name] = c
	go func() { c.Wait(); d.drop(name, c) }()
	return c, nil
}

func (d *sshDialer) drop(name string, c *gossh.Client) {
	c.Close()
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.clients[name] == c {
		delete(d.clients, name)
	}
}

func (d *sshDialer) connect(ctx context.Context, name string) (*gossh.Client, error) {
	addr, hostKey, err := d.sshd(ctx, name)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline) // bound the handshake too
	cc, chans, reqs, err := gossh.NewClientConn(conn, addr, &gossh.ClientConfig{
		User:            "ubuntu",
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(d.key)},
		HostKeyCallback: gossh.FixedHostKey(hostKey),
		// Ubuntu's sshd has ECDSA and RSA keys too, and the client would prefer those to the pinned one.
		HostKeyAlgorithms: []string{hostKey.Type()},
	})
	if err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetDeadline(time.Time{})
	return gossh.NewClient(cc, chans, reqs), nil
}
