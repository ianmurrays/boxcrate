// Package setup prepares a Host for boxcrate: Incus, a storage pool, a bridge, firewall rules and
// the systemd units. Plan turns facts about the Host into the steps still missing; Run shows each
// step and makes it only after the Owner says yes.
package setup

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strings"

	"github.com/ianmurrays/boxcrate/internal/config"
)

const (
	Pool               = "default"
	Bridge             = "incusbr0"
	DockerUserUnit     = "boxcrate-docker-user.service"
	DaemonUnit         = "boxcrate.service"
	DockerUserUnitPath = "/etc/systemd/system/" + DockerUserUnit
	DaemonUnitPath     = "/etc/systemd/system/" + DaemonUnit
)

// Facts is what setup reads from the Host before it plans.
type Facts struct {
	KVM          bool
	Incus        bool                         // the incus command is installed
	Pool, Bridge bool                         // storage pool Pool and network Bridge exist
	Profile      map[string]map[string]string // devices of the default profile
	Used         []netip.Prefix               // routes and Docker networks
	Uplink       string                       // device of the default route
	UFW          bool                         // ufw is installed
	UFWInactive  bool                         // ufw is installed but not enabled
	UFWAdded     string                       // output of `ufw show added`
	Docker       bool                         // docker is installed
	Files        map[string]string            // unit path -> current content ("" if missing)
	Enabled      map[string]bool              // unit -> enabled
	Active       map[string]bool              // unit -> active
	Config       bool                         // config.DefaultPath exists
	Binary       string                       // absolute path of this boxcrate binary
}

// Options are the Owner's choices.
type Options struct {
	PoolGiB     int      // size of the loop file behind the storage pool
	SubnetStart int      // first 10.x.y candidate, as x<<8|y
	Install     *Install // the config and secrets to write; nil leaves them alone
}

// Install is what the daemon reads: the config at config.DefaultPath and the secrets file it names.
type Install struct {
	Config  config.Config
	Secrets config.Secrets
}

// Step is one change to the Host: files to write, then commands to run.
type Step struct {
	Title    string
	Files    []File
	Commands []Command
}

type File struct {
	Path, Content string
	Secret        bool // written readable by root only, and never printed
}

type Command struct {
	Args  []string
	Stdin string
}

func cmd(args ...string) Command { return Command{Args: args} }

// Plan returns the steps still needed, in order, and notes about what it leaves alone. A Host
// that is fully set up gets no steps.
func Plan(f Facts, o Options) (steps []Step, notes []string, err error) {
	if !f.KVM {
		return nil, nil, errors.New("this Host has no KVM (/dev/kvm is missing), so it can't run VMs: enable virtualization in the firmware or use a machine with KVM")
	}
	// Written first, so a declined Host step doesn't lose the credentials the Owner just entered.
	write := installStep(f, o.Install)
	if write != nil {
		steps = append(steps, *write)
	}
	if !f.Incus {
		steps = append(steps, Step{Title: "Install Incus", Commands: []Command{cmd("apt-get", "install", "-y", "incus")}})
	}

	if s, err := incusStep(f, o); err != nil {
		return nil, nil, err
	} else if s != nil {
		steps = append(steps, *s)
	}

	if f.UFW {
		rules := [][]string{
			{"ufw", "allow", "in", "on", Bridge, "to", "any", "port", "67", "proto", "udp"},
			{"ufw", "allow", "in", "on", Bridge, "to", "any", "port", "53"},
			{"ufw", "route", "allow", "in", "on", Bridge, "out", "on", f.Uplink},
		}
		added := strings.Split(f.UFWAdded, "\n")
		var missing []Command
		for _, r := range rules {
			if !contains(added, strings.Join(r, " ")) {
				missing = append(missing, cmd(r...))
			}
		}
		// Routed traffic to private ranges is denied ahead of the allow above, so a VM reaches only
		// the internet: not the Host's LAN, Docker, the Meshes' CGNAT range or link-local services.
		// DHCP and DNS to the bridge are input to the Host, which these rules don't cover. UFW keeps
		// the rules across reboots. They are inserted after the allows, so the list is never empty,
		// which `ufw insert 1` refuses. The bridge has no IPv6, so fc00::/7 needs no rule.
		for _, n := range privateRanges {
			if !contains(added, "ufw route deny in on "+Bridge+" to "+n) {
				missing = append(missing, cmd("ufw", "route", "insert", "1", "deny", "in", "on", Bridge, "to", n))
			}
		}
		if missing != nil {
			steps = append(steps, Step{Title: fmt.Sprintf("Let VMs on %s use DHCP and DNS, and reach the internet through %s but no private address", Bridge, f.Uplink), Commands: missing})
		}
		if f.UFWInactive {
			notes = append(notes, "UFW is inactive: the rules are added but do nothing until `ufw enable`. Until then VMs can reach the Host's own services.")
		}
	} else {
		notes = append(notes, "UFW is not installed: no firewall rules added. VMs can reach the Host's own services.")
	}

	if f.Docker {
		if s := unitStep(f, "Keep VMs on "+Bridge+" away from Docker, also after a reboot", DockerUserUnitPath, dockerUserUnit(f.Uplink), true, false); s != nil {
			steps = append(steps, *s)
		}
	} else {
		notes = append(notes, "Docker is not installed: no DOCKER-USER rule. Run setup again after installing Docker.")
	}

	configured := f.Config || o.Install != nil
	if !configured {
		notes = append(notes, "No "+config.DefaultPath+" yet: the daemon is enabled but not started. Start it with systemctl start "+DaemonUnit+" once the config exists.")
	}
	// The daemon reads its config only at start, so a new config restarts it.
	if s := unitStep(f, "Install and start the boxcrate daemon", DaemonUnitPath, daemonUnit(f.Binary), configured, write != nil); s != nil {
		steps = append(steps, *s)
	}
	return steps, notes, nil
}

