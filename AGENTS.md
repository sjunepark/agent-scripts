# Maintaining agent-scripts

## Sources

- Edit published skills only in `skills/<name>/`. Both Codex and Claude Code
  consume them. `sjskills.toml` selects generated copies in `.agents/skills/`
  and `.claude/skills/`. Never patch those copies. Check discovery against the
  selected subset. Publication alone does not install a skill.
- Keep shared project rules here. Add a nested guide only for a subtree that
  needs different rules. Edit durable user defaults directly in
  [instructions.md](global-agent-instructions/instructions.md). Both home
  symlinks point into this checkout, so even uncommitted edits and branch
  switches affect new sessions. Use a separate worktree for parallel edits
  instead of switching the linked checkout. Verify pointers with `readlink` before
  [changing them](docs/settings-sync.md#global-agent-instructions).
- Keep task decisions, authority and completion checks in the skill. Follow
  [catalog layout](docs/desktop-skills.md#catalog-layout) for new skills and
  edits. Link every runtime resource directly from `SKILL.md`, keep it one
  level down and self-contained, and update references with the behavior.
  No symlinks or outside paths.
- For catalog-wide work, account for each skill. Keep guidance the model
  needs and leave compliant entries alone.

## Skill invocation

- Preserve existing activation policies unless migration was requested. For a
  new skill, default to `Explicit invocation only.` at the end of the
  description and `policy.allow_implicit_invocation: false` in
  `agents/openai.yaml`. Enable implicit selection only for reliably matched
  recurring tasks.
- Claude treats that description as advice. For standalone manual workflows,
  pair the Codex setting with `disable-model-invocation: true` in frontmatter.
  Never set it on a skill another instruction routes to. Test changed routes
  in both hosts with a direct request, a nearby request that should leave the
  skill idle and any required link or second skill. Use the
  [cross-host pilot](docs/desktop-skills.md#cross-host-pilot) to distinguish
  selection, resource reads and behavior. Report unobserved steps as unknown.

## Validation and delivery

- After skill or registry edits run `scripts/validate-skills` and the
  [portable checks](README.md#validation). For registry changes include
  affected manifests with `--consumer`. For Go changes run `go vet ./...`
  and `go test ./...`. For release tooling run `python3 scripts/release_test.py`.
- Follow [plugin maintenance](docs/settings-sync.md#plugin-maintenance-checks)
  for validation, Codex cache versioning and post-merge updates on both hosts.
  Hooks stay read-only unless explicitly asked to mutate. `chezmoi-sync`
  always reports only.
- Keep the [registry](docs/skill-registry.md) authoritative and the global
  baseline small and machine-independent. Read the
  [install rules](docs/skill-registry.md#maintainer-install-rules) first.
  Publish, fetch and verify remote sources before refreshing placements.
  Never use `--all` for scoped installs.
- Consult the [sjskills procedure](skills/sjskills/SKILL.md) for authorized
  sync. Reading the source neither invokes this manual skill nor grants
  permission. No real-home global apply or restore for validation. Require the
  reviewed global plan and digest. Matching bytes never establish ownership.
  Never overwrite unmanaged copies or restore over active paths.
