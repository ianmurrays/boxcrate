package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/ianmurrays/boxcrate/internal/config"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/store"
)

// serviceTargetPort is the port on the VM's NetBird Mesh Device that the VM's proxy service
// targets: the plain-HTTP Private URL, which goes to the VM's proxied port. So `share port`
// needs no API call.
const serviceTargetPort = 80

// hasNetBirdMesh reports whether NetBird is one of the enabled Meshes.
func hasNetBirdMesh(ms []mesh.Mesh) bool {
	for _, m := range ms {
		if m.Name() == "netbird" {
			return true
		}
	}
	return false
}

// dropServices deletes the NetBird proxy service of every VM that has one, once NetBird or its
// proxy domain is turned off, and forgets it. Without the API it logs what is left; a failure
// keeps the service's ID, so the next start tries again.
func dropServices(ctx context.Context, st *store.Store, api mesh.ProxyServices, vms []store.VM) {
	for _, v := range vms {
		id, err := st.NetBirdService(ctx, v.Name)
		if err != nil || id == "" {
			continue
		}
		if api == nil {
			log.Printf("boxcrate: %s: NetBird proxy service %s is left: boxcrate needs the NetBird Admin token to delete it", v.Name, id)
			continue
		}
		if err := api.Delete(ctx, id); err != nil && !errors.Is(err, mesh.ErrNoService) {
			log.Printf("boxcrate: %s: delete NetBird proxy service %s: %v", v.Name, id, err)
			continue
		}
		if err := st.SetNetBirdService(ctx, v.Name, ""); err != nil {
			log.Printf("boxcrate: %s: %v", v.Name, err)
		}
	}
}

// hasNetBird reports whether the VM has a running device on the NetBird Mesh.
func hasNetBird(devs []vmDevice) bool {
	for _, v := range devs {
		if v.mesh == "netbird" {
			return true
		}
	}
	return false
}

// ensureService makes the VM's NetBird proxy service target its NetBird device: it creates the
// service if the store has none or NetBird lost it, and re-points it if the device's peer
// changed, as it does when NetBird deletes an ephemeral peer that was offline. SSO follows the
// store: off only for a public VM with NetBird as the Publisher, so a set-private whose API call
// failed, or a change of Publisher, is put right at the next start.
func (d *vmDevices) ensureService(ctx context.Context, name string) error {
	peer, err := d.services.PeerID(ctx, name)
	if err != nil {
		return fmt.Errorf("netbird proxy service: find the peer of %s: %w", name, err)
	}
	public, err := d.store.Public(ctx, name)
	if err != nil {
		return err
	}
	open := public && d.pub != nil && d.pub.p.Name() == config.PublisherNetBird
	want := mesh.ProxyService{Name: name, Domain: name + "." + d.proxyDomain, PeerID: peer, Port: serviceTargetPort, SSO: !open}
	id, err := d.store.NetBirdService(ctx, name)
	if err != nil {
		return err
	}
	if id != "" {
		have, err := d.services.Get(ctx, id)
		if err == nil {
			want.ID = id
			if have == want {
				return nil
			}
			return d.services.Update(ctx, want)
		}
		if !errors.Is(err, mesh.ErrNoService) {
			return fmt.Errorf("netbird proxy service: %w", err)
		}
	}
	if id, err = d.services.Create(ctx, want); err != nil {
		return fmt.Errorf("netbird proxy service: create: %w", err)
	}
	if err := d.store.SetNetBirdService(ctx, name, id); err != nil {
		return errors.Join(err, d.services.Delete(context.WithoutCancel(ctx), id))
	}
	return nil
}

// removeService deletes the VM's NetBird proxy service, if it has one.
func (d *vmDevices) removeService(ctx context.Context, name string) error {
	if d.services == nil {
		return nil
	}
	id, err := d.store.NetBirdService(ctx, name)
	if errors.Is(err, store.ErrNotFound) || err == nil && id == "" {
		return nil
	} else if err != nil {
		return err
	}
	if err := d.services.Delete(ctx, id); err != nil && !errors.Is(err, mesh.ErrNoService) {
		return fmt.Errorf("delete the netbird proxy service of %s: %w", name, err)
	}
	return d.store.SetNetBirdService(ctx, name, "")
}

// httpsURL returns the VM's NetBird HTTPS URL, or "" when its service is not up.
func (d *vmDevices) httpsURL(name string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.services == nil || !d.withService[name] {
		return ""
	}
	return "https://" + name + "." + d.proxyDomain
}
