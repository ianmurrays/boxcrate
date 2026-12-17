// Package tailscale is the Tailscale Mesh: each Mesh Device is a tsnet node in this process.
//
// It is tested only by the real-Host check (internal/e2e, build tag realhost).
package tailscale

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"tailscale.com/tsnet"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// Mesh joins tsnet nodes with keys minted from an OAuth client.
type Mesh struct {
	// StateDir holds one directory per device. It persists so a restart rejoins as the same node
	// and keeps its certificates.
	StateDir string
	// ClientSecret is the OAuth client secret, "tskey-client-...", with auth_keys write scope for Tag.
	ClientSecret string
	// Tag is advertised by every device, such as "tag:boxcrate".
	Tag string
	// Logf receives tsnet's own logs; nil discards them.
	Logf func(format string, args ...any)
}

func (m *Mesh) Name() string { return "tailscale" }

// Device names become directory names, so keep them to DNS labels.
var deviceName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

func (m *Mesh) AddDevice(ctx context.Context, name string) (mesh.Device, error) {
	if !deviceName.MatchString(name) {
		return nil, errors.New("tailscale: invalid device name " + name)
	}
	s := &tsnet.Server{
		Hostname:      name,
		Dir:           filepath.Join(m.StateDir, "ts", name),
		Ephemeral:     true,
		AuthKey:       m.ClientSecret + "?ephemeral=true&preauthorized=true",
		AdvertiseTags: []string{m.Tag},
		UserLogf:      log.Printf,
		Logf:          m.Logf,
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, err
	}
	// A join cancelled halfway leaves a registered node whose key nobody has. It holds the name until
	// Tailscale drops it, 30 minutes or more later, so let the join finish; Close then logs it out.
	up, cancel := graceContext(ctx, 2*time.Minute, 15*time.Second)
	defer cancel()
	st, err := s.Up(up)
	if err = errors.Join(err, ctx.Err()); err != nil {
		s.Close()
		return nil, err
	}
	return &device{s: s, fqdn: strings.TrimSuffix(st.Self.DNSName, ".")}, nil
}

// graceContext ends after timeout, or grace after ctx is cancelled.
func graceContext(ctx context.Context, timeout, grace time.Duration) (context.Context, context.CancelFunc) {
	g, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	stop := context.AfterFunc(ctx, func() { time.AfterFunc(grace, cancel) })
	return g, func() { stop(); cancel() }
}

type device struct {
	s    *tsnet.Server
	fqdn string // such as "boxcrate.example.ts.net"
}

func (d *device) Name() string { label, _, _ := strings.Cut(d.fqdn, "."); return label }

func (d *device) FQDN() string { return d.fqdn }

func (d *device) URL() string { return "https://" + d.fqdn }

func (d *device) Listen(network, addr string) (net.Listener, error) { return d.s.Listen(network, addr) }

func (d *device) Close() error { return d.s.Close() }

// Remove logs the node out, which deletes an ephemeral node at once, then drops its state.
func (d *device) Remove(ctx context.Context) error {
	var err error
	if lc, lerr := d.s.LocalClient(); lerr == nil {
		err = lc.Logout(ctx)
	}
	return errors.Join(err, d.s.Close(), os.RemoveAll(d.s.Dir))
}
