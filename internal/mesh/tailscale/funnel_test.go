package tailscale

import (
	"crypto/tls"
	"net"
	"net/netip"
	"testing"

	"tailscale.com/ipn"
)

// oneConn is a listener that accepts c once.
type oneConn struct {
	net.Listener
	c net.Conn
}

func (l *oneConn) Accept() (net.Conn, error) { return l.c, nil }

func TestFunnelConnectionsComeFromTheInternetClient(t *testing.T) {
	relay, _ := net.Pipe()
	src := netip.MustParseAddrPort("198.51.100.4:51234")
	// As tsnet's ListenFunnel hands them out: TLS around the FunnelConn of the relay.
	in := tls.Server(&ipn.FunnelConn{Conn: relay, Src: src}, &tls.Config{})
	ln := &funnelListener{Listener: &oneConn{c: in}, conf: &tls.Config{}}

	c, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := c.(*tls.Conn); !ok {
		t.Errorf("got %T, want a bare *tls.Conn so http.Server sets r.TLS", c)
	}
	if got := c.RemoteAddr().String(); got != src.String() {
		t.Errorf("RemoteAddr %s, want %s", got, src)
	}
}
