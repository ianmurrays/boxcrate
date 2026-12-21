package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/ianmurrays/boxcrate/internal/proxy"
	"github.com/ianmurrays/boxcrate/internal/publish"
	"github.com/ianmurrays/boxcrate/internal/store"
)

// publication publishes VMs through the install's Publisher. It implements lobby.Publisher.
// Visibility is the store's; this holds only what is published in this run of the daemon.
type publication struct {
	p   publish.Publisher
	vms *vmDevices

	mu   sync.Mutex
	urls map[string]string // Public URLs, by VM
}

func (p *publication) Publish(ctx context.Context, vm string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if u, ok := p.urls[vm]; ok {
		return u, nil
	}
	u, err := p.p.Publish(ctx, vm, p.vms.devices(vm), proxy.Public(p.vms.handler(vm)))
	if err != nil {
		return "", fmt.Errorf("%s: %w", p.p.Name(), err)
	}
	p.urls[vm] = u
	return u, nil
}

func (p *publication) Unpublish(ctx context.Context, vm string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.urls, vm)
	if err := p.p.Unpublish(ctx, vm); err != nil {
		// With NetBird as the Publisher its service may still be open: have the retry close it.
		p.vms.mu.Lock()
		p.vms.withService[vm] = false
		p.vms.mu.Unlock()
		return fmt.Errorf("%s: %w", p.p.Name(), err)
	}
	return nil
}

func (p *publication) PublicURL(vm string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.urls[vm]
}

// close takes every VM off the internet and keeps their stored visibility, so the next start
// publishes them again.
func (p *publication) close() error {
	p.mu.Lock()
	vms := make([]string, 0, len(p.urls))
	for vm := range p.urls {
		vms = append(vms, vm)
	}
	p.mu.Unlock()
	var err error
	for _, vm := range vms {
		err = errors.Join(err, p.Unpublish(context.Background(), vm))
	}
	return err
}

// republish publishes the VM if the store says it is public and it isn't published yet. A failure
// is logged and leaves the VM's Private URLs up.
func republish(ctx context.Context, st *store.Store, pub *publication, vm string) error {
	public, err := st.Public(ctx, vm)
	if err != nil || !public {
		return err
	}
	if pub == nil {
		log.Printf("boxcrate: %s is public but the install has no Publisher; its Public URL is down", vm)
		return nil
	}
	if _, err := pub.Publish(ctx, vm); err != nil {
		log.Printf("boxcrate: %s: Public URL is down: %v", vm, err)
		return err
	}
	return nil
}
