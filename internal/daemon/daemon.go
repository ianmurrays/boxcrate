// Package daemon wires the store, the VM backend and the Meshes into a running Lobby.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/lobby"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/publish"
	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

// LobbyDevice is the name of the Lobby's Mesh Device on every Mesh.
const LobbyDevice = "boxcrate"

// Options are the daemon's dependencies.
type Options struct {
	Store     *store.Store
	VMs       vm.Backend
	Meshes    []mesh.Mesh
	OwnerKeys []string // authorized_keys lines; they seed the store when it has no keys
	HostKey   gossh.Signer
	// VMKey is the key the Lobby logs in to each VM's sshd with, as ubuntu.
	VMKey gossh.Signer
	// Publisher gives VMs their Public URL; nil when the install has none.
	Publisher publish.Publisher
}

// Daemon is a running boxcrate.
type Daemon struct {
	lobby   *lobby.Server
	devices []mesh.Device
	vms     *vmDevices
}

// Start joins the Lobby's Mesh Device on every Mesh and serves the Lobby on its port 22.
func Start(ctx context.Context, o Options) (*Daemon, error) {
	if len(o.Meshes) == 0 {
		return nil, errors.New("no Mesh enabled")
	}
	if err := seedKeys(ctx, o.Store, o.OwnerKeys); err != nil {
		return nil, err
	}
	authorized := func(k ssh.PublicKey) bool {
		ok, err := o.Store.HasKey(context.Background(), gossh.FingerprintSHA256(k))
		return err == nil && ok
	}
	vms := &vmDevices{meshes: o.Meshes, store: o.Store, vms: o.VMs, running: map[string][]vmDevice{}}
	deps := lobby.Deps{Store: o.Store, VMs: o.VMs, VMKey: o.VMKey, Devices: vms}
	if o.Publisher != nil {
		vms.pub = &publication{p: o.Publisher, vms: vms, urls: map[string]string{}}
		deps.Publisher = vms.pub // only when set: a nil *publication would not be a nil interface
	}
	d := &Daemon{vms: vms, lobby: lobby.New(o.HostKey, authorized, deps)}
	for _, m := range o.Meshes {
		dev, err := m.AddDevice(ctx, LobbyDevice)
		if err != nil {
			d.Close()
			return nil, fmt.Errorf("%s: %w", m.Name(), err)
		}
		if dev.Name() != LobbyDevice {
			// Someone else holds the name, so `ssh boxcrate` would not reach this Lobby.
			// Remove leaves the other device alone and deletes only the one we just joined.
			rerr := dev.Remove(ctx)
			d.Close()
			return nil, errors.Join(fmt.Errorf("%s: the Lobby joined as %q, not %q: the name is taken; remove the other device and restart", m.Name(), dev.Name(), LobbyDevice), rerr)
		}
		d.devices = append(d.devices, dev)
		ln, err := dev.Listen("tcp", ":22")
		if err != nil {
			d.Close()
			return nil, fmt.Errorf("%s: listen on %s:22: %w", m.Name(), dev.Name(), err)
		}
		go d.lobby.Serve(ln)
	}
	// Rejoin every VM's Mesh Devices. A VM that fails keeps running without its Private URLs.
	stored, err := o.Store.VMs(ctx)
	if err != nil {
		d.Close()
		return nil, err
	}
	for _, v := range stored {
		if err := vms.Add(ctx, v.Name); err != nil {
			log.Printf("boxcrate: %s: Private URLs are down: %v", v.Name, err)
		}
	}
	republish(ctx, o.Store, vms.pub, stored)
	return d, nil
}

// Close stops the Lobby and its Mesh Devices, keeping their state for the next start.
func (d *Daemon) Close() error {
	err := d.lobby.Close()
	if d.vms.pub != nil {
		err = errors.Join(err, d.vms.pub.close())
	}
	err = errors.Join(err, d.vms.close())
	for _, dev := range d.devices {
		err = errors.Join(err, dev.Close())
	}
	return err
}

// seedKeys adds the config's keys to the store on first start, when the store has none.
// After that the store is the only source: the Owner manages keys with the key command.
func seedKeys(ctx context.Context, st *store.Store, lines []string) error {
	keys, err := st.Keys(ctx)
	if err != nil || len(keys) > 0 {
		return err
	}
	if len(lines) == 0 {
		return errors.New("no Owner keys configured")
	}
	for i, line := range lines {
		k, err := lobby.ParseKey(line)
		if err != nil {
			return fmt.Errorf("owner key %d: %w", i, err)
		}
		if err := st.AddKey(ctx, k); err != nil && !errors.Is(err, store.ErrExists) {
			return err
		}
	}
	return nil
}
