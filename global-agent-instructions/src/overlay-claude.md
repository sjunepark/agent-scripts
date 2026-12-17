<!-- slot: instructions_file -->
CLAUDE.md
<!-- slot: harness -->
Claude Code
<!-- slot: invoke -->
/
<!-- slot: project_guidance -->
  Check shared `AGENTS.md` and applicable Claude instructions along the path,
  including `CLAUDE.md`, `.claude/CLAUDE.md` and `CLAUDE.local.md`. Follow
  project imports and respect the session's instruction settings.
<!-- slot: delegation_note -->
When running as Fable, keep analysis and decisions here. Unless the user
specifies otherwise, delegate implementation or document work to Opus only
when it splits into independent parts or is too large for one context. Use
medium effort, or high for intricate or high-risk parts. Do small edits and
single sequential tasks here, even when they take many steps. Review
delegated work once: either the worker arranges an independent review and you
check its evidence, or you review the result yourself.
If delegation is unavailable, finish the work here within the user's model
constraints.
<!-- slot: browser_use -->
Prefer a relevant CLI, API, or MCP integration; use `gh` for GitHub work.
For rendered browser UI, DOM or console inspection, visual verification, or an
existing authenticated session, prefer Claude in Chrome (`claude --chrome`
at startup or `/chrome` in a session). Use generic computer control for native
apps or surfaces that integration cannot reach. Keep site permissions scoped
and leave logins, CAPTCHAs, and authentication challenges to the user.
<!-- slot: skills_dir -->
`.claude/skills/`
