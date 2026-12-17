package lobby

import "context"

// Devices runs each VM's Mesh Devices and serves its Private URLs on them.
type Devices interface {
	// Add joins a Mesh Device named vm on every Mesh. If any Mesh gives it another name, because
	// the name is taken there, Add removes every device it joined and fails.
	Add(ctx context.Context, vm string) error
	// Remove deletes the VM's Mesh Devices from every Mesh.
	Remove(ctx context.Context, vm string) error
	// Lock holds the VM against every other change to it, including the daemon rejoining its
	// devices at start and on a retry, until the returned func is called.
	Lock(vm string) (unlock func())
	// URLs returns the VM's Private URLs, one per enabled Mesh. A Mesh on which the VM has no
	// running device is marked down.
	URLs(vm string) []PrivateURL
}

// PrivateURL is a VM's Private URL on one Mesh. Ports 3000 to 9999 are at URL:<port> on
// HTTPS URLs.
type PrivateURL struct {
	Mesh string `json:"mesh"`
	URL  string `json:"url"` // empty when down
	Up   bool   `json:"up"`
}
