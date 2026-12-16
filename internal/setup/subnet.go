package setup

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

type route struct {
	Dst string `json:"dst"`
	Dev string `json:"dev"`
}

func readRoutes(ipJSON string) ([]route, error) {
	var rs []route
	if err := json.Unmarshal([]byte(ipJSON), &rs); err != nil {
		return nil, fmt.Errorf("ip route: %w", err)
	}
	return rs, nil
}

// parseRoutes reads `ip -j -4 route show table all` and returns every destination but the default
// route. A bare address is a /32.
func parseRoutes(ipJSON string) ([]netip.Prefix, error) {
	rs, err := readRoutes(ipJSON)
	if err != nil {
		return nil, err
	}
	var ps []netip.Prefix
	for _, r := range rs {
		if r.Dst == "default" {
			continue
		}
		dst := r.Dst
		if !strings.Contains(dst, "/") {
			dst += "/32"
		}
		p, err := netip.ParsePrefix(dst)
		if err != nil {
			return nil, fmt.Errorf("ip route: %w", err)
		}
		ps = append(ps, p)
	}
	return ps, nil
}

// uplink returns the device of the Host's default route.
func uplink(ipJSON string) (string, error) {
	rs, err := readRoutes(ipJSON)
	if err != nil {
		return "", err
	}
	dev := ""
	for _, r := range rs {
		if r.Dst != "default" || r.Dev == dev {
			continue
		}
		if dev != "" {
			return "", fmt.Errorf("default routes on both %s and %s: can't tell which is the uplink", dev, r.Dev)
		}
		dev = r.Dev
	}
	if dev == "" {
		return "", errors.New("no default route: can't find the uplink")
	}
	return dev, nil
}

// parseDockerSubnets reads one subnet per line, as printed by `docker network inspect`, and keeps
// the IPv4 ones.
func parseDockerSubnets(out string) []netip.Prefix {
	var ps []netip.Prefix
	for _, l := range strings.Fields(out) {
		if p, err := netip.ParsePrefix(l); err == nil && p.Addr().Is4() {
			ps = append(ps, p)
		}
	}
	return ps
}

// pickSubnet returns the first 10.x.y.0/24 that overlaps no used prefix, trying x.y = start,
// start+1, ... and wrapping around.
func pickSubnet(used []netip.Prefix, start int) (netip.Prefix, error) {
	for i := range 1 << 16 {
		n := (start + i) & 0xffff
		c := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, byte(n >> 8), byte(n), 0}), 24)
		free := true
		for _, u := range used {
			if u.Overlaps(c) {
				free = false
				break
			}
		}
		if free {
			return c, nil
		}
	}
	return netip.Prefix{}, errors.New("no free 10.x.y.0/24: every one collides with a route or Docker network")
}
