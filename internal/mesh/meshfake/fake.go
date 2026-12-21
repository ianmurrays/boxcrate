// Package meshfake is an in-memory mesh.Mesh for tests: each listener is a loopback TCP listener.
package meshfake

import (
	"context"
	"fmt"
	"net"
	"sort"
	"sync"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// Mesh records its devices and hands out loopback listeners.
type Mesh struct {
	name    string
	mu      sync.Mutex
	devices map[string]*Device
	taken   map[string]bool
	cert    certOnce
	plain   bool
	// Fail, when set, makes AddDevice fail with it, as a Mesh that is down does.
	Fail error
	held map[string]hold
}

type hold struct{ reached, release chan struct{} }

// Hold makes the next AddDevice for name wait until release is called, as a slow join does.
// reached is closed when that AddDevice starts waiting.
func (m *Mesh) Hold(name string) (reached <-chan struct{}, release func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := hold{make(chan struct{}), make(chan struct{})}
	if m.held == nil {
		m.held = map[string]hold{}
	}
	m.held[name] = h
	return h.reached, func() { close(h.release) }
}

func New(name string) *Mesh {
	return &Mesh{name: name, devices: map[string]*Device{}, taken: map[string]bool{}}
}

// NewPlain is a Mesh without trusted certificates, as NetBird is: its devices serve plain HTTP
// on port 80.
func NewPlain(name string) *Mesh {
	m := New(name)
	m.plain = true
	return m
}

// Taken marks a name as held by someone else, so a device asking for it gets "<name>-1",
// as Tailscale does.
func (m *Mesh) Taken(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.taken[name] = true
}

// Recover makes the Mesh work again, with every name free, while a daemon is running.
func (m *Mesh) Recover() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Fail = nil
	clear(m.taken)
}

func (m *Mesh) Name() string { return m.name }

func (m *Mesh) AddDevice(_ context.Context, name string) (mesh.Device, error) {
	m.mu.Lock()
	if h, ok := m.held[name]; ok {
		delete(m.held, name)
		m.mu.Unlock()
		close(h.reached)
		<-h.release
		m.mu.Lock()
	}
	defer m.mu.Unlock()
	if m.Fail != nil {
		return nil, m.Fail
	}
	if m.taken[name] {
		name += "-1"
	}
	if _, ok := m.devices[name]; ok {
		return nil, fmt.Errorf("%s: device %q already exists", m.name, name)
	}
	d := &Device{m: m, name: name, listeners: map[string]net.Listener{}}
	m.devices[name] = d
	return d, nil
}

// Devices returns the names of the devices currently on the Mesh.
func (m *Mesh) Devices() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for n := range m.devices {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Addr returns the real address of the listener a device opened on addr, such as ":22".
func (m *Mesh) Addr(device, addr string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.devices[device]
	if !ok {
		return ""
	}
	ln, ok := d.listeners[addr]
	if !ok {
		return ""
	}
	return ln.Addr().String()
}

// Device is a fake Mesh Device.
type Device struct {
	m         *Mesh
	name      string
	listeners map[string]net.Listener // guarded by m.mu
	https     *mesh.ConnListener      // guarded by m.mu
	funnel    *mesh.ConnListener      // guarded by m.mu; see funnel.go
}

func (d *Device) Name() string { return d.name }

func (d *Device) FQDN() string { return d.name + "." + d.m.name + ".test" }

func (d *Device) URL() string {
	if d.m.plain {
		return "http://" + d.FQDN()
	}
	return "https://" + d.FQDN()
}

func (d *Device) Listen(network, addr string) (net.Listener, error) {
	ln, err := net.Listen(network, "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	d.m.mu.Lock()
	defer d.m.mu.Unlock()
	d.listeners[addr] = ln
	return ln, nil
}

func (d *Device) Close() error {
	d.m.mu.Lock()
	defer d.m.mu.Unlock()
	for _, ln := range d.listeners {
		ln.Close()
	}
	if d.https != nil {
		d.https.Close()
	}
	if d.funnel != nil {
		d.funnel.Close()
	}
	delete(d.m.devices, d.name)
	return nil
}

func (d *Device) Remove(context.Context) error { return d.Close() }
