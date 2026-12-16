package setup

import (
	"net/netip"
	"testing"
)

// A trimmed copy of `ip -j -4 route show table all` on myhost.
const myhostRoutes = `[{"dst":"100.64.0.2","dev":"tailscale0","table":"52","flags":[]},
{"dst":"default","gateway":"203.0.113.1","dev":"enp41s0","protocol":"static","flags":["onlink"]},
{"dst":"10.163.42.0/24","dev":"incusbr0","protocol":"kernel","scope":"link","prefsrc":"10.163.42.1","flags":["linkdown"]},
{"dst":"172.17.0.0/16","dev":"docker0","protocol":"kernel","scope":"link","prefsrc":"172.17.0.1","flags":["linkdown"]},
{"type":"local","dst":"10.163.42.1","table":"local","dev":"incusbr0","protocol":"kernel","scope":"host","prefsrc":"10.163.42.1","flags":[]},
{"type":"broadcast","dst":"10.163.42.255","table":"local","dev":"incusbr0","protocol":"kernel","scope":"link","prefsrc":"10.163.42.1","flags":[]}]`

func TestParseRoutesSkipsDefaultAndReadsBareAddressesAsHosts(t *testing.T) {
	got, err := parseRoutes(myhostRoutes)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"100.64.0.2/32", "10.163.42.0/24", "172.17.0.0/16", "10.163.42.1/32", "10.163.42.255/32"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestUplinkIsTheDefaultRouteDevice(t *testing.T) {
	if got, err := uplink(myhostRoutes); err != nil || got != "enp41s0" {
		t.Fatalf("got %q, %v; want enp41s0", got, err)
	}
	if _, err := uplink(`[{"dst":"10.0.0.0/24","dev":"eth0"}]`); err == nil {
		t.Fatal("no default route: want an error")
	}
	two := `[{"dst":"default","dev":"eth0"},{"dst":"default","dev":"wlan0"}]`
	if _, err := uplink(two); err == nil {
		t.Fatal("two default routes on different devices: want an error")
	}
}

func TestParseDockerSubnetsSkipsIPv6AndBlanks(t *testing.T) {
	got := parseDockerSubnets("172.17.0.0/16\n\n10.5.0.0/16\nfd00::/64\n")
	if len(got) != 2 || got[0].String() != "172.17.0.0/16" || got[1].String() != "10.5.0.0/16" {
		t.Fatalf("got %v", got)
	}
}

func prefixes(ss ...string) []netip.Prefix {
	var ps []netip.Prefix
	for _, s := range ss {
		ps = append(ps, netip.MustParsePrefix(s))
	}
	return ps
}

func TestPickSubnetStartsAtTheGivenCandidate(t *testing.T) {
	got, err := pickSubnet(nil, 163<<8|42)
	if err != nil || got.String() != "10.163.42.0/24" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestPickSubnetSkipsOverlappingRoutesAndDockerNetworks(t *testing.T) {
	// 10.163.42 is a route, 10.163.43 sits inside a Docker /16 that covers 10.163.x.
	used := prefixes("10.163.42.0/24", "10.163.0.0/16")
	got, err := pickSubnet(used, 163<<8|42)
	if err != nil || got.String() != "10.164.0.0/24" {
		t.Fatalf("got %v, %v; want 10.164.0.0/24", got, err)
	}
}

func TestPickSubnetWrapsAround(t *testing.T) {
	got, err := pickSubnet(prefixes("10.255.255.0/24"), 0xffff)
	if err != nil || got.String() != "10.0.0.0/24" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestPickSubnetFailsWhenAllOf10IsTaken(t *testing.T) {
	if got, err := pickSubnet(prefixes("10.0.0.0/8"), 0); err == nil {
		t.Fatalf("got %v, want an error", got)
	}
}
