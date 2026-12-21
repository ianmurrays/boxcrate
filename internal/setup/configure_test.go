package setup

import (
	"bufio"
	"bytes"
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/ianmurrays/boxcrate/internal/config"
)

const ownerKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl me@laptop"

// fakeNetBird is a NetBird account: it records every call setup makes.
type fakeNetBird struct {
	calls   []string
	group   string // id of the boxcrate group, "" if none
	rejects bool   // peer_hostname_collision_rejected
	policy  string // name of a policy that reaches the group, "" if none
}

func (f *fakeNetBird) GroupID(_ context.Context, name string) (string, error) {
	f.calls = append(f.calls, "GroupID "+name)
	return f.group, nil
}
func (f *fakeNetBird) CreateGroup(_ context.Context, name string) (string, error) {
	f.calls = append(f.calls, "CreateGroup "+name)
	f.group = "g1"
	return f.group, nil
}
func (f *fakeNetBird) CreateSetupKey(_ context.Context, groupID string) (string, error) {
	f.calls = append(f.calls, "CreateSetupKey "+groupID)
	return "nb-setup-key", nil
}
func (f *fakeNetBird) RejectsNameCollisions(context.Context) (bool, error) {
	f.calls = append(f.calls, "RejectsNameCollisions")
	return f.rejects, nil
}
func (f *fakeNetBird) RejectNameCollisions(context.Context) error {
	f.calls = append(f.calls, "RejectNameCollisions")
	f.rejects = true
	return nil
}
func (f *fakeNetBird) PolicyReaching(_ context.Context, groupID string) (string, error) {
	f.calls = append(f.calls, "PolicyReaching "+groupID)
	return f.policy, nil
}

// configure runs Configure with the answers, one per line, and returns what it wrote and printed.
func configure(t *testing.T, nb *fakeNetBird, cfg config.Config, sec config.Secrets, answers ...string) (config.Config, config.Secrets, string, error) {
	t.Helper()
	var out bytes.Buffer
	p := &Prompt{In: bufio.NewReader(strings.NewReader(strings.Join(answers, "\n") + "\n")), Out: &out}
	d := MeshDeps{
		NetBird: func(url, token string) NetBirdAPI {
			if url != "https://api.netbird.io" || token != "nbp_admin" {
				t.Errorf("NetBird API for %q, %q", url, token)
			}
			return nb
		},
	}
	cfg, sec, err := Configure(context.Background(), p, d, "# my keys\n"+ownerKey+"\n\nnot a key\n", cfg, sec)
	return cfg, sec, out.String(), err
}

func TestConfigureWithOnlyATailscaleOAuthClient(t *testing.T) {
	cfg, sec, out, err := configure(t, nil, config.Config{}, config.Secrets{},
		"y", "tskey-client-x", // Tailscale
		"n", // NetBird
		"",  // Publisher: none
	)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Tailscale.Enabled || cfg.Tailscale.Tag != "tag:boxcrate" || cfg.NetBird.Enabled || cfg.Publisher != "" || cfg.StateDir != "/var/lib/boxcrate" || cfg.SecretsFile != "/etc/boxcrate/secrets.json" {
		t.Errorf("config %+v", cfg)
	}
	if sec.TailscaleOAuthClientSecret != "tskey-client-x" {
		t.Errorf("secrets %+v", sec)
	}
	if !reflect.DeepEqual(cfg.OwnerKeys, []string{ownerKey}) {
		t.Errorf("owner keys %q", cfg.OwnerKeys)
	}
	if !strings.Contains(out, `"ip": ["tcp:22", "tcp:443", "tcp:3000-9999"]`) || !strings.Contains(out, `"dst": ["tag:boxcrate"]`) {
		t.Errorf("no grant in:\n%s", out)
	}
	if strings.Contains(out, `"funnel"`) {
		t.Errorf("funnel attribute without Funnel:\n%s", out)
	}
}

func TestConfigurePrintsTheFunnelAttributeForFunnel(t *testing.T) {
	cfg, _, out, err := configure(t, nil, config.Config{}, config.Secrets{}, "y", "tskey-client-x", "n", "tailscale-funnel")
	if err != nil || cfg.Publisher != "tailscale-funnel" {
		t.Fatalf("publisher %q, %v", cfg.Publisher, err)
	}
	if !strings.Contains(out, `"nodeAttrs": [{"target": ["tag:boxcrate"], "attr": ["funnel"]}]`) {
		t.Errorf("no funnel attribute in:\n%s", out)
	}
}

