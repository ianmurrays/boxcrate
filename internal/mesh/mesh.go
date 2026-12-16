// Package mesh defines a Mesh: a private network on which the daemon runs Mesh Devices.
package mesh

import (
	"context"
	"net"
)

// Mesh adds Mesh Devices to one private network, such as Tailscale.
type Mesh interface {
	// Name is the Mesh's kind, such as "tailscale".
	Name() string
	// AddDevice joins a Mesh Device that asks for the given name.
	AddDevice(ctx context.Context, name string) (Device, error)
}

// Device is one Mesh Device run by the daemon.
type Device interface {
	// Name is the device's real name on the Mesh, as one DNS label such as "boxcrate".
	// It can differ from the name asked for, such as "boxcrate-1" when that name is taken.
	Name() string
	// FQDN is the device's full DNS name on the Mesh, such as "boxcrate.example.ts.net".
	FQDN() string
	// Listen opens a listener on the device, such as ("tcp", ":22").
	Listen(network, addr string) (net.Listener, error)
	// URL is the device's Private URL, such as "https://boxcrate.example.ts.net", or
	// "http://vm1.netbird.cloud" on a Mesh without trusted certificates.
	URL() string
	// ListenHTTPS returns a listener of the connections to URL: TLS connections, with a
	// certificate trusted for FQDN, arriving on any port for which HTTPSPort is true. On a Mesh
	// whose URL is plain HTTP they are plain connections to port 80. Each connection's LocalAddr
	// is a *net.TCPAddr with the port it arrived on.
	ListenHTTPS() (net.Listener, error)
	// Close stops the device and keeps its state, so a restart rejoins as the same device.
	Close() error
	// Remove deletes the device from the Mesh and drops its state.
	Remove(ctx context.Context) error
}
