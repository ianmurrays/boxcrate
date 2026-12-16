package publish

import (
	"context"
	"errors"
	"net/http"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// NetBirdName is the NetBird Publisher's Name.
const NetBirdName = "netbird"

// NetBird publishes a VM by turning off the NetBird SSO on its NetBird proxy service, so the
// Public URL is the VM's NetBird HTTPS URL.
type NetBird struct {
	services  mesh.ProxyServices
	serviceID func(ctx context.Context, vm string) (string, error)
}

// NewNetBird returns a NetBird Publisher. serviceID returns the ID of the VM's proxy service, or
// "" when it has none.
func NewNetBird(services mesh.ProxyServices, serviceID func(ctx context.Context, vm string) (string, error)) *NetBird {
	return &NetBird{services: services, serviceID: serviceID}
}

func (*NetBird) Name() string { return NetBirdName }

func (n *NetBird) Publish(ctx context.Context, vm string, _ map[string]mesh.Device, _ http.Handler) (string, error) {
	s, err := n.service(ctx, vm)
	if errors.Is(err, mesh.ErrNoService) {
		return "", errors.New("the VM's NetBird HTTPS URL is not up")
	} else if err != nil {
		return "", err
	}
	if err := n.setSSO(ctx, s, false); err != nil {
		return "", err
	}
	return "https://" + s.Domain, nil
}

func (n *NetBird) Unpublish(ctx context.Context, vm string) error {
	s, err := n.service(ctx, vm)
	if errors.Is(err, mesh.ErrNoService) {
		return nil
	} else if err != nil {
		return err
	}
	return n.setSSO(ctx, s, true)
}

// service returns the VM's proxy service, or mesh.ErrNoService.
func (n *NetBird) service(ctx context.Context, vm string) (mesh.ProxyService, error) {
	id, err := n.serviceID(ctx, vm)
	if err != nil {
		return mesh.ProxyService{}, err
	}
	if id == "" {
		return mesh.ProxyService{}, mesh.ErrNoService
	}
	return n.services.Get(ctx, id)
}

func (n *NetBird) setSSO(ctx context.Context, s mesh.ProxyService, sso bool) error {
	if s.SSO == sso {
		return nil
	}
	s.SSO = sso
	return n.services.Update(ctx, s)
}
