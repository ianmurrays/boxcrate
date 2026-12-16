# Mesh Devices instead of a domain and a login

boxcrate is a daemon on the Host that runs Incus VMs (KVM, so Docker works inside without a privileged Host) and reaches them only through Meshes: for each enabled Mesh (Tailscale, NetBird, or both at once) the daemon runs one Mesh Device for the Lobby and one for every VM, inside its own process. Private means "reachable from the Owner's Mesh", so boxcrate has no login system, needs no domain or open ports on the Host, and leaves the Host's own sshd on port 22 alone, because each Mesh Device has its own address.

## Considered Options

- **A wildcard domain pointed at the Host, with a login page for private URLs** (how exe.dev works). Rejected: every install would need a domain, open ports 80/443 and an identity system, which works against quick setup.
- **The Lobby on a second SSH port on the Host.** Rejected: it is open to the internet, and the Mesh is required anyway.
- **One Mesh per install.** Rejected: the Owner uses Tailscale and NetBird side by side.

## Consequences

- A VM has one URL per enabled Mesh, and its name must be free on every one of them.
- NetBird gives peers no TLS certificates, and NetBird-only services need a self-hosted proxy cluster. So a VM's HTTPS URL on NetBird is a NetBird proxy service reachable from the internet with NetBird SSO in front, which is the one exception to "private means on the Mesh". Its plain-HTTP address on the Mesh needs no login.
- Public URLs come from one Publisher per install (Tailscale Funnel or a NetBird proxy cluster in v1), never from an open port on the Host.
- URLs only work for VMs on Hosts that run boxcrate.
