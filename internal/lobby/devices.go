package lobby

import "context"

// Devices runs each VM's Mesh Devices and serves its Private URLs on them.
type Devices interface {
	// Add joins a Mesh Device named vm on every Mesh. If any Mesh gives it another name, because
	// the name is taken there, Add removes every device it joined and fails.
	Add(ctx context.Context, vm string) error
	// Remove deletes the VM's Mesh Devices from every Mesh.
	Remove(ctx context.Context, vm string) error
	// URLs returns the VM's Private URLs, one per Mesh it has a device on.
	URLs(vm string) []PrivateURL
}

// PrivateURL is a VM's Private URL on one Mesh. Ports 3000 to 9999 are at URL:<port>.
type PrivateURL struct {
	Mesh string `json:"mesh"`
	URL  string `json:"url"`
}
