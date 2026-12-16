package setup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ianmurrays/boxcrate/internal/config"
)

// The functions below touch the real Host. They are checked only by hand on the Host (see
// internal/e2e/realhost_test.go).

func output(name string, args ...string) (string, error) {
	var errb bytes.Buffer
	c := exec.Command(name, args...)
	c.Stderr = &errb
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return string(out), nil
}

func installed(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// Gather reads the Host's facts. It changes nothing.
func Gather() (Facts, error) {
	f := Facts{Files: map[string]string{}, Enabled: map[string]bool{}, Active: map[string]bool{}}
	_, err := os.Stat("/dev/kvm")
	f.KVM = err == nil
	_, err = os.Stat(config.DefaultPath)
	f.Config = err == nil

	if f.Incus = installed("incus"); f.Incus {
		_, err := output("incus", "query", "/1.0/storage-pools/"+Pool)
		f.Pool = err == nil
		_, err = output("incus", "query", "/1.0/networks/"+Bridge)
		f.Bridge = err == nil
		if out, err := output("incus", "query", "/1.0/profiles/default"); err == nil {
			var p struct{ Devices map[string]map[string]string }
			if err := json.Unmarshal([]byte(out), &p); err != nil {
				return f, fmt.Errorf("incus profile default: %w", err)
			}
			f.Profile = p.Devices
		}
	}

	routes, err := output("ip", "-j", "-4", "route", "show", "table", "all")
	if err != nil {
		return f, err
	}
	if f.Used, err = parseRoutes(routes); err != nil {
		return f, err
	}
	if f.Uplink, err = uplink(routes); err != nil {
		return f, err
	}

	if f.Docker = installed("docker"); f.Docker {
		ids, err := output("docker", "network", "ls", "-q")
		if err != nil {
			return f, err
		}
		subnets, err := output("docker", append([]string{"network", "inspect", "-f", "{{range .IPAM.Config}}{{println .Subnet}}{{end}}"}, strings.Fields(ids)...)...)
		if err != nil {
			return f, err
		}
		f.Used = append(f.Used, parseDockerSubnets(subnets)...)
	}

	if f.UFW = installed("ufw"); f.UFW {
		if f.UFWAdded, err = output("ufw", "show", "added"); err != nil {
			return f, err
		}
		status, err := output("ufw", "status")
		if err != nil {
			return f, err
		}
		f.UFWInactive = strings.Contains(status, "Status: inactive")
	}

	for _, path := range []string{DockerUserUnitPath, DaemonUnitPath} {
		b, _ := os.ReadFile(path)
		f.Files[path] = string(b)
		unit := filepath.Base(path)
		// Both commands exit non-zero for "disabled" or "inactive"; the printed word is what counts.
		enabled, _ := exec.Command("systemctl", "is-enabled", unit).Output()
		active, _ := exec.Command("systemctl", "is-active", unit).Output()
		f.Enabled[unit] = strings.TrimSpace(string(enabled)) == "enabled"
		f.Active[unit] = strings.TrimSpace(string(active)) == "active"
	}

	exe, err := os.Executable()
	if err != nil {
		return f, err
	}
	f.Binary, err = filepath.EvalSymlinks(exe)
	return f, err
}

// Apply makes one step on the Host: it writes the files, then runs the commands in order.
func Apply(s Step) error {
	for _, file := range s.Files {
		if err := os.MkdirAll(filepath.Dir(file.Path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file.Path, []byte(file.Content), 0o644); err != nil {
			return err
		}
	}
	for _, c := range s.Commands {
		x := exec.Command(c.Args[0], c.Args[1:]...)
		x.Stdin, x.Stdout, x.Stderr = strings.NewReader(c.Stdin), os.Stdout, os.Stderr
		if err := x.Run(); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(c.Args, " "), err)
		}
	}
	return nil
}
