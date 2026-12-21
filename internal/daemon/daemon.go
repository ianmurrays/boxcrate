// Package daemon wires the store, the VM backend and the Meshes into a running Lobby.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/lobby"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/publish"
	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

// LobbyDevice is the name of the Lobby's Mesh Device on every Mesh.
const LobbyDevice = lobby.Name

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
	// LatestVersion returns the newest release's tag, or "" when unknown. Nil means unknown.
	LatestVersion func() string
	// NetBirdProxy, when set with NetBirdProxyDomain and a NetBird Mesh, gives every VM an HTTPS
	// URL as a NetBird proxy service at <vm>.<NetBirdProxyDomain>, behind NetBird SSO. Set without
	// them, it deletes the services VMs got before NetBird or its proxy domain was turned off.
	NetBirdProxy       mesh.ProxyServices
	NetBirdProxyDomain string // such as "prx.example.com"
	// RetryAfter is the time between tries to bring up what is down; 0 means a minute.
	RetryAfter time.Duration
}

// Daemon is a running boxcrate.
type Daemon struct {
	lobby   *lobby.Server
	devices []mesh.Device
	vms     *vmDevices
	store   *store.Store

	stopRetry context.CancelFunc // nil until Start has finished
	retrying  sync.WaitGroup
}

// Start joins the Lobby's Mesh Device on every Mesh and serves the Lobby on its port 22. It
// starts when at least one Mesh works, and keeps trying whatever failed: see retry.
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
	vms := &vmDevices{meshes: o.Meshes, services: o.NetBirdProxy, store: o.Store, vms: o.VMs, running: map[string][]vmDevice{}, withService: map[string]bool{}}
	if o.NetBirdProxy != nil && o.NetBirdProxyDomain != "" && hasNetBirdMesh(o.Meshes) {
		vms.proxyDomain = o.NetBirdProxyDomain
	}
	deps := lobby.Deps{Store: o.Store, VMs: o.VMs, VMKey: o.VMKey, Devices: vms, HTTPSURL: vms.httpsURL, LatestVersion: o.LatestVersion}
	if o.Publisher != nil {
		vms.pub = &publication{p: o.Publisher, vms: vms, urls: map[string]string{}}
		deps.Publisher = vms.pub // only when set: a nil *publication would not be a nil interface
	}
	d := &Daemon{vms: vms, store: o.Store, lobby: lobby.New(o.HostKey, authorized, deps)}
	// Each Mesh that fails is logged and skipped, so one outage doesn't take down the others.
	var failed error
	var lns []net.Listener
	for _, m := range o.Meshes {
		ln, err := d.joinLobby(ctx, m)
		if err != nil {
			err = fmt.Errorf("%s: %w", m.Name(), err)
			log.Printf("boxcrate: %v; its URLs are down; will retry", err)
			failed = errors.Join(failed, err)
			continue
		}
		vms.up = append(vms.up, m)
		lns = append(lns, ln)
	}
	if len(vms.up) == 0 {
		d.Close()
		return nil, fmt.Errorf("no Mesh works: %w", failed)
	}
	// Read the VMs before the Lobby serves, so a VM made from then on is new's to join.
	stored, err := o.Store.VMs(ctx)
	if err != nil {
		d.Close()
		return nil, err
	}
	for _, ln := range lns {
		go d.lobby.Serve(ln)
	}
	// Rejoin every VM's Mesh Devices, each under its lock, so a command on the VM waits for it.
	// A VM that fails keeps running without its Private URLs until a retry succeeds.
	for _, v := range stored {
		unlock := vms.Lock(v.Name)
		d.rejoin(ctx, v.Name)
		unlock()
	}
	if o.RetryAfter == 0 {
		o.RetryAfter = time.Minute
	}
	rctx, cancel := context.WithCancel(ctx)
	d.stopRetry = cancel
	d.retrying.Go(func() { d.retry(rctx, o.RetryAfter) })
	return d, nil
}

