package vmfake

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
)

func key(name string, port int) string { return fmt.Sprintf("%s:%d", name, port) }

// Serve runs h as a dev server on port in the VM until Close is called on the returned server.
func (b *Backend) Serve(name string, port int, h http.Handler) *httptest.Server {
	s := httptest.NewServer(h)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.servers == nil {
		b.servers = map[string]string{}
	}
	b.servers[key(name, port)] = s.Listener.Addr().String()
	return s
}

func (b *Backend) Dial(ctx context.Context, name string, port int) (net.Conn, error) {
	b.mu.Lock()
	addr, ok := b.servers[key(name, port)]
	_, exists := b.vms[name]
	b.mu.Unlock()
	if !exists || !ok {
		return nil, fmt.Errorf("dial %s: connection refused", key(name, port))
	}
	var d net.Dialer
	return d.DialContext(ctx, "tcp", addr)
}
