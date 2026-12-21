---
name: boxcrate
description: Drive a boxcrate install over SSH to create, use, copy, share and remove sandboxed VMs. Use when the task mentions boxcrate, `ssh boxcrate`, or needs a throwaway VM, a sandbox to run code in, or a URL for a service running in a VM.
---

# boxcrate

boxcrate hands out sandboxed VMs over SSH and gives each VM URLs for the service running in it. One install serves one person, the **Owner**; you act for them. Everything goes through two SSH destinations:

- `ssh boxcrate@boxcrate <command> --json` runs a command in the **Lobby**, the install's control endpoint.
- `ssh <vm>@boxcrate [command]` runs a shell or a command in that VM, as `ubuntu` with passwordless sudo.

Write the Lobby as `boxcrate@boxcrate`, never bare `ssh boxcrate`: bare SSH sends the local user name, and a VM named after that user takes the connection instead of the Lobby.

`<vm>` must name a VM that exists. Any other user name, such as a typo or a VM already removed, reaches the Lobby, which runs a command named like a Lobby command there: `ssh typo@boxcrate rm build` deletes the VM `build`. Take VM names from the output of `new` or `ls --json`.

`boxcrate` is the host name on Tailscale. On NetBird it is `boxcrate.netbird.cloud`, or `boxcrate.` followed by the Owner's own NetBird domain: write `boxcrate@boxcrate.netbird.cloud` and `<vm>@boxcrate.netbird.cloud` there. The examples below use the Tailscale name; on NetBird, run them, and the check below, with the NetBird name. The `ssh` field in the Lobby's JSON always says `<vm>@boxcrate`, whatever the Mesh.

## Check the install first

Before any other command, run:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=10 boxcrate@boxcrate help --json
```

JSON output means the install works. Any other result: stop, tell the Owner which case it is and what fixes it, and wait for them. Setup needs root and the Owner's answers, so it is theirs to run.

| SSH says | Cause | Tell the Owner |
|---|---|---|
| `Could not resolve hostname boxcrate` | No install yet, this device is not on the install's Mesh, or the install has another host name. | Set up a Host, a Linux machine with KVM, with `sudo boxcrate setup`; or join this device to the Mesh; or give the host name. |
| `Host key verification failed.` | This device has never connected to the Lobby under this host name, so SSH has no key to check it against. | Connect once by hand with `ssh boxcrate@boxcrate help` and accept the Lobby's host key. If SSH also printed `REMOTE HOST IDENTIFICATION HAS CHANGED`, the Lobby's key changed: confirm the Host was reinstalled, then remove the old key with `ssh-keygen -R boxcrate`. |
| `Connection timed out` or `Connection refused` | The Host is off, the boxcrate daemon is not running, or the Mesh can't reach the Lobby: no Mesh policy lets this device in, or, on NetBird, the pre-shared key differs. | Start the Host, check `systemctl status boxcrate` on it, or fix the Mesh policy as the Troubleshooting section of boxcrate's README says. |
| `Permission denied (publickey)` | This device's SSH key is not one of the Owner's keys. | From a device that already has access, run `ssh boxcrate@boxcrate key add` with this device's public key. |

## Commands

The `help --json` output lists every command with its usage; read it before your first command. Pass `--json` on every Lobby command and parse the output: the text form is for people. The VM commands (`new`, `cp`, `share`) print the VM as JSON:

```json
{"name": "vm1", "state": "running", "cpu": 2, "memory_gib": 4, "disk_gib": 20, "port": 8000,
 "ssh": "vm1@boxcrate", "private_urls": [{"mesh": "tailscale", "url": "https://vm1.example.ts.net", "up": true}],
 "visibility": "private"}
