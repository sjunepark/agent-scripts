---
name: pushover
description: "Send the user a Pushover phone notification when the requested work finishes or needs their input. Use when a request asks to be notified, pinged, or alerted through Pushover, such as \"작업 다하고 pushover로 알려주세요\"; excludes automatic notifications the user did not ask for."
---

# Pushover

The user asked to hear about this task on their phone. Do the task as usual,
then send one notification when it ends. The notification supplements the
normal final answer in the conversation; it never replaces it.

## When to send

- Send once, after the requested work, its checks, and the final wrap-up are
  done, immediately before the closing message.
- If the work stops early because it needs the user's decision, approval, or
  sign-in, send then instead, saying what is needed. The user stepped away, so
  a silent stop is the failure this skill exists to prevent.
- Do not send progress updates, and do not send for later tasks in the session
  unless the user asks again.

## What to send

Pushover is a third-party service, so the text leaves the machine.

- Title: the project or folder name and the state, for example
  `agent-scripts: 완료` or `KT: 확인 필요`.
- Message: one to three short lines in the user's language with the outcome,
  anything that failed or was not verified, and what the user needs to do.
- Never include secrets, credentials, personal data, client names beyond the
  folder name, or engagement figures. Say the work is done and where to look.

Use priority `0` by default. Use `1` when the user is blocked on a decision.
Use `2` (emergency: repeats every minute for up to 30 minutes until
acknowledged) only when the user asks for a loud, urgent, or wake-me-up alert.

## Send it

Run `scripts/send.mjs` from this skill's directory with Node.js:

```sh
node <skill-dir>/scripts/send.mjs --title "agent-scripts: 완료" --message "pushover skill 추가, 검증 통과. 커밋 전 검토 필요."
```

Options: `--priority -2..2`, `--url` with `--url-title` for a link such as a
PR, `--sound <name>`, `--dry-run` to print the masked payload, and `--check` to
confirm the credentials resolve without sending.

The script reads `PUSHOVER_APP_TOKEN` and `PUSHOVER_USER_KEY`; optional
`PUSHOVER_DEVICE` and `PUSHOVER_SOUND` set defaults. Each credential may be the
value itself or an `op://` reference, which the script resolves with
`op-agent read`. Never print, echo, or pass the resolved values on a command
line.

## When it fails

Report the failure in the closing message with the script's error text, and do
not retry more than once. If the credentials are missing, tell the user to set
both variables, for example to `op://<vault>/<item>/<field>` references in a
vault `op-agent` can read, then restart the app so new sessions inherit them.
Do not search the user's personal 1Password vaults for the values.
