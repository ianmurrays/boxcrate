package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl me@laptop"

func write(t *testing.T, name, body string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoad(t *testing.T) {
	secrets := write(t, "secrets.json", `{"tailscale_oauth_client_secret":"tskey-client-x"}`, 0o600)
	c, err := Load(write(t, "config.json", `{"secrets_file":"`+secrets+`","owner_keys":["`+key+`"],"tailscale":{"enabled":true}}`, 0o644))
	if err != nil {
		t.Fatal(err)
	}
	if c.StateDir != "/var/lib/boxcrate" || c.Tailscale.Tag != "tag:boxcrate" || !c.Tailscale.Enabled {
		t.Errorf("config %+v", c)
	}
	s, err := c.LoadSecrets()
	if err != nil || s.TailscaleOAuthClientSecret != "tskey-client-x" {
		t.Errorf("secrets %+v, %v", s, err)
	}
}

func TestLoadRefusesMissingOrBadKeys(t *testing.T) {
	for _, body := range []string{`{}`, `{"owner_keys":["not a key"]}`} {
		if _, err := Load(write(t, "c.json", body, 0o644)); err == nil || !strings.Contains(err.Error(), "owner_keys") {
			t.Errorf("%s: got %v", body, err)
		}
	}
}

func TestSecretsMustBePrivate(t *testing.T) {
	c := &Config{SecretsFile: write(t, "s.json", `{}`, 0o644)}
	if _, err := c.LoadSecrets(); err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Errorf("got %v", err)
	}
}

func TestLoadChecksPublisher(t *testing.T) {
	for body, want := range map[string]string{
		`{"owner_keys":["` + key + `"],"tailscale":{"enabled":true},"publisher":"tailscale-funnel"}`: "",
		`{"owner_keys":["` + key + `"],"publisher":"tailscale-funnel"}`:                              "needs tailscale enabled",
		`{"owner_keys":["` + key + `"],"publisher":"ngrok"}`:                                         `unknown publisher "ngrok"`,
	} {
		_, err := Load(write(t, "c.json", body, 0o644))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		}
	}
}

func TestLoadChecksTheNetBirdPublisher(t *testing.T) {
	if _, err := Load(write(t, "c.json", `{"owner_keys":["`+key+`"],"netbird":{"enabled":true,"proxy_domain":"prx.example.com"},"publisher":"netbird"}`, 0o644)); err != nil {
		t.Errorf("with a proxy domain: %v", err)
	}
	if _, err := Load(write(t, "c.json", `{"owner_keys":["`+key+`"],"netbird":{"enabled":true},"publisher":"netbird"}`, 0o644)); err == nil || !strings.Contains(err.Error(), "proxy_domain") {
		t.Errorf("without a proxy domain: %v", err)
	}
}
