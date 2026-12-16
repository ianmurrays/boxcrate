package e2e

import (
	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/mesh/meshfake"
)

// ProxyDomain is the Owner's NetBird proxy domain in tests.
const ProxyDomain = "prx.test"

// WithNetBirdProxy enables NetBird, as WithNetBird does, with HTTPS URLs as NetBird proxy
// services on ProxyDomain, through the fake NetBird API h.NetBirdAPI.
func WithNetBirdProxy() Option {
	return func(h *H, o *daemon.Options) {
		if h.NetBird == nil {
			WithNetBird()(h, o)
		}
		h.NetBirdAPI = meshfake.NewProxyServices(h.NetBird)
		o.NetBirdProxy = h.NetBirdAPI
		o.NetBirdProxyDomain = ProxyDomain
	}
}
