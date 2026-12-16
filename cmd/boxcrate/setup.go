package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/ianmurrays/boxcrate/internal/setup"
)

func init() { subcommands["setup"] = runSetup }

func runSetup(args []string) (err error) {
	fs := flag.NewFlagSet("setup", flag.ExitOnError)
	poolGiB := fs.Int("pool-size", 0, "size of the storage pool in GiB (asked if not given)")
	fs.Parse(args)

	if os.Geteuid() != 0 {
		return errors.New("setup changes the Host: run it as root (sudo boxcrate setup)")
	}
	f, err := setup.Gather()
	if err != nil {
		return err
	}
	// Refuse (no KVM, no free subnet) before asking anything.
	if _, _, err := setup.Plan(f, setup.Options{PoolGiB: 1}); err != nil {
		return err
	}
	in := bufio.NewReader(os.Stdin)
	if !f.Pool && *poolGiB == 0 {
		fmt.Printf("Size of the storage pool %q in GiB, a loop file under /var/lib/incus [100]: ", setup.Pool)
		line, _ := in.ReadString('\n')
		*poolGiB = 100
		if s := strings.TrimSpace(line); s != "" {
			if *poolGiB, err = strconv.Atoi(s); err != nil || *poolGiB < 1 {
				return fmt.Errorf("pool size %q: want a whole number of GiB", s)
			}
		}
	}

	cfg, sec, err := setup.Current()
	if err != nil {
		return err
	}
	oldKey := sec.NetBirdSetupKey
	keys, err := setup.InstallerAuthorizedKeys()
	if err != nil {
		return err
	}
	p := &setup.Prompt{In: in, Out: os.Stdout}
	if fd := int(os.Stdin.Fd()); term.IsTerminal(fd) {
		p.ReadSecret = func() (string, error) { b, err := term.ReadPassword(fd); return string(b), err }
	}
	deps := setup.MeshDeps{NetBird: func(url, token string) setup.NetBirdAPI { return setup.NewNetBird(url, token) }}
	// A setup key exists only in what NetBird returned at creation: say so if it isn't saved.
	defer func() {
		if _, saved, _ := setup.Current(); err != nil && sec.NetBirdSetupKey != "" && sec.NetBirdSetupKey != oldKey && saved.NetBirdSetupKey != sec.NetBirdSetupKey {
			fmt.Println("The NetBird setup key boxcrate created was not saved: delete it in the NetBird dashboard under Setup Keys.")
		}
	}()
	if cfg, sec, err = setup.Configure(context.Background(), p, deps, keys, cfg, sec); err != nil {
		return err
	}

	// Start the subnet search at a random 10.100-199.y, away from the low 10.x ranges that home
	// networks and VPNs tend to use.
	steps, notes, err := setup.Plan(f, setup.Options{PoolGiB: *poolGiB, SubnetStart: 100<<8 + rand.IntN(100<<8), Install: &setup.Install{Config: cfg, Secrets: sec}})
	if err != nil {
		return err
	}
	return setup.Run(steps, notes, in, os.Stdout, setup.Apply)
}
