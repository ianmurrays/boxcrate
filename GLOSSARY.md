# boxcrate

A self-hosted service that hands out sandboxed virtual machines over SSH and gives each one HTTPS URLs for the services running in it. One install serves one person.

## Language

**Owner**:
The one person an install of boxcrate serves, identified by their SSH public keys. Every **VM** belongs to the **Owner**.
_Avoid_: User, account, admin

**Host**:
A Linux machine with KVM that runs boxcrate and its **VMs**.
_Avoid_: Server, node, box

**Lobby**:
The SSH endpoint on the **Host** where the **Owner** runs commands such as `new`, `ls` and `rm`.
_Avoid_: Console, shell, CLI

**Mesh**:
A private network, Tailscale or NetBird, that connects the **Owner**'s own devices to the **Lobby** and the **VMs**.
_Avoid_: Tailnet, VPN, overlay

**Mesh Device**:
A member of a **Mesh** that boxcrate runs on behalf of the **Lobby** or one **VM**, with its own name and address on that **Mesh**.
_Avoid_: Node, peer, machine

**Private URL**:
An address for a port in a **VM**, reachable only from a **Mesh**: HTTPS on Tailscale, plain HTTP on NetBird.
_Avoid_: Internal URL, preview URL

**Public URL**:
The one address of a **VM** that anyone on the internet can reach, given to it by the **Publisher**.
_Avoid_: Shared URL, funnel URL

**Publisher**:
The service an install uses to give **VMs** their **Public URLs**, such as Tailscale Funnel or a NetBird proxy cluster. An install has at most one.
_Avoid_: Exposer, gateway, tunnel

**VM**:
A sandboxed virtual machine that boxcrate creates for the **Owner**, with its own disk that persists until it is removed.
_Avoid_: Box, sandbox, instance, machine, container