// privateRanges are the IPv4 ranges VMs may not reach: RFC 1918, CGNAT (Tailscale and NetBird
// use it) and link-local (cloud metadata).
var privateRanges = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10", "169.254.0.0/16"}

func contains(lines []string, s string) bool {
	for _, l := range lines {
		if strings.TrimSpace(l) == s {
			return true
		}
	}
	return false
}

// incusStep returns the preseed for whatever of the pool, bridge and profile is missing.
func incusStep(f Facts, o Options) (*Step, error) {
	eth0, root := f.Profile["eth0"], f.Profile["root"]
	profileOK := eth0["network"] == Bridge && eth0["security.port_isolation"] == "true" && root["pool"] == Pool && root["path"] == "/"
	if f.Pool && f.Bridge && profileOK {
		return nil, nil
	}
	var b strings.Builder
	var parts []string
	if !f.Pool {
		parts = append(parts, fmt.Sprintf("create the storage pool %s (%d GiB)", Pool, o.PoolGiB))
		fmt.Fprintf(&b, "storage_pools:\n- name: %s\n  driver: btrfs\n  config:\n    size: %dGiB\n", Pool, o.PoolGiB)
	}
	if !f.Bridge {
		subnet, err := pickSubnet(f.Used, o.SubnetStart)
		if err != nil {
			return nil, err
		}
		parts = append(parts, fmt.Sprintf("create the bridge %s on %s", Bridge, subnet))
		fmt.Fprintf(&b, "networks:\n- name: %s\n  type: bridge\n  config:\n    ipv4.address: %s/24\n    ipv4.nat: \"true\"\n    ipv6.address: none\n", Bridge, subnet.Addr().Next())
	}
	if !profileOK {
		parts = append(parts, "put eth0 and root in the default profile")
		// security.port_isolation keeps VMs on the bridge from reaching each other.
		fmt.Fprintf(&b, "profiles:\n- name: default\n  devices:\n    eth0:\n      type: nic\n      name: eth0\n      network: %s\n      security.port_isolation: \"true\"\n    root:\n      type: disk\n      path: /\n      pool: %s\n", Bridge, Pool)
	}
	return &Step{
		Title:    "Incus: " + strings.Join(parts, ", "),
		Commands: []Command{{Args: []string{"incus", "admin", "init", "--preseed"}, Stdin: b.String()}},
	}, nil
}

// installStep writes the config and the secrets, unless both are already so.
func installStep(f Facts, i *Install) *Step {
	if i == nil {
		return nil
	}
	c, _ := json.MarshalIndent(i.Config, "", "  ")
	s, _ := json.MarshalIndent(i.Secrets, "", "  ")
	files := []File{{Path: config.DefaultPath, Content: string(c) + "\n"}, {Path: i.Config.SecretsFile, Content: string(s) + "\n", Secret: true}}
	if f.Files[files[0].Path] == files[0].Content && f.Files[files[1].Path] == files[1].Content {
		return nil
	}
	return &Step{Title: "Write the config and the secrets", Files: files}
}

// unitStep writes, enables and (if start) restarts a systemd unit, unless it is already so and
// restart is false.
func unitStep(f Facts, title, path, content string, start, restart bool) *Step {
	unit := path[strings.LastIndex(path, "/")+1:]
	if f.Files[path] == content && f.Enabled[unit] && (!start || f.Active[unit]) && !restart {
		return nil
	}
	cs := []Command{cmd("systemctl", "daemon-reload"), cmd("systemctl", "enable", unit)}
	if start {
		// The start limit counts restarts too, so clear it, or setup run often leaves the daemon
		// stopped. It fails for a unit systemd has not loaded yet, which has nothing to clear.
		cs = append(cs, cmd("sh", "-c", "systemctl reset-failed "+unit+" 2>/dev/null || true"), cmd("systemctl", "restart", unit))
	}
	return &Step{Title: title, Files: []File{{Path: path, Content: content}}, Commands: cs}
}

func dockerUserUnit(uplink string) string {
	rule := fmt.Sprintf("DOCKER-USER -i %s ! -o %s -j DROP", Bridge, uplink)
	return fmt.Sprintf(`[Unit]
Description=boxcrate: keep VMs on %s away from Docker
After=docker.service
PartOf=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/sh -c 'iptables -C %s 2>/dev/null || iptables -I %s'
ExecStop=/bin/sh -c 'iptables -D %s || true'

[Install]
WantedBy=docker.service
`, Bridge, rule, rule, rule)
}

// daemonUnit restarts the daemon on failure, but five failed starts in 30 minutes, such as when no
// Mesh works, leave the unit failed instead of restarting it forever. A start can take two minutes
// per Mesh before it fails (AddDevice's timeout), so five of them fit in the window with two Meshes.
func daemonUnit(binary string) string {
	return fmt.Sprintf(`[Unit]
Description=boxcrate
After=network-online.target incus.service
Wants=network-online.target
StartLimitIntervalSec=1800
StartLimitBurst=5

[Service]
ExecStart=%s daemon -config %s
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`, binary, config.DefaultPath)
}
