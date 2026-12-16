package incusvm

import (
	"context"
	"net"
	"strconv"
)

// Dial connects to port on the VM's bridge address. It reaches only servers that listen on the
// VM's network; #10 replaces it with a dialer that also reaches 127.0.0.1 inside the VM.
func (b *Backend) Dial(ctx context.Context, name string, port int) (net.Conn, error) {
	ip, err := b.ip(name)
	if err != nil {
		return nil, err
	}
	var d net.Dialer
	return d.DialContext(ctx, "tcp", net.JoinHostPort(ip, strconv.Itoa(port)))
}
