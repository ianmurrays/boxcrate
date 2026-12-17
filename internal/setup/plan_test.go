package setup

import (
	"reflect"
	"strings"
	"testing"
)

const wantPreseed = `storage_pools:
- name: default
  driver: btrfs
  config:
    size: 100GiB
networks:
- name: incusbr0
  type: bridge
  config:
    ipv4.address: 10.163.42.1/24
    ipv4.nat: "true"
    ipv6.address: none
profiles:
- name: default
  devices:
    eth0:
      type: nic
      name: eth0
      network: incusbr0
      security.port_isolation: "true"
    root:
      type: disk
      path: /
      pool: default
`

const wantDockerUserUnit = `[Unit]
Description=boxcrate: keep VMs on incusbr0 away from Docker
After=docker.service
PartOf=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/sh -c 'iptables -C DOCKER-USER -i incusbr0 ! -o enp41s0 -j DROP 2>/dev/null || iptables -I DOCKER-USER -i incusbr0 ! -o enp41s0 -j DROP'
ExecStop=/bin/sh -c 'iptables -D DOCKER-USER -i incusbr0 ! -o enp41s0 -j DROP || true'

[Install]
WantedBy=docker.service
`

const wantDaemonUnit = `[Unit]
Description=boxcrate
After=network-online.target incus.service
Wants=network-online.target
StartLimitIntervalSec=1800
StartLimitBurst=5

[Service]
ExecStart=/usr/local/bin/boxcrate daemon -config /etc/boxcrate/config.json
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`

// freshHost is myhost before setup: KVM, UFW and Docker, but no Incus.
func freshHost() Facts {
	return Facts{
		KVM:      true,
		Used:     prefixes("172.17.0.0/16", "100.64.0.2/32"),
		Uplink:   "enp41s0",
		UFW:      true,
		UFWAdded: "Added user rules (see 'ufw status' for running firewall):\nufw allow 22/tcp\n",
		Docker:   true,
		Files:    map[string]string{},
		Enabled:  map[string]bool{},
		Active:   map[string]bool{},
		Config:   true,
		Binary:   "/usr/local/bin/boxcrate",
	}
}

// setUpHost is myhost after a full setup.
func setUpHost() Facts {
	f := freshHost()
	f.Incus, f.Pool, f.Bridge = true, true, true
	f.Profile = map[string]map[string]string{
		"eth0": {"type": "nic", "name": "eth0", "network": "incusbr0", "security.port_isolation": "true"},
		"root": {"type": "disk", "path": "/", "pool": "default"},
	}
	// In ufw's order: setup inserts each deny first, so they come before the allow.
	f.UFWAdded += "ufw allow in on incusbr0 to any port 67 proto udp\nufw allow in on incusbr0 to any port 53\n" +
		"ufw route deny in on incusbr0 to 169.254.0.0/16\nufw route deny in on incusbr0 to 100.64.0.0/10\nufw route deny in on incusbr0 to 192.168.0.0/16\n" +
		"ufw route deny in on incusbr0 to 172.16.0.0/12\nufw route deny in on incusbr0 to 10.0.0.0/8\nufw route allow in on incusbr0 out on enp41s0\n"
	f.Files = map[string]string{DockerUserUnitPath: wantDockerUserUnit, DaemonUnitPath: wantDaemonUnit}
	f.Enabled = map[string]bool{"boxcrate-docker-user.service": true, "boxcrate.service": true}
	f.Active = map[string]bool{"boxcrate-docker-user.service": true, "boxcrate.service": true}
	return f
}

var opts = Options{PoolGiB: 100, SubnetStart: 163<<8 | 42}

func titles(steps []Step) []string {
	var ts []string
	for _, s := range steps {
		ts = append(ts, s.Title)
	}
	return ts
}

func args(cs []Command) []string {
	var as []string
	for _, c := range cs {
		as = append(as, strings.Join(c.Args, " "))
	}
	return as
}

func TestPlanRefusesWithoutKVM(t *testing.T) {
	f := freshHost()
	f.KVM = false
	if _, _, err := Plan(f, opts); err == nil || !strings.Contains(err.Error(), "KVM") {
		t.Fatalf("want a KVM error, got %v", err)
	}
}

