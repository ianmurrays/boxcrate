package incusvm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"

	gossh "golang.org/x/crypto/ssh"
)

// Dial connects to port inside the VM through its sshd (see sshDialer), which also reaches
// servers bound to 127.0.0.1. When sshd can't be reached, such as while cloud-init is still
// installing it on first boot, or refuses to forward, it dials the VM's bridge address, which
// reaches servers on 0.0.0.0.
func (b *Backend) Dial(ctx context.Context, name string, port int) (net.Conn, error) {
	b.tunnelOnce.Do(func() { b.tunnel = &sshDialer{key: b.SSHKey, sshd: b.SSH} })
	conn, err := b.tunnel.dial(ctx, name, port)
	var oce *gossh.OpenChannelError
	if err == nil || errors.As(err, &oce) && oce.Reason == gossh.ConnectionFailed || ctx.Err() != nil {
		return conn, err // sshd dialed and nothing listens there
	}
	ip, ipErr := b.ip(name)
	if ipErr != nil {
		return nil, ipErr
	}
	var d net.Dialer
	conn, bridgeErr := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, strconv.Itoa(port)))
	if bridgeErr != nil {
		return nil, fmt.Errorf("%w (and the VM's sshd: %v)", bridgeErr, err)
	}
	return conn, nil
}
