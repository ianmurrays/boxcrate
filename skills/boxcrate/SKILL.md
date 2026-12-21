---
name: boxcrate
description: Drive a boxcrate install over SSH to create, use, copy, share and remove sandboxed VMs. Use when the task mentions boxcrate, `ssh boxcrate`, or needs a throwaway VM, a sandbox to run code in, or a URL for a service running in a VM.
---

# boxcrate

boxcrate hands out sandboxed VMs over SSH and gives each VM URLs for the service running in it. One install serves one person, the **Owner**; you act for them. Everything goes through two SSH destinations:

- `ssh boxcrate@boxcrate <command> --json` runs a command in the **Lobby**, the install's control endpoint.
- `ssh <vm>@boxcrate [command]` runs a shell or a command in that VM, as `ubuntu` with passwordless sudo.

Write the Lobby as `boxcrate@boxcrate`, never bare `ssh boxcrate`: bare SSH sends the local user name, and a VM named after that user takes the connection instead of the Lobby. If `boxcrate` doesn't resolve, the Owner's device is off the install's Mesh, or the install has another host name: ask the Owner.

## Commands

`ssh boxcrate@boxcrate help --json` lists every command with its usage; read it before your first command. Pass `--json` on every Lobby command and parse the output: the text form is for people. The VM commands (`new`, `cp`, `share`) print the VM as JSON:

```json
{"name": "vm1", "state": "running", "cpu": 2, "memory_gib": 4, "disk_gib": 20, "port": 8000,
 "ssh": "vm1@boxcrate", "private_urls": [{"mesh": "tailscale", "url": "https://vm1.example.ts.net", "up": true}],
 "visibility": "private"}
```

`public_url` and `netbird_https_url` appear only when the VM has one. `ls --json` prints a list of these.

## Create a VM

`ssh boxcrate@boxcrate new [name] [--cpu N] [--memory GiB] [--disk GiB] [--image IMAGE] --json`. Defaults: 2 CPUs, 4 GiB memory, 20 GiB disk, and the image `images:ubuntu/24.04/cloud`; `--image` takes another Incus image alias, such as `images:debian/12/cloud`. Leave the name out and boxcrate picks one; read it from `name` in the output. A name is 1 to 58 lowercase letters, digits and hyphens, starting with a letter.

Give a setup script to install what the task needs. It runs once, as root, at first boot, and must be at most 64 KiB:

```sh
ssh boxcrate@boxcrate new myvm --setup-script /dev/stdin --json < setup.sh
```

`new` returns once the VM has started, before it can take SSH: cloud-init first updates packages and installs sshd. While `ssh myvm@boxcrate` fails with "not reachable over SSH (still booting?)", retry every 10 seconds for up to 5 minutes. The setup script may still be running after SSH works: `ssh myvm@boxcrate cloud-init status --wait` blocks until it is done.

## Work in a VM

- Commands: `ssh myvm@boxcrate 'cd app && make test'`. Stdin, exit status and signals pass through.
- Files: `scp -r ./src myvm@boxcrate:` and `scp myvm@boxcrate:out.log .` (sftp works too).
- Ports: `ssh -L 5432:localhost:5432 myvm@boxcrate` forwards to the VM. Port forwarding through the Lobby is refused.
- A stopped VM refuses SSH with "run: ssh boxcrate start myvm". `stop` keeps the disk, `start` boots it again, `restart` restarts it by force.

## URLs

Each VM's **Private URLs** proxy to one port in the VM, 8000 by default, and are reachable only from the Owner's own devices on the Mesh. A service listening on `localhost` in the VM is enough.

- Change the port: `ssh boxcrate@boxcrate share port myvm 3000 --json`.
- A Tailscale Private URL (HTTPS) also serves ports 3000 to 9999 directly: `https://vm1.example.ts.net:5173`. A NetBird Private URL is plain HTTP.
- "boxcrate: nothing answered on port N" means no service listens on that port in the VM.

A **Public URL** puts the VM's port on the open internet, for anyone with the link. Ask the Owner before you run `share set-public myvm`, and name the VM and the port. `share set-private myvm` takes it off at once. `share show myvm --json` shows the port, the visibility and every URL. An install with no Publisher can't make VMs public; say so to the Owner rather than looking for another way. After `set-public`, check that `public_url` is in the output: it is missing when publishing failed.

## Copy and remove

- `cp myvm [newname] --json` copies a VM, running or stopped, with its disk, size and port. The copy starts private. Copy before a risky change you may want to undo.
- `rm myvm [more...] --json` deletes VMs and their disks at once, with no prompt and no undo. Remove only VMs you created in this task, or ones the Owner named. When `rm` fails partway, its error says to run `rm` again, which finishes the job.

## SSH keys

`key ls`, `key add` and `key rm` manage the Owner's keys, which both let into the Lobby and go into new VMs. Change them only when the Owner asks.
