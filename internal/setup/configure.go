package setup

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/config"
)

// NetBirdGroup is the NetBird group every Mesh Device of boxcrate joins.
const NetBirdGroup = "boxcrate"

// NetBirdAPI is the part of the NetBird REST API setup uses.
type NetBirdAPI interface {
	GroupID(ctx context.Context, name string) (string, error) // "" if there is no such group
	CreateGroup(ctx context.Context, name string) (string, error)
	// CreateSetupKey creates a reusable, ephemeral setup key that never expires, with auto-group
	// groupID, and returns its plain secret.
	CreateSetupKey(ctx context.Context, groupID string) (string, error)
	RejectsNameCollisions(ctx context.Context) (bool, error)
	RejectNameCollisions(ctx context.Context) error // turns on peer_hostname_collision_rejected
	// PolicyReaching returns the name of an enabled policy that lets some group reach groupID,
	// or "" if there is none.
	PolicyReaching(ctx context.Context, groupID string) (string, error)
}

// MeshDeps are the Meshes' APIs setup talks to.
type MeshDeps struct {
	NetBird        func(managementURL, adminToken string) NetBirdAPI
}

// Prompt asks the Owner questions, one line per answer.
type Prompt struct {
	In  *bufio.Reader
	Out io.Writer
	// ReadSecret reads one line without echoing it; nil reads it from In.
	ReadSecret func() (string, error)
}

func (p *Prompt) line() string {
	s, _ := p.In.ReadString('\n')
	return strings.TrimSpace(s)
}

// Ask returns the answer, or def for an empty one.
func (p *Prompt) Ask(q, def string) string {
	if def != "" {
		q += " [" + def + "]"
	}
	fmt.Fprint(p.Out, q+": ")
	if a := p.line(); a != "" {
		return a
	}
	return def
}

func (p *Prompt) Yes(q string, def bool) bool {
	hint := " [y/N] "
	if def {
		hint = " [Y/n] "
	}
	fmt.Fprint(p.Out, q+hint)
	switch strings.ToLower(p.line()) {
	case "":
		return def
	case "y", "yes":
		return true
	}
	return false
}

// Secret returns the answer, or old for an empty one.
func (p *Prompt) Secret(q, old string) (string, error) {
	if old != "" {
		q += " [Enter keeps the current one]"
	}
	fmt.Fprint(p.Out, q+": ")
	a := ""
	if p.ReadSecret != nil {
		s, err := p.ReadSecret()
		if err != nil {
			return "", err
		}
		fmt.Fprintln(p.Out)
		a = strings.TrimSpace(s)
	} else {
		a = p.line()
	}
	if a == "" {
		return old, nil
	}
	return a, nil
}

func (p *Prompt) warn(format string, args ...any) {
	fmt.Fprintf(p.Out, "Warning: "+format+"\n", args...)
}

