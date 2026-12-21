package mesh

import (
	"context"
	"errors"
)

// ErrNoService is what ProxyServices returns for a service that does not exist.
var ErrNoService = errors.New("no such proxy service")

// ProxyService is a NetBird reverse-proxy service: HTTPS at Domain, through NetBird's proxy
// cluster, to Port on the peer PeerID.
type ProxyService struct {
	ID     string // set by Create
	Name   string
	Domain string // such as "vm1.prx.example.com"
	PeerID string
	Port   int
	SSO    bool // a NetBird login is required; false makes the service public
}

// ProxyServices is the part of the NetBird API that manages proxy services.
type ProxyServices interface {
	// PeerID returns the ID of the peer named name, the label of its DNS name.
	PeerID(ctx context.Context, name string) (string, error)
	Create(ctx context.Context, s ProxyService) (id string, err error)
	// Get returns ErrNoService if the service is gone.
	Get(ctx context.Context, id string) (ProxyService, error)
	// Update replaces the whole service s.ID with s.
	Update(ctx context.Context, s ProxyService) error
	// Delete returns ErrNoService if the service is gone.
	Delete(ctx context.Context, id string) error
}