func TestConfigureWithOnlyANetBirdAdminToken(t *testing.T) {
	nb := &fakeNetBird{}
	cfg, sec, out, err := configure(t, nb, config.Config{}, config.Secrets{},
		"n",                  // Tailscale
		"y", "", "nbp_admin", // NetBird, default management URL, token
		"y", "y", "y", // create group, create setup key, reject name collisions
		"psk",             // pre-shared key
		"prx.example.com", // proxy domain
		"netbird",         // Publisher
	)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"GroupID boxcrate", "CreateGroup boxcrate", "CreateSetupKey g1", "RejectsNameCollisions", "RejectNameCollisions", "PolicyReaching g1"}
	if !reflect.DeepEqual(nb.calls, want) {
		t.Errorf("calls %q\nwant %q", nb.calls, want)
	}
	if !cfg.NetBird.Enabled || cfg.NetBird.ManagementURL != "https://api.netbird.io" || cfg.NetBird.ProxyDomain != "prx.example.com" || cfg.Publisher != "netbird" || cfg.Tailscale.Enabled {
		t.Errorf("config %+v", cfg)
	}
	if sec.NetBirdAdminToken != "nbp_admin" || sec.NetBirdSetupKey != "nb-setup-key" || sec.NetBirdPreSharedKey != "psk" {
		t.Errorf("secrets %+v", sec)
	}
	for _, s := range []string{"account-wide", "No NetBird policy lets anyone reach the group boxcrate", `"destinations": ["g1"]`, "can't check the pre-shared key"} {
		if !strings.Contains(out, s) {
			t.Errorf("output lacks %q:\n%s", s, out)
		}
	}
}

func TestConfigureWarnsWhenTheOwnerKeepsSuffixedNames(t *testing.T) {
	nb := &fakeNetBird{group: "g1", policy: "owner-to-boxcrate"}
	_, _, out, err := configure(t, nb, config.Config{}, config.Secrets{}, "n", "y", "", "nbp_admin", "y", "n", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(nb.calls, []string{"GroupID boxcrate", "CreateSetupKey g1", "RejectsNameCollisions", "PolicyReaching g1"}) {
		t.Errorf("calls %q", nb.calls)
	}
	if !strings.Contains(out, "`new` will fail on NetBird") || !strings.Contains(out, `policy "owner-to-boxcrate"`) {
		t.Errorf("output:\n%s", out)
	}
}

func TestASecondConfigureKeepsCredentialsAndChangesNothing(t *testing.T) {
	cfg := config.Config{StateDir: "/var/lib/boxcrate", OwnerKeys: []string{"ssh-ed25519 AAAA kept"}, SecretsFile: "/etc/boxcrate/secrets.json",
		Tailscale: config.Tailscale{Enabled: true, Tag: "tag:boxcrate"},
		NetBird:   config.NetBird{Enabled: true, ManagementURL: "https://api.netbird.io", ProxyDomain: "prx.example.com"}, Publisher: "netbird"}
	sec := config.Secrets{TailscaleOAuthClientSecret: "tskey-client-x", NetBirdAdminToken: "nbp_admin", NetBirdSetupKey: "nb-setup-key", NetBirdPreSharedKey: "psk"}
	nb := &fakeNetBird{group: "g1", rejects: true, policy: "p"}
	gotCfg, gotSec, _, err := configure(t, nb, cfg, sec, "", "", "", "", "", "", "", "") // Enter for every question
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotCfg, cfg) || gotSec != sec {
		t.Errorf("got %+v %+v\nwant %+v %+v", gotCfg, gotSec, cfg, sec)
	}
	if !reflect.DeepEqual(nb.calls, []string{"GroupID boxcrate", "RejectsNameCollisions", "PolicyReaching g1"}) {
		t.Errorf("a second run changed NetBird: %q", nb.calls)
	}
}

func TestConfigureNeedsAMeshAndAKey(t *testing.T) {
	if _, _, _, err := configure(t, nil, config.Config{}, config.Secrets{}, "n", "n"); err == nil || !strings.Contains(err.Error(), "Mesh") {
		t.Errorf("no Mesh: %v", err)
	}
	// Checked before anything changes in NetBird.
	nb := &fakeNetBird{}
	var out bytes.Buffer
	p := &Prompt{In: bufio.NewReader(strings.NewReader("n\ny\n\nnbp_admin\ny\ny\ny\n\n\n\n")), Out: &out}
	d := MeshDeps{NetBird: func(string, string) NetBirdAPI { return nb }}
	if _, _, err := Configure(context.Background(), p, d, "# nothing\n", config.Config{}, config.Secrets{}); err == nil || !strings.Contains(err.Error(), "authorized_keys") || nb.calls != nil {
		t.Errorf("no keys: %v, NetBird calls %q", err, nb.calls)
	}
}

func TestConfigureRefusesAPublisherWithoutItsMesh(t *testing.T) {
	_, _, _, err := configure(t, nil, config.Config{}, config.Secrets{}, "y", "tskey-client-x", "n", "netbird")
	if err == nil || !strings.Contains(err.Error(), "netbird") {
		t.Errorf("got %v", err)
	}
}

