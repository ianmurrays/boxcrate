package tailscale

import (
	"fmt"
	"net"

	"tailscale.com/tsnet"

	"github.com/ianmurrays/boxcrate/internal/publish"
)

var _ publish.Funneler = (*device)(nil)

// ListenFunnel opens the device's :443 to the internet through Tailscale Funnel. FunnelOnly keeps
// it off the tailnet, where ListenHTTPS already holds :443; tsnet routes Funnel flows only to
// Funnel listeners, so the Private URL never receives them. Closing the listener removes the
// device's Funnel entry from its serve config.
func (d *device) ListenFunnel() (net.Listener, error) {
	ln, err := d.s.ListenFunnel("tcp", ":443", tsnet.FunnelOnly())
	if err != nil {
		return nil, fmt.Errorf("%w (the tailnet needs HTTPS certificates, and its policy the node attribute \"funnel\" for the devices' tag)", err)
	}
	return ln, nil
}