func TestPlanOnAFreshHost(t *testing.T) {
	steps, _, err := Plan(freshHost(), opts)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Install Incus",
		"Incus: create the storage pool default (100 GiB), create the bridge incusbr0 on 10.163.42.0/24, put eth0 and root in the default profile",
		"Let VMs on incusbr0 use DHCP and DNS, and reach the internet through enp41s0 but no private address",
		"Keep VMs on incusbr0 away from Docker, also after a reboot",
		"Install and start the boxcrate daemon",
	}
	if got := titles(steps); !reflect.DeepEqual(got, want) {
		t.Fatalf("steps:\n%q\nwant\n%q", got, want)
	}

	if got := args(steps[0].Commands); !reflect.DeepEqual(got, []string{"apt-get install -y incus"}) {
		t.Errorf("install: %q", got)
	}

	init := steps[1].Commands
	if len(init) != 1 || strings.Join(init[0].Args, " ") != "incus admin init --preseed" || init[0].Stdin != wantPreseed {
		t.Errorf("preseed:\n%+v\nwant stdin\n%s", init, wantPreseed)
	}

	wantUFW := []string{
		"ufw allow in on incusbr0 to any port 67 proto udp",
		"ufw allow in on incusbr0 to any port 53",
		"ufw route allow in on incusbr0 out on enp41s0",
		// Inserted ahead of the allow, after it so the rule list is never empty.
		"ufw route insert 1 deny in on incusbr0 to 10.0.0.0/8",
		"ufw route insert 1 deny in on incusbr0 to 172.16.0.0/12",
		"ufw route insert 1 deny in on incusbr0 to 192.168.0.0/16",
		"ufw route insert 1 deny in on incusbr0 to 100.64.0.0/10",
		"ufw route insert 1 deny in on incusbr0 to 169.254.0.0/16",
	}
	if got := args(steps[2].Commands); !reflect.DeepEqual(got, wantUFW) {
		t.Errorf("ufw:\n%q\nwant\n%q", got, wantUFW)
	}

	du := steps[3]
	if len(du.Files) != 1 || du.Files[0].Path != "/etc/systemd/system/boxcrate-docker-user.service" || du.Files[0].Content != wantDockerUserUnit {
		t.Errorf("DOCKER-USER unit:\n%+v\nwant\n%s", du.Files, wantDockerUserUnit)
	}
	wantSystemctl := []string{"systemctl daemon-reload", "systemctl enable boxcrate-docker-user.service", "sh -c systemctl reset-failed boxcrate-docker-user.service 2>/dev/null || true", "systemctl restart boxcrate-docker-user.service"}
	if got := args(du.Commands); !reflect.DeepEqual(got, wantSystemctl) {
		t.Errorf("DOCKER-USER commands: %q", got)
	}

	d := steps[4]
	if len(d.Files) != 1 || d.Files[0].Path != "/etc/systemd/system/boxcrate.service" || d.Files[0].Content != wantDaemonUnit {
		t.Errorf("daemon unit:\n%+v\nwant\n%s", d.Files, wantDaemonUnit)
	}
	wantSystemctl = []string{"systemctl daemon-reload", "systemctl enable boxcrate.service", "sh -c systemctl reset-failed boxcrate.service 2>/dev/null || true", "systemctl restart boxcrate.service"}
	if got := args(d.Commands); !reflect.DeepEqual(got, wantSystemctl) {
		t.Errorf("daemon commands: %q", got)
	}
}