// Configure asks for the Meshes, the Publisher and the Owner's keys, sets up NetBird through its
// API with the Owner's consent, and returns the config and secrets to write. The current cfg and
// sec are the defaults, so a second run keeps every credential the Owner doesn't replace.
func Configure(ctx context.Context, p *Prompt, d MeshDeps, authorizedKeysFile string, cfg config.Config, sec config.Secrets) (config.Config, config.Secrets, error) {
	// The config file is written whole, so an empty field would override the daemon's default.
	if cfg.StateDir == "" {
		cfg.StateDir = config.DefaultStateDir
	}
	if cfg.SecretsFile == "" {
		cfg.SecretsFile = config.DefaultSecretsFile
	}
	if len(cfg.OwnerKeys) == 0 {
		cfg.OwnerKeys = authorizedKeys(authorizedKeysFile)
		if len(cfg.OwnerKeys) == 0 {
			return cfg, sec, errors.New("no SSH keys in your ~/.ssh/authorized_keys: add the key you will use for the Lobby and run setup again")
		}
		fmt.Fprintf(p.Out, "Importing %d key(s) from your ~/.ssh/authorized_keys as the Owner's keys.\n", len(cfg.OwnerKeys))
	}
	var err error

	cfg.Tailscale.Enabled = p.Yes("Use Tailscale?", cfg.Tailscale.Enabled)
	if cfg.Tailscale.Enabled {
		if cfg.Tailscale.Tag == "" {
			cfg.Tailscale.Tag = config.DefaultTailscaleTag
		}
		fmt.Fprintf(p.Out, "boxcrate needs a Tailscale OAuth client with write access to auth keys for %s.\n", cfg.Tailscale.Tag)
		if sec.TailscaleOAuthClientSecret, err = p.Secret("Tailscale OAuth client secret (tskey-client-...)", sec.TailscaleOAuthClientSecret); err != nil {
			return cfg, sec, err
		}
		if sec.TailscaleOAuthClientSecret == "" {
			return cfg, sec, errors.New("Tailscale needs an OAuth client secret")
		}
	}

	cfg.NetBird.Enabled = p.Yes("Use NetBird?", cfg.NetBird.Enabled)
	if cfg.NetBird.Enabled {
		if err := netbird(ctx, p, d, &cfg, &sec); err != nil {
			return cfg, sec, err
		}
	}
	if !cfg.Tailscale.Enabled && !cfg.NetBird.Enabled {
		return cfg, sec, errors.New("boxcrate needs at least one Mesh: Tailscale, NetBird or both")
	}

	// "none" is what the Owner types for config.PublisherNone, which is empty.
	const none = "none"
	choices := []string{none}
	if cfg.Tailscale.Enabled {
		choices = append(choices, config.PublisherFunnel)
	}
	if cfg.NetBird.Enabled && cfg.NetBird.ProxyDomain != "" {
		choices = append(choices, config.PublisherNetBird)
	}
	def := cfg.Publisher
	if def == config.PublisherNone {
		def = none
	}
	pub := p.Ask("Publisher, which gives VMs their Public URLs ("+strings.Join(choices, ", ")+")", def)
	if !contains(choices, pub) {
		return cfg, sec, fmt.Errorf("publisher %q: choose one of %s", pub, strings.Join(choices, ", "))
	}
	cfg.Publisher = pub
	if pub == none {
		cfg.Publisher = config.PublisherNone
	}

	if cfg.Tailscale.Enabled {
		printTailscalePolicy(p.Out, cfg.Tailscale.Tag, cfg.Publisher == config.PublisherFunnel)
	}
	return cfg, sec, nil
}

