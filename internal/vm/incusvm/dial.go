package incusvm

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/lxc/incus/v6/shared/api"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// Dial connects to port on the VM's bridge address. It reaches only servers that listen on the
// VM's network; #10 replaces it with a dialer that also reaches 127.0.0.1 inside the VM.
func (b *Backend) Dial(ctx context.Context, name string, port int) (net.Conn, error) {
	st, _, err := b.c.GetInstanceState(name)
	if api.StatusErrorCheck(err, 404) {
		return nil, vm.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	for _, n := range st.Network {
		if n.HostName == "" { // lo, docker0 and other in-guest interfaces have no host side
			continue
		}
		for _, a := range n.Addresses {
			if a.Family == "inet" && a.Scope == "global" {
				var d net.Dialer
				return d.DialContext(ctx, "tcp", net.JoinHostPort(a.Address, strconv.Itoa(port)))
			}
		}
	}
	return nil, fmt.Errorf("vm %s has no IPv4 address yet", name)
}
