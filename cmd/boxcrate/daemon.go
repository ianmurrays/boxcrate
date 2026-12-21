package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/ianmurrays/boxcrate/internal/config"
	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/mesh/netbird"
	"github.com/ianmurrays/boxcrate/internal/mesh/tailscale"
	"github.com/ianmurrays/boxcrate/internal/publish"
	"github.com/ianmurrays/boxcrate/internal/release"
	"github.com/ianmurrays/boxcrate/internal/store"
	"github.com/ianmurrays/boxcrate/internal/vm/incusvm"
)

func init() { subcommands["daemon"] = runDaemon }

func runDaemon(args []string) error {
	fs := flag.NewFlagSet("daemon", flag.ExitOnError)
	path := fs.String("config", config.DefaultPath, "config file")
	fs.Parse(args)

	cfg, err := config.Load(*path)
	if err != nil {
		return err
	}
	secrets, err := cfg.LoadSecrets()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return err
	}
	hostKey, err := daemon.LoadOrCreateHostKey(filepath.Join(cfg.StateDir, "lobby_host_key"))
	if err != nil {
		return err
	}
	st, err := store.Open(filepath.Join(cfg.StateDir, "boxcrate.db"))
	if err != nil {
		return err
	}
	defer st.Close()
	vmKey, err := daemon.LoadOrCreateHostKey(filepath.Join(cfg.StateDir, "vm_client_key"))
	if err != nil {
		return err
	}
	vms, err := incusvm.Connect()
	if err != nil {
		return err
	}
	vms.SSHKey = vmKey

	var meshes []mesh.Mesh
	if cfg.Tailscale.Enabled {
		if secrets.TailscaleOAuthClientSecret == "" {
			return errors.New("tailscale is enabled but tailscale_oauth_client_secret is empty")
		}
		meshes = append(meshes, &tailscale.Mesh{StateDir: cfg.StateDir, ClientSecret: secrets.TailscaleOAuthClientSecret, Tag: cfg.Tailscale.Tag})
	}
	if cfg.NetBird.Enabled {
		if secrets.NetBirdSetupKey == "" || secrets.NetBirdAdminToken == "" {
			return errors.New("netbird is enabled but netbird_setup_key or netbird_admin_token is empty")
		}
		meshes = append(meshes, &netbird.Mesh{StateDir: cfg.StateDir, ManagementURL: cfg.NetBird.ManagementURL, SetupKey: secrets.NetBirdSetupKey, PreSharedKey: secrets.NetBirdPreSharedKey, AdminToken: secrets.NetBirdAdminToken})
	}

	// With NetBird or its proxy domain off, the API still deletes the services VMs got before.
	var proxy mesh.ProxyServices
	var proxyDomain string
	if secrets.NetBirdAdminToken != "" {
		proxy = netbird.NewServices(cfg.NetBird.ManagementURL, secrets.NetBirdAdminToken)
	}
	if cfg.NetBird.Enabled {
		proxyDomain = cfg.NetBird.ProxyDomain
	}
	var pub publish.Publisher
	switch cfg.Publisher {
	case config.PublisherFunnel:
		pub = publish.NewFunnel()
	case config.PublisherNetBird:
		pub = publish.NewNetBird(proxy, st.NetBirdService)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var latest atomic.Value // string
	latest.Store("")
	if cfg.UpdateCheckOn() && release.Version != "dev" {
		go checkLatest(ctx, &latest)
	}
	// Before Start: once the Lobby serves, a new VM's state may exist before the store has it.
	pruneState(ctx, cfg.StateDir, st)
	d, err := daemon.Start(ctx, daemon.Options{Store: st, VMs: vms, Meshes: meshes, OwnerKeys: cfg.OwnerKeys, HostKey: hostKey, VMKey: vmKey, Publisher: pub, LatestVersion: func() string { return latest.Load().(string) }, NetBirdProxy: proxy, NetBirdProxyDomain: proxyDomain})
	if err != nil {
		return err
	}
	log.Printf("boxcrate: Lobby is up")
	<-ctx.Done()
	return d.Close()
}

// checkLatest stores the latest release's tag in latest now and every 6 hours. A failure is
// only logged and keeps the last tag it found.
func checkLatest(ctx context.Context, latest *atomic.Value) {
	c := &http.Client{Timeout: 30 * time.Second}
	for {
		if tag, err := release.Latest(ctx, c); err != nil {
			log.Printf("boxcrate: check for a new release: %v", err)
		} else {
			latest.Store(tag)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(6 * time.Hour):
		}
	}
}

// pruneState deletes the Mesh state of devices whose VM is gone, such as one removed while its
// Mesh was down or turned off. A failure is only logged.
func pruneState(ctx context.Context, dir string, st *store.Store) {
	vms, err := st.VMs(ctx)
	if err != nil {
		log.Printf("boxcrate: prune Mesh state: %v", err)
		return
	}
	keep := map[string]bool{daemon.LobbyDevice: true}
	for _, v := range vms {
		keep[v.Name] = true
	}
	kept := func(name string) bool { return keep[name] }
	if err := errors.Join(tailscale.PruneState(dir, kept), netbird.PruneState(dir, kept)); err != nil {
		log.Printf("boxcrate: prune Mesh state: %v", err)
	}
}
