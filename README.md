<img src="assets/logo.png" width="96" height="96" alt="boxcrate logo">

# Boxcrate

A self-hosted [exe.dev](https://exe.dev) for one person. Run it on a Linux server you own and you get sandboxed VMs over SSH, each with HTTPS URLs for whatever it serves. There is no login, no domain and no open port: everything is reached through your Tailscale and/or NetBird network (the **Mesh**).

```
 your laptop ──(Tailscale / NetBird)──▶ Host: boxcrate daemon ──▶ Incus VMs
```

Your laptop needs nothing but `ssh` and a Mesh client. The daemon runs on a **Linux Host with KVM**, because it runs Incus VMs. See [`GLOSSARY.md`](GLOSSARY.md) for the terms used here and [ADR 0001](docs/adr/0001-mesh-devices-instead-of-a-login.md) for why it works this way.

## Install

### 1. Build

You need Go 1.27.4 or newer. You can build on any machine and copy the binary to the Host:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o boxcrate ./cmd/boxcrate
scp boxcrate host:/tmp/ && ssh host 'sudo install /tmp/boxcrate /usr/local/bin/'
```

Leave the binary where you put it: the systemd unit runs it from the path it had when you ran setup.

### 2. Gather credentials

- **Tailscale:** an OAuth client that can write auth keys for `tag:boxcrate`. MagicDNS and HTTPS certificates must be on in the tailnet.
- **NetBird:** an Admin token (a service user's access token with the Admin role). Optionally, your NetBird proxy domain, for HTTPS URLs on NetBird.

### 3. Run setup

```sh
sudo boxcrate setup
```

Setup prints every change it will make to the Host and asks before it makes it:

- checks for KVM, and installs Incus if it is missing;
- creates a btrfs storage pool of the size you choose (100 GiB by default) as a loop file;
- creates a bridge on a free `10.x.y.0/24` subnet;
- adds UFW and `DOCKER-USER` rules so VMs reach only the internet, not the Host, other VMs, Docker containers or private ranges;
- asks which Meshes to use and which Publisher gives VMs their Public URLs (Tailscale Funnel, NetBird, or none);
- on NetBird, offers to create the `boxcrate` group and its setup key, and to turn on the account setting `peer_hostname_collision_rejected`;
- imports your `~/.ssh/authorized_keys` as the Owner's keys;
- installs and starts the `boxcrate` systemd unit.

Paste the Tailscale policy it prints into your policy file. On NetBird, make sure a policy lets your devices reach the `boxcrate` group on TCP 22 and 80; setup checks this and prints one if none exists.

Running setup again is safe: it starts from your current config, Enter keeps each current answer, and it only changes what you changed. Config lives in `/etc/boxcrate/config.json`, secrets in `/etc/boxcrate/secrets.json` (root only).

## Use

The Lobby is the Mesh device named `boxcrate`: `ssh boxcrate` on Tailscale, `ssh boxcrate.netbird.cloud` (or your NetBird domain) on NetBird. The Host's own sshd is left alone.

```sh
ssh boxcrate                          # help
ssh boxcrate new                      # generated name; 2 vCPU, 4 GiB, 20 GiB, Ubuntu 24.04
ssh boxcrate new web --cpu 4 --memory 8 --disk 40 --image images:debian/12/cloud
ssh boxcrate new web --setup-script /dev/stdin < bootstrap.sh   # runs once at first boot
ssh boxcrate new web --docker         # installs Docker (docker.io) at first boot; ubuntu is in the docker group
ssh boxcrate ls                       # VMs, state, size, URLs and which are down
ssh web@boxcrate                      # shell in the VM as ubuntu, passwordless sudo
ssh web@boxcrate 'docker ps'          # one command, exit status passed back; scp, rsync and -L work too
ssh boxcrate stop web                 # also start, restart
ssh boxcrate resize web --cpu 4 --memory 8 --disk 40   # restarts it if running; the disk only grows
ssh boxcrate cp web web2              # copy-on-write copy with its own IP and machine-id; starts private
ssh boxcrate rm web web2              # also removes its Mesh Devices and Public URL
ssh boxcrate key add < ~/.ssh/id_ed25519.pub   # also key rm <fingerprint>, key ls
```

Every command takes `--json` for scripts and agents. Docker works inside VMs, and VMs that were running are set to start again after a Host reboot (not yet tested on a real reboot).

### URLs

| | Address | Reachable from |
|---|---|---|
| Private URL, Tailscale | `https://web.<tailnet>.ts.net`, and `:3000`-`:9999` | your tailnet |
| Private URL, NetBird | `http://web.netbird.cloud` | your NetBird peers |
| HTTPS on NetBird | `https://web.<proxy domain>` | anyone, after NetBird SSO |
| Public URL | the Tailscale or NetBird proxy URL above | anyone |

The URLs serve port 8000 in the VM until you change it, and reach servers bound to `127.0.0.1`. WebSockets and server-sent events work, and the app gets `X-Forwarded-Proto`, `-Host` and `-For`.

```sh
ssh boxcrate share port web 3000      # serve another port; visibility is kept
ssh boxcrate share set-public web     # give it a Public URL through the Publisher
ssh boxcrate share set-private web    # take it away
ssh boxcrate share show web           # visibility, port and URLs
```

## Troubleshooting

- **`ssh` to the Lobby hangs at `Connecting to ... port 22`.** The Mesh can't reach the device. On NetBird, check that a policy lets your device's group reach `boxcrate`, and that boxcrate's pre-shared key matches your devices'. If you stopped using one, run setup again and answer `none`.
- **`Permission denied (publickey)`.** Your key isn't one of the Owner's keys. Add it with `ssh boxcrate key add` from a device that works, or run setup again.
- **Logs:** `journalctl -u boxcrate`.

## Known limitations

- On NetBird a VM serves one port; ports 3000-9999 work only on Tailscale or through `ssh -L`.
- With a NetBird pre-shared key, NetBird's shared proxy can't reach VMs, so HTTPS on NetBird and the NetBird Publisher don't work.
- Tailscale may give a device an address inside NetBird's range; a machine on both Meshes can't reach that device over Tailscale.
- There is no uninstall. Setup changes UFW, adds two systemd units and may change a NetBird account setting.

## Agent skill

[`skills/boxcrate/SKILL.md`](skills/boxcrate/SKILL.md) teaches an AI agent to drive boxcrate over SSH. Every release tag versions it. Install it at the newest release your boxcrate checkout contains (`git describe --tags --abbrev=0`):

- With [skills.sh](https://skills.sh): `npx skills add ianmurrays/boxcrate@<tag> --skill boxcrate`
- As a Claude Code plugin: `/plugin marketplace add ianmurrays/boxcrate#<tag>`, then `/plugin install boxcrate@boxcrate`

Leave out the tag to follow `main`.
