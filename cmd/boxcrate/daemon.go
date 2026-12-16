package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/ianmurrays/boxcrate/internal/config"
	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/mesh"
	"github.com/ianmurrays/boxcrate/internal/mesh/netbird"
	"github.com/ianmurrays/boxcrate/internal/mesh/tailscale"
	"github.com/ianmurrays/boxcrate/internal/publish"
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

	var proxy mesh.ProxyServices
	if cfg.NetBird.Enabled && cfg.NetBird.ProxyDomain != "" {
		proxy = netbird.NewServices(cfg.NetBird.ManagementURL, secrets.NetBirdAdminToken)
	}
	var pub publish.Publisher
	switch cfg.Publisher {
	case "tailscale-funnel":
		pub = publish.NewFunnel()
	case publish.NetBirdName:
		pub = publish.NewNetBird(proxy, st.NetBirdService)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	d, err := daemon.Start(ctx, daemon.Options{Store: st, VMs: vms, Meshes: meshes, OwnerKeys: cfg.OwnerKeys, HostKey: hostKey, VMKey: vmKey, Publisher: pub, NetBirdProxy: proxy, NetBirdProxyDomain: cfg.NetBird.ProxyDomain})
	if err != nil {
		return err
	}
	log.Printf("boxcrate: Lobby is up")
	<-ctx.Done()
	return d.Close()
}