```

`public_url` and `netbird_https_url` appear only when the VM has one. `netbird_https_url` is on the internet, behind a NetBird login while the VM is private. `ls --json` prints a list of these.

## Create a VM

`ssh boxcrate@boxcrate new [name] [--cpu N] [--memory GiB] [--disk GiB] [--image IMAGE] [--docker] --json`. Defaults: 2 CPUs, 4 GiB memory, 20 GiB disk, and the image `images:ubuntu/24.04/cloud`; `--image` takes another Incus image alias, such as `images:debian/12/cloud`. Leave the name out and boxcrate picks one; read it from `name` in the output. A name is 1 to 58 lowercase letters, digits and hyphens, starting with a letter.

Give a setup script to install what the task needs. It runs once, as root, at first boot, and must be at most 64 KiB:

```sh
ssh boxcrate@boxcrate new myvm --setup-script /dev/stdin --json < setup.sh
```

`new` returns once the VM has started, before it can take SSH: cloud-init first updates packages and installs sshd. Until then `ssh myvm@boxcrate` fails with errors such as `has no IPv4 address yet`, `read host key` or `not reachable over SSH (still booting?)`: retry every 10 seconds for up to 5 minutes. Stop at once on `is stopped` or `missing from the VM backend`. The setup script may still be running after SSH works: `ssh myvm@boxcrate cloud-init status --wait` blocks until it is done, then exits 0 when it finished, 2 when it finished with warnings, and 1 when it failed.

`--docker` installs Docker (`docker.io`) at first boot, after sshd and before the setup script, and puts `ubuntu` in the `docker` group, so `docker` works without sudo. SSH can work before Docker is installed: wait with `cloud-init status --wait`. A failed Docker install does not fail cloud-init, which still exits 0. It only writes `boxcrate: Docker install failed` to `/var/log/cloud-init-output.log`. Check with `ssh myvm@boxcrate docker version` before you rely on it. The install needs `docker.io` in the image's archive, which Ubuntu and Debian images have.

## Work in a VM

- Commands: `ssh myvm@boxcrate 'cd app && make test'`. Stdin, exit status and signals pass through.
- Files: `scp -r ./src myvm@boxcrate:` and `scp myvm@boxcrate:out.log .` (sftp works too).
- Ports: `ssh -L 5432:localhost:5432 myvm@boxcrate` forwards to the VM. Port forwarding through the Lobby is refused.
- A stopped VM refuses SSH with "run: ssh boxcrate start myvm". `stop` keeps the disk, `start` boots it again, `restart` restarts it by force.
- `resize myvm [--cpu N] [--memory GiB] [--disk GiB] --json` changes a VM's size; give at least one. It stops a running VM and starts it again, which ends every SSH session and process in it, so ask the Owner before resizing a VM that runs their work. CPU and memory can shrink; the disk only grows, and a smaller `--disk` fails without touching the VM. When the start fails, for example on more CPUs than the Host has, the VM stays stopped at the new size: resize back, then `start`.

## URLs

Each VM's **Private URLs** proxy to one port in the VM, 8000 by default. They are not on the internet, but anyone the Owner's Mesh policy lets in can reach them, such as every member of their tailnet: give a service its own login when it must stay private. Once the VM is public, its `public_url` serves the port to anyone, and that URL can be one of these same addresses: the Tailscale Private URL with Funnel, `netbird_https_url` without its login with NetBird. A service listening on `localhost` in the VM is enough.

- Change the port: `ssh boxcrate@boxcrate share port myvm 3000 --json`. On a public VM this also changes what the Public URL serves on the internet: ask the Owner first.
- A Tailscale Private URL (HTTPS) also serves ports 3000 to 9999 directly: `https://vm1.example.ts.net:5173`. A NetBird Private URL is plain HTTP.
- "boxcrate: nothing answered on port N" means no service answered on that port, or the VM is stopped or still booting. `state` in `share show myvm --json` says `stopped` for a stopped VM; a VM that is `running` but refuses `ssh myvm@boxcrate` is still booting.

A **Public URL** puts the VM's port on the open internet, for anyone with the link. Ask the Owner before you run `share set-public myvm`, and name the VM and the port. `share set-private myvm` takes it off: at once with Tailscale Funnel, and after a delay with NetBird: confirm the URL asks for a NetBird login before you tell the Owner it is closed. If `set-private` exits non-zero, the URL may still be open: tell the Owner. `share show myvm --json` shows the port, the visibility and every URL. An install with no Publisher can't make VMs public; say so to the Owner rather than looking for another way. A failed `set-public` exits non-zero with `publish myvm: ...` and prints no JSON.

## Copy and remove

- `cp myvm [newname] --json` copies a VM, running or stopped, with its disk, size and port. The copy starts private. Copy before a risky change you may want to undo.
- `rm myvm [more...] --json` deletes VMs and their disks at once, with no prompt and no undo. Remove only VMs you created in this task, or ones the Owner named. When `rm` fails partway, its error says to run `rm` again, which finishes the job.

## Version

`version --json` prints `{"running": "v0.9.0", "latest": "v0.10.0", "update_available": true}`. `latest` is `""` until the daemon has checked GitHub, or when the Owner turned the check off. When an update is available, tell the Owner: only they can upgrade, by running `sudo boxcrate upgrade` on the Host, and it drops every open SSH session. Without `--json`, `help`, `ls` and `version` print that notice on stderr.

## SSH keys

`key ls`, `key add` and `key rm` manage the Owner's keys, which both let into the Lobby and go into new VMs. Change them only when the Owner asks.
