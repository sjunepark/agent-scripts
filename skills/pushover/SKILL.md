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
- If a decision, approval or sign-in blocks progress, send an attention
  alert then. Explain what is needed in the conversation.
- Do not send progress updates, and do not send for later tasks in the session
  unless the user asks again.

## What to send

Pushover is a third party. Keep engagement details in the conversation,
including when the working folder has an ordinary name. For client work or
uncertain scope, send **only** a fixed status. Never include a folder or
client name, a preview, an amount, a file path or a link. Use `완료`,
`"확인 필요"` or `실패` in Korean and `done`, `attention` or `failed` in English.

For clearly non-engagement work, use `--non-engagement` for a short summary
in the user's language. Give the outcome, any failed or unverified check,
and any action needed. Omit secrets, personal information and client data.

Use priority `0` by default. Use `1` when the user is blocked on a decision.
Use `2` (emergency: repeats every minute for up to 30 minutes until
acknowledged) only when the user asks for a loud, urgent, or wake-me-up alert.

## Send it

Run `scripts/send.mjs` with Node.js from the task's working directory.
Use the skill's absolute path. Choose one command for the requested alert.

```sh
node "<skill-dir>/scripts/send.mjs" --status 완료
node "<skill-dir>/scripts/send.mjs" --status "확인 필요" --priority 1
node "<skill-dir>/scripts/send.mjs" --non-engagement --title "agent-scripts: 완료" --message "pushover skill 추가, 검증 통과. 커밋 전 검토 필요."
```

Use `--url` and `--url-title` only with `--non-engagement`. A fixed status
ignores all custom text and links. Custom messages are refused under
`Audit`. Both modes support `--priority -2..2` and `--sound <name>`.
Use `--dry-run` for an offline payload preview or `--check` separately
to verify credentials without sending.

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
