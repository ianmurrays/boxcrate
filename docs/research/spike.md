# Spike: one VM, two Mesh Devices, one NetBird proxy service

Run on myhost on 2026-12-16 with Incus 6.0.5 (Ubuntu 26.04 `universe`), `tailscale.com` v1.106.7 and `github.com/netbirdio/netbird` v0.85.1. The throwaway program is not in the repo.

## Host setup

- `incus admin init --preseed`: loop-file btrfs pool `default` of 100 GiB, bridge `incusbr0` on `10.163.42.1/24` with NAT and no IPv6. Docker and the Host's routes use all of `172.16–31.0.0/16` and most of `192.168.0.0/16`, and nothing in `10.0.0.0/8`.
- UFW (active, `INPUT DROP`) blocked DHCP and DNS from VMs, so VMs got no address. Fixed with `ufw allow in on incusbr0 to any port 67 proto udp`, `ufw allow in on incusbr0 to any port 53`, and `ufw route allow in on incusbr0 out on enp41s0`.
- Docker's DNAT for published ports matches every interface, so a VM reached `172.17.0.1:3000` past UFW. Fixed with `iptables -I DOCKER-USER -i incusbr0 ! -o enp41s0 -j DROP`, which does not survive a reboot. Docker containers, their internet access and `127.0.0.1:3000` kept working.
- The same DNAT rule probably makes myhost's `0.0.0.0:3000` reachable from the internet. Not tested from outside.
- `golang-go` 1.26 is too old: `tailscale.com` v1.106.7 needs Go 1.27.4, which the Go toolchain downloads by itself.
- NetBird v0.85.1 needs its own `replace` lines in the consuming module: `github.com/cloudflare/circl => codeberg.org/cunicu/circl v0.0.0-20230801113412-fec58fc7b5f6` and `github.com/mailru/easyjson => github.com/netbirdio/easyjson v0.9.0`. With them, tsnet and NetBird embed build into one binary of 78,562,144 bytes.

## VM timings

- Image download `images:ubuntu/24.04/cloud` (VM): 9.3 s, once.
- `incus launch` (2 vCPU, 4 GiB, 20 GiB) to Incus agent ready: 18.6 s; to cloud-init done: 23.4 s. exe.dev quotes about 2 s.
- `incus copy` of the running VM: 0.11 s. The copy's agent was ready 18.0 s after `incus start`.
- The copy got the same IPv4 address as its source (`10.163.42.79`): it keeps `/etc/machine-id`, from which systemd-networkd builds its DHCP client ID. `cp` must reset the machine-id (and SSH host keys) in the copy.

## Mesh Devices

- Tailscale (tsnet, ephemeral, tagged `tag:boxcrate` auth key): joined in 53.6 s on first start, as `spike1.example.ts.net` (the requested name). `ListenTLS(":443")` with a reverse proxy to the VM's `:8000` worked from laptop once the policy had a grant from `autogroup:member` to `tag:boxcrate`. Not measured: why the first join took 53.6 s.
- NetBird (embed, userspace, setup key, `WireguardPort` 0): joined in 1.0 s, but as `spike1-212-243.netbird.cloud`, not `spike1`. Not established: why NetBird added the suffix. Reachability needs a policy: the peer was only in `All` until the Owner added it to `sandbox`, which `trusted` devices may reach.
- Memory (process RSS): 48,688 kB at start, 71,500 kB after the tsnet device, 92,088 kB after the NetBird client. Roughly 22.8 MB and 20.6 MB for the first device of each kind; later devices may cost less, not measured.

## NetBird proxy service

- `prx.example.com` is a custom domain on NetBird's shared cluster `eu1.netbird.services` (`supports_private: false`), not a self-hosted cluster. The API still accepted a service with `private: true` and issued it a certificate, but it timed out: NetBird-only services need a self-hosted cluster.
- A public service with `auth.bearer_auth.enabled: true` (NetBird SSO) and a `peer` target pointing at the embedded client worked: unauthenticated requests get `302` to `login.netbird.io`, and after login the page from the VM loads. So the shared proxy reaches a userspace embedded peer listening with `ListenTCP`.
- Service create and update through `POST`/`PUT /api/reverse-proxies/services` with a service-user token (Admin) worked.

- Laptop could not reach the embedded client directly (`http://100.64.0.10:8000/` timed out). Laptop showed the peer as `Connected`, P2P, but with no WireGuard handshake. The Owner's devices use a NetBird pre-shared key, and the embedded client had none, so the handshake fails. `embed.Options` has a `PreSharedKey` field for this.

## Cleanup

- The spike process was killed when the session ended, so its deferred cleanup did not run. The NetBird service `spike1.prx.example.com` was deleted by hand afterwards (`DELETE` returned 200). Both Mesh Devices were ephemeral and are removed by their meshes once offline.

## Open

- Memory and join time for dozens of devices in one process.
- Why Tailscale's first join took 53.6 s, and why NetBird named the device `spike1-212-243`.

## Update from the real-Host check (2026-12-17)

- The pre-shared key and the shared proxy exclude each other. With the Owner's key on a VM's NetBird device, the Owner's devices reach it and the proxy times out; without the key, the proxy reaches it and the Owner's devices time out. So with a pre-shared key, VMs have no NetBird HTTPS URL and the NetBird Publisher does not work; use Tailscale Funnel.
