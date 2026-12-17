package lobby

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

// The SSH user picks the destination: a user that names a VM in the store is passed through to
// that VM's sshd as ubuntu; any other user gets the Lobby, because `ssh boxcrate` sends the
// Owner's local user name.

type upstreamKey struct{}

// upstream is a connection's link to its VM. Both fields nil means the user is not a VM.
type upstream struct {
	c   *gossh.Client
	err error // why the VM can't be reached, shown to the Owner
}

// upstream dials the VM named by the connection's SSH user once, and reuses it for every channel.
func (l *Server) upstream(ctx ssh.Context) upstream {
	ctx.Lock()
	defer ctx.Unlock()
	if u, ok := ctx.Value(upstreamKey{}).(upstream); ok {
		return u
	}
	u := l.dialVM(ctx, ctx.User())
	ctx.SetValue(upstreamKey{}, u)
	if u.c != nil {
		go func() { <-ctx.Done(); u.c.Close() }()
	}
	return u
}

func (l *Server) dialVM(ctx context.Context, name string) upstream {
	if _, err := l.deps.Store.VM(ctx, name); errors.Is(err, store.ErrNotFound) {
		return upstream{}
	} else if err != nil {
		return upstream{err: err}
	}
	st, err := l.deps.VMs.State(ctx, name)
	if errors.Is(err, vm.ErrNotFound) {
		return upstream{err: fmt.Errorf("vm %q is missing from the VM backend; remove it with: ssh boxcrate rm %s", name, name)}
	} else if err != nil {
		return upstream{err: fmt.Errorf("vm %q: %w", name, err)}
	}
	if st != vm.Running {
		return upstream{err: fmt.Errorf("vm %q is %s; run: ssh boxcrate start %s", name, st, name)}
	}
	addr, hostKey, err := l.deps.VMs.SSH(ctx, name)
	if err != nil {
		return upstream{err: fmt.Errorf("vm %q: %w", name, err)}
	}
	c, err := dialSSH(ctx, addr, &gossh.ClientConfig{
		User:            "ubuntu",
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(l.deps.VMKey)},
		HostKeyCallback: gossh.FixedHostKey(hostKey),
		// Ubuntu's sshd has ECDSA and RSA keys too, and the client would prefer those to the pinned one.
		HostKeyAlgorithms: []string{hostKey.Type()},
	})
	if err != nil {
		return upstream{err: fmt.Errorf("vm %q is not reachable over SSH (still booting?): %w", name, err)}
	}
	return upstream{c: c}
}

// dialSSH is gossh.Dial with a deadline on the handshake too, so a stuck VM can't hang the Owner.
func dialSSH(ctx context.Context, addr string, cfg *gossh.ClientConfig) (*gossh.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	cc, chans, reqs, err := gossh.NewClientConn(conn, addr, cfg)
	if err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetDeadline(time.Time{})
	return gossh.NewClient(cc, chans, reqs), nil
}

func (l *Server) sessionChannel(srv *ssh.Server, conn *gossh.ServerConn, nc gossh.NewChannel, ctx ssh.Context) {
	if u := l.upstream(ctx); u.c != nil {
		proxyChannel(u.c, nc)
		return
	}
	// The Lobby, or a VM that can't be reached: run reports u.err on the session's stderr.
	ssh.DefaultSessionHandler(srv, conn, nc, ctx)
}

// directTCPIPChannel serves `ssh -L` through <vm>@boxcrate: the VM's sshd does the forwarding.
func (l *Server) directTCPIPChannel(_ *ssh.Server, _ *gossh.ServerConn, nc gossh.NewChannel, ctx ssh.Context) {
	u := l.upstream(ctx)
	switch {
	case u.c != nil:
		proxyChannel(u.c, nc)
	case u.err != nil:
		nc.Reject(gossh.ConnectionFailed, u.err.Error())
	default:
		nc.Reject(gossh.Prohibited, "port forwarding works only through <vm>@boxcrate")
	}
}

// proxyChannel forwards one channel and its requests verbatim to the VM, so PTYs, window
// changes, exec, subsystems (sftp for scp), exit status and signals all pass through unparsed.
func proxyChannel(up *gossh.Client, nc gossh.NewChannel) {
	upCh, upReqs, err := up.OpenChannel(nc.ChannelType(), nc.ExtraData())
	if err != nil {
		var oce *gossh.OpenChannelError
		if errors.As(err, &oce) {
			nc.Reject(oce.Reason, oce.Message)
		} else {
			nc.Reject(gossh.ConnectionFailed, err.Error())
		}
		return
	}
	downCh, downReqs, err := nc.Accept()
	if err != nil {
		upCh.Close()
		return
	}
	fwd := func(dst gossh.Channel, reqs <-chan *gossh.Request) {
		for r := range reqs {
			ok, err := dst.SendRequest(r.Type, r.WantReply, r.Payload)
			if r.WantReply {
				r.Reply(ok && err == nil, nil)
			}
		}
	}
	go fwd(upCh, downReqs)
	upDone := make(chan struct{})
	go func() { fwd(downCh, upReqs); close(upDone) }()
	// Not waited on: an OpenSSH client keeps stdin open until the channel closes.
	go func() { io.Copy(upCh, downCh); upCh.CloseWrite() }()
	// Both stdout and stderr must drain before EOF, or the tail of stderr is lost.
	var out sync.WaitGroup
	out.Add(2)
	go func() { io.Copy(downCh, upCh); out.Done() }()
	go func() { io.Copy(downCh.Stderr(), upCh.Stderr()); out.Done() }()
	out.Wait()
	downCh.CloseWrite()
	<-upDone // upReqs closes after the VM closed its side, so exit-status has been forwarded
	downCh.Close()
	upCh.Close()
}
