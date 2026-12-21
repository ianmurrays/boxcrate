package publish

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"

	"github.com/ianmurrays/boxcrate/internal/config"
	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// Funneler is a Mesh Device that can listen on the internet through Tailscale Funnel.
type Funneler interface {
	// ListenFunnel returns a listener of TLS connections from the internet only, on port 443
	// of the device's FQDN, each with the internet client's address as its RemoteAddr. Closing it
	// takes the device off the internet.
	ListenFunnel() (net.Listener, error)
}

// Funnel publishes a VM on its own Tailscale Mesh Device through Tailscale Funnel, so the Public
// URL is the VM's ts.net name.
type Funnel struct {
	mu   sync.Mutex
	open map[string]*funnelServer // by VM
}

func NewFunnel() *Funnel { return &Funnel{open: map[string]*funnelServer{}} }

func (*Funnel) Name() string { return config.PublisherFunnel }

func (f *Funnel) Publish(ctx context.Context, vm string, devices map[string]mesh.Device, h http.Handler) (string, error) {
	dev, ok := devices["tailscale"]
	fdev, canFunnel := dev.(Funneler)
	if !ok || !canFunnel {
		return "", errors.New("Tailscale Funnel needs the VM's Tailscale Mesh Device, which is not running")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if old := f.open[vm]; old != nil {
		old.close()
		delete(f.open, vm)
	}
	ln, err := fdev.ListenFunnel()
	if err != nil {
		return "", err
	}
	s := newFunnelServer(ln, h)
	f.open[vm] = s
	go s.srv.Serve(ln)
	return "https://" + dev.FQDN(), nil
}

func (f *Funnel) Unpublish(_ context.Context, vm string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s := f.open[vm]; s != nil {
		delete(f.open, vm)
		return s.close()
	}
	return nil
}

// funnelServer serves one Public URL. It tracks every connection, because http.Server.Close
// leaves hijacked ones, such as WebSockets, open. Connections are not wrapped: http.Server sets
// r.TLS, and with it X-Forwarded-Proto, only for a bare *tls.Conn.
type funnelServer struct {
	ln  net.Listener
	srv *http.Server

	mu    sync.Mutex
	conns map[net.Conn]bool
}

func newFunnelServer(ln net.Listener, h http.Handler) *funnelServer {
	s := &funnelServer{ln: ln, conns: map[net.Conn]bool{}}
	s.srv = &http.Server{Handler: h, ConnState: func(c net.Conn, st http.ConnState) {
		s.mu.Lock()
		defer s.mu.Unlock()
		switch st {
		case http.StateNew:
			s.conns[c] = true
		case http.StateClosed:
			delete(s.conns, c)
		}
		// shortcut: a hijacked connection stays in conns after its WebSocket ends, until
		// Unpublish; track its Close if VMs stay public with heavy WebSocket churn.
	}}
	return s
}

func (s *funnelServer) close() error {
	err := s.srv.Close() // closes ln too, once Serve has it
	if lerr := s.ln.Close(); !errors.Is(lerr, net.ErrClosed) {
		err = errors.Join(err, lerr)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		c.Close()
	}
	return err
}
