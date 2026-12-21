package tailscale

import (
	"crypto/tls"
	"errors"
	"log"
	"net"
	"net/netip"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// ListenHTTPS serves the device's Let's Encrypt certificate on :443 through ListenTLS, and on
// ports 3000 to 9999 through a fallback handler, instead of 7,000 listeners.
func (d *device) ListenHTTPS() (net.Listener, error) {
	lc, err := d.s.LocalClient()
	if err != nil {
		return nil, err
	}
	ln443, err := d.s.ListenTLS("tcp", ":443")
	if err != nil {
		return nil, err
	}
	out := mesh.NewConnListener(ln443.Addr())
	conf := &tls.Config{GetCertificate: lc.GetCertificate}
	unregister := d.s.RegisterFallbackTCPHandler(func(_, dst netip.AddrPort) (func(net.Conn), bool) {
		if dst.Port() == 443 || !mesh.HTTPSPort(dst.Port()) {
			return nil, false
		}
		return func(c net.Conn) {
			out.Push(tls.Server(mesh.PortConn{Conn: c, Local: net.TCPAddrFromAddrPort(dst)}, conf))
		}, true
	})
	go func() {
		for {
			c, err := ln443.Accept()
			if err != nil {
				if !errors.Is(err, net.ErrClosed) {
					log.Printf("tailscale: %s: accept on :443: %v", d.fqdn, err)
				}
				out.Close()
				return
			}
			out.Push(c)
		}
	}()
	go func() {
		<-out.Done()
		unregister()
		ln443.Close()
	}()
	return out, nil
}