func netbird(ctx context.Context, p *Prompt, d MeshDeps, cfg *config.Config, sec *config.Secrets) error {
	if cfg.NetBird.ManagementURL == "" {
		cfg.NetBird.ManagementURL = config.DefaultNetBirdManagementURL
	}
	cfg.NetBird.ManagementURL = p.Ask("NetBird management URL", cfg.NetBird.ManagementURL)
	var err error
	if sec.NetBirdAdminToken, err = p.Secret("NetBird Admin token (a service user's access token, role Admin)", sec.NetBirdAdminToken); err != nil {
		return err
	}
	if sec.NetBirdAdminToken == "" {
		return errors.New("NetBird needs an Admin token")
	}
	nb := d.NetBird(cfg.NetBird.ManagementURL, sec.NetBirdAdminToken)

	group, err := nb.GroupID(ctx, NetBirdGroup)
	if err != nil {
		return fmt.Errorf("NetBird group %s: %w", NetBirdGroup, err)
	}
	if group == "" {
		fmt.Fprintf(p.Out, "\nNetBird has no group %s. Every Mesh Device of boxcrate joins it.\n  POST /api/groups {\"name\": %q}\n", NetBirdGroup, NetBirdGroup)
		if !p.Yes("Create it?", false) {
			return errors.New("stopped: NetBird needs the group " + NetBirdGroup)
		}
		if group, err = nb.CreateGroup(ctx, NetBirdGroup); err != nil {
			return fmt.Errorf("create NetBird group %s: %w", NetBirdGroup, err)
		}
	}

	if sec.NetBirdSetupKey == "" {
		fmt.Fprintf(p.Out, "\nboxcrate needs its own setup key: reusable, ephemeral (devices of removed VMs disappear), never expiring, with auto-group %s.\n  POST /api/setup-keys {\"name\": \"boxcrate\", \"type\": \"reusable\", \"ephemeral\": true, \"expires_in\": 0, \"usage_limit\": 0, \"auto_groups\": [%q]}\n", NetBirdGroup, group)
		if !p.Yes("Create it?", false) {
			return errors.New("stopped: NetBird needs a setup key")
		}
		if sec.NetBirdSetupKey, err = nb.CreateSetupKey(ctx, group); err != nil {
			return fmt.Errorf("create NetBird setup key: %w", err)
		}
	}

	rejects, err := nb.RejectsNameCollisions(ctx)
	if err != nil {
		return fmt.Errorf("NetBird account settings: %w", err)
	}
	if !rejects {
		fmt.Fprint(p.Out, "\nNetBird gives every ephemeral peer a name with an IP suffix (vm1-212-243) unless the account setting\n"+
			"peer_hostname_collision_rejected is on. With it on, a taken name fails instead.\n"+
			"This is account-wide: it changes how every peer in your NetBird account registers, not only boxcrate's.\n"+
			"  PUT /api/accounts/{id} with settings.peer_hostname_collision_rejected = true\n")
		if p.Yes("Turn it on?", false) {
			if err := nb.RejectNameCollisions(ctx); err != nil {
				return fmt.Errorf("NetBird account settings: %w", err)
			}
		} else {
			p.warn("left off: `new` will fail on NetBird, because every VM's device gets a suffixed name.")
		}
	}

	policy, err := nb.PolicyReaching(ctx, group)
	if err != nil {
		return fmt.Errorf("NetBird policies: %w", err)
	}
	if policy == "" {
		p.warn("No NetBird policy lets anyone reach the group %s, so your devices can't reach VMs over NetBird. Add one, for example:", NetBirdGroup)
		fmt.Fprintf(p.Out, `  POST /api/policies
  {"name": "owner-to-boxcrate", "enabled": true, "rules": [{"name": "owner-to-boxcrate", "enabled": true,
    "action": "accept", "bidirectional": false, "protocol": "tcp", "ports": ["22", "80"],
    "sources": ["<your devices' group id>"], "destinations": [%q]}]}
`, group)
	} else {
		fmt.Fprintf(p.Out, "NetBird policy %q lets devices reach the group %s.\n", policy, NetBirdGroup)
	}

	if sec.NetBirdPreSharedKey, err = p.Secret("NetBird pre-shared key, if your account uses one (Enter for none)", sec.NetBirdPreSharedKey); err != nil {
		return err
	}
	if sec.NetBirdPreSharedKey != "" {
		p.warn("setup can't check the pre-shared key. If it is wrong, your devices can't complete a WireGuard handshake with VM devices.")
	}
	cfg.NetBird.ProxyDomain = p.Ask("NetBird proxy domain for VMs' HTTPS URLs (Enter for none)", cfg.NetBird.ProxyDomain)
	return nil
}

func printTailscalePolicy(out io.Writer, tag string, funnel bool) {
	fmt.Fprintf(out, `
Add this to your Tailscale policy file. It lets your devices reach VMs on SSH, HTTPS and ports 3000-9999,
and lets boxcrate's OAuth client tag devices %s:
  "tagOwners": {%q: ["autogroup:admin"]},
  "grants": [{"src": ["autogroup:member"], "dst": [%q], "ip": ["tcp:22", "tcp:443", "tcp:3000-9999"]}],
`, tag, tag, tag)
	if funnel {
		fmt.Fprintf(out, "  \"nodeAttrs\": [{\"target\": [%q], \"attr\": [\"funnel\"]}],\n", tag)
	}
	fmt.Fprintln(out, "MagicDNS and HTTPS certificates must be on in the tailnet.")
}

// authorizedKeys returns the lines of an authorized_keys file that hold a key.
func authorizedKeys(file string) []string {
	var keys []string
	for _, l := range strings.Split(file, "\n") {
		l = strings.TrimSpace(l)
		if _, _, _, _, err := gossh.ParseAuthorizedKey([]byte(l)); err == nil {
			keys = append(keys, l)
		}
	}
	return keys
}
