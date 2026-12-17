package netbird

import (
	"context"
	"fmt"
	"strings"

	"github.com/netbirdio/netbird/shared/management/client/rest"
	"github.com/netbirdio/netbird/shared/management/http/api"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// Services is mesh.ProxyServices on the NetBird REST API. The token must be an Admin's:
// Network Admins have no permission on services.
type Services struct{ c *rest.Client }

func NewServices(managementURL, adminToken string) *Services {
	return &Services{c: rest.New(managementURL, adminToken)}
}

func (s *Services) PeerID(ctx context.Context, name string) (string, error) {
	peers, err := s.c.Peers.List(ctx, rest.PeerNameFilter(name))
	if err != nil {
		return "", err
	}
	// The filter may match more than the exact name. DnsLabel is the peer's full DNS name, such as
	// "vm1.netbird.cloud", and is unique in the account.
	for _, p := range peers {
		if label, _, _ := strings.Cut(p.DnsLabel, "."); label == name {
			return p.Id, nil
		}
	}
	return "", fmt.Errorf("netbird: no peer named %q", name)
}

func (s *Services) Create(ctx context.Context, ps mesh.ProxyService) (string, error) {
	out, err := s.c.ReverseProxyServices.Create(ctx, request(ps))
	if err != nil {
		return "", err
	}
	return out.Id, nil
}

func (s *Services) Get(ctx context.Context, id string) (mesh.ProxyService, error) {
	out, err := s.c.ReverseProxyServices.Get(ctx, id)
	if rest.IsNotFound(err) {
		return mesh.ProxyService{}, mesh.ErrNoService
	} else if err != nil {
		return mesh.ProxyService{}, err
	}
	ps := mesh.ProxyService{ID: out.Id, Name: out.Name, Domain: out.Domain, SSO: out.Auth.BearerAuth != nil && out.Auth.BearerAuth.Enabled}
	if len(out.Targets) > 0 {
		ps.PeerID, ps.Port = out.Targets[0].TargetId, out.Targets[0].Port
	}
	return ps, nil
}

// Update sends the whole service: the API's PUT takes no partial request.
func (s *Services) Update(ctx context.Context, ps mesh.ProxyService) error {
	_, err := s.c.ReverseProxyServices.Update(ctx, ps.ID, request(ps))
	if rest.IsNotFound(err) {
		return mesh.ErrNoService
	}
	return err
}

func (s *Services) Delete(ctx context.Context, id string) error {
	err := s.c.ReverseProxyServices.Delete(ctx, id)
	if rest.IsNotFound(err) {
		return mesh.ErrNoService
	}
	return err
}

// request is the full ServiceRequest for ps. It never sets private: that needs a self-hosted
// proxy cluster (docs/research/spike.md). SSO off, with no other auth, makes it public.
func request(ps mesh.ProxyService) api.ServiceRequest {
	mode := api.ServiceRequestModeHttp
	return api.ServiceRequest{
		Name: ps.Name, Domain: ps.Domain, Enabled: true, Mode: &mode,
		Targets: &[]api.ServiceTarget{{
			TargetId: ps.PeerID, TargetType: api.ServiceTargetTargetTypePeer,
			Protocol: api.ServiceTargetProtocolHttp, Port: ps.Port, Enabled: true,
		}},
		Auth: &api.ServiceAuthConfig{BearerAuth: &api.BearerAuthConfig{Enabled: ps.SSO}},
	}
}
