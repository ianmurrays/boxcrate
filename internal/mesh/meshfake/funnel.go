package meshfake

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// ListenFunnel opens the device to the internet on port 443, as Tailscale Funnel does.
// FunnelDialContext reaches it.
func (d *Device) ListenFunnel() (net.Listener, error) {
	d.m.mu.Lock()
	defer d.m.mu.Unlock()
	if d.funnel != nil {
		select {
		case <-d.funnel.Done():
		default:
			return nil, fmt.Errorf("%s: funnel listener already open", d.name)
		}
	}
	d.funnel = mesh.NewConnListener(&net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 443})
	return &funnelListener{Listener: d.funnel}, nil
}

// funnelListener fails a second Close, as tsnet's listener does.
type funnelListener struct {
	net.Listener
	closed atomic.Bool
}

func (l *funnelListener) Close() error {
	if l.closed.Swap(true) {
		return fmt.Errorf("tsnet: %w", net.ErrClosed)
	}
	return l.Listener.Close()
}

// InternetClient is the address of every client on the internet, as Funnel reports it.
var InternetClient = &net.TCPAddr{IP: net.IPv4(203, 0, 113, 9), Port: 40000}

// FunnelDialContext connects to "<fqdn>:<port>" from the internet, off the Mesh: only a device's
// open funnel listener on port 443 answers.
func (m *Mesh) FunnelDialContext(_ context.Context, _, addr string) (net.Conn, error) {
	return m.dial(addr, InternetClient, func(d *Device, port uint16) *mesh.ConnListener {
		if port != 443 {
			return nil
		}
		return d.funnel
	})
}