// rejoin brings up what is missing of the VM's devices and URLs, unless the VM is gone. The caller
// holds the VM's Lock.
func (d *Daemon) rejoin(ctx context.Context, name string) error {
	if _, err := d.store.VM(ctx, name); errors.Is(err, store.ErrNotFound) {
		return nil // removed since the list was read
	} else if err != nil {
		return err
	}
	// NetBird or its proxy domain was turned off: delete the service the VM got before.
	var serviceErr error
	if d.vms.proxyDomain == "" && (d.vms.services != nil || d.stopRetry == nil) {
		if serviceErr = d.vms.removeService(ctx, name); serviceErr != nil {
			log.Printf("boxcrate: %v", serviceErr)
		}
	}
	// A VM in the store but not in the backend is half removed, or new has yet to create it.
	if _, err := d.vms.vms.State(ctx, name); errors.Is(err, vm.ErrNotFound) {
		return serviceErr
	}
	err := errors.Join(serviceErr, d.vms.rejoin(ctx, name))
	if d.vms.pub == nil && d.stopRetry != nil {
		return err // no Publisher, which Start has logged
	}
	return errors.Join(err, republish(ctx, d.store, d.vms.pub, name))
}

// retry tries again, until ctx ends, to join the Meshes that are down and to bring up what is
// missing of every VM. It waits after between passes, and twice as long after each failed pass, up
// to 15 times after. A pass with nothing missing only reads the
// store and the VMs' states.
func (d *Daemon) retry(ctx context.Context, after time.Duration) {
	for wait := after; ; {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if err := d.retryOnce(ctx); err != nil {
			wait = min(2*wait, 15*after)
		} else {
			wait = after
		}
	}
}

func (d *Daemon) retryOnce(ctx context.Context) error {
	var failed error
	up := d.vms.upMeshes()
	for _, m := range d.vms.meshes {
		if slices.ContainsFunc(up, func(u mesh.Mesh) bool { return u.Name() == m.Name() }) {
			continue
		}
		ln, err := d.joinLobby(ctx, m)
		if err != nil {
			log.Printf("boxcrate: %s: %v; its URLs are still down", m.Name(), err)
			failed = errors.Join(failed, err)
			continue
		}
		d.vms.mu.Lock()
		d.vms.up = append(d.vms.up, m)
		d.vms.mu.Unlock()
		go d.lobby.Serve(ln)
		log.Printf("boxcrate: %s: the Lobby is up", m.Name())
	}
	stored, err := d.store.VMs(ctx)
	if err != nil {
		return errors.Join(failed, err)
	}
	for _, v := range stored {
		// Skip a VM that a command holds, such as a long new: the next pass gets to it.
		if unlock, ok := d.vms.tryLock(v.Name); ok {
			failed = errors.Join(failed, d.rejoin(ctx, v.Name))
			unlock()
		}
	}
	return failed
}

// joinLobby joins the Lobby's Mesh Device on m and listens on its port 22.
func (d *Daemon) joinLobby(ctx context.Context, m mesh.Mesh) (net.Listener, error) {
	dev, err := m.AddDevice(ctx, LobbyDevice)
	if err != nil {
		return nil, err
	}
	if dev.Name() != LobbyDevice {
		// Someone else holds the name, so `ssh boxcrate` would not reach this Lobby.
		// Remove leaves the other device alone and deletes only the one we just joined.
		return nil, errors.Join(fmt.Errorf("the Lobby joined as %q, not %q: the name is taken; remove the other device", dev.Name(), LobbyDevice), dev.Remove(ctx))
	}
	ln, err := dev.Listen("tcp", ":22")
	if err != nil {
		return nil, errors.Join(fmt.Errorf("listen on %s:22: %w", dev.Name(), err), dev.Close())
	}
	d.devices = append(d.devices, dev)
	return ln, nil
}

// Close stops the Lobby and its Mesh Devices, keeping their state for the next start.
func (d *Daemon) Close() error {
	if d.stopRetry != nil {
		d.stopRetry()
		d.retrying.Wait()
	}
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
