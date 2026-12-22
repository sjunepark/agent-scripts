# AGENTS.md

## Scope
- This repository publishes personal agent skills, the `sjskills` reconciler
  that installs them, desktop plugins and hooks, and the user-level global agent
  instructions.
- Skills and global instructions are consumed by both Claude Code and Codex.
  Write and verify changes for both harnesses unless a file is explicitly
  harness-specific.
- `skills/` is the published catalog and the only skill source to edit or
  distribute. Publication makes a skill installable from the GitHub `skills/`
  subpath; it does not make it global.
- Repo-local `.agents/skills/` and `.claude/skills/` are git-ignored placements
  that `sjskills` generates from `sjskills.toml`. Edit `skills/<skill-name>/`
  instead of those copies.
- `plugins/` holds repo-managed Codex plugin source, and
  `.agents/plugins/marketplace.json` is its repo-local marketplace metadata.
- Keep shared instructions in this file. Add a nested `AGENTS.md` only when one
  subtree needs different rules. See [desktop skill authoring](docs/desktop-skills.md)
  for project discovery, model guidance and checks in both apps.

## Global agent instructions
- On a machine set up from this repo, `~/.codex/AGENTS.md` is a symlink to
  `global-agent-instructions/global-codex.md` and `~/.claude/CLAUDE.md` is a
  symlink to `global-agent-instructions/global-claude.md` in this checkout.
  Those generated files are the live user-level instructions for every project:
  a rebuild, branch switch, or checkout here takes effect in new sessions
  before anything is committed.
- Edit only `global-agent-instructions/src/` (`template.md` for shared rules,
  `overlay-<harness>.md` for harness-specific material), then run
  `scripts/build-global-instructions` and commit sources with the regenerated
  files. Never hand-edit `global-agent-instructions/global-*.md` or write
  through the home-directory symlinks.
- Keep durable personal defaults there, this repository's maintenance rules
  here, and task-specific decisions, authority boundaries, and completion
  checks in skills.
- See `global-agent-instructions/README.md` for the slot format and
  `docs/settings-sync.md#global-agent-instructions` for pointer ownership.
  Verify a pointer with `readlink ~/.codex/AGENTS.md` or
  `readlink ~/.claude/CLAUDE.md` before changing it.

## Skill layout
- Follow [catalog layout](docs/desktop-skills.md#catalog-layout), including
  the OpenAI skill-creator starting point for new skills. Keep portable
  frontmatter in `SKILL.md`, Codex metadata in `agents/openai.yaml` and
  self-contained runtime files one level down. Link or name each directly
  from the entry and say when to use it. No symlinks or outside paths.

## Skill invocation
- New skills default to explicit invocation: end the description with
  `Explicit invocation only.` and set `policy.allow_implicit_invocation: false`
  in `agents/openai.yaml`, which is what stops Codex from selecting the skill
  on its own. Opt into implicit discovery only for recurring tasks the
  description matches reliably. Preserve an existing skill's policy unless a
  change is requested.
- Claude Code treats `Explicit invocation only.` as advice, not enforcement;
  only `disable-model-invocation: true` in frontmatter makes a skill
  manual-only. The field also stops Claude from loading the skill when an
  instruction names it. Never set it on a skill another instruction routes
  to. Set it only when
  `agents/openai.yaml` also disables implicit invocation.
- Reserve that field for user-invoked, standalone workflows. When changing
  how a skill starts, test both a direct invocation and a request that should
  leave it idle. Include a link or a second skill if the workflow needs one.

## Skill install scope
- `skill-registry.json` is the authoritative classification and install policy
  for published repo skills and deliberately recommended external skills. See
  `docs/skill-registry.md` for its contract.
- Keep the fixed global baseline small and machine-independent.
- Projects select profiles or direct skills in their committed `sjskills.toml`;
  registry profile membership does not make a skill global.
- The registry's `.agents` and `.claude` targets map to `~/.agents/skills` and
  `~/.claude/skills`. The reconciler creates no Pi-specific copies.
- When checking which skills an agent loads, verify the intended installed
  subset, not every skill under `skills/`.

## Desktop plugins
- Follow [plugin packaging, validation and updates](docs/settings-sync.md#plugin-maintenance-checks)
  for both hosts. Hooks stay read-only unless explicitly asked to mutate.
  `chezmoi-sync` always checks and reports only. Bump the Codex cachebuster
  for Codex changes, validate before publication and follow per-host
  updates after landing on main.

## Commands
- `bin/` holds stable user-facing commands and is the only directory intended
  for `PATH` or symlinking into `~/.local/bin`. Name its commands without
  extensions.
- `scripts/` holds repository maintenance helpers. Add a `bin/` wrapper only
  when a command is meant to be used across repositories.
- `scripts/audit-global-skills` is only a read-only transition wrapper for
  `bin/sjskills plan --global`; its profile and mutation interfaces are
  retired.

## Validation
- Run `scripts/validate-skills` after changing skills, the registry, or global
  instructions. `git config core.hooksPath hooks` enables it as a pre-commit
  hook.
- Run [portable checks](README.md#validation) with
  `npm ci --prefix scripts/skill-docs --ignore-scripts --no-audit` then
  `python3.12 scripts/quick-check.py HEAD` for working changes.
- Run `go vet ./...` and `go test ./...` after changing `cmd/` or `internal/`,
  and `python3 scripts/release_test.py` after changing release tooling.
- Development PRs run on Linux. Main PRs and merge groups, main pushes that
  change Go or release files, manual checks and releases also exercise native
  targets. See `docs/sjskills-releases.md`.
- Inspect the skills this repo exposes with `bunx skills add ./skills --list`,
  or one skill with `bunx skills add ./skills/<skill-name> --list`.
  `bunx skills add . ...` does not work for this repo; do not document it.
- `bunx skills list` shows project-visible skills for the current directory;
  `bunx skills list -g` shows user-level global installs.

## Installing and reconciling
- Read [install and restore rules](docs/skill-registry.md#maintainer-install-rules)
  first. Publish, fetch and verify skill trees before ongoing installs from
  the remote `skills/` subpath. Never use `--all` for scoped installs.
- No real-home global apply or restore for validation. Follow
  `skills/sjskills/SKILL.md` for authorized sync, including reviewed global
  plan and digest. Matching bytes never grant ownership. Never overwrite
  unmanaged paths or restore over active paths.

## Editing expectations
- Prefer editing an existing skill in place over adding new top-level
  conventions.
- When a skill's behavior changes, update `SKILL.md` and any referenced files
  in the same change.
- For catalog-wide revisions, account for each skill, keep only guidance a
  current model would not supply on its own, and retain compliant skills
  without cosmetic edits. Preserve activation policies unless their migration is
  requested.
