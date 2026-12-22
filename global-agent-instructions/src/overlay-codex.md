<!-- slot: instructions_file -->
AGENTS.md
<!-- slot: harness -->
Codex
<!-- slot: project_guidance -->
  Check `AGENTS.md` from the project root down to the target. At each level
  a nonempty `AGENTS.override.md` takes precedence.
  For work under the KICPA `Audit` folder, also read the `AGENTS.md` files from
  `Audit` down to the project root, which automatic discovery skips.
<!-- slot: delegation_note -->
Use ordinary subagents for non-implementation work.
<!-- slot: browser_use -->
Prefer a relevant CLI, API, or connector; use `gh` for GitHub work.
Use a browser when the task needs rendered UI, an authenticated session, or
visual verification. A URL alone does not require a browser.
