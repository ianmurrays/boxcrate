package setup

import (
	"context"
	"errors"
	"fmt"

	"github.com/netbirdio/netbird/shared/management/client/rest"
	"github.com/netbirdio/netbird/shared/management/http/api"
)

// NetBird is NetBirdAPI on the NetBird REST API.
type NetBird struct{ c *rest.Client }

func NewNetBird(managementURL, adminToken string) *NetBird {
	return &NetBird{c: rest.NewWithOptions(rest.WithManagementURL(managementURL), rest.WithPAT(adminToken))}
}

func (n *NetBird) GroupID(ctx context.Context, name string) (string, error) {
	g, err := n.c.Groups.GetByName(ctx, name)
	// The client turns an empty list into ErrGroupNotFound, but NetBird Cloud answers 404 instead.
	if errors.Is(err, rest.ErrGroupNotFound) || rest.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return g.Id, nil
}

func (n *NetBird) CreateGroup(ctx context.Context, name string) (string, error) {
	g, err := n.c.Groups.Create(ctx, api.GroupRequest{Name: name})
	if err != nil {
		return "", err
	}
	return g.Id, nil
}

func (n *NetBird) CreateSetupKey(ctx context.Context, groupID string) (string, error) {
	ephemeral := true
	k, err := n.c.SetupKeys.Create(ctx, api.CreateSetupKeyRequest{Name: "boxcrate", Type: "reusable", Ephemeral: &ephemeral, AutoGroups: []string{groupID}})
	if err != nil {
		return "", err
	}
	return k.Key, nil
}

func (n *NetBird) account(ctx context.Context) (*api.Account, error) {
	accts, err := n.c.Accounts.List(ctx)
	if err != nil {
		return nil, err
	}
	if len(accts) != 1 {
		return nil, fmt.Errorf("the token sees %d NetBird accounts, want 1", len(accts))
	}
	return &accts[0], nil
}

func (n *NetBird) RejectsNameCollisions(ctx context.Context) (bool, error) {
	a, err := n.account(ctx)
	if err != nil {
		return false, err
	}
	return a.Settings.PeerHostnameCollisionRejected != nil && *a.Settings.PeerHostnameCollisionRejected, nil
}

func (n *NetBird) RejectNameCollisions(ctx context.Context) error {
	a, err := n.account(ctx)
	if err != nil {
		return err
	}
	// The PUT replaces every setting, so send back the ones read with this one changed.
	s, on := a.Settings, true
	s.PeerHostnameCollisionRejected = &on
	_, err = n.c.Accounts.Update(ctx, a.Id, api.AccountRequest{Settings: s})
	return err
}

// PolicyReaching finds an enabled accept rule with the group, or All, as a destination, or as a
// source of a bidirectional rule.
// shortcut: ports and protocol are not checked; a tcp rule without port 22 or 80 passes. Check
// them if Owners report policies that pass setup but don't let them in.
func (n *NetBird) PolicyReaching(ctx context.Context, groupID string) (string, error) {
	ps, err := n.c.Policies.List(ctx)
	if err != nil {
		return "", err
	}
	has := func(gs *[]api.GroupMinimum) bool {
		if gs != nil {
			for _, g := range *gs {
				if g.Id == groupID || g.Name == "All" {
					return true
				}
			}
		}
		return false
	}
	for _, p := range ps {
		for _, r := range p.Rules {
			if p.Enabled && r.Enabled && r.Action == api.PolicyRuleActionAccept && (has(r.Destinations) || r.Bidirectional && has(r.Sources)) {
				return p.Name, nil
			}
		}
	}
	return "", nil
}
