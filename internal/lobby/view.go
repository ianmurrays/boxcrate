package lobby

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// vmView is a VM as new and ls print it. Its JSON form is part of the Lobby's contract.
type vmView struct {
	Name        string       `json:"name"`
	State       string       `json:"state"`
	CPU         int          `json:"cpu"`
	MemoryGiB   int          `json:"memory_gib"`
	DiskGiB     int          `json:"disk_gib"`
	Port        int          `json:"port"` // the port the Private URLs proxy to
	SSH         string       `json:"ssh"`  // the SSH destination, such as "vm1@boxcrate"
	PrivateURLs []PrivateURL `json:"private_urls"`
	Visibility  string       `json:"visibility"`           // "private" or "public"
	PublicURL   string       `json:"public_url,omitempty"` // empty when private, or when publishing failed
	// NetBirdHTTPSURL is the VM's NetBird proxy service, behind NetBird SSO.
	NetBirdHTTPSURL string `json:"netbird_https_url,omitempty"`
}

// viewVM reads a VM's current state from the backend.
func (c *Call) viewVM(ctx context.Context, name string) (vmView, error) {
	v, err := c.Store.VM(ctx, name)
	if err != nil {
		return vmView{}, err
	}
	st, err := c.VMs.State(ctx, name)
	if errors.Is(err, vm.ErrNotFound) {
		st = "missing" // in the store but gone from the backend
	} else if err != nil {
		return vmView{}, err
	}
	port, err := c.Store.Port(ctx, name)
	if err != nil {
		return vmView{}, err
	}
	out := vmView{
		Name: name, State: st, CPU: v.CPU, MemoryGiB: v.MemoryGiB, DiskGiB: v.DiskGiB,
		Port: port, SSH: name + "@" + Name, PrivateURLs: c.Devices.URLs(name), Visibility: "private",
	}
	if c.HTTPSURL != nil {
		out.NetBirdHTTPSURL = c.HTTPSURL(name)
	}
	if public, err := c.Store.Public(ctx, name); err != nil {
		return vmView{}, err
	} else if public {
		out.Visibility = "public"
		if c.Publisher != nil {
			out.PublicURL = c.Publisher.PublicURL(name)
		}
	}
	return out, nil
}

// printVM prints a VM as new and cp show it: its name, state, SSH destination and URLs.
func printVM(w io.Writer, v vmView) {
	fmt.Fprintf(w, "%s\t%s\n", v.Name, v.State)
	fmt.Fprintf(w, "ssh\t%s\n", v.SSH)
	for _, u := range v.PrivateURLs {
		if !u.Up {
			fmt.Fprintf(w, "%s\tdown until boxcrate restarts with it working\n", u.Mesh)
			continue
		}
		fmt.Fprintf(w, "%s\t%s (port %d%s)\n", u.Mesh, u.URL, v.Port, otherPorts(u, "; other ports at "))
	}
	printHTTPSURL(w, v)
}

// otherPorts returns prefix and "<url>:<3000-9999>" for a Private URL that serves ports 3000 to
// 9999, which only HTTPS ones do, and "" for one that doesn't.
func otherPorts(u PrivateURL, prefix string) string {
	if !strings.HasPrefix(u.URL, "https://") {
		return ""
	}
	return prefix + u.URL + ":<3000-9999>"
}

// printHTTPSURL prints the VM's NetBird HTTPS URL, if it has one.
func printHTTPSURL(w io.Writer, v vmView) {
	if v.NetBirdHTTPSURL != "" {
		fmt.Fprintf(w, "netbird\t%s (port %d, after a NetBird login)\n", v.NetBirdHTTPSURL, v.Port)
	}
}