func TestPlanPicksASubnetClearOfRoutesAndDockerNetworks(t *testing.T) {
	f := freshHost()
	f.Used = append(f.Used, prefixes("10.163.42.0/24")...)
	steps, _, err := Plan(f, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(steps[1].Commands[0].Stdin, "ipv4.address: 10.163.43.1/24\n") {
		t.Fatalf("want 10.163.43.1/24 in\n%s", steps[1].Commands[0].Stdin)
	}
}

func TestASecondRunChangesNothing(t *testing.T) {
	steps, _, err := Plan(setUpHost(), opts)
	if err != nil || len(steps) != 0 {
		t.Fatalf("want no steps, got %q, %v", titles(steps), err)
	}
}

func TestPlanKeepsAnExistingBridgeAndPool(t *testing.T) {
	f := setUpHost()
	f.Profile = map[string]map[string]string{} // fresh Incus: the default profile has no devices
	steps, _, err := Plan(f, opts)
	if err != nil || len(steps) != 1 || steps[0].Title != "Incus: put eth0 and root in the default profile" {
		t.Fatalf("want one profile step, got %q, %v", titles(steps), err)
	}
	in := steps[0].Commands[0].Stdin
	if strings.Contains(in, "storage_pools") || strings.Contains(in, "networks") || !strings.Contains(in, "profiles:") {
		t.Fatalf("preseed should only fix the profile:\n%s", in)
	}
}

func TestPlanRestartsAChangedUnit(t *testing.T) {
	f := setUpHost()
	f.Files[DockerUserUnitPath] = strings.ReplaceAll(wantDockerUserUnit, "enp41s0", "eth0")
	steps, _, err := Plan(f, opts)
	if err != nil || len(steps) != 1 || steps[0].Files[0].Content != wantDockerUserUnit {
		t.Fatalf("want the DOCKER-USER unit rewritten, got %q, %v", titles(steps), err)
	}
}

func TestPlanAddsOnlyMissingUFWRules(t *testing.T) {
	f := setUpHost()
	f.UFWAdded = strings.Replace(f.UFWAdded, "ufw allow in on incusbr0 to any port 53\n", "", 1)
	steps, _, err := Plan(f, opts)
	if err != nil || len(steps) != 1 {
		t.Fatalf("got %q, %v", titles(steps), err)
	}
	if got := args(steps[0].Commands); !reflect.DeepEqual(got, []string{"ufw allow in on incusbr0 to any port 53"}) {
		t.Fatalf("got %q", got)
	}

	// A Host set up before private ranges were blocked gets only the blocks.
	f = setUpHost()
	f.UFWAdded = strings.Replace(f.UFWAdded, "ufw route deny in on incusbr0 to 192.168.0.0/16\n", "", 1)
	steps, _, _ = Plan(f, opts)
	if len(steps) != 1 || !reflect.DeepEqual(args(steps[0].Commands), []string{"ufw route insert 1 deny in on incusbr0 to 192.168.0.0/16"}) {
		t.Fatalf("got %+v", steps)
	}
}

func TestPlanSkipsUFWAndDockerWhenAbsentAndSaysSo(t *testing.T) {
	f := freshHost()
	f.UFW, f.Docker = false, false
	steps, notes, err := Plan(f, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range steps {
		if strings.Contains(s.Title, "UFW") || strings.Contains(s.Title, "Docker") || strings.Contains(s.Title, "DHCP") {
			t.Fatalf("unexpected step %q", s.Title)
		}
	}
	all := strings.Join(notes, "\n")
	if !strings.Contains(all, "UFW") || !strings.Contains(all, "Docker") {
		t.Fatalf("notes should mention UFW and Docker: %q", notes)
	}
}

func TestPlanEnablesButDoesNotStartTheDaemonWithoutAConfig(t *testing.T) {
	f := freshHost()
	f.Config = false
	steps, notes, err := Plan(f, opts)
	if err != nil {
		t.Fatal(err)
	}
	last := steps[len(steps)-1]
	if got := args(last.Commands); !reflect.DeepEqual(got, []string{"systemctl daemon-reload", "systemctl enable boxcrate.service"}) {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(strings.Join(notes, "\n"), "/etc/boxcrate/config.json") {
		t.Fatalf("notes should say the config is missing: %q", notes)
	}

	// Without a config, an enabled unit is all a second run expects.
	f = setUpHost()
	f.Config, f.Active["boxcrate.service"] = false, false
	if steps, _, _ := Plan(f, opts); len(steps) != 0 {
		t.Fatalf("want no steps, got %q", titles(steps))
	}
}

func TestPlanWarnsWhenUFWIsInactive(t *testing.T) {
	f := setUpHost()
	f.UFWInactive = true
	_, notes, _ := Plan(f, opts)
	if !strings.Contains(strings.Join(notes, "\n"), "UFW is inactive") {
		t.Fatalf("notes: %q", notes)
	}
}
