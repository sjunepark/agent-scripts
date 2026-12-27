---
name: merge-branch
description: "Plan, perform or audit a local Git merge, rebase a feature branch, transplant work or resolve conflicts. Excludes requests solely to land a hosted PR."
---

# Merge Branch

For a hosted PR alone, use the host's PR workflow. Enter a mode below
only for local branch work. Preserve branch intent through integration.

Use clear branch terms: the destination receives the work and `<source>` supplies
it. Establish both from the request and repository state before mutation; ask
only when ambiguity remains about which branch should receive which work.

## Choose One Mode

- **Dry plan:** When the user asks to analyze or plan without changing repository state, read and follow [modes/dry-plan.md](modes/dry-plan.md). A plan-only request finishes with the plan and any unresolved decisions.
- **Audit:** When the user asks to review a completed or in-progress merge result, read and follow [modes/audit.md](modes/audit.md). Do not start or redo a merge unless separately authorized.
- **Integrate:** When the user asks to perform a merge or rebase, transplant branch work, or resolve conflicts, read and follow [modes/integrate.md](modes/integrate.md) through the authorized committed or uncommitted endpoint. Use the rebase procedure there only for an authorized rebase.

If the request combines assessment and integration, complete the read-only mode first, then perform the already authorized integration. Ask only for consequential decisions or authority still missing from the request and inspected evidence.

## Shared Guardrail

When runtime checks matter, identify the checkout, revision and local edits
behind the running app. Plan separate ports, mutable test data and output
paths where runs can interfere, or take turns from a known test state.
Leave other writers' services alone. A passing check against a different
instance leaves the requested behavior unverified.

Do not move, force-update, or delete the source branch automatically. Convergence means the source tip is reachable from destination `HEAD`; aligning branch refs requires explicit approval.
