// Package config reads the daemon's config file and its root-only secrets file.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	gossh "golang.org/x/crypto/ssh"
)

// DefaultPath is where the daemon looks for its config.
const DefaultPath = "/etc/boxcrate/config.json"

// The defaults of the config's fields, used by Load and by setup.
const (
	DefaultStateDir             = "/var/lib/boxcrate"
	DefaultSecretsFile          = "/etc/boxcrate/secrets.json"
	DefaultTailscaleTag         = "tag:boxcrate"
	DefaultNetBirdManagementURL = "https://api.netbird.io" // NetBird Cloud
)

// The Publishers, as the config's publisher field names them. An install has at most one.
const (
	PublisherNone    = ""
	PublisherFunnel  = "tailscale-funnel"
	PublisherNetBird = "netbird"
)

// Config is the daemon's config file. Example:
//
//	{
//	  "state_dir": "/var/lib/boxcrate",
//	  "secrets_file": "/etc/boxcrate/secrets.json",
//	  "owner_keys": ["ssh-ed25519 AAAA... me@laptop"],
//	  "tailscale": {"enabled": true, "tag": "tag:boxcrate"},
//	  "netbird": {"enabled": true, "management_url": "https://api.netbird.io", "proxy_domain": "prx.example.com"},
//	  "publisher": "tailscale-funnel",
//	  "update_check": false
//	}
//
// publisher is "" (no Publisher: no VM can be public), "tailscale-funnel" or "netbird". An
// install has at most one.
type Config struct {
	StateDir    string    `json:"state_dir"`
	SecretsFile string    `json:"secrets_file"`
	OwnerKeys   []string  `json:"owner_keys"`
	Tailscale   Tailscale `json:"tailscale"`
	NetBird     NetBird   `json:"netbird"`
	Publisher   string    `json:"publisher"`
	// UpdateCheck, on unless false, has the daemon ask GitHub every 6 hours for the latest release.
	UpdateCheck *bool `json:"update_check,omitempty"`
}

// UpdateCheckOn reports whether update_check is on: it is unless set to false.
func (c *Config) UpdateCheckOn() bool { return c.UpdateCheck == nil || *c.UpdateCheck }

// NetBird needs the account setting peer_hostname_collision_rejected turned on, or every
// device fails to join with a suffixed name.
type NetBird struct {
	Enabled bool `json:"enabled"`
	// ManagementURL is the management server and REST API, without "/api".
	ManagementURL string `json:"management_url"`
	// ProxyDomain is the Owner's NetBird proxy domain. When set, every VM gets an HTTPS URL
	// <vm>.<proxy_domain> as a NetBird proxy service behind NetBird SSO.
	ProxyDomain string `json:"proxy_domain"`
}

type Tailscale struct {
	Enabled bool   `json:"enabled"`
	Tag     string `json:"tag"`
}

// Secrets is the secrets file. It must not be readable by group or others.
type Secrets struct {
	TailscaleOAuthClientSecret string `json:"tailscale_oauth_client_secret"`
	// NetBirdSetupKey is reusable and ephemeral, with auto-group boxcrate.
	NetBirdSetupKey   string `json:"netbird_setup_key"`
	NetBirdAdminToken string `json:"netbird_admin_token"`
	// NetBirdPreSharedKey is the Owner's WireGuard pre-shared key; empty if they use none.
	NetBirdPreSharedKey string `json:"netbird_pre_shared_key"`
}

// Load reads and checks the config file.
func Load(path string) (*Config, error) {
	c := &Config{StateDir: DefaultStateDir, SecretsFile: DefaultSecretsFile, Tailscale: Tailscale{Tag: DefaultTailscaleTag}, NetBird: NetBird{ManagementURL: DefaultNetBirdManagementURL}}
	if err := readJSON(path, c); err != nil {
		return nil, err
	}
	if _, err := c.ParseOwnerKeys(); err != nil {
		return nil, err
	}
	switch c.Publisher {
	case PublisherNone:
	case PublisherFunnel:
		if !c.Tailscale.Enabled {
			return nil, errors.New("config: publisher tailscale-funnel needs tailscale enabled")
		}
	case PublisherNetBird:
		if !c.NetBird.Enabled || c.NetBird.ProxyDomain == "" {
			return nil, errors.New("config: publisher netbird needs netbird enabled with a proxy_domain")
		}
	default:
		return nil, fmt.Errorf("config: unknown publisher %q; use \"tailscale-funnel\", \"netbird\" or leave it out", c.Publisher)
	}
	return c, nil
}

// ParseOwnerKeys parses owner_keys, which are authorized_keys lines. There must be at least one.
// They seed the store on the daemon's first start only; after that the Lobby's key command manages keys.
func (c *Config) ParseOwnerKeys() ([]gossh.PublicKey, error) {
	if len(c.OwnerKeys) == 0 {
		return nil, errors.New("config: owner_keys is empty")
	}
	var keys []gossh.PublicKey
	for i, line := range c.OwnerKeys {
		k, _, _, _, err := gossh.ParseAuthorizedKey([]byte(line))
		if err != nil {
			return nil, fmt.Errorf("config: owner_keys[%d]: %w", i, err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// LoadSecrets reads the secrets file named in the config.
func (c *Config) LoadSecrets() (*Secrets, error) {
	fi, err := os.Stat(c.SecretsFile)
	if err != nil {
		return nil, err
	}
	if fi.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("%s is readable by group or others (mode %v); run: chmod 600 %s", c.SecretsFile, fi.Mode().Perm(), c.SecretsFile)
	}
	s := &Secrets{}
	return s, readJSON(c.SecretsFile, s)
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