func TestConfigureSkipsKeysWithOptions(t *testing.T) {
	var out bytes.Buffer
	p := &Prompt{In: bufio.NewReader(strings.NewReader("y\ntskey-client-x\nn\n\n")), Out: &out}
	keys := `from="10.0.0.1" ` + ownerKey + "\nrestrict,command=\"/bin/true\" ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJm ci\n" + ownerKey + "\n"

	cfg, _, err := Configure(context.Background(), p, MeshDeps{}, keys, config.Config{}, config.Secrets{})

	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.OwnerKeys, []string{ownerKey}) {
		t.Errorf("owner keys %q", cfg.OwnerKeys)
	}
	if !strings.Contains(out.String(), "Warning: skipped 2 key(s) with options") {
		t.Errorf("no warning:\n%s", out.String())
	}
}

func TestConfigureCreatesASetupKeyForANewAdminToken(t *testing.T) {
	cfg := config.Config{OwnerKeys: []string{ownerKey}, NetBird: config.NetBird{Enabled: true, ManagementURL: "https://api.netbird.io"}}
	sec := config.Secrets{NetBirdAdminToken: "nbp_old", NetBirdSetupKey: "old-key"}
	nb := &fakeNetBird{group: "g1", rejects: true, policy: "p"}

	_, got, _, err := configure(t, nb, cfg, sec, "n", "", "", "nbp_admin", "y", "", "", "")

	if err != nil {
		t.Fatal(err)
	}
	if got.NetBirdSetupKey != "nb-setup-key" {
		t.Errorf("kept the old account's setup key: %+v", got)
	}
}

func TestConfigureStopsWhenTheAnswersRunOut(t *testing.T) {
	nb := &fakeNetBird{}
	var out bytes.Buffer
	p := &Prompt{In: bufio.NewReader(strings.NewReader("n\ny\n")), Out: &out} // then EOF
	d := MeshDeps{NetBird: func(string, string) NetBirdAPI { return nb }}

	_, _, err := Configure(context.Background(), p, d, ownerKey, config.Config{}, config.Secrets{})

	if err == nil || !strings.Contains(err.Error(), "no answer") || nb.calls != nil {
		t.Errorf("err %v, NetBird calls %q", err, nb.calls)
	}
}

func TestConfigureClearsThePreSharedKeyAndProxyDomainWithNone(t *testing.T) {
	cur := config.Config{NetBird: config.NetBird{Enabled: true, ProxyDomain: "prx.example.com"}}
	sec := config.Secrets{NetBirdAdminToken: "nbp_admin", NetBirdSetupKey: "k", NetBirdPreSharedKey: "psk"}
	nb := &fakeNetBird{group: "g1", rejects: true, policy: "p"}
	const warning = "can't reach VMs and their HTTPS URLs time out"

	cfg, got, out, err := configure(t, nb, cur, sec, "n", "y", "", "", "", "", "") // Enter keeps both
	if err != nil || got.NetBirdPreSharedKey != "psk" || cfg.NetBird.ProxyDomain != "prx.example.com" || !strings.Contains(out, warning) {
		t.Errorf("kept: %+v, psk %q, %v\n%s", cfg.NetBird, got.NetBirdPreSharedKey, err, out)
	}
	cfg, got, out, err = configure(t, nb, cur, sec, "n", "y", "", "", "none", "none", "")
	if err != nil || got.NetBirdPreSharedKey != "" || cfg.NetBird.ProxyDomain != "" || strings.Contains(out, warning) {
		t.Errorf("cleared: %+v, psk %q, %v\n%s", cfg.NetBird, got.NetBirdPreSharedKey, err, out)
	}
}

func TestConfigureOffersNoPublisherWhenTheCurrentOnesMeshIsGone(t *testing.T) {
	sec := config.Secrets{TailscaleOAuthClientSecret: "tskey-client-x", NetBirdAdminToken: "nbp_admin", NetBirdSetupKey: "k"}
	for name, c := range map[string]struct {
		publisher string
		answers   []string
	}{
		"proxy domain cleared": {config.PublisherNetBird, []string{"y", "", "y", "", "", "", "none", ""}},
		"NetBird off":          {config.PublisherNetBird, []string{"y", "", "n", ""}},
		"Tailscale off":        {config.PublisherFunnel, []string{"n", "y", "", "", "", "", ""}},
	} {
		cur := config.Config{Publisher: c.publisher, Tailscale: config.Tailscale{Enabled: true}, NetBird: config.NetBird{Enabled: true, ProxyDomain: "prx.example.com"}}
		cfg, _, out, err := configure(t, &fakeNetBird{group: "g1", rejects: true, policy: "p"}, cur, sec, c.answers...)
		if err != nil || cfg.Publisher != config.PublisherNone || !strings.Contains(out, ") [none]: ") {
			t.Errorf("%s: publisher %q, %v\n%s", name, cfg.Publisher, err, out)
		}
	}
}
