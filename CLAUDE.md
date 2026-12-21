## Agent skills

### Issue tracker

Issues live in GitHub Issues on ianmurrays/boxcrate and are managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels, named as-is: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

## Agent skill

`skills/boxcrate/SKILL.md` teaches other people's agents to use boxcrate, and it is a cache of what the code does. Update it in the same change whenever you change something an agent using boxcrate sees:

- Lobby commands, their flags, errors or `--json` output (`internal/lobby/`).
- A new VM's defaults: size, image, setup script, the `ubuntu` user (`internal/lobby/new.go`, `internal/vm/`).
- URLs: the default port, the ports a Private URL serves, Mesh names, publishing (`internal/proxy/`, `internal/mesh/`, `internal/publish/`).
- How SSH reaches the Lobby or a VM, or what passes through to a VM.
- `boxcrate setup`, the systemd unit, or any SSH error the skill's "Check the install first" table lists.

Leave out what `help --json` already shows. Write down the gotchas `help` doesn't show.

## Releases

Every merge to `main` is a release once CI passes on it: `.github/workflows/release.yml` tags it and publishes a GitHub release. The tag versions boxcrate and its agent skill together, so leave version numbers and tags to the workflow. A merge is a patch release by default. Label the PR before merging:

- `release:minor` when it adds or changes something an Owner or their agent sees, such as a Lobby command or its `--json` output.
- `release:major` when it breaks something they rely on (from v1.0.0 on).
