package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"slices"
	"sync"

	"github.com/ianmurrays/boxcrate/internal/lobby"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/proxy"
	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

// vmDevices runs every VM's Mesh Devices, each serving the VM's proxy. It implements lobby.Devices.
type vmDevices struct {
	meshes []mesh.Mesh // every enabled Mesh
	store  *store.Store
	vms    vm.Backend
	pub    *publication // nil without a Publisher

	services    mesh.ProxyServices // nil without the NetBird API
	proxyDomain string             // "" when VMs get no NetBird proxy service

	mu          sync.Mutex
	up          []mesh.Mesh            // the Meshes the Lobby has joined
	running     map[string][]vmDevice  // by VM name
	withService map[string]bool        // VMs whose NetBird proxy service targets their device
	locks       map[string]*sync.Mutex // by VM name; see Lock
}

// Lock holds the VM against every other change to it until unlock is called.
// shortcut: a lock stays in the map after its VM is removed; a few bytes per name ever used.
func (d *vmDevices) Lock(name string) (unlock func()) {
	l := d.lock(name)
	l.Lock()
	return l.Unlock
}

// tryLock is Lock, but gives up at once when the VM is held.
func (d *vmDevices) tryLock(name string) (unlock func(), ok bool) {
	l := d.lock(name)
	return l.Unlock, l.TryLock()
}

func (d *vmDevices) lock(name string) *sync.Mutex {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.locks == nil {
		d.locks = map[string]*sync.Mutex{}
	}
	l := d.locks[name]
	if l == nil {
		l = &sync.Mutex{}
		d.locks[name] = l
	}
	return l
}

type vmDevice struct {
	mesh string
	dev  mesh.Device
	srv  *http.Server
}

// handler is the VM's proxy, behind its Private URLs and, wrapped, its Public URL.
func (d *vmDevices) handler(name string) http.Handler {
	return proxy.New(name,
		func(ctx context.Context) (int, error) { return d.store.Port(ctx, name) },
		func(ctx context.Context, port int) (net.Conn, error) { return d.vms.Dial(ctx, name, port) })
}

// devices returns the VM's running Mesh Devices, by Mesh name.
func (d *vmDevices) devices(name string) map[string]mesh.Device {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[string]mesh.Device{}
	for _, v := range d.running[name] {
		out[v.mesh] = v.dev
	}
	return out
}

// upMeshes returns the Meshes the Lobby has joined.
func (d *vmDevices) upMeshes() []mesh.Mesh {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.up)
}

// Add joins the VM's device on every Mesh that is up. A Mesh that is down gets no device and
// no name check until the daemon's retry reaches it.
func (d *vmDevices) Add(ctx context.Context, name string) error {
	var added []vmDevice
	for _, m := range d.upMeshes() {
		v, err := d.join(ctx, m, name)
		if err != nil {
			for _, a := range added {
				err = errors.Join(err, a.remove(context.WithoutCancel(ctx)))
			}
			return err
		}
		added = append(added, v)
	}
	service := d.proxyDomain != "" && hasNetBird(added)
	if service {
		if err := d.ensureService(ctx, name); err != nil {
			for _, a := range added {
				err = errors.Join(err, a.remove(context.WithoutCancel(ctx)))
			}
			return err
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.running[name] = added
	d.withService[name] = service
	return nil
}

// rejoin joins the VM's missing devices on the Meshes that are up, at start and on every retry. A
// Mesh that fails is logged, and the VM keeps its URLs on the others. The caller holds the VM's Lock.
func (d *vmDevices) rejoin(ctx context.Context, name string) error {
	d.mu.Lock()
	devs, service := slices.Clone(d.running[name]), d.withService[name]
	d.mu.Unlock()
	var failed error
	for _, m := range d.upMeshes() {
		if slices.ContainsFunc(devs, func(v vmDevice) bool { return v.mesh == m.Name() }) {
			continue
		}
		v, err := d.join(ctx, m, name)
		if err != nil {
			log.Printf("boxcrate: %s: Private URL on %s is down: %v", name, m.Name(), err)
			failed = errors.Join(failed, err)
			continue
		}
		devs = append(devs, v)
	}
	if !service && d.proxyDomain != "" && hasNetBird(devs) {
		if err := d.ensureService(ctx, name); err != nil {
			log.Printf("boxcrate: %s: NetBird HTTPS URL is down: %v", name, err)
			failed = errors.Join(failed, err)
		} else {
			service = true
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.running[name] = devs
	d.withService[name] = service
	return failed
}

// join joins the VM's device on m and serves its proxy there. If m gives the device another
// name, because the name is taken there, join removes it and fails.
func (d *vmDevices) join(ctx context.Context, m mesh.Mesh, name string) (vmDevice, error) {
	dev, err := m.AddDevice(ctx, name)
	if err != nil {
		return vmDevice{}, fmt.Errorf("%s: %w", m.Name(), err)
	}
	v := vmDevice{mesh: m.Name(), dev: dev}
	if dev.Name() != name {
		return vmDevice{}, errors.Join(fmt.Errorf("the name %q is taken on %s (the device joined as %q); pick another name", name, m.Name(), dev.Name()), v.remove(context.WithoutCancel(ctx)))
	}
	ln, err := dev.ListenHTTPS()
	if err != nil {
		return vmDevice{}, errors.Join(fmt.Errorf("%s: listen on %s: %w", m.Name(), dev.FQDN(), err), v.remove(context.WithoutCancel(ctx)))
	}
	v.srv = &http.Server{Handler: d.handler(name)}
	go v.srv.Serve(ln)
	return v, nil
}

func (d *vmDevices) Remove(ctx context.Context, name string) error {
	d.mu.Lock()
	devs := d.running[name]
	delete(d.running, name)
	delete(d.withService, name)
	d.mu.Unlock()
	var err error
	if d.pub != nil {
		err = d.pub.Unpublish(ctx, name)
	}
	err = errors.Join(err, d.removeService(ctx, name))
	for _, v := range devs {
		err = errors.Join(err, v.remove(ctx))
	}
	return err
}

// URLs returns one Private URL per enabled Mesh. A Mesh without a running device for the VM is
// marked down, with no URL.
func (d *vmDevices) URLs(name string) []lobby.PrivateURL {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []lobby.PrivateURL{}
	for _, m := range d.meshes {
		u := lobby.PrivateURL{Mesh: m.Name()}
		for _, v := range d.running[name] {
			if v.mesh == m.Name() {
				u.URL, u.Up = v.dev.URL(), true
			}
		}
		out = append(out, u)
	}
	return out
}

// close stops every VM's devices and keeps their state, so the next start rejoins them.
func (d *vmDevices) close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	for _, devs := range d.running {
		for _, v := range devs {
			if v.srv != nil {
				v.srv.Close()
			}
			err = errors.Join(err, v.dev.Close())
		}
	}
	d.running = map[string][]vmDevice{}
	d.withService = map[string]bool{}
	return err
}

func (v vmDevice) remove(ctx context.Context) error {
	if v.srv != nil {
		v.srv.Close()
	}
	return v.dev.Remove(ctx)
}
