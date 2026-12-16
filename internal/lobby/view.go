package lobby

import (
	"context"
	"errors"
	"fmt"
	"io"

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
	PrivateURLs []PrivateURL `json:"private_urls"`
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
	var https string
	if c.HTTPSURL != nil {
		https = c.HTTPSURL(name)
	}
	return vmView{
		NetBirdHTTPSURL: https,
		Name:            name, State: st, CPU: v.CPU, MemoryGiB: v.MemoryGiB, DiskGiB: v.DiskGiB,
		Port: port, PrivateURLs: c.Devices.URLs(name),
	}, nil
}

// printHTTPSURL prints the VM's NetBird HTTPS URL, if it has one.
func printHTTPSURL(w io.Writer, v vmView) {
	if v.NetBirdHTTPSURL != "" {
		fmt.Fprintf(w, "netbird\t%s (port %d, after a NetBird login)\n", v.NetBirdHTTPSURL, v.Port)
	}
}
