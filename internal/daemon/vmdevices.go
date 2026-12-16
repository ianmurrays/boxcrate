package daemon

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"

	"github.com/ianmurrays/boxcrate/internal/lobby"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/proxy"
	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

// vmDevices runs every VM's Mesh Devices, each serving the VM's proxy. It implements lobby.Devices.
type vmDevices struct {
	meshes []mesh.Mesh
	store  *store.Store
	vms    vm.Backend
	pub    *publication // nil without a Publisher

	mu      sync.Mutex
	running map[string][]vmDevice // by VM name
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

func (d *vmDevices) Add(ctx context.Context, name string) error {
	h := d.handler(name)
	var added []vmDevice
	fail := func(err error) error {
		for _, a := range added {
			err = errors.Join(err, a.remove(context.WithoutCancel(ctx)))
		}
		return err
	}
	for _, m := range d.meshes {
		dev, err := m.AddDevice(ctx, name)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", m.Name(), err))
		}
		added = append(added, vmDevice{mesh: m.Name(), dev: dev})
		if dev.Name() != name {
			return fail(fmt.Errorf("the name %q is taken on %s (the device joined as %q); pick another name", name, m.Name(), dev.Name()))
		}
		ln, err := dev.ListenHTTPS()
		if err != nil {
			return fail(fmt.Errorf("%s: listen on %s: %w", m.Name(), dev.FQDN(), err))
		}
		srv := &http.Server{Handler: h}
		added[len(added)-1].srv = srv
		go srv.Serve(ln)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.running[name] = added
	return nil
}

func (d *vmDevices) Remove(ctx context.Context, name string) error {
	d.mu.Lock()
	devs := d.running[name]
	delete(d.running, name)
	d.mu.Unlock()
	var err error
	if d.pub != nil {
		err = d.pub.Unpublish(ctx, name)
	}
	for _, v := range devs {
		err = errors.Join(err, v.remove(ctx))
	}
	return err
}

func (d *vmDevices) URLs(name string) []lobby.PrivateURL {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []lobby.PrivateURL{}
	for _, v := range d.running[name] {
		out = append(out, lobby.PrivateURL{Mesh: v.mesh, URL: "https://" + v.dev.FQDN()})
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
	return err
}

func (v vmDevice) remove(ctx context.Context) error {
	if v.srv != nil {
		v.srv.Close()
	}
	return v.dev.Remove(ctx)
}
