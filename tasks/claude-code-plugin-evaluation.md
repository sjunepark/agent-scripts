# Hook support in Codex and Claude Code

The [plugin table](../README.md#desktop-plugins-and-hooks) records the
packaging decisions. Choose behavior by host and event. Astra, Opus and
Fable need the same facts when a check finds a problem.

## Shared checks

Each shared plugin has two marketplace entries, two manifests and one
`hooks/hooks.json`. Keep the manifests free of extra hook paths so Claude
loads each handler once. Use the installed plugin directory even when the
session starts in a different checkout.

- [sjskills](../docs/sjskills-startup-hook.md) shares the native status
  check. Codex also checks its own installed plugin. A failed plugin lookup
  should leave verified skill results intact.
- [chezmoi](../docs/settings-sync.md#chezmoi-sync) shares a read-only startup
  check. Both hosts add startup text to model context, so keep paths, raw
  errors and Git details in the explicit review.
- [xllock](../plugins/xllock-audit/README.md) uses the same audit on Windows.
  The Codex adapter preserves the shell result. Claude receives the report
  directly on success or failure.

The [Codex hook reference](https://learn.chatgpt.com/docs/hooks) and
[Claude Code hook reference](https://code.claude.com/docs/en/hooks) describe
the event, process and output contracts.

## Host-specific behavior

Keep automatic phone notifications with the Codex integration. Its
[Pushover hook](../plugins/codex-pushover-notify/README.md#configuration)
sends a fixed status by default. Only a designated non-engagement directory
can opt into previews or folder names. In either app, the
[pushover skill](../skills/pushover/SKILL.md) sends a completion alert
when requested and an attention alert if work is blocked on the user.
Engagement alerts use a fixed status. The Claude taskbar
plugin targets a specific Windows process. The standalone Codex repairs touch
Codex-owned state. Git runs the pre-commit validator independently of the app.

## Acceptance

Run `node --test scripts/sjskills-hook.test.js scripts/plugin-hooks.test.js`
for the source checks. Use a temporary home and synthetic data. Never send
a real notification as part of validation.

After publication and installation, review changed hooks in each host.
Start and resume a fresh session in each app. Compare a clean case, a known
finding and a missing prerequisite. Check that a finding appears once, that
the requested task continues, and that the agent leaves maintenance to the
user's decision. Include a failed shell call with a synthetic workbook
warning and verify that both the failure and the warning reach the agent.
Source tests cannot establish trust or presentation in a live session.
