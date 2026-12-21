package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/ianmurrays/boxcrate/internal/config"
	"github.com/ianmurrays/boxcrate/internal/release"
	"github.com/ianmurrays/boxcrate/internal/setup"
)

func init() {
	subcommands["version"] = func([]string) error { fmt.Println(release.Version); return nil }
	subcommands["upgrade"] = runUpgrade
}

const restartWarning = "This restarts " + setup.DaemonUnit + ": open SSH sessions to the Lobby and VMs drop, and URLs are down for a few seconds. VMs keep running."

func runUpgrade(args []string) error {
	fs := flag.NewFlagSet("upgrade", flag.ExitOnError)
	yes := fs.Bool("y", false, "don't ask before restarting")
	rollback := fs.Bool("rollback", false, "go back to the binary and database from before the last upgrade")
	force := fs.Bool("force", false, "replace a local (dev) build with the latest release")
	path := fs.String("config", config.DefaultPath, "config file")
	fs.Parse(args)

	if os.Geteuid() != 0 {
		return errors.New("upgrade replaces the binary and restarts the daemon: run it as root (sudo boxcrate upgrade)")
	}
	cfg, err := config.Load(*path)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	if unit, err := unitBinary(setup.DaemonUnitPath); err != nil {
		return err
	} else if unit != exe {
		return fmt.Errorf("%s runs %s, not this binary (%s): run %s upgrade instead", setup.DaemonUnit, unit, exe, unit)
	}
	u := &upgrader{exe: exe, db: filepath.Join(cfg.StateDir, "boxcrate.db"), systemctl: systemctl, settle: 5 * time.Second}

	if *rollback {
		if err := u.canRestore(); err != nil {
			return err
		}
		if !*yes && !confirm("Roll back to the binary and database from before the last upgrade? Changes since then are lost. "+restartWarning) {
			return errors.New("cancelled")
		}
		if err := u.restore(); err != nil {
			return err
		}
		fmt.Println("Rolled back.")
		return nil
	}

	if release.Version == "dev" && !*force {
		return errors.New("this boxcrate is a local build (dev); run with --force to replace it with the latest release")
	}
	ctx := context.Background()
	c := &http.Client{Timeout: 5 * time.Minute}
	tag, err := release.Latest(ctx, c)
	if err != nil {
		return err
	}
	// Never an older or the same release: an old signed release must not be installable again.
	if release.Version != "dev" && !release.Newer(tag, release.Version) {
		fmt.Printf("boxcrate %s is the latest release.\n", release.Version)
		return nil
	}
	bin, err := release.Download(ctx, c, tag, runtime.GOARCH)
	if err != nil {
		return err
	}
	if !*yes && !confirm(fmt.Sprintf("Upgrade boxcrate %s to %s? %s", release.Version, tag, restartWarning)) {
		return errors.New("cancelled")
	}
	if err := u.install(bin); err != nil {
		return err
	}
	fmt.Printf("boxcrate %s is running. If something is wrong: sudo boxcrate upgrade --rollback\n", tag)
	return nil
}

// unitBinary returns the program the unit's ExecStart runs.
func unitBinary(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("is boxcrate set up? %w", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(line, "ExecStart="); ok {
			if f := strings.Fields(rest); len(f) > 0 {
				return f[0], nil
			}
		}
	}
	return "", fmt.Errorf("%s has no ExecStart", path)
}

func confirm(question string) bool {
	fmt.Printf("%s\nContinue? [y/N] ", question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.EqualFold(strings.TrimSpace(line), "y")
}

func systemctl(args ...string) error {
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// upgrader swaps the daemon's binary and keeps the previous binary and database as .prev files.
type upgrader struct {
	exe, db   string
	systemctl func(args ...string) error
	settle    time.Duration // how long the daemon must stay up after starting
}

// dbFiles are the database and its WAL files, which must be copied together and only while the daemon is stopped.
func (u *upgrader) dbFiles() []string { return []string{u.db, u.db + "-wal", u.db + "-shm"} }

func (u *upgrader) install(bin []byte) error {
	// A WAL backup from an earlier upgrade must not pair up with this upgrade's database backup.
	if err := u.removePrev(); err != nil {
		return err
	}
	// A running binary can't be written over, but it can be renamed over.
	if err := os.WriteFile(u.exe+".new", bin, 0o755); err != nil {
		return err
	}
	return u.whileStopped(func() error {
		if err := copyFile(u.exe, u.exe+".prev"); err != nil {
			return err
		}
		for _, f := range u.dbFiles() {
			if err := copyIfExists(f, f+".prev"); err != nil {
				return err
			}
		}
		return os.Rename(u.exe+".new", u.exe)
	})
}

// canRestore checks that a full backup exists: restoring a binary without its database would
// leave the old binary on a newer schema, or with no database at all.
func (u *upgrader) canRestore() error {
	for _, f := range []string{u.exe, u.db} {
		if _, err := os.Stat(f + ".prev"); err != nil {
			return fmt.Errorf("nothing to roll back to: %w", err)
		}
	}
	return nil
}

func (u *upgrader) restore() error {
	if err := u.canRestore(); err != nil {
		return err
	}
	return u.whileStopped(func() error {
		for _, f := range u.dbFiles() {
			if err := copyIfExists(f+".prev", f); err != nil {
				return err
			}
			if _, err := os.Stat(f + ".prev"); f != u.db && errors.Is(err, os.ErrNotExist) {
				// A WAL file the backup didn't have belongs to the newer database.
				if err := os.Remove(f); err != nil && !errors.Is(err, os.ErrNotExist) {
					return err
				}
			}
		}
		if err := copyFile(u.exe+".prev", u.exe+".new"); err != nil {
			return err
		}
		if err := os.Rename(u.exe+".new", u.exe); err != nil {
			return err
		}
		// Once restored, the backup is spent: a second rollback would throw away changes made since.
		return u.removePrev()
	})
}

func (u *upgrader) removePrev() error {
	for _, f := range append(u.dbFiles(), u.exe) {
		if err := os.Remove(f + ".prev"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// whileStopped stops the daemon, runs fn, and starts the daemon again even when fn fails, then
// checks that it stays up.
func (u *upgrader) whileStopped(fn func() error) error {
	if err := u.systemctl("stop", setup.DaemonUnit); err != nil {
		return err
	}
	ferr := fn()
	if err := u.systemctl("start", setup.DaemonUnit); err != nil {
		return errors.Join(ferr, err)
	}
	if ferr != nil {
		return ferr
	}
	time.Sleep(u.settle)
	if err := u.systemctl("is-active", "--quiet", setup.DaemonUnit); err != nil {
		return fmt.Errorf("%s did not stay up; see journalctl -u %s, and to go back: sudo boxcrate upgrade --rollback", setup.DaemonUnit, setup.DaemonUnit)
	}
	return nil
}

func copyIfExists(src, dst string) error {
	if err := copyFile(src, dst); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// copyFile copies src to dst with src's mode, through a temporary file so dst is never half written.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst+".tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(dst+".tmp", dst)
}
