<!-- slot: instructions_file -->
AGENTS.md
<!-- slot: harness -->
Codex
<!-- slot: invoke -->
$
<!-- slot: project_guidance -->
  Check `AGENTS.md` from the project root down to the target. At each level
  a nonempty `AGENTS.override.md` takes precedence.
<!-- slot: delegation_note -->
Use ordinary subagents for non-implementation work.
<!-- slot: browser_use -->
Prefer a relevant CLI, API, or connector; use `gh` for GitHub work.
Use a browser when the task needs rendered UI, an authenticated session, or
visual verification. A URL alone does not require a browser.
<!-- slot: skills_dir -->
`.agents/skills/`
