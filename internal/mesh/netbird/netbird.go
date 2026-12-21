// Package netbird is the NetBird Mesh: each Mesh Device is an embedded NetBird client in this
// process, in userspace mode.
//
// Exact device names need the account setting peer_hostname_collision_rejected: without it,
// NetBird names every ephemeral peer "<name>-<3rd>-<4th octet of its IP>"
// (docs/research/netbird-names.md). Setup turns it on (ticket #17); until then AddDevice fails.
//
// It is tested only by the real-Host check (internal/e2e, build tag realhost).
package netbird

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/netbirdio/netbird/client/embed"
	"github.com/netbirdio/netbird/shared/management/client/rest"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// Mesh joins embedded NetBird clients with a reusable, ephemeral setup key.
type Mesh struct {
	// StateDir holds one config file per device. It persists so a restart logs in as the same
	// peer, with the same WireGuard key, instead of colliding with its own previous peer.
	StateDir string
	// ManagementURL is the management server and REST API, such as config.DefaultNetBirdManagementURL.
	ManagementURL string
	// SetupKey is reusable and ephemeral, with auto-group boxcrate.
	SetupKey string
	// PreSharedKey is the Owner's WireGuard pre-shared key, or "" if they use none.
	PreSharedKey string
	// AdminToken is a NetBird Admin token, used to delete a device's peer at once.
	AdminToken string
}

func (m *Mesh) Name() string { return "netbird" }

// Device names become file names, so keep them to DNS labels.
var deviceName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

func (m *Mesh) AddDevice(ctx context.Context, name string) (dev mesh.Device, err error) {
	if !deviceName.MatchString(name) {
		return nil, errors.New("netbird: invalid device name " + name)
	}
	random := 0
	d := &device{m: m, config: filepath.Join(m.StateDir, "nb", name+".json")}
	if err := os.MkdirAll(filepath.Dir(d.config), 0o700); err != nil {
		return nil, err
	}
	d.c, err = embed.New(embed.Options{
		DeviceName:    name,
		SetupKey:      m.SetupKey,
		PreSharedKey:  m.PreSharedKey,
		ManagementURL: m.ManagementURL,
		ConfigPath:    d.config,
		WireguardPort: &random, // a random UDP port, so clients starting at once don't race for one
		LogOutput:     io.Discard,
	})
	if err != nil {
		return nil, err
	}
	err = startOver(ctx, d.c.Start)
	if err != nil {
		if strings.Contains(err.Error(), "is already registered") {
			return nil, fmt.Errorf("the name %q is taken on netbird; pick another name", name)
		}
		return nil, err
	}
	st, err := d.c.Status()
	if err != nil {
		return nil, errors.Join(err, d.Close())
	}
	d.fqdn = strings.TrimSuffix(st.LocalPeerState.FQDN, ".")
	d.ip, _, _ = strings.Cut(st.LocalPeerState.IP, "/")
	if d.Name() != name {
		// Without peer_hostname_collision_rejected, NetBird suffixes every ephemeral peer, so
		// the name tells us nothing about whether it is free. Drop the peer and say why.
		return nil, errors.Join(fmt.Errorf("NetBird named the device %q, not %q: turn on the account setting peer_hostname_collision_rejected (Settings > Peers in the NetBird dashboard, or boxcrate setup), then try again", d.Name(), name), d.Remove(context.WithoutCancel(ctx)))
	}
	return d, nil
}

// startOver runs start, which joins the Mesh. A join takes about a second. At times the proxy before
// NetBird Cloud's Signal server refuses a connection ("overflow") until it is closed; a new
// connection may get through, so a join that hangs is started over.
func startOver(ctx context.Context, start func(context.Context) error) (err error) {
	for range 3 {
		sctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err = start(sctx)
		cancel()
		// Compared, not unwrapped: start ignores sctx while it dials the management server, and the
		// 30 s timeout of that dial wraps the same error. Trying that three times takes 90 s.
		if err != context.DeadlineExceeded || ctx.Err() != nil {
			break
		}
	}
	return err
}

type device struct {
	m      *Mesh
	c      *embed.Client
	config string
	fqdn   string // such as "vm1.netbird.cloud"
	ip     string // such as "100.64.0.10"
}

func (d *device) Name() string { label, _, _ := strings.Cut(d.fqdn, "."); return label }

func (d *device) FQDN() string { return d.fqdn }

// URL is plain HTTP: NetBird has no trusted certificates for peer names.
func (d *device) URL() string { return "http://" + d.fqdn }

func (d *device) Listen(network, addr string) (net.Listener, error) {
	if network != "tcp" {
		return nil, fmt.Errorf("netbird: listen on %s: only tcp", network)
	}
	return d.c.ListenTCP(addr)
}

// ListenHTTPS listens on port 80 for the plain-HTTP Private URL.
// shortcut: no ports 3000 to 9999 on NetBird, because the embedded client has no fallback
// handler and 7,000 listeners per VM is too many; add them if the Owner needs them there.
func (d *device) ListenHTTPS() (net.Listener, error) { return d.c.ListenTCP(":80") }

func (d *device) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return d.c.Stop(ctx)
}

// Remove stops the client, deletes its peer through the API so the name is free at once
// (Stop alone leaves it for 10 minutes), and drops its config.
func (d *device) Remove(ctx context.Context) error {
	err := errors.Join(d.Close(), deletePeer(ctx, rest.New(d.m.ManagementURL, d.m.AdminToken), d.ip))
	return errors.Join(err, os.Remove(d.config))
}

// deletePeer deletes the peer with address ip.
func deletePeer(ctx context.Context, c *rest.Client, ip string) error {
	peers, err := c.Peers.List(ctx, rest.PeerIPFilter(ip))
	if err != nil {
		return err
	}
	// The filter matches part of an address too: 100.64.0.16 also returns 100.64.0.167.
	for _, p := range peers {
		if p.Ip == ip && ip != "" {
			return c.Peers.Delete(ctx, p.Id)
		}
	}
	return fmt.Errorf("netbird: no peer with IP %s to delete", ip)
}
