# Why NetBird named the spike's device `spike1-212-243`

Read on 2026-12-16 in the source of `github.com/netbirdio/netbird` v0.85.1. Paths are relative to that module.

## Cause

It is not deduplication against a taken name. `AddPeer` in `management/server/peer.go` (lines 871–896) gives **every ephemeral peer** an IP-based label unless the account setting `PeerHostnameCollisionRejected` is on:

```go
rejectLabelCollision := settings.PeerHostnameCollisionRejected
...
if !rejectLabelCollision && (ephemeral || labelTaken) {
	freeLabel, err = getPeerIPDNSLabel(freeIP, peer.Meta.Hostname) // "%s-%d-%d", name, ip[2], ip[3]
}
```

The spike's setup key was ephemeral and its peer got `100.64.0.10`, which gives `spike1-212-243`. Non-ephemeral peers get the plain name, or the suffix only when the name is taken.

## With `peer_hostname_collision_rejected` on

- Ephemeral peers get the plain name.
- A taken name fails registration with gRPC `PermissionDenied`, `peer with hostname "x" is already registered` (`errPeerHostnameInUse`, peer.go:1054, raised at :996).
- The client treats PermissionDenied as permanent: `embed.Client.Start` returns `login: …already registered…` at once, with no retry (`client/embed/embed.go` around line 306).
- API: `AccountSettings.peer_hostname_collision_rejected` (bool), set with `PUT /api/accounts/{accountId}`. The OpenAPI description: "When enabled, registering or renaming a peer to a hostname already used by another peer in the account fails instead of receiving an IP-based suffix. Applies to ephemeral peers as well."
- ⚠ The setting is **account-wide**: it changes registration for all of the Owner's devices, so setup must ask before turning it on.
- Labels: `GetParsedDomainLabel` lowercases, replaces invalid characters with `-`, and truncates past 58 characters, so VM names are capped at 58.

## What boxcrate does

- Setup (#17) turns the setting on, with the Owner's consent.
- The NetBird Mesh (`internal/mesh/netbird`) treats `already registered` as a taken name, and a device whose name differs from the one asked for as the setting being off. In both cases `new` fails and removes the VM's devices on every Mesh. A suffixed name is never accepted, because without the setting it says nothing about whether the name is free.
- Each device keeps its NetBird config (`<state_dir>/nb/<name>.json`) on disk, so a daemon restart logs in as the same peer. A new peer per restart would collide with the previous one, which lingers for up to 10 minutes of inactivity plus a 1-minute cleanup tick.
- `Stop` does not deregister a peer, so removing a device also deletes its peer with `DELETE /api/peers/{id}`, found by its IP with `GET /api/peers?ip=`.

Alternatives rejected: non-ephemeral setup keys with API deletion (against story 65, devices of deleted VMs must disappear on their own), and accepting suffixed names (against story 28).
