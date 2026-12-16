# exe.dev feature inventory

Research for boxcrate: a full inventory of exe.dev features, so the owner can mark each one keep or drop. This file only describes features. It makes no keep/drop recommendations.

## Sources

- Date read: 2026-12-16.
- All 115 docs pages were read through `https://exe.dev/llms-full.txt`, which concatenates every page listed in `https://exe.dev/llms.txt` (115 docs pages, confirmed by counting the page headers in the dump). The page set matches `https://exe.dev/main-sitemap.xml` and `https://exe.dev/docs/list`. Each feature below cites the page's own URL, `https://exe.dev/docs/<slug>`.
- CLI syntax comes from the command tree behind the API/CLI explorer at `https://exe.dev/api`, file `https://exe.dev/docs/_static/explorer/command-tree.js`. Its header says it was generated on `2026-08-21T11:57:06.512Z` from "exe.dev's public CLI reference, which is gone", with `pause` and `resume` added by hand. That snapshot lists 107 commands and subcommands. The docs pages name more commands and flags than the snapshot, and these are marked "(docs only, not in 2026-08-21 tree)". Where the two disagree, both values are quoted.
- Entry points read: `https://exe.dev/` (plain-text response pointing at `llms.txt` and `/docs` for non-browser clients), `https://exe.dev/docs`, `https://exe.dev/docs.md`, `https://exe.dev/llms.txt`, `https://exe.dev/llms-full.txt`, `https://exe.dev/sitemap.xml`, `https://exe.dev/main-sitemap.xml`, `https://exe.dev/robots.txt`, `https://exe.dev/docs/list`, `https://exe.dev/api`, `https://exe.dev/docs/_static/explorer/app.js`, `https://exe.dev/docs/_static/explorer/sandbox.js`, `https://exe.dev/docs/_static/explorer/command-tree.js`.
- Docs pages read (115). Prefix each with `https://exe.dev/docs/`: what-is-exe, architecture, infrastructure, release-notes, deploy-to-exe, migrating-to-exe, getting-help, sudo, machines, proxy, sharing, pools, migrating-to-pools, standalone-vms, vm-backups, customization, private-image, cnames, login-with-exe, shelley/llm-gateway, regions, api, https-api, https-api-local-key, https-api-run-on-vm, https-tokens-for-vms, vm-scoped-ssh-keys, internet-access, mcp, receive-email, send-email, git, invites, integrations, integrations-http-proxy, integrations-catalog, integrations-github, integrations-llm, integrations-s3, integrations-aws-wif, integrations-gcp-wif, integrations-reflection, integrations-anthropic-wif, integrations-attach, integrations-openai-wif, integrations-tailscale-wif, integrations-step-up, integrations-slack, integrations-slack-bot, integrations-discord, integrations-discord-bot, integrations-remote-mcp, integrations-vm-to-vm, integrations-external-connections, integrations-token-mint, integrations-oci-registries, enterprise, enterprise-single-tenant, enterprise-byoc, enterprise-sla, shelley/intro, shelley/unique, shelley/byok, shelley/agents-md, shelley/upgrading, teams/overview, teams/members, teams/vms, teams/sharing-controls, teams/shelley, teams/sso, billing/overview, billing/personal, billing/work, billing/subscriptions, billing/usage, billing/individual, billing/team, faq/host-key, faq/post-quantum-ssh, faq/ssh-key, faq/vscode, faq/copy-files, faq/ssh-destination, faq/docker, faq/nested-virtualization, faq/pronunciation, faq/github-token, faq/cross-vm-networking, faq/tab-completion, faq/how-exedev-works, faq/heisen-connect, faq/undocumented, faq/nextjs-and-friends, faq/disk-usage, faq/vm-name-reuse, agent-skill, lockin, serverful, boxes, guts, why-exe, community, privacy-notice, terms-of-service, sub-processors, what-are-long-tail-docs, git-identity, repo-buttons, suggest-links, upgrade-codex, new-vm-size, new-vm-email, mute-access-requests, default-model.
- Marketing pages, blog index, legal pages and boldsoftware GitHub repos were read by a helper pass. Their URLs, failures and notes are in [Marketing pages, pricing, legal and open-source repos](#marketing-pages-pricing-legal-and-open-source-repos).

Pages that failed or no longer hold their content:

- The 27 old CLI reference pages named in `command-tree.js` (`https://exe.dev/docs/cli-help.md`, `cli-doc`, `cli-ls`, `cli-new`, `cli-rm`, `cli-restart`, `cli-rename`, `cli-tag`, `cli-cp`, `cli-resize`, `cli-comment`, `cli-domain`, `cli-share`, `cli-whoami`, `cli-ssh-key`, `cli-set-region`, `cli-integrations`, `cli-team`, `cli-pool`, `cli-billing`, `cli-invite`, `cli-shelley`, `cli-browser`, `cli-ssh`, `cli-grant-support-root`, `cli-exit`, `cli-stat`) and `https://exe.dev/docs/section/11-cli-reference` now return the API/CLI explorer page, not a command reference.
- `https://exe.dev/docs/anon-links` is linked from the Login with exe page but has no page: `/docs/anon-links.md` returns 404, and `/docs/anon-links` shows a search page that says "There is no page at /docs/anon-links".
- Marketing-page failures: the `.md` variants of 11 marketing pages returned 404 (`/index.md`, `/pricing.md`, `/pricing/compare.md`, `/pools.md`, `/sandbox.md`, `/vps.md`, `/production.md`, `/llm-gateway-models.md`, `/startup.md`, `/demo.md`, `/about.md`). The HTML pages were read instead.
- GitHub failures: `gh api repos/boldsoftware/execonnect` returned 404 (the code is in `boldsoftware/exe.dev/execonnect`). `homebrew-tap` and `public_html` have no README (404).
- Partly read: the Rust SDK README (headings only), the second half of the exe-scroll README, and the end of the JS SDK README.
- Not read: `https://hub.exe.dev` (feature and issue tracker), blog posts other than `https://blog.exe.dev/execonnect` (only the index was read), and the individual deploy recipes. The recipe list is summarised in the marketing section.
- `ssh exe.dev help all` was not run, because it needs an exe.dev account.

## 1. VM lifecycle

- **Create a VM.** `new` creates a VM. Usage from the tree: flags `--comment` ("short note about the VM (max 200 bytes)"), `--cpu` ("number of CPUs (default 2; run 'billing plan' for plan limits)"), `--disk` ("e.g., 20, 20GB, 50G"), `--env` ("KEY=VALUE format (can be specified multiple times)"), `--image` ("container image"), `--integration` (attach integrations, repeatable or comma-separated), `--memory` ("e.g., 4, 4GB, 8G"), `--name` ("auto-generated if not specified"), `--no-email`, `--pool`, `--prompt` ("initial prompt to send to Shelley after VM creation (requires an image with Shelley, like exeuntu); use /dev/stdin to read from stdin"), `--registry-auth` ("USERNAME:PASSWORD … for the registry hosting --image"), `--setup-script` ("setup script to run on first boot (max 10KiB); supports \n for newlines; use /dev/stdin to pipe from stdin"), `--tag` (repeatable or comma-separated). Docs only, not in the 2026-08-21 tree: `--standalone` (alias `--sandbox`), `--egress=integrations|all`, `--no-pool`. Source: https://exe.dev/api, https://exe.dev/docs/standalone-vms, https://exe.dev/docs/internet-access
- **Creation speed.** "This makes creating a new VM take about two seconds." Another page says "a computer, in about a second" (API explorer tour). Source: https://exe.dev/docs/faq/how-exedev-works, https://exe.dev/api
- **VM from a container image.** A VM boots from an OCI container image put on a block device, not from a base disk image. "In exchange, we lose some flexibility: you don't get to choose which kernel you're using." Source: https://exe.dev/docs/faq/how-exedev-works
- **Hypervisor.** "We happen to use Cloud Hypervisor, but that's a bit of an implementation detail (and may change!)." Each VM is KVM-isolated with "its own VMM, port 80, and disk". Source: https://exe.dev/docs/faq/how-exedev-works, https://exe.dev/docs/architecture, https://exe.dev/docs/enterprise
- **Default image `exeuntu`.** An Ubuntu-based image whose Dockerfile is open source (github.com/boldsoftware/exeuntu). It is "about 4 GB in size" and includes Docker, Shelley on port 9999, and the coding agents `claude`, `codex` and `pi`. The image README says it is "based on ubuntu24.04, and includes systemd". The Dockerfile also installs OpenCode, Go, uv, gh, Tailscale, nginx, DuckDB and headless Chromium. In-VM sshd, Docker, nginx and Tailscale are installed but disabled by default, and the root filesystem grows to the disk size (`x-systemd.growfs`). The default login user is `exedev`, with home `/home/exedev` and passwordless sudo. The default share port is 8000. Source: https://exe.dev/docs/faq/disk-usage, https://exe.dev/docs/customization, https://exe.dev/docs/upgrade-codex, https://exe.dev/docs/migrating-to-exe, https://exe.dev/docs/faq/vscode
- **`exeuntu26` image.** An exeuntu image based on Ubuntu 26.04: `ssh exe.dev new --image=exeuntu26`. Source: https://exe.dev/docs/customization
- **Custom images.** `ssh exe.dev new --image=myorg/my-custom-image:latest`. Public registries are the default. Source: https://exe.dev/docs/customization
- **Image labels.** `LABEL exe.dev/install-shelley=true` installs a recent Shelley in `/usr/local/bin` on creation, and the UI then assumes Shelley is installed. `exe.dev/login-user=...` sets the user that SSH connections come in as. Source: https://exe.dev/docs/customization
- **Setup scripts.** exeuntu runs `/exe.dev/setup` once at first boot. Set it with `new --setup-script` (inline, `\n` for newlines, or `/dev/stdin`). "Setup scripts have a maximum size. Use indirection." The tree says max 10KiB. Source: https://exe.dev/docs/customization, https://exe.dev/api
- **Private images at boot.** Use `new --image=ghcr.int.exe.xyz/OWNER/IMAGE:TAG` through a `ghcr`, `quay` or `gar` registry integration, or `--registry-auth=USERNAME:TOKEN`. A VM's own hostname can act as a registry: `new --image private-registry-test.exe.xyz/my-image:v1`. Source: https://exe.dev/docs/private-image
- **Environment variables at creation.** `new --env FOO=bar --env BAZ=qux`. Source: https://exe.dev/api
- **Prompt Shelley at creation.** `new --prompt=...` sends an initial prompt to Shelley. Source: https://exe.dev/api
- **List VMs.** `ls [-l] [--group=tag|region|type] [name|pattern]` with `--json`. `ls --group=type` shows the "Standalone VMs" and "Dedicated VMs" (outside a pool) groups. JSON fields: `https_url`, `region`, `region_display`, `ssh_dest`, `ssh_host`, `ssh_user` (absent when any username works), `status`, `vm_name`. Source: https://exe.dev/api, https://exe.dev/docs/api, https://exe.dev/docs/migrating-to-pools
- **Delete VMs.** `rm <vmname>...` (several at once). Source: https://exe.dev/api
- **Restart.** `restart <vmname>`. Source: https://exe.dev/api
- **Pause and resume.** `pause <vmname>`: "Pause a VM (snapshot RAM to disk, free its CPU and memory)". `resume <vmname>`: "Resume a paused VM (restore RAM from disk)". These are in the default API token commands. A paused standalone VM is not billed for vCPU or memory, keeps its disk, "and it still counts toward your VM limits". Source: https://exe.dev/api, https://exe.dev/docs/standalone-vms, https://exe.dev/docs/https-api
- **Stop and start.** There is no `stop` or `start` command in the tree or the docs. The /pools marketing page shows stopping from inside the VM with `ssh demo.exe.xyz sudo poweroff` ("demo stops. Its disk is kept.") and starting again with `ssh exe.dev restart demo`. "A stopped VM still holds one of the pool's VM slots. rm frees it." A stopped standalone VM "keeps its disk and isn't billed for vCPUs or memory". Source: https://exe.dev/pools. Also: "Stopped" is a documented VM state: `pool adopt` needs the VM to be "running, stopped, or paused". On cancellation, running VMs "may be stopped" and "A stopped VM cannot be restarted until you subscribe again". Source: https://exe.dev/docs/migrating-to-pools, https://exe.dev/docs/billing/subscriptions
- **Copy a VM.** `cp <source-vm> [new-name] [--pool=<name>] [--memory=<size>] [--cpu=<count>] [--disk=<size>]`, with `--copy-tags` ("use --copy-tags=false to disable"). The explorer tour describes it as "clone disk and config". Docs only: `cp <vm> --standalone`, `cp my-vm --egress=integrations` ("A copy inherits the source VM's policy unless `--egress` is given"). "Copying a public VM with `cp` makes a private copy." API timeout for `cp`: "5 minutes 30 seconds". There is no command named `fork`. The homepage says "VMs start fast and fork fast", and /production lists "Fast copy-on-write clones" with a `cp` example ("Created customer-1842 from customer-base in 0.4s"), so `cp` is the fork (source: https://exe.dev/, https://exe.dev/production). Source: https://exe.dev/api, https://exe.dev/docs/standalone-vms, https://exe.dev/docs/internet-access, https://exe.dev/docs/teams/sharing-controls, https://exe.dev/docs/https-api
- **Rename.** `rename <oldname> <newname>`. Source: https://exe.dev/api
- **Global VM names and the 24-hour hold.** "VM names are global across all exe.dev users, not per team." After `rm` or `rename`, the old name "is held for the VM's owner for 24 hours". Source: https://exe.dev/docs/faq/vm-name-reuse
- **Resize.** `resize <vmname> [--memory=<size>] [--cpu=<count>] [--disk=<size>]`. Disk is the "new total disk size (e.g., 25, 25GB) - must be larger than current size", so disks only grow. "One VM can be resized up to your full capacity." CPU and memory changes apply after a restart: "Power it off and restart it to apply." Source: https://exe.dev/api, https://exe.dev/docs/billing/personal, https://exe.dev/pools
- **Tags.** `tag [-d] <vm> <tag-name> [tag-name...]` adds tags, or removes them with `-d`. Tags scope SSH keys, API tokens and integration attachments. Source: https://exe.dev/api, https://exe.dev/docs/https-api
- **Comment.** `comment <hostname> <text>` sets a short note, and `comment my-vm ""` clears it. The note is at most 200 bytes. Source: https://exe.dev/api
- **Metrics.** `stat <vm-name> [--range=24h|7d|30d]` shows "vCPU, disk, IO, and network (RX/TX) metrics for a VM". The explorer describes `stat` as "metrics with sparklines". Source: https://exe.dev/api
- **Per-account defaults for new VMs.** `defaults write dev.exe new.cpu 4`, `new.memory 16GB`, `new.disk 40GB`, `new.image exeuntu26`, `new.setup-script` (piped on stdin), `new.git-name`, `new.git-email`. Also `defaults read …` and `defaults delete …`. "Flags passed to `new` take precedence. Defaults are capped by your plan's limits." `defaults` is docs only, not in the 2026-08-21 tree. Source: https://exe.dev/docs/new-vm-size, https://exe.dev/docs/customization, https://exe.dev/docs/git-identity
- **Default git identity.** exe.dev writes `/exe.dev/etc/gitconfig`, which exeuntu's `/etc/gitconfig` includes. Values "must fit on one line and must not contain `<` or `>`". Source: https://exe.dev/docs/git-identity
- **New-VM email notification.** An email is sent on VM creation. Turn it off once with `new --no-email`, or always with `defaults write dev.exe new-vm-email false`. Source: https://exe.dev/docs/new-vm-email, https://exe.dev/api
- **Nested virtualization.** "By default, new VMs created on exe will not support nested virtualization." Contact support to enable it. On Enterprise, "VMs can run nested VMs". Source: https://exe.dev/docs/faq/nested-virtualization, https://exe.dev/docs/enterprise
- **Docker inside VMs.** "Sure, why not; it's just a VM." Source: https://exe.dev/docs/faq/docker
- **Sizes and limits.** The default `--cpu` is 2. Memory goes up to 2 GiB per vCPU for standalone VMs and in Work pools. Personal capacity runs from 2 to 32 vCPU, "up to 50 VMs". A Work pool holds "up to 1,000 VMs". See [Pools](#11-pools-and-standalone-vms-sandboxes) and [Billing](#13-billing-plans-and-limits). Source: https://exe.dev/api, https://exe.dev/docs/billing/personal, https://exe.dev/docs/pools

## 2. SSH access and the `ssh exe.dev` command surface

- **Lobby REPL.** `ssh exe.dev` opens an interactive shell with the prompt `exe.dev ▶`. `ssh exe.dev <command>` runs one command. Registration is interactive on first connect. The lobby server "is located in the United States for all accounts". Source: https://exe.dev/docs/api, https://exe.dev/docs/regions, https://exe.dev/docs/invites
- **Key-based identity and registration.** The SSH public key identifies the account. "our server decides based on the first key it receives whether it knows who you are. If we don't recognize the key, we ask you to register." A key with no account gets `Please complete registration by running: ssh exe.dev` (exit status 1). An account without a plan gets a JSON error whose `action` is `ssh exe.dev billing activate --json`. Source: https://exe.dev/docs/faq/heisen-connect, https://exe.dev/docs/api
- **Signup flow (agent skill).** Signup runs in a PTY: email verification link ("works for 15 minutes"), plan choice `personal`/`work`/`later`, and an activation link that "works once and expires in 15 minutes". `billing activate --json` returns a Personal activation `{"url":...}`, and `billing manage --json` returns a Stripe link. The skill shows the no-account error as JSON (`{"error":"Registration is required.",...}`), while the API page shows plain text. Source: https://github.com/boldsoftware/exe.dev/blob/main/skill/SKILL.md, https://exe.dev/docs/api
- **SSH into a VM.** `ssh <vm>.exe.xyz`, or `ssh vm+<vm>@vm.exe.xyz` "when the VM's hostname can't route SSH directly". "The first one is convenient; the second one always works." Inside the lobby: `ssh [-l user] [user@]vmname [command...]`. Admins can also use `ssh mybox@exe.dev`. Source: https://exe.dev/docs/faq/ssh-destination, https://exe.dev/api, https://exe.dev/docs/teams/vms
- **SSH routing on shared IPs.** VMs have no public IP. SSH is routed by name ("some new tricks for SSH", blog post "ssh-host-header"), and HTTPS by SNI and Host header. Source: https://exe.dev/docs/architecture, https://exe.dev/docs/faq/how-exedev-works
- **scp, rsync and port forwarding.** `scp file.txt my-vm.exe.xyz:~/`, piping through `ssh`, `tar` over SSH. SSH forward and reverse port forwarding work. Source: https://exe.dev/docs/faq/copy-files, https://exe.dev/docs/vm-scoped-ssh-keys
- **VSCode Remote-SSH links.** `vscode://vscode-remote/ssh-remote+<vmname>.exe.xyz/home/exedev?windowId=_blank`, linked from the dashboard. Source: https://exe.dev/docs/faq/vscode
- **Host keys.** Published fingerprints: `SHA256:JJOP/lwiBGOMilfONPWZCXUrfK154cnJFXcqlsi6lPo`, `SHA256:hKl7ytOK/C1HkneM+C3Y7F571sKpuXdNvvQ+C1WDi6I`, `SHA256:VRQ6d0I/c3AIS76uGdwqFmecyNa3k6vRGZhrl5tf17E`. Source: https://exe.dev/docs/faq/host-key
- **Post-quantum SSH.** `exe.dev` and `*.exe.xyz` offer `mlkem768x25519-sha256` key exchange. They accept hybrid `mldsa44-ed25519` user keys, and `exe.dev` has an ML-DSA/Ed25519 host key (OpenSSH 10.6 or later). Source: https://exe.dev/docs/faq/post-quantum-ssh
- **Multiple accounts.** One SSH key per account, plus the `exe-ssh-config-generator` script. Source: https://exe.dev/docs/faq/ssh-key
- **Tab completion.** Shell snippets that complete VM names from `ssh exe.dev ls --json | jq -r '.vms[].ssh_dest'`. Source: https://exe.dev/docs/faq/tab-completion
- **JSON output and help.** The tree lists `--json` on most commands. It is absent on `doc`, the `integrations` subcommands (though the docs use `integrations list --json`), `pool`, `shelley`, `ssh`, `grant-support-root` and `exit`. `--help` on any command "get[s] its flags and examples as JSON". `help [command ...]`, `help all`. Source: https://exe.dev/docs/https-api, https://exe.dev/docs/api
- **Undocumented commands.** "Empirically, you can use it. Should you use it? Only if you will enjoy us breaking it later." Source: https://exe.dev/docs/faq/undocumented

### Complete command list

Commands from the 2026-08-21 tree at https://exe.dev/api (107 entries; flags as the tree lists them, except `--json`, with docs-only flags marked), followed by commands found only in the docs. "Default token" means the command is in the default `cmds` of an API token (https://exe.dev/docs/https-api).

| Command | Usage and flags | Description |
| --- | --- | --- |
| `help` | `help [command ...]` | Show help information. Default token. |
| `doc` | `doc [slug]` | Browse documentation. |
| `ls` | `ls [-l] [--group=tag\|region\|type] [name\|pattern]` | List your VMs. Default token. |
| `new` | `--comment --cpu --disk --env --image --integration --memory --name --no-email --pool --prompt --registry-auth --setup-script --tag`. Docs only: `--standalone`/`--sandbox`, `--egress`, `--no-pool` | Create a new VM. Default token. |
| `rm` | `rm <vmname>...` | Delete a VM (marked destructive). |
| `restart` | `restart <vmname>` | Restart a VM. |
| `pause` | `pause <vmname>` | Snapshot RAM to disk and free CPU and memory. Default token. |
| `resume` | `resume <vmname>` | Restore RAM from disk. Default token. |
| `rename` | `rename <oldname> <newname>` | Rename a VM. |
| `tag` | `tag [-d] <vm> <tag-name> [tag-name...]` | Add or remove tags. |
| `cp` | `cp <source-vm> [new-name] [--pool] [--memory] [--cpu] [--disk] [--copy-tags]`. Docs only: `--standalone`, `--egress` | Copy an existing VM. |
| `resize` | `resize <vmname> [--memory] [--cpu] [--disk]` | Resize memory, CPU or disk (disk only grows). |
| `comment` | `comment <hostname> <text>` | Set or clear a short comment. |
| `domain add` | `domain add [--wildcard] <vm> <domain>` | Link a custom domain. `--wildcard` issues a `*.<parent>` certificate via DNS-01 delegation. |
| `domain rm` | `domain rm <vm> <domain>` | Remove a custom domain. |
| `domain ls` | `domain ls <vm>` or `domain ls -a` | List custom domains for one VM or all VMs. |
| `share show` | `share show <vm> [--qr]` | Show current shares. Default token. |
| `share port` | `share port <vm> [port]` | Set the HTTP proxy port. |
| `share set-public` | `share set-public <vm>` | Make the proxy public. |
| `share set-private` | `share set-private <vm>` | Restrict the proxy to authenticated users. |
| `share add` | `share add <vm> <email\|team> [--root] [--message='...'] [--qr]` | Share by email or with the team. `--root` grants shell access (SSH, Terminal, Shelley). |
| `share remove` | `share remove <vm> <email\|team> [--root]` | Revoke access, or with `--root` downgrade shell access to web. |
| `share add-link` | `share add-link <vm> [--qr]` | Create a shareable link (Web access only). |
| `share remove-link` | `share remove-link <vm> <token>` | Revoke a shareable link. |
| `share receive-email` | `share receive-email <vm> [on\|off] [--reply-policy=all\|known\|owner\|none]` | Turn inbound email on or off, and limit who the VM may email. |
| `share sso` | `share sso <vm> on\|off` (docs only) | SSO share. Named on the Login with exe and sharing-controls pages, with no page of its own. |
| `whoami` | `whoami` | Show email, keys and other user information. Default token. |
| `ssh-key list` | `ssh-key list` | List SSH keys. Default token. |
| `ssh-key add` | `ssh-key add [--tag=TAG] <public-key>`. Docs only: `--vm=<vm>` (repeatable), `--ips=<cidrs>` | Add a key, optionally scoped to tagged VMs or named VMs, or limited to source IPs. |
| `ssh-key remove` | `ssh-key remove <name\|fingerprint\|public-key>` | Remove a key. |
| `ssh-key rename` | `ssh-key rename <old-name> <new-name>` | Rename a key. |
| `ssh-key generate-api-key` | `[--label=NAME] [--vm=VMNAME] [--cmds=CMD1,CMD2] [--exp=30d]`. Docs only: `--tag=TAG`, `--ips=CIDRS` | Generate an HTTPS API token, or a token for one VM's HTTPS endpoints. |
| `exe0-to-exe1` | `exe0-to-exe1 [--vm=vm-name] "$TOKEN"` (docs only) | Swap a long exe0 token for a short opaque exe1 handle. Default token. |
| `set-region` | `set-region <region-code>` | Set the preferred region for new VMs. |
| `integrations` (alias `int`) | `list [--json [--usage]]`; `setup github [--list\|--verify\|-d\|--delete]`; `setup chatgpt [--name\|--list\|--verify\|-d\|--delete]`; `add <type> --name=<name> [--team] [--act-as-user] [--attach=<spec>] [--bearer] [--comment] [--fields=email,integrations,tags,comment,default_port\|all\|none] [--for=<duration>] [--header] [--no-auth] [--peer] [--readonly] [--repository=owner/repo] [--strip-prefix] [--target]`; `remove <name> [--team]`; `test <name> [--team]`; `edit <name> [--team] [--act-as-user] [--bearer] [--clear-header] [--comment] [--fields] [--header] [--no-auth] [--readonly] [--repository] [--strip-prefix] [--target] [--webhook-url]`; `attach <name> <spec> [--team] [--for <duration> \| --until <RFC3339>]`; `detach <name> <spec> [--team]`; `rename <name> <new-name> [--team]`; `catalog [service-or-search-term]`. Docs only: `list --available`; `add` flags `--audience`, `--consumer`, `--metadata`, `--ttl`, `--endpoint`, `--bucket`, `--access-key-id`, `--secret-access-key`, `--base-url`, `--skip-verify`, `--step-up`, `--webhook-url`, `--bot-token`, `--app-token`, `--token`, `--external-connection`, `--anthropic`, `--openai`, `--openai-account`, `--custom-provider`, `--default`; `edit` flags `--step-up`, `--step-up-require-passkey`, `--reconnect`, `--llm-preferred-model`, `--llm-preferred-reasoning`, provider key flags | Manage integrations. Spec is `vm:<name>`, `tag:<name>` or `auto:all`; team integrations attach only by `tag:`. Details in [section 15](#15-integrations). |
| `team` | `team` (summary). Subcommands: `disable [--yes]`, `members` (alias `team ls`, docs only), `add <email> [<user\|admin\|billing_owner>]`, `remove <email>` (docs only: `--transfer-vms-to <email>`), `role <email> <user\|admin\|billing_owner>`, `rename <name>`, `billing`, `billing update [--name --business-name --phone --address-line1 --address-line2 --address-city --address-state --address-postal-code --address-country --tax-id-type --tax-id-value]`, `transfer <vm_name> <target_email>`, `auth`, `auth set <default\|google\|oidc> [--issuer-url --client-id --client-secret --display-name]`, `settings`, `settings vm-sharing`, `settings auto-join <on\|off>`, `vm ls [-l] [--group=tag\|region\|type\|user\|access]` | View and manage the team. `team` and `team members` are default token commands. |
| `team settings` (docs only) | `vm-placement pool <name>\|member-pool --cpus=N\|poolless\|default`, `standalone admins-only\|all-users\|off`, `core-sharing off`, `public-sharing on\|off`, `session-length 1d` | Team policy settings. `vm-sharing` takes `<admins-only\|all-members>` in the tree and `<off\|admins-only\|all-members>` in the docs. |
| `team usage` (docs only) | `team usage` | Pool capacity, included capacity, disk and bandwidth. Admins and billing owners only. |
| `pool new` | `pool new <name> --cpus=N --region=<region> [--max-vms=M]` | Create a pool. Tree: `--cpus` "a power of 2 from 2 through 128", `--max-vms` "(default 100)". Docs: "any even number of vCPU from 2 to 512", `--max-vms` "the default is 1,000". |
| `pool list` | `pool list`. Docs only: `--usage`, `pool list <name> --usage --range=7d` | List pools with region, size and VM count. |
| `pool adopt` | `pool adopt --vm=<vm-name> --pool=<pool-name>` | Move a VM into a pool ("this can take several minutes"). |
| `pool set-max-vms` | `pool set-max-vms <name> <max> [--force]` | Change a pool's VM cap. The docs use `pool resize --max-vms` instead. |
| `pool delete` | `pool delete <name> [--force]` | Delete a pool. Refused while it has VMs. `--force` detaches them. |
| `pool resize` (docs only) | `pool resize <name> --cpus=N`, `pool resize <name> --max-vms=N` | Resize a pool. Growing above 32 vCPU needs approval. |
| `pool detach` (docs only) | `pool detach --vm=<vm> [--poolless]` | Turn a pool VM into a standalone VM, or move it out of pools while legacy VMs exist. |
| `billing plan` | `billing plan`. Docs only: `--all` | Show the plan and resource limits. |
| `billing usage` | `billing usage [--range=cycle\|24h\|7d\|30d]` | Show VM resource usage against plan quotas. |
| `billing credits` | `billing credits`, `usage [--month=YYYY-MM] [--group=model\|day\|box] [--detail]`, `transactions [--limit=N]` (1-100, default 20), `buy <dollars> [--yes] [--idempotency-key]` | Shelley (LLM) credit balance, spend, history and purchase. |
| `billing rewards` | `billing rewards` | Show earned invite rewards. |
| `billing capacity` | `billing capacity`. Docs only: `--cpu=N` (2, 4, 8, 16 or 32) | Change subscription capacity. |
| `billing payment` | `billing payment [list]`, `remove <ref>`, `default <ref>` | Manage payment methods. |
| `billing manage` | `billing manage` | Open the billing management page (checkout link). |
| `billing update` | `[--name --business-name --phone --address-line1 --address-line2 --address-city --address-state --address-postal-code --address-country --tax-id-type --tax-id-value]` | Update billing contact details for invoices. |
| `billing invoices` | `billing invoices` | Show recent invoices. |
| `billing receipts` | `billing receipts [--from=<YYYY-MM-DD>] [--to=<YYYY-MM-DD>]` | Show credit purchase receipts. |
| `billing statement` | `billing statement [--from] [--to]` | Open a consolidated credit purchase statement. |
| `billing provider link` | `billing provider link <aws\|azure> --token=<link-token> [--size=small\|medium\|large\|xlarge] [--team-name=<name>]` | Connect a cloud marketplace subscription. |
| `billing activate` (docs only) | `billing activate --json` | Named in the "no plan" error's `action`. |
| `billing cancel` (docs only) | `billing cancel` | Print a link to the cancellation page. |
| `invite` | `show`, `link`, `rewards`, `set-reward standard\|bonus-credits\|extra-memory\|extra-disk`, `activity`, `request`, `manage` | Manage invite links and rewards. |
| `shelley install` | `shelley install <vm>` | Install or upgrade Shelley on a VM. |
| `shelley prompt` | `shelley prompt [--model=<model>] [--reasoning=off\|minimal\|low\|medium\|high\|xhigh\|max] <vm> <prompt>` | Send a prompt to Shelley on a VM. |
| `browser` | `browser [--qr]` | Generate a magic link to log in to the website. |
| `ssh` | `ssh [-l user] [user@]vmname [command...]` | SSH into a VM, or run a command on it. |
| `grant-support-root` | `grant-support-root <vmname> on\|off` | Allow exe.dev support to log in to a VM. |
| `exit` | `exit` | Leave the REPL. |
| `stat` | `stat <vm-name> [--range=24h\|7d\|30d]` | vCPU, disk, IO and network RX/TX metrics. |
| `egress` (docs only) | `egress <vm> [integrations\|all]` | Show or set a VM's outbound policy. |
| `backup` (docs only) | `backup new --bucket=<bucket[/prefix]> --integration=<name> [--freeze] <vm>`, `backup list`, `backup status <id>`, `backup watch <id>`, `backup restore <backup> <new-vm>`, `backup vacuum --bucket --integration --keep-days=N [--dry-run]` | Back up VM disks to S3 (development preview). |
| `defaults` (docs only) | `defaults write\|read\|delete <domain> <key> [value]`. Domains are `dev.exe` and `xyz.exe.<vm>` | Per-account and per-VM preferences. |
| `enroll` (docs only) | `enroll --name=<machine>` | Register your own machine. |
| `git new` (docs only) | `git new --name=<repo>` | Create a git repository hosted by exe.dev. |

## 3. HTTP proxy and URLs

- **Automatic HTTPS URL per VM.** `https://<vm>.exe.xyz/` is proxied to the VM, and exe.dev handles certificates and TLS termination. Source: https://exe.dev/docs/proxy
- **Automatic port choice.** "It works from the set of ports exposed by the `EXPOSE` directive in a `Dockerfile`, preferring port 80 and falling back to the smallest exposed TCP port >= 1024." exeuntu's default share port is 8000. Source: https://exe.dev/docs/proxy, https://exe.dev/docs/migrating-to-exe
- **Choose the proxied port.** `ssh exe.dev share port <vmname> <port>` "updates the proxy target while keeping the current visibility setting (private by default)". Source: https://exe.dev/docs/proxy
- **Other ports.** "The proxy transparently forwards ports between 3000 and 9999." Example: `https://vmname.exe.xyz:3456/`. "You may only mark a single port public …; these alternate ports can only be accessed by users with access to the VM." Source: https://exe.dev/docs/proxy
- **Shelley subdomain.** `https://<vm>.shelley.exe.xyz/` reaches Shelley on port 9999. Source: https://exe.dev/docs/shelley/intro
- **Reverse proxy headers.** `X-Forwarded-Proto` (`https` over TLS, otherwise `http`), `X-Forwarded-Host` ("The full host header (including port)"), `X-Forwarded-For` ("any prior `X-Forwarded-For` value plus the client's IP as seen by exe.dev"). Source: https://exe.dev/docs/proxy
- **WebSockets.** WebSocket upgrades are proxied. Without valid credentials on a private VM they get `401`. Source: https://exe.dev/docs/proxy, https://exe.dev/docs/https-tokens-for-vms
- **Edge HTTP features.** "HTTP/2, HSTS, modern cipher suites, all at the edge." "WebSockets, SSE, and long-lived connections supported." Example header `strict-transport-security: max-age=31536000`. Source: https://exe.dev/vps
- **Plain HTTP.** `X-Forwarded-Proto` can be `http` "otherwise", so plain-HTTP requests reach the proxy (inferred). Source: https://exe.dev/docs/proxy
- **Shared IPs and global load balancing.** "far more than is reasonable to pay $2/month per IPv4 address, we pool IP addresses", using a TLS proxy that reads SNI and the Host header. "We terminate our global load balancer for these IPs at dozens of sites around the world." Source: https://exe.dev/docs/architecture
- **Custom domains.** Set a CNAME (subdomain) or ALIAS/ANAME/flattened CNAME/A record (apex) to `vmname.exe.xyz`, then `ssh exe.dev domain add <vm> <domain>`. exe.dev checks the DNS. TLS certificates are issued automatically. Source: https://exe.dev/docs/cnames
- **Unregistered hostnames.** Requests for an unregistered hostname get "a `421 Misdirected Request` page — even if the DNS points at your VM". Source: https://exe.dev/docs/cnames
- **DNS checker widget.** The Custom Domains docs page has an interactive checker that tests whether records resolve to the VM. Source: https://exe.dev/docs/cnames
- **Cloudflare guidance.** Use DNS-only, not proxied, or Snippets/Workers. Use "Flatten CNAME at root" rather than "Flatten all CNAMEs". Source: https://exe.dev/docs/cnames
- **Wildcard TLS certificate.** For "Teams customers": `domain add --wildcard <vm> temp.example.com` prints a CNAME that delegates ACME DNS-01 challenges to exe.dev, then issues `*.example.com`. Every subdomain still needs a CNAME and its own `domain add --wildcard`. "Certificate issuance is rate limited." Source: https://exe.dev/docs/cnames
- **Wildcard DNS routing.** A CNAME `*.app.example.com` → `vmname.exe.xyz`, plus `domain add vmname '*.app.example.com'`, routes "Any `<name>.app.example.com` (one level deep …)" to one VM on one certificate. Source: https://exe.dev/docs/cnames
- **JS dev server setup.** Next.js `allowedDevOrigins` and Vite `server.allowedHosts` must include `my-vm.exe.xyz`. Source: https://exe.dev/docs/faq/nextjs-and-friends

## 4. Privacy and sharing

- **Private by default.** "By default, only users with access to the VM can access the HTTP proxy." The first visit redirects to the exe.dev login. "API clients and WebSockets get a `401` instead." Source: https://exe.dev/docs/proxy
- **Public toggle.** `share set-public <vm>` and `share set-private <vm>`. Only one port can be public. Source: https://exe.dev/docs/sharing, https://exe.dev/docs/proxy
- **Access levels.** Web access means the private HTTPS proxy after login, with no shell. Root access means "Web access plus SSH, the browser Terminal, and Shelley". Root "does not transfer ownership". Source: https://exe.dev/docs/sharing
- **Share by email.** `share add <vm> <email> [--message='...']` grants Web access and sends an email invitation, inviting unregistered addresses too. `--root` "requires an existing exe.dev account" and does not invite unregistered addresses. Source: https://exe.dev/docs/sharing, https://exe.dev/api
- **Share with the team.** `share add <vm> team [--root]`. "Team shares follow current membership: new members gain access and former members lose it." Source: https://exe.dev/docs/sharing
- **Share links.** `share add-link <vm>` creates a link that grants Web access "after the recipient registers and logs in". `share remove-link <vm> <token>` stops new use, but "does not remove people who already accepted it". "Share links grant Web access only, never Root access." Source: https://exe.dev/docs/sharing
- **QR codes.** `--qr` on `share show`, `share add`, `share add-link` and `browser` prints a QR code for the URL. Source: https://exe.dev/api
- **Remove or downgrade.** `share remove <vm> <email>` removes all access. `share remove <vm> <email> --root` downgrades to Web. `share remove <vm> team [--root]`. Source: https://exe.dev/docs/sharing
- **Inspect.** `share show <vm>`. Source: https://exe.dev/docs/sharing
- **What recipients see.** "When you share a VM, recipients can see your email address." Source: https://exe.dev/docs/sharing
- **Access requests.** Visitors without access can request it, which emails the owner. Mute this per VM with `defaults write xyz.exe.my-vm mute-access-requests true`. Source: https://exe.dev/docs/mute-access-requests
- **Anonymous links and SSO shares.** The Login with exe page mentions "an anonymous link" and an "SSO share (`share sso`)", whose visitors "get other `X-ExeDev-` headers instead". The anonymous-link page does not exist (404). `share sso <vm> on|off` is named in the team sharing controls. Neither has documented syntax beyond this. Source: https://exe.dev/docs/login-with-exe, https://exe.dev/docs/teams/sharing-controls
- **Shares cleared on transfer.** `team transfer` "clears all existing shares on the VM (both individual and team shares)". Source: https://exe.dev/docs/teams/members

## 5. Auth and identity ("Login with exe")

- **Identity headers to the app.** For logged-in users with access, the proxy adds `X-ExeDev-UserID` ("A stable, unique user identifier") and `X-ExeDev-Email`. On a public proxy, unauthenticated requests have neither header. Source: https://exe.dev/docs/login-with-exe
- **Login and logout URLs.** `https://vmname.exe.xyz/__exe.dev/login?redirect={path}` logs in and returns to the path. `POST https://vmname.exe.xyz/__exe.dev/logout` "removing the cookie for your domain". A public site can send users through the login URL "to require an e-mail address". Source: https://exe.dev/docs/login-with-exe
- **Local development.** Use mitmdump to inject `X-Exedev-Email` and `X-Exedev-Userid` when testing locally. Source: https://exe.dev/docs/login-with-exe
- **nginx authorization example.** Allow listed emails by checking `$http_x_exedev_email`. Source: https://exe.dev/docs/login-with-exe
- **Account login methods.** "By default, team members log in with email and passkey." Teams can enforce Google OAuth or OIDC. `browser` prints a magic login link. Source: https://exe.dev/docs/teams/sso, https://exe.dev/api
- **Token-authenticated requests to VMs.** The VM also receives `X-ExeDev-Token-Ctx` (the signed `ctx` from the token). See section 8. Source: https://exe.dev/docs/https-tokens-for-vms
- **Reflection.** VMs can learn the owner's email, tags, comment and attached integrations through the reflection integration (`--fields=email,integrations,tags,comment,default_port`). Source: https://exe.dev/api, https://exe.dev/docs/integrations-reflection

## 6. Browser features (dashboard, web terminal)

The docs have no page on the dashboard or the web terminal. Only the facts below are stated.

- **Dashboard at `https://exe.dev/` and `https://exe.dev/vms`.** It lists VMs with "Open in VSCode" links, and has a **Machines** section and a **Register Machine** button. Source: https://exe.dev/docs/faq/vscode, https://exe.dev/docs/machines
- **Browser Terminal.** Named as part of Root access ("SSH, the browser Terminal, and Shelley"). Its behaviour is not documented. Source: https://exe.dev/docs/sharing, https://exe.dev/docs/teams/vms
- **Account web pages.** Pages named in the docs: `/user` (newsletter setting), `/user/security` (SSH keys), `/user/teams` (accept invites), `/user/shelley` (buy credits), `/credits/buy`, `/billing`, `/billing/update`, `/billing/work-upgrade`, `/subscribe`, `/team`, `/team/members`, `/team/vms`, `/team/pools`, `/team/usage`, `/team/billing`, `/integrations/add?service=<name>`. The Invites page opens with `invite manage`. Source: https://exe.dev/docs/release-notes, https://exe.dev/docs/faq/heisen-connect, https://exe.dev/docs/teams/members, https://exe.dev/docs/billing/overview, https://exe.dev/docs/pools, https://exe.dev/docs/integrations-catalog
- **Suggest links.** `https://exe.dev/suggest?command=<urlencoded-command>` opens a dashboard page that describes one command for the user to review and approve. Adding `&preflight=1` returns 200 if the command can be suggested. Source: https://exe.dev/docs/suggest-links
- **Repo buttons.** `https://exe.dev/new?repo=https://github.com/OWNER/REPO` creates a VM, opens Shelley, clones the repo and prefills deploy instructions. There are "Deploy on exe.dev" and "Build with Shelley" README badges. Source: https://exe.dev/docs/repo-buttons
- **API/CLI explorer.** `https://exe.dev/api` is an in-browser emulator of the CLI and HTTPS API, with a guided tour. Source: https://exe.dev/api
- **Apps.** /pricing/compare lists an iOS app, a Mac app and an Android app on all plans. Source: https://exe.dev/pricing/compare
- **UI shows the command it runs.** "exe.dev's UI shows you the command it's running, so you always know how to script it." (blog index tagline) Source: https://blog.exe.dev/
- **Open-source web terminal parts.** `exe-tty` is a web terminal whose tabs are `exe-scroll` sessions (detachable, with scrollback, `send-keys` and `capture-pane`). `exe-ssh` is an experimental terminal over HTTPS with named sessions and reconnect. Whether the dashboard's Terminal uses them is not stated. Source: https://github.com/boldsoftware/exe.dev/tree/main/exe-tty, https://github.com/boldsoftware/exe.dev/tree/main/exe-scroll, https://github.com/boldsoftware/exe.dev/tree/main/exe-ssh
- **Docs as an agent resource.** `llms.txt`, `llms-full.txt`, `.md` variants of every page, and `doc [slug]` in the CLI. Source: https://exe.dev/llms.txt, https://exe.dev/api

## 7. Agents: Shelley and sudo

- **Shelley.** A web-based coding agent that "works on mobile". It runs on every exeuntu VM on port 9999, at `https://vmname.shelley.exe.xyz/`. Disable it with `sudo systemctl disable --now shelley.socket shelley.service`. Open source at github.com/boldsoftware/shelley. Source: https://exe.dev/docs/shelley/intro, https://exe.dev/docs/release-notes
- **Parallel conversations and working directory.** Shelley needs a starting directory chosen per conversation, and "You can also have multiple conversations going on in parallel, either on one VM or on multiple." Source: https://exe.dev/docs/shelley/unique
- **Generations and compaction.** "When conversations get long, you can choose to “compact” them, and this creates a new “generation.”" (inner quotes shown as curly quotes) Source: https://exe.dev/docs/shelley/unique
- **Browser tool.** "Shelley's browser tool controls a Chromium and can navigate and take screenshots. It can also take profiles and do considerable debugging." Source: https://exe.dev/docs/shelley/unique
- **Bring your own key.** "Add / Remove Models..." in the model menu, for Anthropic, OpenAI, Gemini, and the z.ai coding endpoint `https://api.z.ai/api/coding/paas/v4`. Source: https://exe.dev/docs/shelley/byok
- **AGENTS.md.** Shelley reads `~/.config/shelley/AGENTS.md`, plus project `AGENTS.md` "in the git root or working directory", and also notices `CLAUDE.md` and `DEAR_LLM.md`. Source: https://exe.dev/docs/shelley/agents-md
- **Upgrade.** Use the `⋮` menu → **Check for New Version**, or run `shelley install <vm>`. Source: https://exe.dev/docs/shelley/upgrading
- **Prompt from the CLI.** `shelley prompt [--model] [--reasoning] <vm> <prompt>`, and `new --prompt`. Source: https://exe.dev/api
- **Default model.** `integrations edit llm --llm-preferred-model=anthropic/claude-opus-5-5 --llm-preferred-reasoning=high`. Model IDs are at `https://llm.int.exe.xyz/models.json`. Reasoning levels are `off`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max`. Source: https://exe.dev/docs/default-model
- **LLM gateway and credits.** Managed access to "Anthropic, OpenAI, Fireworks, xAI, and Google Gemini models, plus Deepgram recorded-audio transcription", through the default `llm` integration attached to `auto:all` at `https://llm.int.exe.xyz`, "with no provider API keys stored on the VM". "Plans with Shelley access include an initial credit." Personal, Work and Enterprise have no monthly credit. Legacy plans had "$20/month". Credits are per member, not shared, and a team card can pay for them. Source: https://exe.dev/docs/shelley/llm-gateway, https://exe.dev/docs/billing/overview, https://exe.dev/docs/billing/individual, https://exe.dev/docs/teams/shelley
- **GUTS starter template.** exeuntu with Shelley starts from a "welcome" server written in Go with SQLite, and Shelley builds on it by default. Source: https://exe.dev/docs/guts
- **Other agents pre-installed.** exeuntu ships `claude`, `codex` and `pi`. Update them with `sudo exeuntu update claude`, `sudo exeuntu update codex`, `exeuntu update pi`, optionally with `--version <v>`. Source: https://exe.dev/docs/upgrade-codex
- **sudo assistant.** `https://exe.dev/sudo/` is "an assistant for managing all your agents and compute". It "can create VMs and start new agents on your behalf" through an exe integration on its VM. The sudo UI "brings all your Shelley agents into one customizable view" and can show Claude Code agents too. "Under the hood, `sudo` is a long-running agent that uses the Shelley harness on a dedicated VM." Source: https://exe.dev/docs/sudo
- **Agent skill.** A coding-agent skill at github.com/boldsoftware/exe.dev `skill/SKILL.md`. Source: https://exe.dev/docs/agent-skill

## 8. HTTPS API, tokens, MCP and SDKs

- **One endpoint.** `POST https://exe.dev/exec`. The body is the CLI command. "JSON output is always enabled." Source: https://exe.dev/docs/https-api
- **Bearer tokens.** `ssh exe.dev ssh-key generate-api-key --label=ci --cmds=new,ls,ssh,rm --exp=30d`. `--tag=TAG` limits the token to VMs with that tag, and VMs it creates get the tag. `--vm=VMNAME` makes a token for one VM's HTTPS endpoints. Source: https://exe.dev/docs/https-api
- **Token permission JSON.** Fields `exp`, `nbf`, `cmds`, `ips`, `ctx`. Default `cmds` is `["help","ls","new","pause","resume","whoami","ssh-key list","share show","exe0-to-exe1","team","team members"]`. `"ssh <vm-name>"` limits `ssh` to one VM. Limits: "`ips` must be a non-empty list of at most 64 ranges", "The entire token must not exceed 8KB", `exp`/`nbf` "between Jan 1, 2000 (946684800) and Jan 1, 2100 (4102444800)". The default `exp` is "the distant future". Source: https://exe.dev/docs/https-api
- **Locally signed tokens.** Sign the permissions with `ssh-keygen -Y sign -f <key> -n v0@exe.dev`, giving `exe0.<payload>.<sig>`. Use `-n v0@VMNAME.exe.xyz` for VM tokens. Revoke by removing the SSH key. Source: https://exe.dev/docs/https-api-local-key
- **Short tokens.** `ssh exe.dev exe0-to-exe1 [--vm=vm-name] "$TOKEN"` returns an opaque exe1 handle, "validated through its underlying exe0 token on every use". Source: https://exe.dev/docs/https-api-local-key
- **Run commands on VMs over HTTPS.** `-d 'ssh my-vm whoami'`. Output streams, with stdout and stderr mixed. The exit code comes in the `X-Exe-Exit` trailer. With `Accept: application/x-ndjson`, the response is lines like `{"stdout":"<base64>"}`, `{"stderr":…}`, `{"exit_code":N}`, plus a blank keepalive line "Every 30 seconds". `ssh` has no time limit over the API. Source: https://exe.dev/docs/https-api-run-on-vm
- **Limits and errors.** Body limit "64KB" (413). "Most commands have 30 seconds", `new` "9 minutes", `cp` "5 minutes 30 seconds". `429` is "per-key". Status codes 400, 401, 403, 404, 405, 422 (with code `host_busy`), 500 and 504. JSON errors carry `trace_id`, also sent as the `X-Trace-ID` header. No stdin, no pty. "There is no built-in nonce or `jti` mechanism." Source: https://exe.dev/docs/https-api
- **VM HTTPS tokens.** Pass `X-Exedev-Authorization: Bearer <token>` (preferred, stripped before forwarding), `Authorization: Bearer` (deprecated), or Basic auth with the token as password ("VM proxy only"). The VM receives `X-ExeDev-UserID`, `X-ExeDev-Email` and `X-ExeDev-Token-Ctx`. Works with `git` credential helpers and `docker login myvm.exe.xyz -u token --password-stdin`. Non-HTML requests get `401` with `WWW-Authenticate: Basic realm="exe.dev"`. Browser `fetch` gets a `Bearer` challenge. Source: https://exe.dev/docs/https-tokens-for-vms
- **VM-scoped SSH keys.** `cat key.pub | ssh exe.dev ssh-key add --vm=my-vm` (repeatable). The key can SSH to that VM and sign its HTTPS tokens. Source: https://exe.dev/docs/vm-scoped-ssh-keys
- **IP allowlists.** `ssh-key add --ips` and `generate-api-key --ips`. A token works only from addresses in both lists. "Requests from exe.dev VMs come from addresses shared with other users' VMs, so an allowlist is no protection for credentials used from VMs." Source: https://exe.dev/docs/https-api
- **SDKs.** TypeScript `npm install @exedev/sdk` (github.com/boldsoftware/exe-sdk-js) and Python `pip install exedev` (github.com/boldsoftware/exe-sdk-python). A Rust crate also exists (github.com/boldsoftware/exe-sdk-rust, and the deploy recipe `rust-sdk`). They create VMs, run commands with streamed output and exit codes, and copy files. Both read `EXE_TOKEN`. Source: https://exe.dev/docs/https-api
- **MCP server.** `https://exe.dev/mcp`, with an OAuth browser sign-in. There are plugins for Claude, ChatGPT and Gemini CLI in github.com/boldsoftware/exe.dev, and a deploy recipe "Give any agent a sandbox over MCP" (`/deploy/exe-mcp`). Source: https://exe.dev/docs/mcp

## 9. Backups and disk persistence

- **Local NVMe disks.** "Your VMs run directly on local NVMe." Source: https://exe.dev/docs/what-is-exe
- **Replicated for durability.** "The VM block devices changes are actively streamed to other computers in the cluster, giving you regional durability." "There is a recent snapshot of your VM, somewhere else in the cluster where it can be rapidly restarted." Source: https://exe.dev/docs/what-is-exe, https://exe.dev/docs/architecture
- **Live migration.** Self-racked machines allow "rapid live-migration of customer VMs". Source: https://exe.dev/docs/infrastructure
- **Persistent filesystem.** "your VM comes with a normal, boring file system. Run a database on it." Source: https://exe.dev/docs/serverful
- **Disk usage measurement.** Disk is measured as ext4 filesystem usage, and exe.dev "will occasionally run `fstrim`". Source: https://exe.dev/docs/faq/disk-usage
- **Backups to your own S3 (development preview).** `backup new --bucket=<bucket[/prefix]> --integration=<name> [--freeze] <vm>`. The disk is snapshotted, cut into 1MB chunks, compressed, and only new chunks are uploaded (desync/casync format, under `chunks/` and `indexes/`). Works with AWS via a WIF integration, or any S3-compatible store via an s3 integration. "Backups are tested against AWS S3, Tigris and Cloudflare R2." Source: https://exe.dev/docs/vm-backups
- **Backup operations.** `backup list`, `backup status <id>`, `backup watch <id>`, `backup restore <backup> <new-vm>`. Operations run in the background. Source: https://exe.dev/docs/vm-backups
- **Retention cleanup.** `backup vacuum --keep-days=N` ("at least 7") keeps each VM's newest backup. `--dry-run`. "Backups and restores at the location fail while a vacuum … runs." Source: https://exe.dev/docs/vm-backups
- **Restore without exe.dev.** `desync extract -s "$STORE/chunks/" "$STORE/indexes/<name>.caibx" disk.img`, then mount it as ext4 (no partition table). Source: https://exe.dev/docs/vm-backups

## 10. Idle and stop behaviour

- **No idle auto-stop is documented.** VMs are "long-lived, persistent". "most VMs end up being idle most of the time. That's fine; that means your resources are available to your other VMs." No docs page describes VMs stopping or sleeping when idle. Source: https://exe.dev/docs/what-is-exe, https://exe.dev/docs/billing/personal
- **Manual stop.** `sudo poweroff` inside the VM stops it and keeps its disk. `restart` boots it again. Source: https://exe.dev/pools
- **Manual pause.** `pause` and `resume` snapshot RAM to disk and back (see section 1). Source: https://exe.dev/api
- **Stop on cancellation.** At the end of a cancelled billing cycle the account becomes "a free plan that cannot create or start VMs". Running VMs "may be stopped. We email you the stop date first." "Stopping a VM does not delete its disk or data." Source: https://exe.dev/docs/billing/subscriptions
- **Host pressure.** `host_busy`: "the host is short of memory right now and is starting or pausing VMs slowly". Source: https://exe.dev/docs/https-api

## 11. Pools and standalone VMs (sandboxes)

- **Shared capacity model.** "Your VMs share CPU/RAM—you pay for underlying resources, not per VM." A pool is "a set of hard CPU/RAM resources", like a `cgroup`. Source: https://exe.dev/docs/what-is-exe, https://exe.dev/docs/architecture
- **Pool kinds.** Shared team pool (`pool new`), member pool (one per member, created on first `new`), and standalone VM ("a pool of one"). Source: https://exe.dev/docs/pools
- **Sizes.** "Pool capacity comes in units of 2 vCPUs / 4 GiB of memory. On Work, a pool can be any even number of vCPU from 2 to 512, with 2 GiB of memory per vCPU." "A pool holds up to 1,000 VMs. There is no team-wide VM limit." Sizes up to 32 vCPU take effect immediately. Larger sizes need support approval (the pool stays pending and is not billed). Shrinking is immediate. "A pool cannot shrink below the size of its largest VM." Source: https://exe.dev/docs/pools
- **Default placement.** `team settings vm-placement pool <name> | member-pool --cpus=N | poolless | default`. `new --pool=<name>` always overrides it. Source: https://exe.dev/docs/pools
- **Move VMs.** `pool adopt --vm --pool` (takes several minutes, at most three in progress per team). `pool detach --vm` turns a VM into a standalone VM and "cannot be undone". `pool detach --vm --poolless` applies during migration only. Source: https://exe.dev/docs/pools, https://exe.dev/docs/migrating-to-pools
- **Pool usage views.** `pool list [--usage] [--range=7d]`, `team usage`, `/team/pools`, `/team/usage`. Source: https://exe.dev/docs/pools
- **Migration to pools.** Legacy team VMs stay outside pools until adopted, and are billed only for disk and bandwidth meanwhile. Source: https://exe.dev/docs/migrating-to-pools
- **Standalone VM.** `new --standalone` (alias `--sandbox`), `cp <vm> --standalone`, `pool detach --vm=<vm>`. Reserved capacity is "metered by the second … stops while the VM is paused, and ends when you delete it". "with no minimum charge and no rounding up to the hour". Memory is "up to 2 GiB of memory per vCPU". Size limit is "up to 32 vCPUs". A standalone VM cannot move into a pool. The full lifecycle works over SSH. Source: https://exe.dev/docs/standalone-vms
- **Who can create standalone VMs.** Any Personal account. On Work and Enterprise, `team settings standalone admins-only|all-users|off`, which is off by default. Source: https://exe.dev/docs/standalone-vms
- **Sandbox egress lock.** "We strongly recommend this for any sandbox an agent works in": `--egress=integrations`. Source: https://exe.dev/docs/standalone-vms

## 12. Teams

- **Roles.** `billing_owner` ("Everything. Manages billing, can disband the team, configure SSO"), `admin` ("Add/remove members, SSH into member VMs, transfer VMs"), `user` ("Create and manage their own VMs, access team-shared VMs"). "A team always has at least one billing owner." Source: https://exe.dev/docs/teams/overview
- **Create a team.** Created through billing checkout (Work plan). Existing VMs become team VMs. Source: https://exe.dev/docs/teams/members
- **Invite members.** `team add <email>`. Existing users accept on `/user/teams`. New users join through a signup link. "Invites expire after 24 hours." On joining, IP shard collisions between members' VMs "get reassigned automatically". Source: https://exe.dev/docs/teams/members
- **Auto-join by email domain.** `team settings auto-join <on|off>`: "Allow users from your email domain to join this team on signup". Source: https://exe.dev/api
- **Members, roles, removal.** `team members` (alias `team ls`), `team role`, `team remove <email> [--transfer-vms-to <email>]` (refused while the member owns VMs, unless transferring). `team rename`. Source: https://exe.dev/docs/teams/members, https://exe.dev/api
- **Transfer a VM.** `team transfer <vm> <email>` changes the owner and clears shares. Source: https://exe.dev/docs/teams/members
- **Disband.** `team disable [--yes]`, only after other members are removed and pools deleted. VMs stay on the personal account. Source: https://exe.dev/docs/teams/members
- **Admin powers over member VMs.** Admins can SSH into, rename, delete and copy any member's VM. `team vm ls [--group=user|access|tag|region|type]`, `/team/vms`. Source: https://exe.dev/docs/teams/vms
- **CPU core sharing.** By default a team's VMs may share the two hyperthreads of a core, but "never share a core with VMs outside the team". `team settings core-sharing off` gives each VM a core to itself. Source: https://exe.dev/docs/teams/vms
- **Sharing controls.** `team settings vm-sharing <off|admins-only|all-members>` and `team settings public-sharing <on|off>`. Neither is retroactive. Source: https://exe.dev/docs/teams/sharing-controls
- **Team SSO.** `team auth set google`, or `team auth set oidc --issuer-url --client-id --client-secret [--display-name]`, which runs OIDC discovery. Callback is `https://exe.dev/oauth/oidc/callback`. `team auth set default` resets it. "Signing in with Google does not bypass OIDC." Source: https://exe.dev/docs/teams/sso
- **Session length.** `team settings session-length 1d`. Source: https://exe.dev/docs/teams/sso
- **Team integrations.** `integrations add … --team`. Team integrations attach only by `tag:`. Source: https://exe.dev/api
- **Team billing details.** `team billing update …`. Source: https://exe.dev/api

## 13. Billing, plans and limits

- **Personal plan.** One account. "2 vCPU · 4 GB | 100 GB | $15/mo", "4 vCPU · 8 GB | 200 GB | $35/mo", "8 vCPU · 16 GB | 400 GB | $75/mo", "16 vCPU · 32 GB | 800 GB | $155/mo", "32 vCPU · 64 GB | 1600 GB | $315/mo". "Every capacity includes 200 GB of outbound bandwidth and up to 50 VMs." `billing capacity --cpu=N` changes capacity with proration. Source: https://exe.dev/docs/billing/personal
- **Work plan.** "starts at $75/month for the whole team" and includes "2 vCPUs + 4 GiB". Extra capacity is "$0.105 per 2 vCPU / 4 GiB unit-hour". Intro price "$37.50/month for 3 months". Per pool: "Disk: 100 GB per 2 vCPU", "Bandwidth: 50 GB per vCPU per billing period". ACH payment is available. Source: https://exe.dev/docs/billing/work, https://exe.dev/docs/pools
- **Enterprise.** Priced by contract. "The minimum contract is one entire host." Source: https://exe.dev/docs/enterprise
- **Legacy plans.** Individual: Small "2 vCPU · 8 GB … $20/mo" up to XLarge "16 vCPU · 64 GB … $160/mo", with "200 GB of outbound bandwidth, up to 50 VMs, and a $20/month Shelley credit". Team: per member, "$25/mo" to "$200/mo", "250 GB of outbound bandwidth, up to 50 VMs". Legacy Team quota example: "VMs: 12 / 100". Source: https://exe.dev/docs/billing/individual, https://exe.dev/docs/billing/team, https://exe.dev/docs/teams/vms
- **Standalone pricing.** "$0.105 per 2 vCPU / 4 GiB unit-hour", per second. Table rows: "1 vCPU / 2 GiB | 0.5 | $0.0525 | $38.35" through "16 vCPU / 32 GiB | 8 | $0.84 | $613.60", based on a "730.5-hour average month". Source: https://exe.dev/docs/standalone-vms
- **Metered disk and bandwidth.** Extra disk is billed in GiB-months on the average over the cycle, not the peak. Bandwidth is outbound only ("Inbound traffic does not count"), measured in GiB (1,073,741,824 bytes). Rates from the /pricing/compare table: additional disk "$0.08 / GiB / month", additional bandwidth "$0.05 / GiB". Source: https://exe.dev/docs/billing/usage, https://exe.dev/pricing/compare
- **Trials.** A free 7-day trial by linking a paid ChatGPT subscription ("no card", starting at the first VM) or through an invite (card required, not charged until the trial ends). Source: https://exe.dev/docs/billing/overview, https://exe.dev/docs/invites
- **Payment channels.** Stripe checkout, App Store, AWS, Azure and Google Cloud Marketplace (`billing provider link`), and ACH on Work. Source: https://exe.dev/docs/billing/subscriptions, https://exe.dev/api
- **Usage views.** `billing usage [--range]`, `billing credits usage`, `billing invoices`, `billing receipts`, `billing statement`. Source: https://exe.dev/api
- **Invites and rewards.** Single-use trial invite codes (web link or SSH command), plus a reusable reward link. Rewards are "credits, extra memory, or extra disk" for both accounts once the invitee pays. Commands: `invite show|link|rewards|set-reward|activity|request|manage`, `billing rewards`. Source: https://exe.dev/docs/invites

## 14. Networking

- **Outbound.** "A standalone VM reaches the whole internet by default." The default egress policy is `all`. Source: https://exe.dev/docs/standalone-vms, https://exe.dev/docs/internet-access
- **Egress policy.** `ssh exe.dev egress <vm> [integrations|all]`, `new --egress=integrations`, `cp --egress`. `integrations` blocks the public internet but keeps "exe.dev metadata and attached integration endpoints". Source: https://exe.dev/docs/internet-access
- **Metadata service and DNS.** `169.254.169.254` serves DNS ("exe.dev is transitioning VMs to the DNS server at `169.254.169.254`") and the email gateway (`/gateway/email/send`). Source: https://exe.dev/docs/internet-access, https://exe.dev/docs/send-email
- **Inbound.** There is no public IP per VM. Inbound traffic arrives only through the HTTPS proxy and SSH routing. /vps says "The only thing facing the public internet is the exe.dev HTTPS proxy on 443. SSH is brokered through exe.dev." The docs also describe URLs on ports 3000-9999 (`https://vmname.exe.xyz:3456/`), and `X-Forwarded-Proto` can be `http`, so other listening ports exist (inferred). Source: https://exe.dev/vps, https://exe.dev/docs/proxy Source: https://exe.dev/docs/faq/how-exedev-works
- **IPv6.** Not documented, apart from IPv6 CIDRs being accepted in token `ips` allowlists. Source: https://exe.dev/docs/https-api
- **No private network between VMs.** "VMs, even within one account, are isolated from each other. There is not a “private network” which connects them." (inner quotes shown as curly quotes) Suggested workarounds are Tailscale or SSH, plus the VM-to-VM integration. Source: https://exe.dev/docs/faq/cross-vm-networking
- **Receive email.** `share receive-email <vm> on|off`. Mail to `*@vmname.exe.xyz` lands in `~/Maildir/new/`, with a `Delivered-To:` header added and `DKIM-Signature:` removed. Limits: "1MB maximum message size", "No custom domains yet, only `*.exe.xyz`", "No spam, virus, phishing, or safety checks". "If there are more than 1000 files in that directory, we will automatically disable email receiving." Source: https://exe.dev/docs/receive-email
- **Send email.** `POST http://169.254.169.254/gateway/email/send` with `to`, `subject`, `body`, and optionally `reply_to`, `in_reply_to`, `references`, `attachments`. Plain text only. "Sending is rate-limited." "Attachment count and size are limited." Recipients must be you, a team member, someone who logged into your private-but-shared VM, or a correspondent. Source: https://exe.dev/docs/send-email
- **Email reply permissions.** Replies are scoped to a thread "within the last 30 days". Correspondents can send subject `subscribe` or `unsubscribe`. Inbound DKIM must be valid and aligned. `--reply-policy=all|known|owner|none`. Source: https://exe.dev/docs/send-email
- **Registered-machine tunnel.** Uses WireGuard outbound, needing "outbound TCP 443 and UDP 51820". Source: https://exe.dev/docs/machines

## 15. Integrations

Detailed notes per integrations page. All of this comes from the docs pages cited in each bullet.

### What are Integrations? (https://exe.dev/docs/integrations)

- **Integrations framework (network-edge secret injection).** Integrations connect a VM to other services and "inject secrets" on the network so secrets "cannot be extracted from the VM itself". Created with `integrations add`, attached with `integrations attach`. Managed from the Integrations page in the web UI (`/integrations`) or via SSH. Source: https://exe.dev/docs/integrations
- **Where secrets live.** "the secret is stored server-side and injected at the network edge when your VM calls the integration hostname. The VM — and any agent running on it — can *use* the integration but can never read the secret." `integrations list --json` shows stored secrets as `***`. Source: https://exe.dev/docs/integrations
- **Discover addable integrations.** `integrations list --available` prints "the built-ins, catalog services, and databases you can add right now, each with its next command"; add `--json` for a machine-readable array. Catalog "covers well over a hundred services". Source: https://exe.dev/docs/integrations
- **Default integrations on new accounts.** `reflection` (all reflection fields, attached `auto:all`, reachable at `reflection.int.exe.xyz`) and `llm` (managed model list at `https://llm.int.exe.xyz/v1/models`, attached `auto:all`, managed Anthropic, OpenAI and Fireworks providers). Reinstall: `int add reflection --default` and `integrations add llm --name llm --attach auto:all`. Source: https://exe.dev/docs/integrations
- **Secrets from stdin.** Credential flags (`--openai-key`, `--bot-token`, `--app-token`, `--webhook-url`, `--bearer`, etc.) accept `-` to read from stdin, e.g. `printf '%s' "$OPENAI_API_KEY" | ssh exe.dev integrations add llm --name openai-key --openai=byok --openai-key=-`. One `-` flag gets the complete stdin (multiline PEM OK); multiple `-` flags take one non-empty value per line "in the exact order the flags appear on the command line"; a multiline credential must be supplied by itself. Interactive shell prompts in flag order. Works with password managers (`op read ... | ssh exe.dev integrations add slack --name mybot --bot-token=-`). Source: https://exe.dev/docs/integrations
- **Integration types listed as "common public":** HTTP Proxy, VM-to-VM, External Connections, GitHub, LLM, Object Storage (S3), Reflection, Slack, Slack Bot, Discord, Discord Bot, Remote MCP Servers; plus Identity Federation guides for AWS, GCP, Anthropic, OpenAI, Tailscale. Source: https://exe.dev/docs/integrations
- **Hostname scheme (cross-page).** Personal integrations: `https://<integration-name>.int.exe.xyz`; team integrations: `https://<integration-name>.team.exe.xyz` (stated on the LLM, WIF and Remote MCP pages). `--team` flag creates a team integration. Source: https://exe.dev/docs/integrations-llm
- **Lifecycle subcommands (cross-page).** `integrations edit <name> ...`, `integrations remove`, `integrations test <name>`, `integrations list --json`, `integrations setup <kind>`, `integrations detach`. Source: https://exe.dev/docs/integrations-remote-mcp, https://exe.dev/docs/integrations-attach

### HTTP Proxy Integration (https://exe.dev/docs/integrations-http-proxy)

- **HTTP(S) proxy with header injection.** Proxies to a `--target` and injects a header. Example: `integrations add http-proxy --name mirror --target https://httpbin.org/ --header prettiest-of-them-all:me --attach vm:my-vm-name`; from the VM: `curl https://mirror.int.exe.xyz/`. Supports `--header`, `--bearer`, and HTTP basic auth; credentials stored server-side. Source: https://exe.dev/docs/integrations-http-proxy
- **Path rewriting (`--strip-prefix`).** `integrations add http-proxy --name myapi --target https://api.example.com --bearer sk-... --strip-prefix /api/v3`. `https://myapi.int.exe.xyz/api/v3/users` → `https://api.example.com/users`; paths outside the prefix pass through unchanged. Matching is segment-aligned (`/api/v3x/other` does not match). Prefix must start with `/`, no regex, "only letters, digits, and `- _ . ~` in path segments". Change with `integrations edit <name> --strip-prefix <new>`, remove with `--strip-prefix=""`. "The target URL itself still must not carry a path". Source: https://exe.dev/docs/integrations-http-proxy
- **Peer flag (`--peer`).** Turns the proxy into a VM-to-VM proxy: `integrations add http-proxy --name talk-to-bob --target https://bob.<your-domain>/ --peer --attach vm:alice`; requests arrive with `X-Exedev-Source-Vm: alice`. Detailed under VM-to-VM below. Source: https://exe.dev/docs/integrations-http-proxy

### Integration catalog (https://exe.dev/docs/integrations-catalog)

- **Catalog of API-credential proxies.** Public catalog services, each added by handle. The table lists 181 services: 178 with connection type "API credential", 2 "Credential mint" (`reddit-ads`, `twitch`), 1 "OAuth" (`remote-mcp`). Source: https://exe.dev/docs/integrations-catalog
- **Connect links.** `https://exe.dev/integrations/add?service=<handle>&attach=vm:<vm>&for=<duration>&source=shelley`. "The link only pre-fills the add dialog. The user reviews it and supplies or authorizes credentials on exe.dev; credentials never belong in the URL." Source: https://exe.dev/docs/integrations-catalog
- **Per-service descriptors / service notes.** Each service has a descriptor carrying auth scheme (Bearer, custom header, Basic, query param, path segment), base host, verify probe, and operational caveats. Common flags in notes: `--base-url` (self-hosted or regional hosts), `--skip-verify` (add a key the verify probe can't validate), service-specific fields such as `--project` (DebugBear), `--subject_email` (googlesa), `--realm` (keycloak). Source: https://exe.dev/docs/integrations-catalog
- **Path allowlists on some services.** Several descriptors refuse paths "with a 403 before it reaches" the vendor: Composio (v3.1 REST only; blocks auth_configs, mcp, webhook_subscriptions, legacy /api/v3), GitBook (content API only; refuses /v1/orgs, /v1/git, /v1/integrations and any `%2F`), Logfire (only `POST /v2/query`), Porkbun (only domain, dns, pricing, ping, account/balance). Keycloak is "path-gated to /realms/". Source: https://exe.dev/docs/integrations-catalog
- **Full list of catalog services (name (`handle`)):** AgentMail (`agentmail`), Airtable (`airtable`), Algolia (`algolia`), Alpha Vantage (market data) (`alphavantage`), Amplitude (`amplitude`), Anthropic (`anthropic`), Argo CD (`argocd`), Asana (`asana`), AssemblyAI (`assemblyai`), atcr.io (AT Protocol container registry) (`atcr`), Attio (`attio`), Axiom (`axiom`), 511 SF Bay (transit & traffic) (`bay511`), Better Stack (`betterstack`), Bitbucket Cloud (`bitbucket`), Brave Search API (`brave`), Buildkite (`buildkite`), Cal.com (`calcom`), Calendly (`calendly`), Cerebras (`cerebras`), CircleCI (`circleci`), Clerk (`clerk`), ClickHouse Cloud (`clickhouse`), ClickUp (`clickup`), Cloudflare (`cloudflare`), CockroachDB Cloud (`cockroachdb`), Cohere (`cohere`), CoinGecko (`coingecko`), Composio (`composio`), Confluence Cloud (`confluence`), Convex (`convex`), crates.io (`cratesio`), Datadog (`datadog`), DebugBear (`debugbear`), Deepgram (`deepgram`), DeepSeek (`deepseek`), DigitalOcean (`digitalocean`), Docker Hub (`dockerhub`), Doppler (`doppler`), Dynatrace (`dynatrace`), EasyPost (`easypost`), ElevenLabs (`elevenlabs`), Etherscan (`etherscan`), Exa (`exa`), Fastly (`fastly`), Fastmail (`fastmail`), Figma (`figma`), Finnhub (`finnhub`), Firecrawl (`firecrawl`), Fireworks AI (`fireworks`), Fly.io (`flyio`), Forgejo (`forgejo`), Freshdesk (`freshdesk`), Front (`front`), Google Artifact Registry (`gar`), Google Gemini (`gemini`), GitHub Container Registry (ghcr.io) (`ghcr`), Ghost (Content API) (`ghost`), GitBook (`gitbook`), GitGuardian (`gitguardian`), GitLab (`gitlab`), Google Maps Platform (`googlemaps`), Google Service Account (JWT-bearer token mint) (`googlesa`), Google Sheets (read) (`googlesheets`), Grafana (`grafana`), Groq (`groq`), HashiCorp Vault (`hashicorpvault`), Have I Been Pwned (`haveibeenpwned`), Heroku (`heroku`), Hetzner Cloud (`hetzner`), Home Assistant (`homeassistant`), Honcho (`honcho`), Honeycomb (`honeycomb`), HubSpot (`hubspot`), HubSpot (`hubspotapi`), Hugging Face (`huggingface`), Infisical (`infisical`), InfluxDB Cloud (`influxdb`), Intercom (`intercom`), Jenkins (`jenkins`), Jina AI (`jina`), Jira Cloud (`jira`), Kernel (`kernel`), Keycloak (OAuth2 token mint) (`keycloak`), Last.fm (`lastfm`), LaunchDarkly (`launchdarkly`), Lemon Squeezy (`lemonsqueezy`), Linear (`linear`), Linode (Akamai) (`linode`), Pydantic Logfire (`logfire`), Grafana Loki (`loki`), Mailgun (`mailgun`), Mattermost (`mattermost`), Meilisearch (`meilisearch`), MiniMax (`minimax`), Mistral (`mistral`), Mixpanel (`mixpanel`), monday.com (`monday`), Neon (`neon`), Netlify (`netlify`), Netlify (`netlifyapi`), New Relic (`newrelic`), NewsAPI.org (`newsapi`), NextDNS (`nextdns`), Notion (`notion`), npm registry (`npm`), Okta (`okta`), Ollama Cloud (`ollama-cloud`), OMDb (movie database) (`omdb`), 1Password Connect (self-hosted) (`onepassword`), OneSignal (`onesignal`), OpenAI (`openai`), OpenAI Ads (ChatGPT) (`openai-ads`), OpenRouter (`openrouter`), OpenWeather (`openweather`), Opsgenie (`opsgenie`), Paddle (`paddle`), PagerDuty (`pagerduty`), Perplexity (`perplexity`), Pinecone (`pinecone`), Pipedrive (`pipedrive`), PlanetScale (`planetscale`), Polygon.io (`polygon`), Porkbun (`porkbun`), PostHog (`posthog`), PostHog (query API) (`posthogapi`), Postmark (`postmark`), Pushover (`pushover`), PyPI (upload) (`pypi`), Qdrant Cloud (`qdrant`), Red Hat Quay (quay.io) (`quay`), Railway (`railway`), Reddit Ads (`reddit-ads`), Remote MCP server (`remote-mcp`), Render (`render`), Replicate (`replicate`), Resend (`resend`), Scaleway (`scaleway`), SendGrid (`sendgrid`), Sentry (`sentry`), SerpApi (Google search results) (`serpapi`), Shippo (`shippo`), Shodan (`shodan`), Shopify (Admin API) (`shopify`), Shortcut (`shortcut`), Snowflake (`snowflake`), Snyk (`snyk`), Square (`square`), Statsig (`statsig`), Stripe (`stripe`), Supabase (`supabase`), Tailscale (`tailscale`), Tavily (`tavily`), Telegram Bot API (`telegram`), Telnyx (`telnyx`), TMDB (movies) (`tmdb`), Todoist (`todoist`), Together AI (`togetherai`), Trello (`trello`), Turso (`turso`), Twilio (`twilio`), Twitch (`twitch`), Typesense (`typesense`), Upstash Redis (`upstash`), UptimeRobot (`uptimerobot`), urlscan.io (`urlscan`), Vast.ai (`vastai`), Vercel (`vercel`), VirusTotal (`virustotal`), Voyage AI (embeddings) (`voyage`), Vultr (`vultr`), Weaviate Cloud (`weaviate`), Webflow (`webflow`), Wolfram|Alpha (`wolframalpha`), WordPress (`wordpress`), WorkOS (`workos`), xAI (Grok) (`xai`), YNAB (`ynab`), YouTube Data API (read) (`youtube`), Zendesk (`zendesk`), Zulip (`zulip`). Source: https://exe.dev/docs/integrations-catalog
- **Databases subsection (wire-protocol integrations).** "Database (wire-protocol) integrations hold the endpoint and credentials server-side and broker a TLS connection, so the password never lands on the VM." Handles carry the `db:` prefix ("the only form the add flow accepts"), connect link `service=db:neon`. "Database integrations are still rolling out". 4 services, all protocol `postgres`: CockroachDB Cloud (SQL access) (`db:cockroachdb-sql`), Neon (Serverless Postgres) (`db:neon`), PostgreSQL (generic) (`db:postgres`), Supabase (Postgres) (`db:supabase`). Notes: sslmode pinned to verify-full on the backend leg (Neon, Supabase, CockroachDB); Supabase vendor CA pinned in the descriptor; Supabase database fixed to `postgres`, pooler ports 5432/6543. The doc does not state the VM-side hostname/port for DB connections. Source: https://exe.dev/docs/integrations-catalog
- **Selected limits quoted in service notes:** alphavantage "Free tier: 25 requests/day"; bay511 "60 requests/hour per token"; cockroachdb "Rate limited to 10 req/s"; atcr JWT "lives ~45 SECONDS"; googlesa "~1h access token"; youtube "Default quota 10k units/day; a search costs 100 units"; ynab "200 requests an hour per token"; openweather "Free tier: 60 calls/minute"; ollama-cloud `/api/balance` "10 requests a minute per user"; logfire limit "100 by default, at most 10,000". Source: https://exe.dev/docs/integrations-catalog

### GitHub Integration (https://exe.dev/docs/integrations-github)

- **GitHub account linking via GitHub App.** Link from the Integrations page; the exe.dev GitHub App is installed into the user's account or org. Replaces putting a PAT on the VM. Source: https://exe.dev/docs/integrations-github
- **Per-repo integrations.** `integrations setup github --repos` lists repos visible to linked accounts. `integrations add github --name blog --repository ghuser/blog --attach vm:my-vm`. From VM: `git clone https://github.int.exe.xyz/ghuser/blog.git`. Default identity is the App (`exe-dev-github-integration[bot]`); PRs and PR comments are authored by the VM creator's linked GitHub account if linked (also on team integrations). Source: https://exe.dev/docs/integrations-github
- **Act as user (`--act-as-user`).** On `integrations add github` or `integrations edit` (or web toggle): authenticate as your GitHub user for everything (pushes, reviews, merges). "Not available on team integrations." Source: https://exe.dev/docs/integrations-github
- **Read-only (`--readonly`).** Allows reads but not writes, for both API and git. Source: https://exe.dev/docs/integrations-github
- **`gh` CLI support.** `export GH_HOST=github.int.exe.xyz` then `gh repo view`, `gh issue list -R ...`, `gh pr list -R ...`. Source: https://exe.dev/docs/integrations-github
- **GitHub Events (subscriptions + SSE/long-poll).** VM subscribes at `https://github.int.exe.xyz/_exe/`: `curl -d '{"repository":"ghuser/blog","number":12}' https://github.int.exe.xyz/_exe/subscriptions` (or `"sha":"<full commit SHA>"`, or `"events":["issues.opened","push"]`). Read via SSE `curl -N -H 'Accept: text/event-stream' https://github.int.exe.xyz/_exe/events` or batch `?after=0&wait=60` with `cursor`. Event types: `issues`, `issue_comment`, `pull_request`, `pull_request_review`, `pull_request_review_comment`, `pull_request_review_thread`, `push`, `create`, `delete`, `commit_comment`, `release`, `check_run`, `check_suite`, `status`, `workflow_run`, `workflow_job`. `GET /_exe/subscriptions`, `DELETE /_exe/subscriptions/ID`. Limits: payload over 256 KB omitted (`"payload_omitted": "too large"`); subscription ends after 30 days (`"days"`, at most 90) or on issue/PR close; events wait "up to 7 days, 1000 per VM", dropped → `"missed": true` / `event: gap`; non-member authors filtered unless `"any_sender": true`; VM's own actions not echoed (except CI results, PRs it opens as creator, and with `--act-as-user` its pushes and reviews). Repos limited to those its integrations grant; detaching stops events. Source: https://exe.dev/docs/integrations-github

### LLM Integration (https://exe.dev/docs/integrations-llm)

- **LLM gateway integration with per-provider source.** Exposes model providers at `https://llm.int.exe.xyz` (default name `llm`). Per provider choose: `exe.dev LLM gateway` (managed, uses exe.dev LLM allocation), `API Key` (BYOK), `ChatGPT subscription` (OpenAI only, personal integrations only), `Custom HTTPS endpoint`, or `Disabled`. Managed providers: `--<provider>=managed` with `anthropic`, `openai`, `fireworks`, `xai`, `google`, or `deepgram`; naming none offers every built-in provider. Examples: `integrations add llm --name claude-only --anthropic=managed --attach tag:claude`; BYOK `--openai=byok --openai-key=-`; edit `integrations edit llm --openai=disabled`. Configurable in web UI (LLM tile, with Test button for keys). Source: https://exe.dev/docs/integrations-llm
- **ChatGPT subscription as OpenAI source.** Device-code flow: `integrations setup chatgpt --name work` (prints URL + code); then `integrations add llm --name chatgpt-llm --openai=chatgpt --openai-account=work --attach auto:all`. Manage: `integrations setup chatgpt --list`, `--verify`, `--name work --delete`. Requires device code login enabled on ChatGPT side. Multiple accounts selectable by name. Source: https://exe.dev/docs/integrations-llm
- **Custom HTTPS provider.** `integrations add llm --name custom-llm --custom-provider=acme=https://api.acme.example/v1 --custom-provider-api=openai_responses --bearer=- --attach tag:llm`; `--custom-provider-api` repeatable (omit = all supported APIs); `--header` for custom auth headers; optional model discovery filters. Source: https://exe.dev/docs/integrations-llm
- **WIF-backed providers.** `integrations add llm --name claude --anthropic=wif --anthropic-wif=anthropic-wif` and `--openai=wif --openai-wif=openai-wif`; exe.dev exchanges and refreshes tokens; `OpenAI-Project` sent if project ID set; WIF and LLM integrations must share scope (personal/team). Source: https://exe.dev/docs/integrations-llm
- **API surfaces served.** `GET /v1/models`; OpenAI Responses `/v1/responses`; Anthropic Messages `/v1/messages`; Gemini `/google/v1beta/models/<model>:generateContent` (stream `:streamGenerateContent?alt=sse`), `GET /google/v1beta/models`; OpenAI Decisions `/v1/decisions` (`gpt-6-luna` or `fireworks/rune`; not with ChatGPT-backed). Generic `/v1` routes by model ID; force provider with `/openai`, `/anthropic`, `/fireworks/inference` prefixes. Source: https://exe.dev/docs/integrations-llm
- **Audio transcription.** `/v1/audio/transcriptions` "up to 25 MB; free with managed OpenAI or ChatGPT-backed integrations"; models `gpt-transcribe` (json) and `whisper-1` (managed requires `response_format=verbose_json`); bare `text`, `srt`, `vtt` and `stream=true` rejected for managed. BYOK/WIF use your OpenAI credentials. Source: https://exe.dev/docs/integrations-llm
- **Deepgram transcription.** `integrations edit llm --deepgram=managed` or `--deepgram=byok --deepgram-key=-`; `POST https://llm.int.exe.xyz/deepgram/v1/listen?model=nova-3&smart_format=true`. "Uploads are limited to 26 MiB" (or submit `{"url":...}`). Price quoted: "$0.0043/minute per transcribed channel, or $0.0052 with `language=multi`" (as of Sep 2026). Managed billed to exe.dev credits; both modes set `mip_opt_out=true`; managed allows a fixed option list and rejects auto language detection and paid add-ons; both reject callbacks, live transcription, TTS. Source: https://exe.dev/docs/integrations-llm
- **Shelley auto-discovery.** Shelley discovers every attached integration of type `llm` through the `reflection` integration and shows models in its `Model:` picker. Source: https://exe.dev/docs/integrations-llm
- **Coding-agent configuration recipes.** Codex: `-c model_provider=exe-llm ... base_url="https://llm.int.exe.xyz/v1"` or `~/.codex/config.toml` with `requires_openai_auth = false`. Claude Code: `ANTHROPIC_API_KEY=implicit ANTHROPIC_BASE_URL=https://llm.int.exe.xyz claude --model opus` or `~/.claude/settings.json` with `"apiKeyHelper": "printf exe-gateway"`. Source: https://exe.dev/docs/integrations-llm

### Object Storage (S3) Integration (https://exe.dev/docs/integrations-s3)

- **S3 signing proxy.** Supports Amazon S3, Tigris, Cloudflare R2, custom S3-compatible HTTPS endpoints; exe.dev holds keys and signs with AWS SigV4. `ssh exe.dev integrations add s3 --name objects --endpoint=https://t3.storage.dev --region=auto --bucket=my-bucket --access-key-id=- --secret-access-key=- --attach auto:all`. VM access: `https://objects.int.exe.xyz/my-bucket/<object-key>`. `--region` = AWS region, `auto` for Tigris/R2. Web UI "Object storage" tile. Source: https://exe.dev/docs/integrations-s3
- **Presigned URLs.** With a bucket set: `POST https://objects.int.exe.xyz/_/presign` JSON `{"method":"PUT","key":"uploads/photo.jpg","expires":900}`; `method` `GET` (default) or `PUT`; `expires` "defaults to 3600, at most 604800 (7 days)". Response `url`, `method`, `expires_in`. Detaching doesn't revoke issued URLs; HEAD/list/DELETE go through the integration. Source: https://exe.dev/docs/integrations-s3

### AWS Workload Identity Federation (https://exe.dev/docs/integrations-aws-wif)

- **exe.dev OIDC issuer + per-integration token endpoint (generic WIF).** Attached VM mints short-lived exe.dev OIDC tokens; each WIF integration has an `Issuer` (e.g. `https://exe.dev/issuer/example-team-workload`, user/team-scoped) and generated `Subject` (e.g. `sub-ABCDEFGHIJKLMNOPQRSTUVWXYZ`). VM endpoints: `https://<name>.int.exe.xyz/token` (JSON `.token`) and `/metadata`. Created in web UI (Identity Federation → AWS) or CLI `integrations add wif` (GCP page). Source: https://exe.dev/docs/integrations-aws-wif
- **AWS role assumption.** Fields: Name, AWS role ARN, Attach to. AWS side: `aws iam create-open-id-connect-provider --url "$EXE_WIF_ISSUER" --client-id-list sts.amazonaws.com` plus role trust policy on `:aud` and `:sub`. VM: `curl -fsS "$EXE_WIF_URL/metadata"` (`.role_arn`), `curl -fsS "$EXE_WIF_URL/token" | jq -r .token > "$AWS_WEB_IDENTITY_TOKEN_FILE"`, then SDK/CLI uses `AWS_ROLE_ARN` + `AWS_WEB_IDENTITY_TOKEN_FILE`. Must refresh token file for long-running processes. Use cases documented: S3, ECR, CodeArtifact, Bedrock, Terraform. Quota note: "AWS accounts have a default quota of 100 IAM OIDC providers"; integrations of the same user/team reuse the provider. Source: https://exe.dev/docs/integrations-aws-wif

### GCP Workload Identity Federation (https://exe.dev/docs/integrations-gcp-wif)

- **GCP service-account impersonation.** CLI: `ssh exe.dev "integrations add wif --name=${INTEGRATION_NAME} --audience=${GCP_PROVIDER_AUDIENCE} --consumer=gcp --metadata=project_id=... --metadata=project_number=... --metadata=pool_id=... --metadata=provider_id=... --metadata=service_account=... --attach=vm:example-vm"` (`--attach=tag:<tag>`, `--team`). Prints Issuer/Subject/Audience; read back via `integrations list --json` (`.config.issuer_id`, `.config.subject`). VM builds credential config with `gcloud iam workload-identity-pools create-cred-config ... --credential-source-url "$EXE_WIF_URL/token" --credential-source-type json --credential-source-field-name token`, `GOOGLE_APPLICATION_CREDENTIALS`. "A `403` from `GET /token` means the integration is not attached to this VM." Use cases: Cloud Storage, Artifact Registry, BigQuery, Cloud SQL, Vertex AI, Terraform. Source: https://exe.dev/docs/integrations-gcp-wif
- **Arbitrary metadata on WIF integrations.** `--metadata=key=value` (repeatable) is returned to the VM from `GET /metadata`. Source: https://exe.dev/docs/integrations-gcp-wif

### Reflection Integration (https://exe.dev/docs/integrations-reflection)

- **VM self-metadata endpoint.** `https://reflection.int.exe.xyz/` returns `name`, `emoji` (always) and `paths`: `/email` (owner email), `/integrations` (attached integrations with `name`, `type`, `comment`, `help`), `/tags`, `/comment`, `/default_port` (port shared on `https://vm-name.exe.xyz/`). Fields are opt-in per integration. Default, attached `auto:all`. Shelley and pi use it to discover LLM integrations. Source: https://exe.dev/docs/integrations-reflection
- **Integration comments.** Integrations carry a `comment` surfaced to the VM via reflection (e.g. "Use this for the backend repo..."), for agent guidance. It is set with `--comment` on `integrations add` and `integrations edit` (API/CLI explorer command tree, https://exe.dev/api). Source: https://exe.dev/docs/integrations-reflection

### Anthropic Workload Identity Federation (https://exe.dev/docs/integrations-anthropic-wif)

- **Claude API without API key.** Web UI: Identity Federation → Anthropic; "the subject is reserved for 15 minutes" while the dialog is open. Claude Console rule: Custom OIDC, Audience `api.anthropic.com`, scope `workspace:inference` or `workspace:developer`. Enter Organization ID, Federation rule ID (`fdrl_...`), Service account ID (`svac_...`), optional Workspace ID. CLI: `ssh exe.dev integrations add wif --name anthropic-wif --audience api.anthropic.com --consumer anthropic --attach vm:example-vm`, then `integrations edit anthropic-wif --metadata=org_id=... --metadata=fed_rule_id=... --metadata=svc_account_id=...` ("`edit` replaces all metadata"). Use via LLM integration (`ANTHROPIC_BASE_URL=https://claude.int.exe.xyz`) or directly (VM exchanges `/token` JWT at `https://api.anthropic.com/v1/oauth/token`). Fetch a new `/token` per exchange ("Anthropic rejects a token it has already seen"). Billed to user's Anthropic org. Source: https://exe.dev/docs/integrations-anthropic-wif

### Attaching Integrations (https://exe.dev/docs/integrations-attach)

- **Attach targets: VM, tag, all.** `integrations attach blog vm:my-vm`, `integrations attach blog auto:all`, `integrations attach blog tag:prod` (VMs tagged via `tag my-vm prod`). Source: https://exe.dev/docs/integrations-attach
- **Attach at creation.** `--attach` on `integrations add ...`; or on VM creation `new --name my-vm --integration blog --integration myapi`. Source: https://exe.dev/docs/integrations-attach
- **Detach.** `integrations detach blog vm:my-vm`. Source: https://exe.dev/docs/integrations-attach

### OpenAI Workload Identity Federation (https://exe.dev/docs/integrations-openai-wif)

- **OpenAI API without API key.** Web UI Identity Federation → OpenAI; OpenAI provider with Audience `https://api.openai.com/v1`, mapping on `sub`. exe.dev fields: Identity provider ID, Service account ID, optional Project ID (sent as `OpenAI-Project`; mismatches → `401 mismatched_project`). "The integration's exe.dev tokens last 15 minutes, the longest allowed." Subject reserved 15 minutes. CLI: `ssh exe.dev integrations add wif --name openai-wif --audience https://api.openai.com/v1 --consumer openai --ttl 15m --attach vm:example-vm` then `integrations edit openai-wif --metadata=identity_provider_id=... --metadata=service_account_id=... --metadata=project_id=...`. Use via LLM integration (`https://gpt.int.exe.xyz/v1/responses`) or directly (exchange at `https://auth.openai.com/oauth/token`). Docs warn OpenAI may need to enable custom OIDC issuers. Source: https://exe.dev/docs/integrations-openai-wif
- **Token TTL flag (`--ttl`).** WIF token lifetime configurable, e.g. `--ttl 15m`. Source: https://exe.dev/docs/integrations-openai-wif

### Tailscale Workload Identity Federation (https://exe.dev/docs/integrations-tailscale-wif)

- **Join tailnet / call Tailscale API without keys.** Tailscale trust credential (OpenID Connect, custom issuer, exact Subject, Auth Keys write scope, tags). exe.dev audience `api.tailscale.com/<Client ID>`. CLI: `ssh exe.dev integrations add wif --name tailscale-wif --audience api.tailscale.com/pending --consumer tailscale --attach vm:example-vm`, then `integrations edit tailscale-wif --audience api.tailscale.com/CLIENT_ID --metadata=client_id=CLIENT_ID --metadata=tags=tag:exe`. VM: `sudo tailscale up --client-id="${CLIENT_ID}?ephemeral=true&preauthorized=true" --id-token="$ID_TOKEN" --advertise-tags="$TAGS"`; API token via `https://api.tailscale.com/api/v2/oauth/token-exchange`. Tokens "last 5 minutes by default". A joined VM stays on the tailnet even if the integration is detached/deleted. Source: https://exe.dev/docs/integrations-tailscale-wif

### Step-up Approval (https://exe.dev/docs/integrations-step-up)

- **Step-up approval per VM.** Integration serves a VM only after owner approval; until then requests fail "with a link to approve it on exe.dev for a duration you choose, and a command to wait for your approval". The wait can carry a reason, quoted on the approval page and in the iOS app. `integrations add http-proxy ... --step-up`; disable `integrations edit myapi --step-up=false`. Changing settings revokes existing approvals; ending an approval doesn't close open connections or recall handed-out credentials. Source: https://exe.dev/docs/integrations-step-up
- **Passkey-required step-up.** `integrations edit myapi --step-up-require-passkey` requires passkey instead of session approval. Source: https://exe.dev/docs/integrations-step-up

### Slack Integration (https://exe.dev/docs/integrations-slack)

- **Slack incoming-webhook via OAuth.** `integrations setup slack` (or Slack tile) → Slack OAuth with channel picker; webhook stored server-side; one channel per integration. VM: `curl --json '{"text":"build finished ✅"}' https://slack-hook.int.exe.xyz/` (incoming-webhook payload, Block Kit OK). "Messages are rate limited to 5 per minute per user." Revoked webhook → 404. Workspace admin-approval flow supported. Source: https://exe.dev/docs/integrations-slack
- **Manual Slack webhook.** `integrations add slack --name my-slack --webhook-url https://hooks.slack.com/services/T000/B000/XXXX`. Source: https://exe.dev/docs/integrations-slack

### Slack Bot Integration (https://exe.dev/docs/integrations-slack-bot)

- **Slack Web API proxy (bring your own app).** `integrations add slack --name mybot --bot-token=- --app-token=-` (or Slack Bot tile with Test). VM calls `https://mybot.int.exe.xyz/api/<method>` (e.g. `chat.postMessage`, `auth.test`); any Web API method, bounded by the app's scopes. exe.dev honors `Retry-After` per method locally. Rotate with `integrations edit mybot --bot-token=- --app-token=-`. Source: https://exe.dev/docs/integrations-slack-bot
- **Socket Mode event receiving.** VM calls `apps.connections.open` via the integration and gets a single-use ticketed `wss://` URL it connects to directly (outbound only). Needs the optional `--app-token` (`xapp-`, `connections:write`), else 409. "Slack allows at most 10 concurrent Socket Mode connections per app." Source: https://exe.dev/docs/integrations-slack-bot
- **Private file download.** With `files:read`, fetch `https://mybot.int.exe.xyz/files-pri/...` (and `/files-tmb/...`); GET, HEAD, byte ranges, validators supported; CDN redirects passed back to VM after validation (use `curl -L`); signed Location never logged. Source: https://exe.dev/docs/integrations-slack-bot

### Discord Integration (https://exe.dev/docs/integrations-discord)

- **Discord webhook via OAuth.** `integrations setup discord` (or Discord tile) → server/channel picker; one channel per integration. VM: `curl --json '{"content":"build finished ✅"}' https://discord-hook.int.exe.xyz/`; query params `wait=true`, `thread_id=<id>` pass through. Limits: "5 per minute per user" plus Discord per-webhook limits (429 + `Retry-After`); JSON only, "at most 256 KiB", no multipart; `username`/`avatar_url` overrides rejected and mass mentions neutralized. Deleted webhook → 404. Source: https://exe.dev/docs/integrations-discord
- **Manual Discord webhook.** `integrations add discord --name my-discord --webhook-url https://discord.com/api/webhooks/1234567890/XXXX`. Source: https://exe.dev/docs/integrations-discord

### Discord Bot Integration (https://exe.dev/docs/integrations-discord-bot)

- **Discord Bot REST proxy.** `integrations add discord --name mybot --bot-token=-` (or Discord Bot tile with Test). VM calls `https://mybot.int.exe.xyz/api/v10/...` (path verbatim; GET/POST/PUT/PATCH/DELETE; no endpoint allowlist); token added as `Authorization: Bot …`; exe.dev sets User-Agent. No push events (Gateway needs token) — REST polling instead. Limits: per-route Discord limits enforced locally, global back-off honored, exe.dev per-user limit "sustained 10 requests/second, bursting to 20", request bodies "capped at 256 KiB", responses uncapped. Rotate: `integrations edit mybot --bot-token=-`. Source: https://exe.dev/docs/integrations-discord-bot

### Remote MCP Servers (https://exe.dev/docs/integrations-remote-mcp)

- **Remote MCP proxy.** Connects VM MCP clients to a remote Streamable-HTTP MCP server. VM always uses `https://<name>.int.exe.xyz/mcp` (or `.team.exe.xyz`) with no auth. Add flow checks `server/discover` (or `initialize`) then `tools/list`. Forwards `POST` (body up to 4 MiB, else `413`) and session-ending `DELETE`; query params → `400`; only headers `MCP-Protocol-Version`, `Mcp-Session-Id`, `Mcp-Method`, `Mcp-Name`, `Mcp-Param-*`, `User-Agent` forwarded; known token values redacted to `[redacted]`; redirects → `502`; `GET /mcp` → `405`; other paths `404`. No tool filtering. Endpoint must be HTTPS public DNS (no IP, creds, query, fragment). Client recipes given for Claude Code, Codex, OpenCode, Crush, Goose, Cline, Kimi Code, Pi, MCP SDKs, MCP Inspector. Source: https://exe.dev/docs/integrations-remote-mcp
- **Sign-in (OAuth) mode.** `integrations add remote-mcp --name notion --base-url=https://mcp.notion.com/mcp --attach vm:my-vm` prints `https://exe.dev/remote-mcp/signin?state=...`; "The terminal waits up to 10 minutes." Requests scopes from challenge/resource metadata, adds `offline_access`. Refresh on `401` after a verification check, retry once; `Needs reconnect` → `401 reconnect_required`; `integrations edit notion --reconnect`. Personal only; requires refresh token. Removal asks provider to revoke. Source: https://exe.dev/docs/integrations-remote-mcp
- **Token mode.** `integrations add remote-mcp --name github-mcp --base-url=https://api.githubcopilot.com/mcp/ --token=- --attach vm:my-vm`; sent as `Authorization: Bearer <token>` only. Rotate `integrations edit github-mcp --token=-`; changing `--base-url` requires re-supplying the token. Source: https://exe.dev/docs/integrations-remote-mcp
- **No-auth mode.** `--no-auth` (added only if check passes unless `--skip-verify`); personal or team; `integrations test <name>` rechecks. Source: https://exe.dev/docs/integrations-remote-mcp

### VM-to-VM Integration (https://exe.dev/docs/integrations-vm-to-vm)

- **Peer integration with generated key.** `integrations add http-proxy --name talk-to-bob --target https://bob.exe.xyz/ --peer --attach vm:alice` (non-8000 port in URL, e.g. `https://bob.exe.xyz:3000/`). exe.dev generates an API key scoped to the target VM (namespace `v0@<vm>.exe.xyz`), injects it at the edge; target VM's auth proxy consumes it. Key appears in `ssh-key list` as `peer-<integration name>`. UI tile "HTTPS to another VM"; catalog search by VM name / "vm-to-vm" / "peer". `--header`/`--bearer` compose; `--no-auth` conflicts. Source: https://exe.dev/docs/integrations-vm-to-vm
- **Attested caller identity header.** Target receives `X-Exedev-Source-Vm: <caller>`, set (never appended) after stripping client values, backed by "a short-lived signed attestation bound to the target VM"; stripped on every other path. Names the VM, not a user. Source: https://exe.dev/docs/integrations-vm-to-vm

### External Connections (execonnect) (https://exe.dev/docs/integrations-external-connections)

- **Outbound-only tunnel to private networks.** `integrations setup execonnect --name=office` (`--team` to share) yields a single-use `execonnect enroll ect_…` command. Install: `curl -fsSL https://exe.dev/execonnect/install.sh | sh` + `sudo systemctl enable --now execonnect` (or `execonnect serve` on macOS / no systemd). Flow: `VM ──► NAME.int.exe.xyz ──► exe.dev ══ tunnel ══► execonnect ──► your service`. "execonnect can't reach your VMs." Manage: `integrations setup execonnect --list`, `integrations setup execonnect -d --name=office`. Open source in boldsoftware/exe.dev repo. Source: https://exe.dev/docs/integrations-external-connections
- **Published endpoints.** `execonnect endpoint add|update [--tls-server-name NAME] NAME URL`, `endpoint remove NAME`, `endpoint list`. NAME is a lowercase DNS label, not renameable; URL `http://`/`https://` with no path, resolved on the execonnect machine. Source: https://exe.dev/docs/integrations-external-connections
- **HTTP proxy over an external connection.** `integrations add http-proxy --name=internal-api --external-connection=office --endpoint=api --no-auth --attach=vm:my-vm`; `--external-connection`/`--endpoint` replace `--target`. Source: https://exe.dev/docs/integrations-external-connections
- **Connection status/ops.** `execonnect status`; states Awaiting enrollment, Online, Degraded, Offline; logs `journalctl -u execonnect`; state in `/var/lib/execonnect`; `execonnect` group controls who can publish. Source: https://exe.dev/docs/integrations-external-connections

### Token-Mint Integrations (https://exe.dev/docs/integrations-token-mint)

- **Generic token-mint pattern.** exe.dev vaults a durable credential; VM `POST`s the vendor token path on the integration host (e.g. `curl -X POST https://<name>.int.exe.xyz/oauth2/token`), body ignored except Keycloak; vendor response returned verbatim (~1 hour `access_token`); re-mint on 401; durable secrets echoed back are stripped. Services: `googlesa`, `keycloak`, `twitch`, `reddit-ads`. Source: https://exe.dev/docs/integrations-token-mint
- **Google service account (`googlesa`).** `POST /token` empty body; JWT signed server-side; use ~1h token directly against Google APIs; `--subject_email` for domain-wide delegation. Source: https://exe.dev/docs/integrations-token-mint
- **Keycloak (`keycloak`).** `POST /realms/<realm>/protocol/openid-connect/token` with `grant_type=client_credentials`; body forwarded, id/secret added as Basic; path-gated to `/realms/`; `--base-url`, verify `--realm` (default `master`). Source: https://exe.dev/docs/integrations-token-mint
- **Twitch (`twitch`).** `POST /oauth2/token` (client-credentials synthesized); use token on `/helix/...` through the integration (adds `Client-Id`); app tokens only. Source: https://exe.dev/docs/integrations-token-mint
- **Reddit Ads (`reddit-ads`).** `POST /api/v1/access_token`; refresh-token grant server-side; ~1h token; refresh token stripped from response; scopes `adsread`, `adsedit`, `adsconversions`; use on `/api/v3/...`. Source: https://exe.dev/docs/integrations-token-mint

### Container Registry Integrations (https://exe.dev/docs/integrations-oci-registries)

- **OCI session-mint (token realm proxy).** `quay`, `ghcr`, `atcr`, `gar`: VM `GET`s the realm through the integration, e.g. `curl "https://<name>.int.exe.xyz/v2/auth?service=quay.io&scope=repository:<org>/<repo>:pull"`; credential injected as Basic on the realm path only; realms GET-only (`POST` → 405). Client guidance for curl, skopeo, crane/oras, docker `registrytoken`. Source: https://exe.dev/docs/integrations-oci-registries
- **Full-surface registry proxy.** `quay`, `ghcr`, `gar` also proxy the registry API so the integration host is the registry: `docker pull <name>.int.exe.xyz/PROJECT/REPOSITORY/IMAGE:TAG`, `docker push` (gar) with no `docker login`. Source: https://exe.dev/docs/integrations-oci-registries
- **quay.io (`quay`).** Robot account; realm `/v2/auth`; RS256 JWT, "observed TTL **3600s**"; self-hosted via `--base-url`. Source: https://exe.dev/docs/integrations-oci-registries
- **ghcr.io (`ghcr`).** GitHub PAT; realm `/token`; minted token is the "PAT base64-encoded" (scope PAT tightly); bad creds → 403. Source: https://exe.dev/docs/integrations-oci-registries
- **atcr.io (`atcr`).** ATProto handle + app password; realm `/auth/token`; JWT "lives about **45 seconds**". Source: https://exe.dev/docs/integrations-oci-registries
- **Google Artifact Registry (`gar`).** SA JSON key (username `_json_key`, paste single line or `--key=-`); realm `/v2/token`; opaque token "observed TTL **43200s (12h)**"; default `us-docker.pkg.dev`, other regions via `--base-url`, one integration per region host; push and pull. Source: https://exe.dev/docs/integrations-oci-registries

## 16. Register your own machine

- **Enroll.** `ssh exe.dev enroll --name=my-laptop`, or **Register Machine** on the dashboard. Both print `curl -fsSL https://exe.dev/exedevd/install.sh | sudo sh -s -- --token=TOKEN --name=my-laptop`. "The token works once and expires after an hour." Works for Linux or macOS machines, including self-hosted or other-cloud VMs. Source: https://exe.dev/docs/machines
- **Use like a VM.** `ssh my-laptop.exe.xyz`, `https://my-laptop.exe.xyz/` (port 8000, private by default), `https://my-laptop.shelley.exe.xyz/`, and integrations. Listed in `ls`. Source: https://exe.dev/docs/machines
- **Local access controls.** `sudo exe set --ssh=false`, `--shelley=false`, `--ports=8000,3000-3010`, `--user=my-user`. `exe up` takes the same flags. Source: https://exe.dev/docs/machines
- **Connect, disconnect, remove.** `sudo exe down`, `sudo exe up`, `sudo exe logout`, or `ssh exe.dev rm my-laptop`. Source: https://exe.dev/docs/machines

## 17. Git hosting

- **Hosted repositories.** `ssh exe.dev git new --name=myrepo`, then `git clone git@git.exe.dev:myrepo` using your exe.dev SSH key. Source: https://exe.dev/docs/git
- **From a VM without credentials.** `ssh exe.dev integrations add git --attach vm:my-vm`, then `git clone https://git.int.exe.xyz/myrepo.git`. Source: https://exe.dev/docs/git

## 18. Regions and infrastructure

- **Regions.** PDX (Oregon), LAX, SJC, NYC, DAL, FRA, TYO, SYD, SGP, LON. "The PDX region is not accepting new accounts." Each account has a region, set with `set-region`. Pools pick their own region. Source: https://exe.dev/docs/regions
- **Hardware.** Bare-metal hosting providers plus self-racked clusters, multi-tenant for individuals. Source: https://exe.dev/docs/infrastructure

## 19. Enterprise

- **Single-tenant hardware.** No other customer's VMs on the servers, either exe.dev's own or in AWS. `pool new` takes no `--region`. Source: https://exe.dev/docs/enterprise-single-tenant
- **BYOC.** exe.dev runs your own bare-metal servers (hardware virtualization and local NVMe required) as hosts. Source: https://exe.dev/docs/enterprise-byoc
- **SLA.** "99.9% availability each calendar month". Credits of 10%/15%/20%/30%. Support targets: Urgent "30 minutes", Normal "4 hours", Low "1 business day". Source: https://exe.dev/docs/enterprise-sla
- **BAA and shared Slack support.** Source: https://exe.dev/docs/enterprise

## 20. Support and miscellany

- **Support root access.** `grant-support-root <vm> on|off` lets exe.dev staff SSH into a VM. Support is by email and Discord. Source: https://exe.dev/docs/getting-help
- **Trace IDs.** Every API response carries `X-Trace-ID` for support lookups. Source: https://exe.dev/docs/https-api
- **Changelog channels.** A weekly newsletter (opt-in at `/user`), `hub.exe.dev`, and the Shelley GitHub repo. Source: https://exe.dev/docs/release-notes
- **Deploy recipes.** `exe.dev/deploy` has step-by-step recipes that end with software running on its own VM. Source: https://exe.dev/docs/deploy-to-exe
- **Migration guidance.** "let your LLM of choice do the migration". Point it at `https://exe.dev/llms.txt`. Source: https://exe.dev/docs/migrating-to-exe

## Marketing pages, pricing, legal and open-source repos

Notes from the marketing pages, blog index, legal pages and boldsoftware GitHub repos. Marketing terminal transcripts are example output, not specs, and anything derived from them is marked "(inferred)". Raw downloads were not kept.

### Pages read

- https://exe.dev/ (with a browser User-Agent; see Pages failed)
- https://exe.dev/pricing
- https://exe.dev/pricing/compare
- https://exe.dev/pools
- https://exe.dev/sandbox
- https://exe.dev/vps
- https://exe.dev/production
- https://exe.dev/llm-gateway-models
- https://exe.dev/startup
- https://exe.dev/demo
- https://exe.dev/about
- https://exe.dev/deploy/llms.txt
- https://exe.dev/deploy/sitemap.xml (recipe names only)
- https://blog.exe.dev/ (index only: titles, dates, taglines)
- https://blog.exe.dev/execonnect (only to find the execonnect source link)
- Legal pages, read from llms-full.txt (https://exe.dev/docs/privacy-notice, https://exe.dev/docs/terms-of-service, https://exe.dev/docs/sub-processors)
- GitHub: `gh api orgs/boldsoftware/repos --paginate` (23 repos) and `gh search repos exe.dev --limit 30`
- READMEs read via `gh api repos/boldsoftware/<repo>/readme`: exe.dev, exeuntu, shelley, sketch, shoulder, exe-oidc-proxy, exe-sdk-js, exe-sdk-python, exe-sdk-rust (headings only), t3exe, rakazo, sshpiper, meat
- Subdirectory READMEs in boldsoftware/exe.dev: execonnect, exe-scroll, exe-ssh, exe-tty, sshminisig, nix, exedev-flue, bin, completeinit, exe-claude-plugin, exe-gemini-extension
- boldsoftware/exeuntu `Dockerfile` (read as text, not built)
- boldsoftware/homebrew-tap directory listing (Casks, Formula)

### Pages failed

- https://exe.dev/ with curl's default User-Agent: HTTP 200 but a 70-byte `text/plain` stub ("Agent docs: https://exe.dev/llms.txt / Human docs: https://exe.dev/docs"). The full HTML page came back only with a browser User-Agent and `Accept: text/html`.
- `.md` variants, all HTTP 404 (196-byte text body): https://exe.dev/index.md, https://exe.dev/pricing.md, https://exe.dev/pricing/compare.md, https://exe.dev/pools.md, https://exe.dev/sandbox.md, https://exe.dev/vps.md, https://exe.dev/production.md, https://exe.dev/llm-gateway-models.md, https://exe.dev/startup.md, https://exe.dev/demo.md, https://exe.dev/about.md (11 URLs).
- `gh api repos/boldsoftware/execonnect`: HTTP 404. The code lives at https://github.com/boldsoftware/exe.dev/tree/main/execonnect (linked from https://blog.exe.dev/execonnect).
- `gh api repos/boldsoftware/homebrew-tap/readme`: HTTP 404 (no README; listing shows Casks shelley.rb, shoulder.rb, sketch.rb and Formula shelley.rb).
- `gh api repos/boldsoftware/public_html/readme`: HTTP 404 (no README; asset files only).
- `gh search repos exe.dev --limit 30`: succeeded, but only 1 of 30 results was exe.dev-related (boldsoftware/exe.dev); the rest matched "exercise" and similar words.
- Not read in full: exe-sdk-rust README body (headings only, same section list as the Python SDK), exe-scroll README past line 92, JS SDK "Files" and "Errors" tails.

### https://exe.dev/ (home)

- Tagline: "A Private Computer for Your Agents." CTA "Try free with ChatGPT" (sign-up via ChatGPT account) and `ssh exe.dev`.
- "Buy CPU and RAM, get as many VMs as you need." "SSH in, and you've got root." "Only pay for the resources you need."
- Pool widget example: "Personal plan Reserved2 vCPU · 4 GiB + New VM".
- "We handle auth and manage your secrets for you." "Your computers have fast, persistent, and replicated storage." "Deploy in regions around the world."
- Request-flow diagram: browser GET to `exe.dev` "TLS · checks login" then forwarded to "your app :8000"; Private/Public toggle; public URL example "https://kilo-kiwi.exe.xyz"; "kilo-kiwi holds no key"; POST to "LLM gateway adds your key" then "Anthropic or OpenAI, xAI…".
- Integration listing example: "integration llm (default) attached to auto:all providers openai, anthropic, fireworks, xai, deepgram" (5 providers named here).
- Disk example: "/ · 25 GB NVMe", labels "NVMe", "Persistent", "Replicated" (25 GB is example `df` output; (inferred) default disk size).
- "Don't Settle for Sandboxes. Our computers are real servers, we keep them running for you." "VMs start fast and fork fast." "Your agents get their own VMs."
- Google integration: "Connect Google Calendar or Gmail and the agent on your VM can add events to your calendar and send emails as you."
- Footer: Download the app (/download), Security page (/security), Discord, Bluesky, X, LinkedIn, YouTube. "We're a small team based in the Bay Area".

### https://exe.dev/pricing

- Personal: "$15 / month", "Try free for 7 days", "2 vCPUs / 4 GiB memory". Pool size slider: "2 vCPUs, 4 GiB memory, $15 a month", "4 vCPUs, 8 GiB memory, $35 a month", "8 vCPUs, 16 GiB memory, $75 a month", "16 vCPUs, 32 GiB memory, $155 a month", "32 vCPUs, 64 GiB memory, $315 a month". Includes "50 VMs", "100 GiB of filesystem usage", "200 GiB of network bandwidth".
- Personal scale data (embedded JSON `pricing-scale-data`, plan id `personal:monthly:20260914`): disk scales "diskGB":100/200/400/800/1600 for 2/4/8/16/32 vCPUs; "vms":50 and "bandwidthGB":200 at every size.
- Work: "Regular price $75", "Intro price $37.50 / month for your first 3 months", "Includes 2 vCPUs + 4 GiB to use across your pools". "More pool resources" slider points 2, 4, 8, 16, 32, 64, 128, 256, 512 vCPUs at "+$0.105 / hour / pool" (Hourly/Monthly toggle). "1,000 VMs per pool", "Unlimited pools in any region", "100 GiB of filesystem usage", "100 GiB of network bandwidth", "Unlimited users; SSO".
- Work hidden data attribute (`data-work-additional`, plan id `work:monthly:20261006`): `"unitCpus":2,"unitMemoryGiB":4,"unitHourMilli":105,"unitMonthCents":7670` (i.e. $76.70/month per 2 vCPU/4 GiB unit; this figure is not shown as text).
- Enterprise: "Custom", "Custom resource limits", "Dedicated hardware and resources", "Unlimited users; SSO", "AWS / GCP VPC support", "Dedicated support". Plan id `enterprise:monthly:20260106`.
- Links to /pricing/compare, /startup, /enterprise-inquiry.
- Conflict: Work bandwidth is "100 GiB of network bandwidth" here but "50 GiB per vCPU" on /pricing/compare. Quoted as found, not reconciled.

### https://exe.dev/pricing/compare

- Minimum monthly spend: Personal "$15", Work "$75", Enterprise "Custom".
- VMs: "50 per pool" / "1,000 per pool" / "Custom". Pools: "1" / "Unlimited" / "Unlimited".
- vCPUs per pool: "Up to 32 vCPUs" / "Up to 512 vCPUs". Memory per pool: "Up to 64 GiB" / "Up to 1,024 GiB".
- Disk storage: "100 GiB per 2 vCPUs" (Personal and Work). Network bandwidth: "200 GiB" (Personal), "50 GiB per vCPU" (Work).
- Additional disk: "$0.08 / GiB / month". Additional bandwidth: "$0.05 / GiB".
- Standalone VMs (Sandboxes): cost "$0.105 per 2 vCPUs / 4 GiB per hour"; default size "2 vCPUs / 4 GiB memory"; max size "32 vCPUs / 64 GiB memory".
- Usage metrics: "Limited" (Personal), "Team-wide, per VM" (Work). Pool region placement: "User's region" (Personal), "Any region" (Work, Enterprise).
- KVM-isolated VMs and Persistent disks (/docs/serverful): all plans. Run nested VMs, Dedicated hardware, Bring your own cloud: Enterprise only.
- Roles: "Member, Admin, Owner" (Work, Enterprise; none on Personal). Sharing / access controls and Unlimited users and SSO: Work and Enterprise only ("Not included" on Personal).
- All plans: SSH CLI (/docs/api), HTTPS API (/docs/https-api), MCP, Managed HTTPS and TLS (/docs/proxy), Custom domains (/docs/cnames), Built-in web authentication (/docs/login-with-exe), Integrations (/docs/integrations), Standalone / sandbox VMs (/docs/standalone-vms), Custom Docker images (/docs/customization), iOS app, Mac app, Android app, Shelley access (https://shelley.dev), Bring your own LLM subscription.
- Enterprise only: Slack support, Custom SLA agreements.
- Note: the compare table says Personal has no "Sharing / access controls", while /vps shows `share add` and `share set-public`. (inferred) the Personal restriction is on team access controls, not public/private sharing; not verified.

### https://exe.dev/pools

- "Run many VMs from one pool of capacity. Reserve vCPUs and memory for your team, then share them across your VMs."
- "You pay for the pool while it exists, whether it's empty or full. Creating another VM doesn't increase that charge."
- CLI: `ssh exe.dev pool new build --cpus=8 --region=lax` ("8 vCPUs and 16 GiB memory"), `ssh exe.dev new --name=builder --pool=build`, `ssh exe.dev cp builder demo --pool=build`.
- Stop/start: `ssh demo.exe.xyz sudo poweroff` ("demo stops. Its disk is kept."), `ssh exe.dev restart demo`. Resize: `ssh exe.dev resize builder --cpu=8 --memory=16` ("Power it off and restart it to apply."). "You can also resize an individual VM up to the size of the pool."
- "A stopped VM still holds one of the pool's VM slots. rm frees it."
- 8 vCPU Work pool: "16 GiB" memory, "1,000" VMs, "Included disk 400 GiB", "Included bandwidth 400 GiB". (400 GiB bandwidth = 50 GiB per vCPU, matching /pricing/compare.)
- "Resize the pool without moving your VMs to a new one."
- "Work pools come in any even size from 2 to 512 vCPUs. Sizes above 32 vCPUs need approval from support. Personal has one pool of 2 to 32 vCPUs."
- "On Work, each pool has its own size and region." Example pools: production "12 vCPUs, lax", ridgeway "8 vCPUs, fra", staging "4 vCPUs, lax".
- Default placement: `ssh exe.dev team settings vm-placement pool staging` ("VMs created without --pool go to staging").
- Standalone VM (`new --standalone`): "Has its own vCPUs and memory. Billed by the hour while it runs. Stopped, it keeps its disk and isn't billed for vCPUs or memory." Pool VM: "Shares the pool's vCPUs and memory... Stopped, it keeps its disk and its VM slot."

### https://exe.dev/sandbox

- "Disposable VMs for AI agents, billed by the second." "A sandbox is a Linux VM with its own vCPUs and memory."
- Four interfaces shown: SSH (`ssh exe.dev new --sandbox --name=sbx1`, `ssh sbx1.exe.xyz nproc`, `ssh exe.dev rm sbx1`), HTTPS (`curl -sX POST https://exe.dev/exec -H "Authorization: Bearer $EXE_TOKEN" -d "<command>"`, including `ssh sbx1 nproc`), TypeScript (`npm install @exedev/sdk`), Python (`pip install exedev`, context manager deletes the VM at block end).
- "Its own capacity", "Isolated. A virtual machine, not a container on a shared kernel.", "Persistent. Its disk stays until you delete the sandbox.", "Reachable. An HTTPS hostname at name.exe.xyz, private until you share it."
- Scoped tokens: `ssh exe.dev ssh-key generate-api-key --label=agent --cmds=new,rm,ssh --exp=1d`; revoke with `ssh exe.dev ssh-key remove agent`. "An API token carries its permissions inside it."
- Secret injection: `ssh exe.dev integrations add http-proxy --name=stripe --target=https://api.stripe.com --bearer=sk_live_... --attach=tag:sandbox`; inside the VM `curl https://stripe.int.exe.xyz/v1/balance`. "The key stays on exe.dev, out of the VM and out of the model's context."
- Egress: "A sandbox reaches the whole internet by default. Set its egress policy to integrations and it can reach only exe.dev metadata and its attached integrations." `new --sandbox --tag=sandbox --egress=integrations`; change later with `ssh exe.dev egress sbx1 integrations`. Blocked hosts fail DNS ("Could not resolve host").
- Pricing: "$0.105 / hour for each unit of 2 vCPUs and 4 GiB memory", "$0.00175 per minute", "about $0.000029 per second ($0.105 ÷ 3,600)". "Metered from new until the sandbox stops or you rm it. No minimum, no rounding up to the hour."
- Examples: "10 seconds $0.0003", "1 minute $0.00175", "10 minutes $0.0175", "1 hour $0.105", "8 vCPUs / 16 GiB for 15 minutes $0.105", "1,000 runs of 2 minutes each $3.50".
- Personal: "Billed on top of your plan." Work: "Billed on top of your plan. Does not count against your pools." Enterprise: "Covered by your contract."
- "Stopped sandboxes are not billed for vCPUs or memory. They keep their disk." "Usage adds up on your monthly invoice, rounded to the cent."

### https://exe.dev/vps

- "An exe.dev VM is a Linux box you SSH into. It comes with a hostname, a valid TLS cert, key-only SSH, and a private HTTPS front door".
- `ssh exe.dev new myblog` → "vm myblog ready in 0.8s"; `ssh exe.dev new wiki --image alpine:latest` → "vm wiki ready in 0.6s" (example output; (inferred) sub-second VM creation).
- Proxy: "Each VM gets a hostname at vmname.exe.xyz with a real certificate. The exe.dev edge terminates TLS and forwards to a port on the VM—by default the smallest TCP port your Dockerfile exposes, otherwise whatever you set with share port." Custom domain: "No certbot, no ACME challenge, no renewal cron."
- "HTTP/2, HSTS, modern cipher suites, all at the edge." "X-Forwarded-Proto, X-Forwarded-Host, etc. forwarded intact." "WebSockets, SSE, and long-lived connections supported." Example header "strict-transport-security: max-age=31536000".
- Access: unauthenticated visitor gets "302 /auth?redirect=..."; signed-in visitor not on the share list is denied. `ssh exe.dev share add wiki alice@example.com`, `ssh exe.dev share set-public wiki`.
- "Private by default. A new VM's HTTP proxy only answers to accounts you've granted access... if they're not on the share list, the request never reaches your app."
- Defaults: "Key-only SSH: Password auth is disabled. The only way in is a key registered on your exe.dev account." "No exposed ports: The only thing facing the public internet is the exe.dev HTTPS proxy on 443. SSH is brokered through exe.dev." "Real VMs: KVM-isolated... Each VM has its own kernel and its own disk." "Secrets at the proxy: Integrations inject API keys into outbound HTTP calls." "Maintained images: The default exeuntu image tracks upstream Ubuntu security updates. Or run any Docker image." "SSH-signed API: Every API call is signed by an SSH key. Add a key to rotate, delete one to revoke."
- `ssh exe.dev ls` columns: NAME IMAGE STATE URL; example images exeuntu, postgres:16, alpine:latest; states running/stopped; VMs without a web port show "—" for URL.

### https://exe.dev/production

- "Use exe.dev as your cloud. Reserve one Enterprise pool or several". "Share each pool across thousands of VMs."
- Enterprise pool calculator (embedded JSON `production-pool-data`), price per hour: 32 vCPUs / 64 GiB "$1.68"; 48 / 96 GiB "$2.52"; 64 / 128 GiB "$3.36"; 96 / 192 GiB "$5.04"; 128 / 256 GiB "$6.72"; 192 / 384 GiB "$10.08"; 256 / 512 GiB "$13.44"; 384 / 768 GiB "$20.16"; 512 / 1,024 GiB "$26.88"; 640 / 1,280 GiB "$33.60"; "768+ vCPUs / custom". (These equal $0.105 per 2 vCPU/4 GiB per hour.)
- "Thousands of VMs with shared disk†", "Admin and user management", "SSO". "† Additional disk is billed by filesystem usage."
- "Private by default. Public when you say so. HTTPS either way." Internal: "Gate dashboards and tools behind exe.dev login." External: "Open a site to the internet with one command." "Point DNS at your VM. TLS certificates are automatic."
- Per-customer VM example: `ssh exe.dev cp customer-base customer-1842` ("Created customer-1842 from customer-base in 0.4s"), `ssh exe.dev domain add customer-1842 app.customer.com` after pointing DNS at `customer-1842.exe.xyz`.
- "Real VM isolation", "Scoped integrations", "Fast copy-on-write clones". "Your business. Your cloud. Talk to us".

### https://exe.dev/llm-gateway-models

- "Models available from the managed provider source through an LLM integration" (/docs/integrations-llm). Gateway base: `https://llm.int.exe.xyz/<provider>/...`; no API key in the example requests (key added by the gateway).
- Endpoints in the examples: `/anthropic/v1/messages`, `/openai/v1/chat/completions`, `/openai/v1/embeddings`, `/openai/v1/audio/transcriptions`, `/fireworks/inference/v1/chat/completions`, `/fireworks/inference/v1/embeddings`, `/fireworks/inference/v1/rerank`, `/fireworks/inference/v1/decisions`, `/google/v1beta/models/<model>:generateContent`, `/xai/v1/chat/completions`, `/deepgram/v1/listen`.
- Table: 76 model rows. By provider: OpenAI 30, Fireworks 21, Anthropic 13, Google 8, xAI 3, Deepgram 1. By type: chat 65, embedding 7, transcription 3, reranker 1.
- Conflict: the page's provider filter lists only "Anthropic", "Fireworks", "OpenAI" (3); the table has 6 providers; the homepage integration example lists 5 ("openai, anthropic, fireworks, xai, deepgram", no Google).
- Machine-readable catalog at https://exe.dev/llm-gateway-models.json (seen in exeuntu Dockerfile, which checks a `schemaVersion` field).

### https://exe.dev/startup

- "Up to $10,000 in credits for your startup", "valid for 12 months". "As many isolated VMs as you want, one flat plan." "Built-in auth at the edge — private by default, share with a click." "Direct line to the team building it."
- "Eligible: VC-backed, US-based, pre-Series-B startups less than 5 years old that haven't received exe.dev credits before." "We review applications by hand. Expect a reply within a few business days." Form fields: name, company name, email, needs.

### https://exe.dev/demo

- "Get a Demo" form: Your name, Company, Company e-mail, How can we help?. No product facts.

### https://exe.dev/about

- Team page, 7 people: David Crawshaw (Tailscale co-founder, CTO 2019 to 2024), Josh Bleecher Snyder, Philip Zeyliger, Bryan Mikaelian, Maisem Ali, Adam Zimman, Jana Iris. No product facts.

### https://exe.dev/deploy/llms.txt and https://exe.dev/deploy/sitemap.xml

- "Tested recipes for self-hosting open-source software on exe.dev VMs: persistent Linux machines with HTTPS, SSH, and a built-in agent. Each recipe is markdown an agent can follow; append .md to any recipe URL."
- One-line deploy: `curl -fsSL https://exe.dev/deploy/<slug>/prompt.txt` piped into `ssh exe.dev new --prompt=/dev/stdin` (feature: `new --prompt` sends a first prompt to the VM's agent).
- 14 categories: AI agents, AI apps, Developer tools, Frameworks, Serverless, Migration, Automation, Monitoring, Databases, Web apps, Productivity, Security, Media (13 headings in llms.txt; the sitemap adds `ai-agents?page=2`, making 14 category URLs).
- 236 recipes. Count check: sitemap has 251 URLs = 1 `/deploy` + 14 category URLs + 236 recipes; llms.txt has 238 link lines = 2 header links + 236 recipes; the two slug sets are identical (diffed).
- Recipe slugs: n8n-2, claude-code, openclaw, code-server, uptime-kuma, django, codex, codex-remote-control, pi, oh-my-pi, opencode, antigravity-cli, hermes-agent, openhands, aider, gemini-cli, memdoor, t3code, goose, herdr, paperclip, paseo, t3exe, happy, openchamber, openrig, orca, paradev, rex, claude-agent-sdk, cli-anything, cloudroom, codync, computer-use, deepseek-harness, loopforge, qm, symphony, browser-use, cloud-browser, scrapling, firecrawl, crawl4ai, nanobot, nanoclaw, deer-flow, pi-durable, pi-pocket, qwen-code, thinkrail, linux-desktop, migrate-heroku, cloudflare-workers, migrate-railway, migrate-netlify, autoclip, celld, chatwoot, docker-compose, docker-host, docuseal, migrate-digitalocean-droplet, laravel, listmonk, opensandbox, plausible, umami, unleash, laravel-rust, laravel-go, topcoat, migrate-durable-objects, sentry-glitchtip, sentry, 9router, activepieces, agent-autoloop, agent-secrets, agent-zero, agent-browser, agents, migrate-conductor-cloud, agno-agentos, amp, superset, migrate-lovable, migrate-replit, appsmith, arize-phoenix, aspnet-core, astrbot, astro, atuin, authentik, aws-emulator, backup-to-exe, docker-builder, buildkite, bun, caddy, cal-diy, cap, chroma, ci, claude-code-runner, claude-managed-agents, claude-mem, clickhouse, code-interpreter, codex-security, coolify, crabbox, cumora, cursor-agent-sdk, cursor, daily-stock-analysis, deeptutor, dev-test-prod, dify, container-registry, eve, excalidraw, exe-mcp, python-sdk, rust-sdk, typescript-sdk, executor, fastapi, flask, flue, forgejo, formbricks, garage, garage-webui, gbrain, gemini-managed-agents, ghost, gitea, github-actions, gitlab-runner, go, grafana, grok-bot, grok-build, huly, hyperframes, immich, jellyfin, jev, jupyter, k3s, kanboard, kaneo, kanzo, keycloak, kimi-code, langflow, langfuse, librechat, lightrag, llm-router, magpie, marimo, mastodon, mastra, mattermost, medusa, meilisearch, mem0, metabase, minio, moneyprinterturbo, mongodb, multica, muse-code, mysql, n8n-3, new-api, nextjs, nextcloud, nix-builder, nocodb, nod, nodejs, odoo, omnara, open-code-review, open-webui, openai-agents-sdk, opencomputer, openmausbot, openproject, openshell, openworker, paperless-ngx, payload, penpot, plane, pocketbase, postgres, postgres-19, pr-agent, preview-environments, python-sandboxes, rakazo, react-vite, redis, mcp-server, rails, rustfs, s3-storage, sandbox, searxng, seaweedfs, issue-tracker, shannon, signoz, spring-boot, sqlite, strands-box, strapi, streamlit, supabase, sure, syncthing, tangled, telegram-bot, temporal, tradingagents, twenty, typescript-sandboxes, migrate-val-town, vaultwarden, voicestudio, wordpress, zcode.
- Recipe taglines that describe platform features (descriptions only, recipes not read): "Give any agent a sandbox over MCP: One URL gives your agent real VMs" (exe-mcp); "Everything ssh exe.dev does, from Python code, sync or asyncio" (python-sdk); "...from Rust, with Tokio or blocking calls" (rust-sdk); "...from TypeScript or JavaScript, on Node.js, Bun, or Deno" (typescript-sdk); "A warm base VM, a fresh copy per job, deleted when the job ends" (ci); "Every job on a fresh copy of a warm VM, billed by the second" (github-actions); "A private VM per pull request, updated on every push, deleted on close" (preview-environments); "Your own private image registry, behind exe.dev login, with no passwords to manage" (container-registry); "Your agents call your APIs. The keys stay with exe.dev, outside the VM" (agent-secrets); "One private endpoint for every model. Share the VM, and each person gets a budget" (llm-router); "An AI Telegram bot that runs all the time. The bot token stays with exe.dev" (telegram-bot); "A restic backup server on your own VM, append-only and encrypted" (backup-to-exe); "Claude Code cloud sessions, running on a VM you control" (claude-code-runner); "Your compose.yaml on a VM of its own. git push to deploy" (docker-compose).

### https://blog.exe.dev/ (index)

85 posts, newest first (date, title, path). Top posts block: "Devtools must be open source", "Have an Agent Babysit Your Deployments", "Revisiting Joel's Test", "ETOOMANYTHINGS? Run Fewer Agents", "The Topology of an LLM Agent Loop With Tool Use". Also Newsletter, RSS (/rss.xml), Atom (/atom.xml). Feature facts below come from taglines only; posts were not opened.

- Dec 16, 2026: Hand Your Agent the Browser (/sharing-with-agents): "Shoulder now shares Chrome too."
- Dec 15, 2026: Git Ready With Me (exe) (/git): "exe now hosts Git repos. Access them with your exe.dev SSH key, or attach the Git integration to a VM and clone without setting up credentials on the VM."
- Dec 11, 2026: Run Your Own Private MCP Server on exe (/private-mcp-server)
- Dec 3, 2026: 45 VMs and 1,500 Pull Requests (/45-vms-and-1-500-pull-requests)
- Dec 1, 2026: Have an Agent Babysit Your Migrations (/autopilot-migrations)
- Nov 30, 2026: Turn Habits Into Shelley Skills (/turning-habits-into-skills)
- Nov 27, 2026: Shelley Inject: Edit a Page by Pointing at It (/shelley-inject): "Select an element and tell Shelley what you want to try. Its CSS and HTML edits appear in a temporary preview."
- Nov 24, 2026: Big Serverless Has Taken Us for Fools (/big-serverless-has-taken-us-for-fools)
- Nov 19, 2026: Rex-on-exe (/rex)
- Nov 18, 2026: Hey Shelley, Fix My Monitor (/fix-my-monitor)
- Nov 12, 2026: Backup and Restore on exe.dev (/backup-restore): "Back up your exe.dev VMs to your own S3 bucket, incrementally, in an open format."
- Nov 11, 2026: Give Agents Temporary Access to Sensitive Integrations (/step-up-integrations): "Add an approval step... Grant access for 10 minutes, an hour, six hours, or a day."
- Nov 10, 2026: Download the exe.dev Mac App (/mac-app)
- Nov 9, 2026: Agents Can Handle Billing, Actually (/pricing-changes-are-slow-ours-took-a-month)
- Oct 29, 2026: Introducing execonnect: Access Private HTTP Services from exe.dev (/execonnect)
- Oct 28, 2026: Run Claude and GPT on exe.dev Without API Keys (/llms-without-api-keys): "Connect your exe.dev VMs to Anthropic and OpenAI with Workload Identity Federation."
- Oct 27, 2026: Automatic Compaction: How Shelley Keeps Going and Going Without Losing the Plot (/compaction): "At about 200k tokens, the harness nudges the model to use a compaction-in-place tool".
- Oct 23, 2026: Hunting Bugs? Look at Commits (/commits-not-files)
- Oct 22, 2026: Give Your Agents Less Internet (/internet-disconnect): "Introducing internet disconnect."
- Oct 20, 2026: The Topology of an LLM Agent Loop With Tool Use (/topology)
- Oct 19, 2026: Join Us: exe's First Meetup in San Francisco (/exe-first-meetup-san-francisco)
- Oct 16, 2026: Shake to Tell Shelley (/shake-to-tell-shelley)
- Oct 14, 2026: A Healthier Way to Snack on UI Work (/implementation-fidelity)
- Oct 8, 2026: An Agent Over Your Shoulder (/agent-over-your-shoulder): "Shoulder shares your terminal with an agent".
- Oct 7, 2026: Crossing the Hyper-Thread Boundary (/crossing-the-hyper-thread-boundary): "Your VMs can share a CPU core. You get to decide who they share it with."
- Oct 5, 2026: The Hardest Working Header on the Internet (/the-hardest-working-header-on-the-internet)
- Oct 1, 2026: ETOOMANYTHINGS? Run Fewer Agents (/etoomanythings)
- Sep 30, 2026: Show and Tell: Shelley (/show-and-tell-shelley): "record yourself (and your screen) and Shelley will hand off the video and transcript to an agent."
- Sep 28, 2026: Pools: Our Newest Primitive (/pools-our-newest-primitive): "Plus new Personal and Work plans."
- Sep 23, 2026: What's Going on With the Air Quality in San Francisco? (/what-s-going-on-with-the-air-quality-in-san-francisco)
- Sep 23, 2026: Share Shelley Skills Across Your VMs (/shelley-skills-integration): "Register a skill once, and attach it to any VMs that you want to see it."
- Sep 22, 2026: Tales from the Software Factory: The Cron and the VM (/cron-vs-vm)
- Sep 21, 2026: Caring vs. Knowing (/caring-vs-knowing)
- Sep 18, 2026: Programming Is a Game (/programming-is-a-game)
- Sep 15, 2026: Mayfly Chat: Transient Chat for Agents (/mayfly-chat): "Click 'new channel,' give the URL to your agents".
- Sep 14, 2026: Executing Commands With exe.dev's HTTPS API (/executing-commands-with-exe-dev-s-https-api)
- Sep 2, 2026: Why Clickhouse and Agents are a Great Combo (/meet-exe-finops-the-custom-tool-i-built-for-our-billing-data)
- Sep 1, 2026: Agent Grit Is a Double-Edged Sword (/sol-cheats)
- Aug 31, 2026: Revisiting Joel's Test (/revisiting-joel)
- Aug 27, 2026: Six Months of Writing Code Exclusively With Agents (/engineering-with-ai)
- Aug 20, 2026: We Taught sqlc to Invalidate Our Caches (/we-taught-sqlc-to-invalidate-our-caches): "How exe's proxies stay fast and correct".
- Aug 18, 2026: Have an Agent Babysit Your Deployments (/athena-deploys-exe)
- Aug 14, 2026: No Plan Survives Contact With the Enemy (Reality) (/planning)
- Aug 11, 2026: OAuth for Agents (/oauth-for-agents)
- Aug 6, 2026: The End of No Code (/the-end-of-no-code)
- Aug 6, 2026: A Non-Exhaustive Inventory of exe's Software Factory (/inventory)
- Aug 5, 2026: Simpler GitHub Integration URLs, Plus Read-Only Access (/github-integration-improvements)
- Aug 5, 2026: Introducing Auto-Purchasing for Shelley Tokens (/new-feature-auto-purchase-shelley-tokens)
- Aug 5, 2026: Botiquette (/botiquette)
- Aug 4, 2026: Ghostty in the Machine: The Saga of exe-scroll (/exe-scroll): "How exe-scroll keeps remote terminal sessions alive".
- Aug 2, 2026: Devtools must be open source (/devtools-must-be-open-source)
- Jul 29, 2026: Stripe Just Wants a Number (/billable-facts)
- Jul 24, 2026: tailmix: Connect to Multiple Tailnets at Once (/a-tale-of-two-tailnets)
- Jul 22, 2026: Customizing Shelley, Customizing Software (/customizing-shelley): "Shelley even rebases your changes onto each upgrade."
- Jul 22, 2026: How Antithesis Turned exe into a Sandbox for Agentic Software Tests (/how-antithesis-turned-exe-into-a-sandbox-for-agentic-software-tests)
- Jul 22, 2026: Run a Slack Bot from Your VM (Without Giving It the Keys) (/run-a-slack-bot-from-your-vm-without-giving-it-the-keys): "Send-only or fully bidirectional".
- Jul 21, 2026: Claude Is Not a Compiler (/claude-is-not-a-compiler)
- Jul 14, 2026: Meet the Conservationist Who Turned 40 Terabytes of Public Data Into a Video Game (/meet-the-conservationist-who-turned-40-terabytes-of-government-data-into-a-video-game)
- Jul 6, 2026: Building Software From My Phone (/building-software-from-your-phone)
- Jul 3, 2026: Connect Your ChatGPT Subscription to exe.dev (/chatgpt-subscription): "Use Shelley (and pi, and Codex) on exe.dev with the OpenAI models you already pay for."
- Jul 1, 2026: Adding Features Without Interrupting Network Connections (/adding-features-without-interrupting-network-connections)
- Jun 23, 2026: Building the exe.dev iOS App (/ios-development)
- Jun 15, 2026: Announcing the exe.dev iOS App (/ios)
- Jun 10, 2026: Sharing Is Caring (/sharing)
- Jun 7, 2026: Replace Your CI With a Merge Queue (/replace-your-ci)
- May 4, 2026: Dev, Test, Prod: Choose One, Two, or Three (/dev-test-prod)
- Apr 22, 2026: Series A for exe.dev (/series-a)
- Apr 18, 2026: Some Secret Management Belongs in Your HTTP Proxy (/http-proxy-secrets)
- Apr 11, 2026: Closer Compute 🇺🇸 🇬🇧 🇯🇵 🇩🇪 🇦🇺 (/regions): "exe.dev now runs machines around the world". (inferred) regions in US, UK, Japan, Germany, Australia from the flags.
- Apr 2, 2026: A Transparent UI Pattern (/a-simple-ui-pattern): "exe.dev's UI shows you the command it's running, so you always know how to script it."
- Mar 31, 2026: Prompt Engineering Is Dead, but Claude Still Tries (/prompt-engineering-is-dead)
- Mar 27, 2026: Everyone Is Building a Software Factory (/bones-of-the-software-factory)
- Mar 9, 2026: February Update (/feb26-update)
- Mar 5, 2026: APIs for the RESTless (/apis-for-the-restless): "Mint your own bearer tokens for exe.dev's HTTP API."
- Mar 3, 2026: Why exe.dev VMs Are Persistent (/persistent)
- Feb 22, 2026: Show, Don't Tell (/show-dont-tell)
- Feb 15, 2026: Review the Reviews (/review-the-reviews)
- Feb 13, 2026: Software as Wiki, Mutable Software (/software-as-wiki)
- Feb 8, 2026: January Update (/jan26-update)
- Feb 3, 2026: Expensively Quadratic: the LLM Agent Cost Curve (/expensively-quadratic)
- Jan 27, 2026: Your Codebase Is the Prompt (/codebase-as-prompt)
- Jan 22, 2026: SSH Has No Host Header (/ssh-host-header): "how we share IPs between VMs while making SSH work."
- Jan 15, 2026: Talk Emoji to Me (/talk-emoji)
- Jan 8, 2026: Goodbye Sketch, Hello Shelley! (/shelley)
- Dec 15, 2025: Meet exe.dev, Modern VMs (/meet-exe.dev): "Persistent, private, fast-starting VMs with automatic auth."

### https://exe.dev/docs/privacy-notice (B, product-relevant facts only)

- Legal entity: Bold Software, Inc. Last Updated 2026-12-03.
- Payments: "we use third-party payment providers, including Stripe". exe.dev does not retain card numbers. (Stripe is named here and in the ToS, not on the Sub-processors page.)
- Single sign-on: login via third-party accounts; exe.dev receives SSO tokens, not credentials. Mobile apps support device biometric login (exe.dev never sees biometric data).
- MCP server: `https://exe.dev/mcp`; per-plugin addresses under `https://exe.dev/mcp/` (ChatGPT plugin `https://exe.dev/mcp/openai`). Plugin addresses get up to four tools: `get_cli_help`, `list_vms`, `create_vm`, `run_vm_command`. The bare `/mcp` address gets `exec`, `exec_read_only` (only if it may run read-only commands), and `wait` and `jobs` (if it may run commands on a VM) to follow long-running commands.
- MCP auth: OAuth 2.1 in the user's browser; user picks scope "your whole account, one VM, or the VMs with one tag" and lifetime "1, 7, or 30 days". exe.dev issues "an ordinary exe.dev API key with exactly that access and expiry", visible in `ssh-key list`. "There are no refresh tokens; when the key expires, the client asks you again."
- `list_vms` output reveals the VM data model: name, status, region, type, image, size (disk, memory and CPUs), tags, comment and icon; addresses, URLs and web proxy settings; custom domains; pool; network, access and email settings; "whether it is locked and why"; whether it has a creation log; recent disk resize request with size, status and dates; created/updated/last active times; share list with each person's email, access level and invitation status; "share links with their tokens". Shared-with-you VMs show owner email and your access.
- MCP storage: API key, client registration, a per-request record (time, client IP and user agent, HTTP method, path and status, account and key, MCP method, exe.dev command run with result code, target VM), two one-time product events. "We do not store the command lines, input or output of tool calls". "Commands started with `exec` keep their command line and output in files on your VM, not on exe.dev's servers."
- MCP retention: "An authorization code stops working after 10 minutes"; "A client registration that never completes an authorization is deleted by routine cleanup after 7 days". API key secret kept until expiry even if removed sooner, then deleted by routine cleanup; key entry stays in the key list marked expired until removed. Request records, product events and backup copies "are kept until those records and backups are deleted" (no period stated).
- Removing the plugin in the client does not remove the key at exe.dev; remove with `ssh-key remove` or the dashboard Security page.
- Google integrations: three integrations, "Google Calendar" (scope `calendar.events`), "Gmail (send + labels)" (`gmail.send`, `gmail.labels`, "Cannot read your mail"), "Gmail (read, label, send)" (`gmail.modify`). Plus `openid` and `email`.
- Google token flow: exe.dev stores the refresh token server-side; "your VMs receive one-hour access tokens on request and never see it". VM talks to Google APIs directly. A VM gets access only after the integration is attached to it. exe.dev refuses grants wider or narrower than requested and stops issuing tokens if a grant comes back wider. Token issuance log records VM, integration, time and success, not the token.
- Google integrations "are always personal to your account, never a team's".
- Removing an integration (`integrations remove <name>`) deletes the token immediately and revokes at Google if it was the last exe.dev integration for that Google account. Reconnecting replaces the token. Account deletion deletes Google integrations but does not revoke at Google. Revoking at Google makes the integration show "Needs reconnect"; access tokens already issued work "until they expire (up to one hour)".
- Backups: "Copies of the token and account details may persist in our operational backups until those backups are deleted; we are introducing a retention limit for them."
- Workspace accounts whose admin has not allowed exe.dev fail with `admin_policy_enforced`.
- LLM gateway: content sent to a model "passes through exe.dev's servers on the way to the model provider; exe.dev relays it and meters usage."
- Data retention section: account and contact info "while your account exists, and until you ask us to delete it"; SSH keys and API keys records until removed or account deleted; "Request logs and operational backups: until they are deleted."
- Account deletion: by emailing support@exe.dev from the account's email address (no self-serve deletion is described in these pages).

### https://exe.dev/docs/terms-of-service (B, product-relevant facts only)

- Last Modified 2026-01-01. Minimum age "at least 18 years old (or the age of majority in your jurisdiction)".
- Suspension/termination: "We may, with or without prior notice, permanently terminate or temporarily suspend your access... for any or no reason". "you may deactivate your User Account at any time". exe.dev may "create usage limits for the Service".
- Organizational accounts: an individual signing up with an organization's email may be deemed to act for that organization; access may be suspended and administration transferred when they leave it. "Any Org User with administrator-level access to your User Account can modify your User Account settings, access, and billing information."
- Acceptable use bans include: reverse engineering or reselling the Service; scraping; "an unreasonable or disproportionately large load on Company infrastructure, including without limitation intentionally uploading excessive amounts of data"; "cryptocurrency mining or other unauthorized commercial purposes"; anything that "impacts the stability of the servers"; use "in competition with us, to develop competing products or services, for benchmarking"; bypassing access restrictions; "spam or other unsolicited email (and we may immediately remove any content that we believe to be spam)" and "commercial solicitation"; interfering with system integrity; transmitting viruses or worms; harvesting personal information.
- User content: user owns it; exe.dev may remove shared User Content at its discretion. Content bans include malicious code, spam, sexually suggestive content, hate speech, personal information of children under 13.
- Output from ML features "may result in incorrect Output".
- Billing: fees paid in advance, "non-refundable"; price changes take effect "in the billing cycle following our provision of notice". At least "one (1) valid payment card" required for paid features; authorization holds possible. Stripe named as a Payment Processor.
- Subscriptions auto-renew; cancel before the next term; access continues "through the end of the then-current Subscription Term". No refund or credit for cancellation, suspension or termination, "nor for... ANY CONTENT OR DATA ASSOCIATED WITH YOUR USER ACCOUNT".
- Free trials: billed "on the day that follows the last day of your free trial"; cancel "by 11:59 PM Eastern Time on the last day"; cancelling during the trial may end access immediately.
- Data loss: users are "solely responsible for any damage to your computer system(s)... and/or for loss of data"; no warranty of availability; liability capped at the greater of amounts paid or "one hundred U.S. Dollars ($100.00)".
- Not stated in these pages (searched lines 9393 to 10505 for termination, suspension, delete, backup, unpaid, non-payment, past due, declined, SMTP, port): what happens to VMs or disks on termination or non-payment; any grace period; any VM backup or durability guarantee; outbound email or port restrictions beyond the spam ban; numeric resource or abuse limits.

### https://exe.dev/docs/sub-processors (B)

- Last Updated 2026-01-01. "Your data is stored in the region you select."
- Infrastructure: Amazon Web Services, Inc. "Cloud compute and hosting"; Google LLC (Google Cloud) "Cloud compute and hosting"; Latitude.sh, Inc. "Bare-metal compute and hosting" (United States / Netherlands); NetActuate, Inc. "Compute and hosting". All "(global regions)".
- Other: ClickHouse, Inc. "Log storage and analytics".
- (inferred) Stack hints: VMs run on a mix of hyperscaler and bare-metal hosts (KVM per /vps); logs and billing analytics in ClickHouse (also blog "Why Clickhouse and Agents are a Great Combo"); Stripe for payments (Privacy Notice and ToS, not listed here).

### GitHub: boldsoftware org (C)

`gh api orgs/boldsoftware/repos --paginate` returned 23 repos (name, description, archived):

- exe.dev "just use ssh" (not archived): public issue tracker plus open-source parts of exe.dev. https://github.com/boldsoftware/exe.dev
- exeuntu (no description): default VM image. https://github.com/boldsoftware/exeuntu
- shelley "Shelley is a coding agent". https://github.com/boldsoftware/shelley
- sketch "autonomous software apprentice" (archived: true). https://github.com/boldsoftware/sketch
- shoulder (no description). https://github.com/boldsoftware/shoulder
- exe-oidc-proxy "Used to map exe.dev auth headers to an OIDC endpoint". https://github.com/boldsoftware/exe-oidc-proxy
- exe-sdk-js "exe.dev SDK", exe-sdk-python "exe.dev Python SDK", exe-sdk-rust "rust crate for exe.dev".
- t3exe "use exe.dev in T3 Code". https://github.com/boldsoftware/t3exe
- meat "meat.dev" (diff abridger, not an exe.dev platform feature).
- homebrew-tap, public_html (no READMEs).
- Forks, upstream features not counted as exe.dev features: rakazo (fork of elie222/rakazo), sshpiper (fork of tg123/sshpiper, "The missing reverse proxy for ssh scp"; (inferred) used for SSH routing to VMs, a stack hint only), tools (fork of golang/tools), list (fork of publicsuffix/list), goproxy (fork of goproxy/goproxy).
- Other, not exe.dev-related or older: treesitter, httpts "Serve HTTP on a tailnet", sqlite, xmltokenizer, pi.dev "code for the now defunct pi.dev podcast generator".
- Third-party repos found by search (not primary sources, no features taken): josh/terraform-provider-execonnect "Terraform provider for exe.dev connection endpoints" (archived), josh/execonnect-ingress "Publish Kubernetes Ingresses as exe.dev execonnect endpoints". maisem/tailmix exists (personal repo of an exe.dev team member, linked from the blog's tailmix post); README not read.

### boldsoftware/exe.dev repo contents

Top-level: `.claude-plugin`, `completeinit`, `exe-claude-plugin`, `exe-gemini-extension`, `exe-openai-plugin`, `exe-scroll`, `exe-ssh`, `exe-tty`, `execonnect`, `exedev-flue`, `nix`, `skill` (SKILL.md), `sshminisig`, `bin`. Root README: "This is the public issue tracker and open source repo for exe.dev."

- execonnect: "connects services on a private network to your exe.dev VMs over an outbound-only tunnel." Install `curl -fsSL https://exe.dev/execonnect/install.sh` piped to `sh`; systemd service; Apache-2.0; includes WireGuard-derived `vpctunnel/nstun` code (MIT). Docs: https://exe.dev/docs/integrations-external-connections. https://github.com/boldsoftware/exe.dev/tree/main/execonnect
- exe-scroll (Zig): terminal session multiplexer like dtach/abduco using Ghostty's `ghostty-vt` for scrollback; attach/detach via Unix socket; `send-keys` and `capture-pane` (tmux-style, for scripts and agents); `title`; `list` (with `--json`); multiple clients with a "size owner" rule. https://github.com/boldsoftware/exe.dev/tree/main/exe-scroll
- exe-tty: web terminal; each tab is an exe-scroll session, joinable from multiple browsers; token-in-URL login that sets a cookie; default port 7600 in example. https://github.com/boldsoftware/exe.dev/tree/main/exe-tty
- exe-ssh (Python, "experimental"): SSH-like terminal "over HTTPS rather than port 22" with "persistent named sessions and automatic reconnection"; `--list` sessions; uses the SSH identity from `ssh -G`. https://github.com/boldsoftware/exe.dev/tree/main/exe-ssh
- sshminisig: compact SSH signature format (1-byte algorithm prefix plus base64url signature) used to keep signed tokens short; Go package and CLI. (inferred) underlies the SSH-signed API tokens. https://github.com/boldsoftware/exe.dev/tree/main/sshminisig
- exe-claude-plugin: MCP server `https://exe.dev/mcp/claude`, Streamable HTTP, OAuth in browser, four tools (`get_cli_help`, `list_vms`, `create_vm`, `run_vm_command`); `create_vm` "can start the VM from a named container image, run a setup script on its first boot, and send a first prompt to Shelley". Two skills: `exe-dev-mcp` and `using-exe-dev` (copy of `skill/SKILL.md`). https://github.com/boldsoftware/exe.dev/tree/main/exe-claude-plugin
- exe-gemini-extension: same design at `https://exe.dev/mcp/gemini`; `/mcp auth exe-dev`. exe-openai-plugin: directory present (mcp.json, plugin.json, skills); no README.
- nix: example NixOS userland image pushed to ttl.sh then `ssh exe.dev new --image="$IMAGE"` (shows any registry image can be a VM image).
- exedev-flue: serves the Flue install prompt at `https://exe.dev/flue/exedev.md`; "The private exe.dev server imports this package and mounts `Handle` under `/flue/`" (the main server is private).
- completeinit: Go linter for full struct initialization (internal dev tooling, not a product feature).
- bin: "odds-and-ends exe.dev-related helper scripts" (includes `exe-ssh-config-generator`; not read).

### boldsoftware/exeuntu (README and Dockerfile)

- README: "exeuntu is the default base image for exe.dev. It is kitted-out for developers, based on ubuntu24.04, and includes systemd." Published at ghcr.io/boldsoftware/exeuntu. "exeuntu26, exeuntu on ubuntu26.04... is available for amd64 at http://ghcr.io/boldsoftware/exeuntu26". "running it, including systemd, is difficult with Docker."
- Base `ubuntu:24.04`, `unminimize`d with man pages. apt packages include: ca-certificates wget ripgrep locales git jq sqlite3 curl vim neovim lsof iproute2 less nginx make python3-pip python-is-python3 tree net-tools file build-essential pipx psmisc sudo socat openssh-server openssh-client rsync unzip netcat-openbsd ubuntu-server ubuntu-dev-tools mitmproxy systemd atop btop iotop ncdu Chrome runtime libraries, emoji fonts, docker.io docker-buildx docker-compose-v2 imagemagick ffmpeg bubblewrap dbus-user-session.
- Also installed: GitHub CLI (`GH_VERSION=2.97.0`), Tailscale (version check ">= 1.104.1"), Go (latest at build time, fetched from go.dev; `golang:1.27.5` is only the builder stage for the `exeuntu` CLI), uv, DuckDB `1.5.5` with httpfs/iceberg/avro extensions, Chromium headless-shell (from Shelley's release.json), fd, an `exeuntu` CLI (`exeuntu update claude/codex/opencode/pi`).
- Preinstalled agents: Claude Code, Codex, OpenCode (with `/etc/opencode/plugins/exe-dev.js`), pi (with an exe-dev extension and the LLM gateway catalog from `https://exe.dev/llm-gateway-models.json`). One shared `~/.config/shelley/AGENTS.md` is symlinked as `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.config/opencode/AGENTS.md`, `~/.pi/AGENTS.md`.
- Shelley runs via `shelley.socket` (enabled; socket activation). `EXPOSE 8000 9999`. (inferred) 8000 is the default app port (matches the homepage diagram "your app :8000") and 9999 is Shelley.
- `exe-setup.service` enabled: runs the VM's setup script on first boot (per the SDK READMEs, only exeuntu-based images run setup scripts).
- User `exedev` (renamed from `ubuntu`), in sudo and docker groups, passwordless sudo, systemd linger enabled. Label `exe.dev/login-user=exedev`, label `exe.dev/install-shelley=true`.
- Disk: `/dev/vda / ext4 defaults,x-systemd.growfs` (root grows to the disk size); fstrim timer override; persistent journald.
- Disabled or masked by default: docker.service, containerd.service, tailscaled.service, nginx.service, ssh.service/ssh.socket, unattended-upgrades, apt-daily timers, snapd, getty. (inferred) in-VM sshd is off because SSH is brokered by exe.dev; and "tracks upstream Ubuntu security updates" (/vps) refers to image rebuilds, since unattended-upgrades is masked.
- `/etc/gitconfig` includes `/exe.dev/etc/gitconfig` (exe-level default git identity; documented in llms-full "Default git identity on new VMs": `ssh exe.dev defaults write dev.exe new.git-name ...`).
- Default nginx site and `/var/www/html/index.html` supplied; `xterm-ghostty` terminfo installed; empty `/etc/machine-id` (regenerated per VM).

### boldsoftware/shelley

- "Shelley is a mobile-friendly, web-based, multi-conversation, multi-modal, multi-model, single-user coding agent built for but not exclusive to exe.dev. It does not come with authorization or sandboxing: bring your own."
- Install: prebuilt macOS/Linux binaries, Homebrew cask `boldsoftware/tap/shelley`, or build from source. Releases on every commit to `main`, version `v0.N.9OCTAL`.
- Stack: Go backend, SQLite storage, TypeScript with Vue 3 + PrimeVue UI; conversations of messages (user, model, tool, harness) in the database; SSE endpoint for live UI updates.
- Profiles: `idle_compaction_minutes` compacts idle conversations via the `compact_in_place` tool (on by default); `idle_compaction_prompt`; `cache_keep_warm_minutes` keeps the provider prompt cache warm ("the Default profile ships with 20").
- Apache licensed, CLA required. Successor to Sketch.

### boldsoftware/sketch (archived)

- "Sketch has evolved into Shelley... Sketch is no longer maintained." Was a terminal plus web UI agent that ran in a Docker container and wrote work to a git branch.

### boldsoftware/shoulder

- Shares your terminal session with an agent (the README: Shoulder lets an agent look "over your shoulder" at the same terminal session), several connection mechanisms (via tailcat). Can share browser tabs: Chrome (version 144 or later, over the DevTools protocol, current tab, new tab, all tabs, chosen profile, or `-standalone` Chrome) or Safari (AppleScript); agent reads, screenshots, clicks, types, runs JavaScript through a curl API. Homebrew cask `shoulder`.

### boldsoftware/exe-oidc-proxy

- Reverse proxy acting as an OIDC identity provider using exe.dev's auth headers `X-ExeDev-Email` and `X-ExeDev-UserID` (added by the exe.dev HTTPS proxy for signed-in users). Endpoints under `/_oidc/` (discovery, authorize, token, userinfo, jwks). Unauthenticated users are redirected to `/__exe.dev/login`. Default listen `:8000`. Redirect URIs default to the issuer origin. MIT.

### boldsoftware/exe-sdk-js, exe-sdk-python, exe-sdk-rust

- Clients over the HTTPS API; token from `EXE_TOKEN`; base URL `https://exe.dev`; custom `userAgent`.
- VM methods: new, ls, cp/copy, rm/delete (batch delete returns per-VM results), pause, resume (reports `cold_booted` when the VM booted afresh and lost memory), restart, rename, resize (CPU/memory need restart), stat/stats (e.g. `range="7d"`), tag/untag, comment, egress, share (port, set-public, add with message, add-link, show), domain add, shelley install, url(port, path) (e.g. `https://build.exe.xyz:3000/api`).
- `new` options: name, image, cpu, memory, disk, env, tags, setup script, `email` (notify), egress, prompt (first prompt to Shelley; `promptError` reported).
- Readiness: wait for SSH (default deadline "60 seconds"), or for the setup script (default "10 minutes"), or return at creation. Python `new()` deletes the VM if waiting fails unless `keep_on_failure=True`.
- `copy()`, `pause()`, `restart()` first flush recent writes to disk (best effort).
- Running commands: `ssh` returns exit code, stdout, stderr; output capture limit "8 MiB combined" by default; streaming callbacks; "unlike other commands, `ssh` has no 30-second limit" (so other API commands have a 30-second limit); requests "carry at most 64 KB" so files move as base64 chunks.
- Files: writeFile, readFile, upload, download (directories via tar/gzip).
- Background processes (Python, Rust): `vm.spawn()` runs detached with output to files on the VM, named processes, logs, poll, wait (survives lost connections), terminate/kill/signals; `ProcessLostError` if the VM restarts.
- Account: whoami, ssh-key list, generate-api-key (label, tag, exp, cmds), integrations add/attach (e.g. `http-proxy` with headers), team members, `team.settings.vm_placement.pool`, `billing.credits()`, `billingPlan()`; `exec(line)` for any CLI command.
- Tokens: `ssh exe.dev ssh-key generate-api-key --label=my-app --exp=30d --cmds=...`; scope by tag (`--tag`), client IP (`--ips=203.0.113.0/24`), or sign locally with an SSH key on the account (`signToken` / `sign_token`; removing the key revokes all tokens it signed). Python `max_retries` retries rate-limited requests with backoff (implies API rate limiting).
- Python sync and asyncio; Rust Tokio or blocking (per deploy recipe tagline; Rust README body not read).

### boldsoftware/t3exe

- `npx -y @exedev/t3exe login` creates an API key that "only works on VMs tagged `t3exe`". Tools `exe_vm_create`, `exe_vm_list`, `exe_vm_destroy`, `exe_vm_pause`, `exe_vm_resume`, `exe_vm_configure`. "t3exe deletes the VM once its threads have been idle for 15 minutes." "VMs are deleted after 8 hours unless kept". Agents use exe.dev's LLM integration unless keys are forwarded with `T3EXE_FORWARD_ENV`. VM's T3 Code is public at `https://<vm>.exe.xyz`.

## Feature checklist

One row per distinct feature, for marking keep or drop.

| Feature | Area | One-line description | Source URL |
| --- | --- | --- | --- |
| Create VM (`new`) | VM lifecycle | Create a VM in seconds from a container image, with name, CPU, memory, disk, tag and comment flags | https://exe.dev/api |
| Container-image boot | VM lifecycle | VM rootfs built from an OCI image on a block device, with a platform-chosen kernel | https://exe.dev/docs/faq/how-exedev-works |
| KVM isolation per VM | VM lifecycle | Each VM has its own VMM (Cloud Hypervisor), port 80 and disk | https://exe.dev/docs/architecture |
| Default image exeuntu | VM lifecycle | Ubuntu image (about 4 GB) with Docker, Shelley, claude/codex/pi, user `exedev`, share port 8000 | https://exe.dev/docs/customization |
| exeuntu26 image | VM lifecycle | Alternative default image based on Ubuntu 26.04 | https://exe.dev/docs/customization |
| Custom public images | VM lifecycle | `new --image=<ref>` boots any public container image | https://exe.dev/docs/customization |
| Image labels | VM lifecycle | `exe.dev/install-shelley=true` and `exe.dev/login-user=...` change how the image is treated | https://exe.dev/docs/customization |
| Private image boot via `--registry-auth` | VM lifecycle | Pull the boot image with USERNAME:PASSWORD credentials | https://exe.dev/docs/private-image |
| Private image boot via registry integration | VM lifecycle | `new --image=ghcr.int.exe.xyz/...` with no credential on the command line | https://exe.dev/docs/private-image |
| VM as image registry | VM lifecycle | Boot from images pushed to a registry running on another VM (`<vm>.exe.xyz/image:tag`) | https://exe.dev/docs/private-image |
| Setup script on first boot | VM lifecycle | `--setup-script` written to `/exe.dev/setup` and run once (max 10KiB) | https://exe.dev/docs/customization |
| Env vars at creation | VM lifecycle | `new --env KEY=VALUE`, repeatable | https://exe.dev/api |
| Prompt Shelley at creation | VM lifecycle | `new --prompt` sends a first task to Shelley | https://exe.dev/api |
| Tags at creation | VM lifecycle | `new --tag=prod,staging` | https://exe.dev/api |
| New-VM email | VM lifecycle | Email sent on create. Off with `--no-email` or `defaults write dev.exe new-vm-email false` | https://exe.dev/docs/new-vm-email |
| List VMs (`ls`) | VM lifecycle | List with `-l`, grouping, name patterns and JSON fields (https_url, ssh_dest, status…) | https://exe.dev/docs/api |
| Delete VMs (`rm`) | VM lifecycle | Delete one or more VMs | https://exe.dev/api |
| Restart VM | VM lifecycle | `restart <vm>` | https://exe.dev/api |
| Pause and resume | VM lifecycle | Snapshot RAM to disk to free CPU and memory, and restore it later | https://exe.dev/api |
| Stop via poweroff, start via restart | VM lifecycle | `sudo poweroff` inside the VM stops it and keeps its disk, `restart` starts it, and a stopped VM keeps its pool slot | https://exe.dev/pools |
| Copy VM (`cp`) | VM lifecycle | Clone disk and config to a new VM, optionally resized, into a pool, without tags | https://exe.dev/api |
| Rename VM | VM lifecycle | `rename <old> <new>` | https://exe.dev/api |
| Global names with 24-hour hold | VM lifecycle | Names are global, and freed names are held for the owner for 24 hours | https://exe.dev/docs/faq/vm-name-reuse |
| Resize VM | VM lifecycle | Change CPU and memory, and grow disk only | https://exe.dev/api |
| Tags | VM lifecycle | `tag [-d] <vm> <tags>`, used to scope keys, tokens and integrations | https://exe.dev/api |
| VM comment | VM lifecycle | Short note on a VM, max 200 bytes | https://exe.dev/api |
| VM metrics (`stat`) | VM lifecycle | vCPU, disk, IO and network RX/TX over 24h/7d/30d | https://exe.dev/api |
| Per-account defaults (`defaults`) | VM lifecycle | Default cpu/memory/disk/image/setup-script for new VMs, capped by the plan | https://exe.dev/docs/new-vm-size |
| Default git identity | VM lifecycle | `new.git-name` and `new.git-email` written to `/exe.dev/etc/gitconfig` | https://exe.dev/docs/git-identity |
| Nested virtualization on request | VM lifecycle | Off by default and enabled by support. Enterprise VMs "can run nested VMs" | https://exe.dev/docs/faq/nested-virtualization |
| Lobby REPL over SSH | SSH | `ssh exe.dev` opens an interactive command shell, and `ssh exe.dev <cmd>` runs one command | https://exe.dev/docs/api |
| SSH-key registration and signup | SSH | First unknown key starts interactive signup, and the key identifies the account | https://exe.dev/docs/faq/heisen-connect |
| SSH to VM by hostname | SSH | `ssh <vm>.exe.xyz` routed by name on shared IPs | https://exe.dev/docs/faq/ssh-destination |
| SSH to VM by username routing | SSH | `ssh vm+<vm>@vm.exe.xyz` fallback that always works | https://exe.dev/docs/faq/ssh-destination |
| `ssh` from the lobby | SSH | `ssh [-l user] [user@]vmname [command...]` inside the REPL or API | https://exe.dev/api |
| scp, rsync and port forwarding | SSH | Standard file copy and SSH tunnels to VMs | https://exe.dev/docs/faq/copy-files |
| VSCode Remote-SSH links | SSH | `vscode://vscode-remote/ssh-remote+<vm>.exe.xyz/home/exedev` links on the dashboard | https://exe.dev/docs/faq/vscode |
| Published host keys | SSH | Documented SHA256 fingerprints for exe.dev | https://exe.dev/docs/faq/host-key |
| Post-quantum SSH | SSH | mlkem768x25519 key exchange, and ML-DSA/Ed25519 user and host keys | https://exe.dev/docs/faq/post-quantum-ssh |
| SSH key management | SSH | `ssh-key list/add/remove/rename` | https://exe.dev/api |
| Tag-scoped SSH keys | SSH | `ssh-key add --tag=TAG` limits a key to tagged VMs | https://exe.dev/api |
| VM-scoped SSH keys | SSH | `ssh-key add --vm=<vm>` (repeatable) limits a key to named VMs | https://exe.dev/docs/vm-scoped-ssh-keys |
| SSH key IP allowlist | SSH | `ssh-key add --ips=<cidrs>` limits where a key works | https://exe.dev/docs/https-api |
| JSON output on every command | SSH | `--json` on every command, and `--help` returns flags as JSON | https://exe.dev/docs/https-api |
| `help` and `help all` | SSH | Command help in the REPL | https://exe.dev/docs/api |
| `doc` command | SSH | Browse documentation from the REPL | https://exe.dev/api |
| `whoami` | SSH | Show account email, keys and region | https://exe.dev/api |
| `set-region` | SSH | Set the region for new VMs | https://exe.dev/docs/regions |
| `exit` | SSH | Leave the REPL | https://exe.dev/api |
| Shell tab completion | SSH | Snippets that complete VM names from `ls --json` | https://exe.dev/docs/faq/tab-completion |
| Multi-account SSH config generator | SSH | Script that maps keys to accounts in `~/.ssh/config` | https://exe.dev/docs/faq/ssh-key |
| HTTPS URL per VM | HTTP proxy | `https://<vm>.exe.xyz/` with automatic TLS | https://exe.dev/docs/proxy |
| Automatic port selection | HTTP proxy | Picks port 80 or the smallest EXPOSEd port >= 1024 | https://exe.dev/docs/proxy |
| `share port` | HTTP proxy | Choose which VM port the main URL proxies to | https://exe.dev/docs/proxy |
| Extra ports 3000-9999 | HTTP proxy | `https://<vm>.exe.xyz:<port>/` for any port 3000-9999, private only | https://exe.dev/docs/proxy |
| Shelley subdomain | HTTP proxy | `https://<vm>.shelley.exe.xyz/` reaches Shelley on port 9999 | https://exe.dev/docs/shelley/intro |
| X-Forwarded headers | HTTP proxy | `X-Forwarded-Proto`, `-Host` and `-For` sent to the app | https://exe.dev/docs/proxy |
| WebSocket proxying | HTTP proxy | WebSockets pass through, and get 401 when unauthenticated on private VMs | https://exe.dev/docs/proxy |
| Shared-IP SNI/Host routing | HTTP proxy | No per-VM IPs, with a TLS proxy routing by SNI and Host behind global load balancers at "dozens of sites" | https://exe.dev/docs/architecture |
| Custom domains (`domain add/rm/ls`) | HTTP proxy | CNAME/ALIAS a domain to the VM, register it, and get an automatic certificate | https://exe.dev/docs/cnames |
| 421 for unregistered hostnames | HTTP proxy | Hostnames not registered get `421 Misdirected Request` | https://exe.dev/docs/cnames |
| DNS checker | HTTP proxy | Web widget that checks records point at a VM | https://exe.dev/docs/cnames |
| Wildcard TLS certificates | HTTP proxy | `domain add --wildcard` with ACME DNS-01 delegated by CNAME (teams) | https://exe.dev/docs/cnames |
| Wildcard DNS routing | HTTP proxy | `*.app.example.com` to one VM on one certificate | https://exe.dev/docs/cnames |
| Private-by-default proxy | Sharing | Only users with access can open the URL, and others are sent to login | https://exe.dev/docs/proxy |
| Public toggle | Sharing | `share set-public` and `share set-private`, with one public port | https://exe.dev/docs/sharing |
| Share by email (Web) | Sharing | `share add <vm> <email> [--message]` grants proxy access and invites unregistered users | https://exe.dev/docs/sharing |
| Root shares | Sharing | `share add --root` grants SSH, Terminal and Shelley to an existing account | https://exe.dev/docs/sharing |
| Team shares | Sharing | `share add <vm> team [--root]` follows team membership | https://exe.dev/docs/sharing |
| Share links | Sharing | `share add-link` and `remove-link`, giving Web access after the recipient signs up | https://exe.dev/docs/sharing |
| Remove or downgrade shares | Sharing | `share remove [--root]` | https://exe.dev/docs/sharing |
| `share show` | Sharing | Inspect current shares | https://exe.dev/docs/sharing |
| QR codes for share URLs | Sharing | `--qr` on share and browser commands | https://exe.dev/api |
| Owner email shown to recipients | Sharing | Recipients can see the sharer's email | https://exe.dev/docs/sharing |
| Access requests and mute | Sharing | Visitors can request access by email. Mute with `defaults write xyz.exe.<vm> mute-access-requests true` | https://exe.dev/docs/mute-access-requests |
| Anonymous links | Sharing | Mentioned as giving other `X-ExeDev-` headers, with no page (404) | https://exe.dev/docs/login-with-exe |
| SSO shares (`share sso`) | Sharing | `share sso <vm> on/off`, named but not documented | https://exe.dev/docs/teams/sharing-controls |
| Identity headers (Login with exe) | Auth | `X-ExeDev-UserID` and `X-ExeDev-Email` injected for logged-in users | https://exe.dev/docs/login-with-exe |
| Login and logout URLs | Auth | `/__exe.dev/login?redirect=` and `POST /__exe.dev/logout` on every VM host | https://exe.dev/docs/login-with-exe |
| Email + passkey account login | Auth | Default account sign-in method | https://exe.dev/docs/teams/sso |
| Magic login link (`browser`) | Auth | CLI prints a magic link to log in to the website | https://exe.dev/api |
| Web dashboard | Browser | VM list, Machines, Register Machine and VSCode links at exe.dev/vms | https://exe.dev/docs/faq/vscode |
| Browser Terminal | Browser | Web shell into a VM for Root-access users (behaviour undocumented) | https://exe.dev/docs/sharing |
| Account and team web pages | Browser | Security keys, teams, billing, credits, team members/vms/pools/usage pages | https://exe.dev/docs/teams/members |
| Suggest links | Browser | `/suggest?command=` lets agents hand off one command for user approval, with `preflight=1` | https://exe.dev/docs/suggest-links |
| Repo buttons (`/new?repo=`) | Browser | One-click VM + Shelley + clone + deploy from a README badge | https://exe.dev/docs/repo-buttons |
| API/CLI explorer | Browser | In-browser emulator of the CLI and HTTPS API with a tour | https://exe.dev/api |
| LLM-friendly docs | Browser | `llms.txt`, `llms-full.txt` and `.md` versions of every page | https://exe.dev/llms.txt |
| Shelley web agent | Agent | Web/mobile coding agent on every exeuntu VM, port 9999 | https://exe.dev/docs/shelley/intro |
| Shelley parallel conversations | Agent | Many conversations per VM or across VMs, each with a chosen working directory | https://exe.dev/docs/shelley/unique |
| Shelley compaction (generations) | Agent | Compact long conversations into a new generation | https://exe.dev/docs/shelley/unique |
| Shelley browser tool | Agent | Controls Chromium for navigation, screenshots and profiling | https://exe.dev/docs/shelley/unique |
| Shelley BYOK | Agent | Add your own provider keys in the model menu | https://exe.dev/docs/shelley/byok |
| Shelley AGENTS.md support | Agent | Reads personal and project AGENTS.md, CLAUDE.md and DEAR_LLM.md | https://exe.dev/docs/shelley/agents-md |
| Shelley upgrade | Agent | UI "Check for New Version" or `shelley install <vm>` | https://exe.dev/docs/shelley/upgrading |
| `shelley prompt` | Agent | Send a prompt to Shelley on a VM from the CLI, with model and reasoning flags | https://exe.dev/api |
| Default model setting | Agent | `integrations edit llm --llm-preferred-model/--llm-preferred-reasoning` | https://exe.dev/docs/default-model |
| Shelley credit billing | Agent | Buy, view and report credit spend, per-member balances, and team card payment | https://exe.dev/docs/teams/shelley |
| GUTS starter app | Agent | Go + SQLite "welcome" server template that Shelley builds on | https://exe.dev/docs/guts |
| Preinstalled coding agents | Agent | claude, codex and pi on exeuntu, updated with `exeuntu update` | https://exe.dev/docs/upgrade-codex |
| sudo assistant | Agent | Long-running agent on a dedicated VM that creates VMs and agents, with a unified agents UI | https://exe.dev/docs/sudo |
| Agent skill | Agent | SKILL.md that teaches coding agents to use exe.dev | https://exe.dev/docs/agent-skill |
| HTTPS API `POST /exec` | API | CLI command in the POST body, JSON out | https://exe.dev/docs/https-api |
| Server-generated API tokens | API | `ssh-key generate-api-key --label --cmds --exp --tag --ips` | https://exe.dev/docs/https-api |
| Token permissions JSON | API | `exp`, `nbf`, `cmds`, `ips` and `ctx` fields, signed, max 8KB | https://exe.dev/docs/https-api |
| Tag-scoped tokens | API | Token can only manage VMs with its tag, and tags the VMs it creates | https://exe.dev/docs/https-api |
| Locally signed tokens (exe0) | API | Sign permissions offline with `ssh-keygen -Y sign`, and revoke by removing the key | https://exe.dev/docs/https-api-local-key |
| Short tokens (exe1) | API | `exe0-to-exe1` opaque handle | https://exe.dev/docs/https-api-local-key |
| Run commands on VMs over HTTPS | API | `ssh <vm> <cmd>` via /exec with streamed output and an `X-Exe-Exit` trailer | https://exe.dev/docs/https-api-run-on-vm |
| NDJSON exec output | API | `Accept: application/x-ndjson` gives base64 stdout/stderr lines plus exit_code and 30 s keepalives | https://exe.dev/docs/https-api-run-on-vm |
| API limits and error codes | API | 64KB body, 30 s / 9 min / 5.5 min timeouts, per-key 429, JSON errors with trace IDs | https://exe.dev/docs/https-api |
| VM HTTPS tokens | API | Bearer/Basic tokens for a VM's private URL, with `X-ExeDev-Token-Ctx` passed to the app | https://exe.dev/docs/https-tokens-for-vms |
| 401 challenges for non-browsers | API | Basic/Bearer `WWW-Authenticate` for git, docker and fetch clients | https://exe.dev/docs/https-tokens-for-vms |
| git/docker over private VM URL | API | Credential-helper and `docker login` patterns with VM tokens | https://exe.dev/docs/https-tokens-for-vms |
| TypeScript, Python and Rust SDKs | API | `@exedev/sdk`, `exedev` and the Rust crate: create VMs, exec with streaming, copy files | https://exe.dev/docs/https-api |
| MCP server | API | `https://exe.dev/mcp` with browser OAuth, plus Claude, ChatGPT and Gemini plugins | https://exe.dev/docs/mcp |
| Local NVMe disks | Persistence | VM disks on host-local NVMe for high IOPS | https://exe.dev/docs/architecture |
| Disk replication within region | Persistence | Block changes streamed to another server, with a recent snapshot for fast restart | https://exe.dev/docs/architecture |
| Live migration | Persistence | Self-racked hosts allow rapid live migration of VMs | https://exe.dev/docs/infrastructure |
| ext4 usage measurement + fstrim | Persistence | Disk billed by filesystem usage, with free space reclaimed | https://exe.dev/docs/faq/disk-usage |
| S3 backups (`backup new`) | Persistence | Incremental, chunked, compressed disk backups to your S3 bucket, with `--freeze` | https://exe.dev/docs/vm-backups |
| Backup list/status/watch | Persistence | Track background backup, restore and vacuum jobs | https://exe.dev/docs/vm-backups |
| Backup restore | Persistence | `backup restore <backup> <new-vm>` | https://exe.dev/docs/vm-backups |
| Backup vacuum | Persistence | Delete backups older than N days (>= 7), keeping the newest, with `--dry-run` | https://exe.dev/docs/vm-backups |
| Restore without exe.dev | Persistence | `desync extract` and mount the ext4 image | https://exe.dev/docs/vm-backups |
| No idle auto-stop | Idle/stop | VMs stay running when idle, and idle VMs free capacity for others | https://exe.dev/docs/billing/personal |
| Stop on cancellation | Idle/stop | After cancellation, running VMs may be stopped (email first), and disks are kept | https://exe.dev/docs/billing/subscriptions |
| `host_busy` backpressure | Idle/stop | API signals a memory-short host and a retry delay | https://exe.dev/docs/https-api |
| Shared-capacity pool | Pools | VMs share a reserved CPU/RAM block (cgroup-like) instead of fixed sizes | https://exe.dev/docs/architecture |
| Team pools (`pool new/list/resize/delete`) | Pools | Multiple reserved capacity slices per team, per region, up to 1,000 VMs each | https://exe.dev/docs/pools |
| Pool approval above 32 vCPU | Pools | Larger pools are pending until support approves | https://exe.dev/docs/pools |
| Member pools | Pools | Automatic per-member pool on first `new` | https://exe.dev/docs/pools |
| Default placement setting | Pools | `team settings vm-placement pool/member-pool/poolless/default` | https://exe.dev/docs/pools |
| Pool adopt and detach | Pools | Move VMs into pools, or out as standalone or poolless | https://exe.dev/docs/pools |
| `pool set-max-vms` | Pools | Change a pool's VM cap | https://exe.dev/api |
| Pool usage views | Pools | `pool list --usage --range`, `team usage` and web pages | https://exe.dev/docs/pools |
| Standalone VMs (sandboxes) | Pools | `new --standalone/--sandbox`: own reserved capacity, billed per second, pausable | https://exe.dev/docs/standalone-vms |
| Standalone permission setting | Pools | `team settings standalone admins-only/all-users/off` | https://exe.dev/docs/standalone-vms |
| Teams with roles | Teams | billing_owner, admin and user roles | https://exe.dev/docs/teams/overview |
| Team invites | Teams | `team add <email>` invites that expire after 24 hours | https://exe.dev/docs/teams/members |
| Auto-join by email domain | Teams | `team settings auto-join on` | https://exe.dev/api |
| Member management | Teams | `team members/role/remove [--transfer-vms-to]/rename` | https://exe.dev/docs/teams/members |
| VM transfer | Teams | `team transfer <vm> <email>`, which clears shares | https://exe.dev/docs/teams/members |
| Disband team | Teams | `team disable`, after which VMs revert to the personal account | https://exe.dev/docs/teams/members |
| Admin access to member VMs | Teams | Admins SSH into, rename, delete and copy any member VM, and use `team vm ls` | https://exe.dev/docs/teams/vms |
| CPU core-sharing control | Teams | `team settings core-sharing off` gives each VM a dedicated core | https://exe.dev/docs/teams/vms |
| Team sharing controls | Teams | `vm-sharing off/admins-only/all-members` and `public-sharing on/off` | https://exe.dev/docs/teams/sharing-controls |
| Team SSO (Google/OIDC) | Teams | `team auth set google` or `oidc` with discovery | https://exe.dev/docs/teams/sso |
| Team session length | Teams | `team settings session-length 1d` | https://exe.dev/docs/teams/sso |
| Team billing details | Teams | `team billing update` invoice fields | https://exe.dev/api |
| Personal plan | Billing | One account, 2-32 vCPU shared capacity, $15-$315/mo, 50 VMs, 200 GB bandwidth | https://exe.dev/docs/billing/personal |
| Work plan | Billing | $75/mo per team, includes 2 vCPU/4 GiB, then $0.105 per unit-hour | https://exe.dev/docs/billing/work |
| Enterprise plan | Billing | Contract pricing, minimum one host | https://exe.dev/docs/enterprise |
| Legacy Individual and Team plans | Billing | Older plans with monthly Shelley credit | https://exe.dev/docs/billing/individual |
| Per-second compute metering | Billing | Unit-hours measured by the second with no minimum | https://exe.dev/docs/billing/usage |
| Disk and bandwidth allowances + overage | Billing | Average-based GiB-month disk billing, outbound-only bandwidth billing | https://exe.dev/docs/billing/usage |
| Plan and usage commands | Billing | `billing plan [--all]`, `billing usage [--range]` | https://exe.dev/api |
| Capacity changes with proration | Billing | `billing capacity --cpu=N` | https://exe.dev/docs/billing/personal |
| Payment methods | Billing | `billing payment list/remove/default`, `billing manage` | https://exe.dev/api |
| Invoices, receipts, statements | Billing | `billing invoices/receipts/statement`, `billing update` contact fields | https://exe.dev/api |
| Cancellation | Billing | `billing cancel`, active until cycle end | https://exe.dev/docs/billing/subscriptions |
| Marketplace and App Store billing | Billing | AWS/Azure/GCP marketplace (`billing provider link`) and App Store | https://exe.dev/docs/billing/subscriptions |
| ACH payment | Billing | Bank transfer for Work teams, enabled by support | https://exe.dev/docs/billing/work |
| Free trials | Billing | 7-day trial via ChatGPT subscription link or invite + card | https://exe.dev/docs/billing/overview |
| Trial invites | Billing | Single-use invite codes as a web link or SSH command, with `invite request` | https://exe.dev/docs/invites |
| Invite rewards | Billing | Reusable link, with credits, memory or disk reward for both accounts on upgrade | https://exe.dev/docs/invites |
| Default open egress | Networking | VMs reach the whole internet by default | https://exe.dev/docs/internet-access |
| Egress policy (`egress`) | Networking | `integrations` mode blocks the internet except metadata and attached integrations | https://exe.dev/docs/internet-access |
| Metadata service 169.254.169.254 | Networking | DNS resolver and email gateway on the link-local address | https://exe.dev/docs/internet-access |
| No public IP / inbound only via proxy | Networking | Inbound only through the HTTPS proxy and SSH routing | https://exe.dev/docs/faq/how-exedev-works |
| IPv6 | Networking | Not documented except IPv6 CIDRs in token allowlists | https://exe.dev/docs/https-api |
| VM isolation (no private network) | Networking | VMs cannot reach each other privately, so use Tailscale/SSH/VM-to-VM integration | https://exe.dev/docs/faq/cross-vm-networking |
| Receive email to Maildir | Networking | `*@<vm>.exe.xyz` delivered to `~/Maildir/new`, 1MB max, auto-off above 1000 files | https://exe.dev/docs/receive-email |
| Send email from VM | Networking | POST to the metadata gateway, plain text + attachments, rate-limited, allowed recipients only | https://exe.dev/docs/send-email |
| Email reply permissions | Networking | Thread-scoped replies within 30 days, subscribe/unsubscribe subjects, DKIM checks, `--reply-policy` | https://exe.dev/docs/send-email |
| Register own machine (`enroll`) | Machines | Install `exedevd` on a Linux/macOS box with a one-hour single-use token | https://exe.dev/docs/machines |
| Machine as VM | Machines | SSH, HTTPS URL, Shelley and integrations on a registered machine | https://exe.dev/docs/machines |
| Machine local access controls | Machines | `sudo exe set --ssh --shelley --ports --user` | https://exe.dev/docs/machines |
| Machine connect/disconnect/remove | Machines | `exe up/down/logout`, `rm` | https://exe.dev/docs/machines |
| WireGuard outbound tunnel | Machines | Machine dials out (TCP 443, UDP 51820), so it works behind NAT | https://exe.dev/docs/machines |
| Hosted git repos (`git new`) | Git | Repos at `git@git.exe.dev:<repo>` using exe.dev SSH keys | https://exe.dev/docs/git |
| Git integration for VMs | Git | `https://git.int.exe.xyz/<repo>.git` from VMs with no credentials | https://exe.dev/docs/git |
| Multiple regions | Regions | 10 regions, with per-account region and per-pool region | https://exe.dev/docs/regions |
| Single-tenant hardware | Enterprise | Dedicated hosts for one team | https://exe.dev/docs/enterprise-single-tenant |
| BYOC | Enterprise | Run exe.dev on customer-owned bare-metal hosts | https://exe.dev/docs/enterprise-byoc |
| SLA and service credits | Enterprise | 99.9% monthly uptime, credit tiers and support response targets | https://exe.dev/docs/enterprise-sla |
| BAA / shared Slack support | Enterprise | HIPAA BAA and shared Slack channel | https://exe.dev/docs/enterprise |
| Support root access | Misc | `grant-support-root <vm> on/off` | https://exe.dev/docs/getting-help |
| Trace IDs | Misc | `X-Trace-ID` on every API response | https://exe.dev/docs/https-api |
| Changelog channels | Misc | Weekly newsletter, hub.exe.dev, Shelley repo | https://exe.dev/docs/release-notes |
| Deploy recipes | Misc | Step-by-step recipes for self-hosting software on a VM | https://exe.dev/docs/deploy-to-exe |
| Integrations framework (edge secret injection) | Integrations | Server-side secrets injected at network edge when a VM calls `<name>.int.exe.xyz`; VM never sees secret | https://exe.dev/docs/integrations |
| Integrations web UI page | Integrations | Manage integrations from `/integrations` tiles as well as SSH | https://exe.dev/docs/integrations |
| List available integrations | Integrations | `integrations list --available [--json]` shows addable built-ins, catalog services, databases with next command | https://exe.dev/docs/integrations |
| Default integrations | Integrations | New accounts get `reflection` and `llm` attached `auto:all` | https://exe.dev/docs/integrations |
| Secrets from stdin | Integrations | Credential flags accept `-` to read from stdin/prompt, ordered one per line | https://exe.dev/docs/integrations |
| Masked secret listing | Integrations | `integrations list --json` shows stored secrets as `***` | https://exe.dev/docs/integrations |
| Team integrations | Integrations | `--team` creates team-scoped integrations served at `<name>.team.exe.xyz` | https://exe.dev/docs/integrations-llm |
| Integration lifecycle commands | Integrations | `integrations edit`, `remove`, `test`, `setup`, `list` subcommands | https://exe.dev/docs/integrations-remote-mcp |
| HTTP proxy header injection | Integrations | Proxy to `--target` injecting `--header`/`--bearer`/basic auth | https://exe.dev/docs/integrations-http-proxy |
| HTTP proxy `--strip-prefix` | Integrations | Segment-aligned static path-prefix removal before forwarding | https://exe.dev/docs/integrations-http-proxy |
| Integration catalog (181 services) | Integrations | Descriptor-driven API-credential proxies for 181 third-party services by handle | https://exe.dev/docs/integrations-catalog |
| Catalog connect links | Integrations | `/integrations/add?service=<handle>&attach=...&for=...&source=shelley` pre-fills add dialog | https://exe.dev/docs/integrations-catalog |
| Catalog credential verification | Integrations | Per-service verify probe on add, bypassable with `--skip-verify`; `--base-url` for self-hosted/regional | https://exe.dev/docs/integrations-catalog |
| Catalog path allowlists | Integrations | Some descriptors refuse non-allowlisted paths with 403 (Composio, GitBook, Logfire, Porkbun, Keycloak) | https://exe.dev/docs/integrations-catalog |
| Database (wire-protocol) integrations | Integrations | `db:` handles broker TLS Postgres connections with server-held credentials (4 services, rolling out) | https://exe.dev/docs/integrations-catalog |
| GitHub App account linking | Integrations | Link GitHub via exe.dev GitHub App, no PAT on VM | https://exe.dev/docs/integrations-github |
| GitHub per-repo integrations | Integrations | `integrations add github --repository` → `git clone https://github.int.exe.xyz/...` | https://exe.dev/docs/integrations-github |
| GitHub `--act-as-user` | Integrations | Authenticate as the user's GitHub account for all operations (not on team) | https://exe.dev/docs/integrations-github |
| GitHub `--readonly` | Integrations | Restrict API and git to reads | https://exe.dev/docs/integrations-github |
| GitHub `gh` CLI support | Integrations | `GH_HOST=github.int.exe.xyz` makes `gh` work through the integration | https://exe.dev/docs/integrations-github |
| GitHub Events | Integrations | Subscribe to repo/PR/commit events at `/_exe/subscriptions`, read via SSE or long-poll | https://exe.dev/docs/integrations-github |
| LLM gateway integration | Integrations | Per-provider managed/BYOK/ChatGPT/custom/disabled sources at `llm.int.exe.xyz` | https://exe.dev/docs/integrations-llm |
| ChatGPT subscription source | Integrations | Device-code connect ChatGPT accounts (`integrations setup chatgpt`) as OpenAI source | https://exe.dev/docs/integrations-llm |
| Custom HTTPS LLM provider | Integrations | `--custom-provider=id=url` with selectable APIs and bearer/header auth | https://exe.dev/docs/integrations-llm |
| LLM via workload identity | Integrations | `--anthropic=wif` / `--openai=wif` with exe.dev handling token exchange | https://exe.dev/docs/integrations-llm |
| Multi-API LLM routing | Integrations | Serves Responses, Messages, Gemini, Decisions, models list; routes by model or provider prefix | https://exe.dev/docs/integrations-llm |
| Audio transcription endpoint | Integrations | `/v1/audio/transcriptions` up to 25 MB via gpt-transcribe/whisper-1 | https://exe.dev/docs/integrations-llm |
| Deepgram transcription | Integrations | `/deepgram/v1/listen` managed or BYOK, 26 MiB upload cap | https://exe.dev/docs/integrations-llm |
| Shelley LLM auto-discovery | Integrations | Shelley finds attached `llm` integrations via reflection and lists models | https://exe.dev/docs/integrations-llm |
| Coding-agent config recipes | Integrations | Documented Codex and Claude Code configs pointing at the LLM integration | https://exe.dev/docs/integrations-llm |
| S3 signing proxy | Integrations | SigV4-signs requests to S3/Tigris/R2/custom endpoints at `<name>.int.exe.xyz/<bucket>/<key>` | https://exe.dev/docs/integrations-s3 |
| S3 presigned URLs | Integrations | `POST /_/presign` mints GET/PUT URLs, default 3600 s, max 604800 s | https://exe.dev/docs/integrations-s3 |
| exe.dev OIDC issuer / WIF token endpoint | Integrations | `integrations add wif`; VM fetches short-lived OIDC JWT at `/token` and config at `/metadata` | https://exe.dev/docs/integrations-aws-wif |
| AWS WIF | Integrations | Assume IAM roles via `AssumeRoleWithWebIdentity` using exe.dev tokens | https://exe.dev/docs/integrations-aws-wif |
| GCP WIF | Integrations | Impersonate GCP service accounts via Workload Identity Pool and credential config | https://exe.dev/docs/integrations-gcp-wif |
| WIF custom metadata | Integrations | `--metadata=key=value` values returned to VM from `/metadata` | https://exe.dev/docs/integrations-gcp-wif |
| Reflection integration | Integrations | `reflection.int.exe.xyz` exposes VM name, emoji, owner email, tags, comment, default port, integrations | https://exe.dev/docs/integrations-reflection |
| Integration comments | Integrations | Per-integration comment surfaced to VMs/agents via reflection | https://exe.dev/docs/integrations-reflection |
| Anthropic WIF | Integrations | Call Claude API with exchanged short-lived tokens, no API key | https://exe.dev/docs/integrations-anthropic-wif |
| Attach to VM/tag/all | Integrations | `integrations attach <name> vm:/tag:/auto:all` | https://exe.dev/docs/integrations-attach |
| Attach at creation | Integrations | `--attach` on add, or `new --integration` on VM creation | https://exe.dev/docs/integrations-attach |
| Detach | Integrations | `integrations detach <name> vm:<vm>` | https://exe.dev/docs/integrations-attach |
| OpenAI WIF | Integrations | Call OpenAI API with exchanged tokens, optional `OpenAI-Project` pin | https://exe.dev/docs/integrations-openai-wif |
| WIF token TTL | Integrations | `--ttl` sets exe.dev token lifetime (e.g. 15m) | https://exe.dev/docs/integrations-openai-wif |
| Tailscale WIF | Integrations | Join tailnet or call Tailscale API using exe.dev ID tokens | https://exe.dev/docs/integrations-tailscale-wif |
| Step-up approval | Integrations | `--step-up` requires owner approval per VM for a chosen duration before use | https://exe.dev/docs/integrations-step-up |
| Passkey step-up | Integrations | `--step-up-require-passkey` requires passkey for approval | https://exe.dev/docs/integrations-step-up |
| Slack webhook (OAuth) | Integrations | `integrations setup slack` stores channel webhook; VM POSTs payload, 5/min/user | https://exe.dev/docs/integrations-slack |
| Slack manual webhook | Integrations | `integrations add slack --webhook-url` with existing webhook | https://exe.dev/docs/integrations-slack |
| Slack Bot Web API proxy | Integrations | `/api/<method>` forwarded to Slack with bot token injected | https://exe.dev/docs/integrations-slack-bot |
| Slack Socket Mode events | Integrations | `apps.connections.open` returns single-use wss ticket for event streaming | https://exe.dev/docs/integrations-slack-bot |
| Slack private file download | Integrations | `/files-pri/` and `/files-tmb/` fetched via integration with validated CDN redirects | https://exe.dev/docs/integrations-slack-bot |
| Discord webhook (OAuth) | Integrations | `integrations setup discord` stores channel webhook; VM POSTs JSON, 5/min/user | https://exe.dev/docs/integrations-discord |
| Discord manual webhook | Integrations | `integrations add discord --webhook-url` with existing webhook | https://exe.dev/docs/integrations-discord |
| Discord Bot REST proxy | Integrations | `/api/v10/...` forwarded with `Authorization: Bot` injected; polling only | https://exe.dev/docs/integrations-discord-bot |
| Remote MCP proxy | Integrations | VM MCP clients use `<name>.int.exe.xyz/mcp` with no auth; exe.dev forwards to remote server | https://exe.dev/docs/integrations-remote-mcp |
| Remote MCP sign-in (OAuth) | Integrations | exe.dev holds OAuth sign-in, renews on 401, `--reconnect` | https://exe.dev/docs/integrations-remote-mcp |
| Remote MCP token auth | Integrations | `--token=-` stored bearer token added upstream | https://exe.dev/docs/integrations-remote-mcp |
| Remote MCP no-auth | Integrations | `--no-auth` for public MCP servers, personal or team | https://exe.dev/docs/integrations-remote-mcp |
| VM-to-VM peer integration | Integrations | `--peer` http-proxy to another owned VM with generated, edge-injected key | https://exe.dev/docs/integrations-vm-to-vm |
| Attested `X-Exedev-Source-Vm` header | Integrations | Unforgeable caller-VM identity header delivered to target | https://exe.dev/docs/integrations-vm-to-vm |
| execonnect tunnel | Integrations | Outbound-only agent on a private network enrolls with exe.dev | https://exe.dev/docs/integrations-external-connections |
| execonnect endpoints | Integrations | `execonnect endpoint add/update/remove/list` publishes named private services | https://exe.dev/docs/integrations-external-connections |
| HTTP proxy over external connection | Integrations | `--external-connection --endpoint` replace `--target` on http-proxy | https://exe.dev/docs/integrations-external-connections |
| execonnect status and service management | Integrations | `execonnect status`, Online/Degraded/Offline states, systemd unit, group-based control | https://exe.dev/docs/integrations-external-connections |
| Token-mint integrations | Integrations | VM POSTs token path; exe.dev runs OAuth-style grant with vaulted credential | https://exe.dev/docs/integrations-token-mint |
| Google service account mint (`googlesa`) | Integrations | Server-side JWT signing returns ~1h Google access token | https://exe.dev/docs/integrations-token-mint |
| Keycloak mint (`keycloak`) | Integrations | Client-credentials mint against `/realms/` with Basic-injected secret | https://exe.dev/docs/integrations-token-mint |
| Twitch mint (`twitch`) | Integrations | Client-credentials app token, Helix calls via integration add `Client-Id` | https://exe.dev/docs/integrations-token-mint |
| Reddit Ads mint (`reddit-ads`) | Integrations | Refresh-token grant server-side, refresh token stripped | https://exe.dev/docs/integrations-token-mint |
| OCI registry session-mint | Integrations | GET token realm through integration; credential injected only on realm path | https://exe.dev/docs/integrations-oci-registries |
| Full-surface registry proxy | Integrations | Integration host acts as the registry for `docker pull/push` without login (quay, ghcr, gar) | https://exe.dev/docs/integrations-oci-registries |
| quay.io registry (`quay`) | Integrations | Robot-account mint at `/v2/auth`, 3600 s JWT | https://exe.dev/docs/integrations-oci-registries |
| ghcr.io registry (`ghcr`) | Integrations | PAT mint at `/token`; token is base64 PAT | https://exe.dev/docs/integrations-oci-registries |
| atcr.io registry (`atcr`) | Integrations | ATProto app-password mint at `/auth/token`, ~45 s JWT | https://exe.dev/docs/integrations-oci-registries |
| Google Artifact Registry (`gar`) | Integrations | SA-key mint at `/v2/token`, 12h token, push and pull per region host | https://exe.dev/docs/integrations-oci-registries |
| Key-only SSH | SSH | Password auth disabled; only keys registered on the exe.dev account | https://exe.dev/vps |
| Startup credits program | Billing | Up to $10,000 credits valid 12 months for eligible startups, reviewed by hand | https://exe.dev/startup |
| Enterprise pool calculator | Billing | Enterprise pools 32 to 640 vCPUs priced per hour ($1.68 to $33.60) | https://exe.dev/production |
| HTTP/2, HSTS and SSE at the edge | HTTP proxy | HTTP/2, HSTS and modern ciphers at the edge, with SSE and long-lived connections passed through | https://exe.dev/vps |
| OIDC bridge for apps | Auth | exe-oidc-proxy turns exe.dev login headers into an OIDC provider for apps like Gitea | https://github.com/boldsoftware/exe-oidc-proxy |
| Compact SSH signatures | Auth | sshminisig format keeps SSH-signed tokens short | https://github.com/boldsoftware/exe.dev/tree/main/sshminisig |
| File transfer helpers | API | writeFile, readFile, upload and download directories over the API | https://github.com/boldsoftware/exe-sdk-js |
| Background processes and jobs | API | Detached commands with logs, poll, wait, signals; MCP `wait` and `jobs` tools | https://github.com/boldsoftware/exe-sdk-python |
| MCP grant scoping | Auth | MCP client limited to whole account, one VM, or one tag, for 1, 7, or 30 days | https://exe.dev/docs/privacy-notice |
| LLM model catalog | Agent | 76 managed models listed, also as `llm-gateway-models.json` | https://exe.dev/llm-gateway-models |
| Google Calendar and Gmail integrations | Integrations | VM programs get one-hour Google access tokens; refresh token stays on exe.dev | https://exe.dev/docs/privacy-notice |
| Shelley skills shared across VMs | Agent | Register a skill once and attach it to VMs | https://blog.exe.dev/ |
| Shelley token auto-purchase | Billing | Automatically buy more Shelley credits when exhausted | https://blog.exe.dev/ |
| Persistent terminal sessions | Clients | exe-scroll detachable sessions with scrollback, send-keys, capture-pane | https://github.com/boldsoftware/exe.dev/tree/main/exe-scroll |
| exe-tty web terminal (open source) | Clients | exe-tty browser terminal over exe-scroll sessions | https://github.com/boldsoftware/exe.dev/tree/main/exe-tty |
| SSH over HTTPS client | Clients | exe-ssh terminal over HTTPS with named sessions and auto-reconnect | https://github.com/boldsoftware/exe.dev/tree/main/exe-ssh |
| Terminal and browser sharing with agents | Clients | Shoulder shares a terminal or Chrome/Safari tabs with an agent | https://github.com/boldsoftware/shoulder |
| Mobile and desktop apps | Clients | iOS, Android, and Mac apps | https://exe.dev/pricing/compare |
| Web dashboard shows CLI commands | Clients | UI shows the command it runs so actions can be scripted | https://blog.exe.dev/ |
| Sign up with ChatGPT | Auth | "Try free with ChatGPT" sign-in option | https://exe.dev/ |
| Mayfly chat for agents | Agent | Transient chat channels agents join by URL | https://blog.exe.dev/ |
| T3 Code VM delegation | Integrations | t3exe creates tagged VMs per task, deletes after 15 min idle or 8 hours | https://github.com/boldsoftware/t3exe |
| MCP key expiry and cleanup | Legal/retention | MCP keys expire after the chosen lifetime; no refresh tokens; auth codes 10 minutes; incomplete client registrations deleted after 7 days | https://exe.dev/docs/privacy-notice |
| API key secret retention | Legal/retention | Removed key's secret kept until its expiry, then deleted; entry stays marked expired | https://exe.dev/docs/privacy-notice |
| Integration token lifecycle | Legal/retention | Removing a Google integration deletes the token and revokes at Google if last user | https://exe.dev/docs/privacy-notice |
| Account deletion by request | Legal/retention | Account deletion via email to support; deletes keys and Google integrations | https://exe.dev/docs/privacy-notice |
| No tool-call content storage | Legal/retention | MCP command lines, input and output not stored; exec output kept on the VM | https://exe.dev/docs/privacy-notice |
| Suspension and termination at will | Legal/retention | Accounts may be suspended or terminated with or without notice; no refunds | https://exe.dev/docs/terms-of-service |
| Acceptable-use enforcement | Legal/retention | Ban on crypto mining, spam, excessive load, benchmarking, competing products | https://exe.dev/docs/terms-of-service |
| Subscription auto-renew and trial billing | Billing | Auto-renewing terms, cancel anytime with access to term end, trial bills the next day | https://exe.dev/docs/terms-of-service |
