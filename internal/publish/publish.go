// Package publish defines the Publisher, which gives VMs their one Public URL. An install has at
// most one.
package publish

import (
	"context"
	"net/http"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// Publisher makes one port of a VM reachable from the internet: the proxied port, at its
// Public URL.
type Publisher interface {
	// Name is the Publisher's kind, such as "tailscale-funnel".
	Name() string
	// Publish makes the VM's Public URL serve h and returns the URL. devices are the VM's running
	// Mesh Devices, by Mesh name; a Publisher that needs none ignores them, and h with them.
	// Publishing a VM that is already public replaces its publication.
	Publish(ctx context.Context, vm string, devices map[string]mesh.Device, h http.Handler) (string, error)
	// Unpublish closes the VM's Public URL at once, including open connections. It does nothing
	// for a VM that is not public.
	Unpublish(ctx context.Context, vm string) error
}
