package tailscale

import (
	"crypto/tls"
	"fmt"
	"net"

	"tailscale.com/ipn"
	"tailscale.com/tsnet"

	"github.com/ianmurrays/boxcrate/internal/publish"
)

var _ publish.Funneler = (*device)(nil)

// ListenFunnel opens the device's :443 to the internet through Tailscale Funnel. FunnelOnly keeps
// it off the tailnet, where ListenHTTPS already holds :443; tsnet routes Funnel flows only to
// Funnel listeners, so the Private URL never receives them. Closing the listener removes the
// device's Funnel entry from its serve config.
func (d *device) ListenFunnel() (net.Listener, error) {
	lc, err := d.s.LocalClient()
	if err != nil {
		return nil, err
	}
	ln, err := d.s.ListenFunnel("tcp", ":443", tsnet.FunnelOnly())
	if err != nil {
		return nil, fmt.Errorf("%w (the tailnet needs HTTPS certificates, and its policy the node attribute \"funnel\" for the devices' tag)", err)
	}
	return &funnelListener{Listener: ln, conf: &tls.Config{GetCertificate: lc.GetCertificate}}, nil
}

// funnelListener gives each connection the internet client's address as its RemoteAddr: tsnet's
// is the Funnel relay's, and the client's is in the *ipn.FunnelConn under the TLS.
type funnelListener struct {
	net.Listener
	conf *tls.Config
}

func (l *funnelListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	t, ok := c.(*tls.Conn)
	if !ok {
		return c, nil
	}
	fc, ok := t.NetConn().(*ipn.FunnelConn)
	if !ok || !fc.Src.IsValid() {
		return c, nil
	}
	// No handshake has happened yet, so the TLS can start again on the inner connection.
	return tls.Server(srcConn{fc, net.TCPAddrFromAddrPort(fc.Src)}, l.conf), nil
}

type srcConn struct {
	net.Conn
	src net.Addr
}

func (c srcConn) RemoteAddr() net.Addr { return c.src }
