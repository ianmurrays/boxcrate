// Package setup prepares a Host for boxcrate: Incus, a storage pool, a bridge, firewall rules and
// the systemd units. Plan turns facts about the Host into the steps still missing; Run shows each
// step and makes it only after the Owner says yes.
package setup

import (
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
	PoolGiB     int // size of the loop file behind the storage pool
	SubnetStart int // first 10.x.y candidate, as x<<8|y
}

// Step is one change to the Host: files to write, then commands to run.
type Step struct {
	Title    string
	Files    []File
	Commands []Command
}

type File struct{ Path, Content string }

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
		if missing != nil {
			steps = append(steps, Step{Title: fmt.Sprintf("Let VMs on %s use DHCP and DNS, and reach the internet through %s", Bridge, f.Uplink), Commands: missing})
		}
		if f.UFWInactive {
			notes = append(notes, "UFW is inactive: the rules are added but do nothing until `ufw enable`. Until then VMs can reach the Host's own services.")
		}
	} else {
		notes = append(notes, "UFW is not installed: no firewall rules added. VMs can reach the Host's own services.")
	}

	if f.Docker {
		if s := unitStep(f, "Keep VMs on "+Bridge+" away from Docker, also after a reboot", DockerUserUnitPath, dockerUserUnit(f.Uplink), true); s != nil {
			steps = append(steps, *s)
		}
	} else {
		notes = append(notes, "Docker is not installed: no DOCKER-USER rule. Run setup again after installing Docker.")
	}

	if !f.Config {
		notes = append(notes, "No "+config.DefaultPath+" yet: the daemon is enabled but not started. Start it with systemctl start "+DaemonUnit+" once the config exists.")
	}
	if s := unitStep(f, "Install and start the boxcrate daemon", DaemonUnitPath, daemonUnit(f.Binary), f.Config); s != nil {
		steps = append(steps, *s)
	}
	return steps, notes, nil
}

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

// unitStep writes, enables and (if start) restarts a systemd unit, unless it is already so.
func unitStep(f Facts, title, path, content string, start bool) *Step {
	unit := path[strings.LastIndex(path, "/")+1:]
	if f.Files[path] == content && f.Enabled[unit] && (!start || f.Active[unit]) {
		return nil
	}
	cs := []Command{cmd("systemctl", "daemon-reload"), cmd("systemctl", "enable", unit)}
	if start {
		cs = append(cs, cmd("systemctl", "restart", unit))
	}
	return &Step{Title: title, Files: []File{{path, content}}, Commands: cs}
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

func daemonUnit(binary string) string {
	return fmt.Sprintf(`[Unit]
Description=boxcrate
After=network-online.target incus.service
Wants=network-online.target

[Service]
ExecStart=%s daemon -config %s
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`, binary, config.DefaultPath)
}
