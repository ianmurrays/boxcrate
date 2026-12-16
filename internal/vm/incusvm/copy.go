package incusvm

import (
	"context"
	"strings"

	incus "github.com/lxc/incus/v6/client"
	"github.com/lxc/incus/v6/shared/api"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// networkConfig makes DHCP use the NIC's MAC as its client ID. systemd-networkd otherwise derives
// it from /etc/machine-id, so a copy, which boots with its source's machine-id, would get its
// source's lease.
const networkConfig = `version: 2
ethernets:
  primary:
    match: {name: "en*"}
    dhcp4: true
    dhcp-identifier: mac
`

// copyUserData is a copy's cloud-init user-data. A copy has a new cloud-init instance-id, so
// cloud-init runs its per-instance modules again: cc_ssh replaces the SSH host keys, and the
// bootcmd below gives the copy its own machine-id. It leaves out the source's setup script, which
// must not run again, and its users and packages, which are already on the copied disk.
const copyUserData = `#cloud-config
bootcmd:
  - [cloud-init-per, instance, boxcrate-machine-id, sh, -c, "rm -f /etc/machine-id /var/lib/dbus/machine-id && systemd-machine-id-setup"]
`

// Copy makes a copy-on-write copy of src, running or stopped, and starts it.
//
// Incus can't change a stopped VM's disk (no file push or exec without the agent), so the copy's
// identity is reset by cloud-init at its first boot instead: Incus gives it a new MAC and
// instance-id once the volatile keys are gone, the MAC gives it its own DHCP lease, and
// copyUserData gives it new host keys and machine-id.
func (b *Backend) Copy(ctx context.Context, src, dst string) error {
	inst, _, err := b.c.GetInstance(src)
	if api.StatusErrorCheck(err, 404) {
		return vm.ErrNotFound
	}
	if err != nil {
		return err
	}
	// The client sends these verbatim and incusd keeps them, so strip them as `incus copy` does:
	// otherwise the copy keeps its source's MAC and cloud-init instance-id.
	for k := range inst.Config {
		if strings.HasPrefix(k, "volatile.") && k != "volatile.base_image" {
			delete(inst.Config, k)
		}
	}
	inst.Config["cloud-init.user-data"] = copyUserData
	inst.Config["cloud-init.network-config"] = networkConfig // also for sources made before it was set at new
	op, err := b.c.CopyInstance(b.c, *inst, &incus.InstanceCopyArgs{Name: dst, InstanceOnly: true})
	if err != nil {
		return err
	}
	if err := op.Wait(); err != nil { // a RemoteOperation has no WaitContext
		return err
	}
	return b.Start(ctx, dst)
}
