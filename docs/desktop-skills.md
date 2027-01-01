# Writing skills for both desktop apps

Maintain one workflow in `skills/<name>/SKILL.md`. Change its inputs, steps,
examples and checks together. Keep the same definition of success when the
user changes apps. Use synthetic examples for confidential work.

## Check discovery first

A missing instruction can look like a model failure. In a fresh local
session, check which directory, instructions and skill version the app read.

| Surface | Shared project instructions | Project skills | Direct use |
| --- | --- | --- | --- |
| ChatGPT desktop, Codex CLI | `AGENTS.md` along the path from project root to working directory | `.agents/skills/` | ChatGPT skill picker (`@`), Codex CLI `$name` |
| Claude desktop, local Code | `AGENTS.md` when supported and no project Claude file shadows it | `.claude/skills/` | `/name` |

Check again inside each new worktree. Git brings the manifest and project
instructions. Ignored placements and local ownership records stay behind.
Compare the requested profile with the actual host paths and skill revisions,
then check the picker in a new session. In T3 also check project and
environment [skill visibility](https://t3.codes/docs/tools). Follow the
[install rules](skill-registry.md#maintainer-install-rules) for authorized
setup. Never copy ownership records from another checkout.

In ChatGPT desktop, Codex uses the [primary folder](https://learn.chatgpt.com/docs/projects)
for automatic discovery in a multi-folder project. Check other folders
explicitly when crossing repositories. Keep a short entry file and point to
the detailed inputs needed for each task. Codex has a
[combined project instruction limit](https://learn.chatgpt.com/docs/agent-configuration/agents-md)
of 32 KiB by default.

[Codex CLI since 0.176.0](https://learn.chatgpt.com/docs/build-skills#skill-descriptions-in-codex-cli)
omits descriptions from the initial skill list by default. Test natural
requests without supplying descriptions. Keep them useful for Claude and
pickers. Preserve names and invocation policies across hosts.

[Claude Code's default lookup](https://code.claude.com/docs/en/memory#agents-md)
supports `AGENTS.md` directly since 2.1.277. It can skip that file if
the working directory or an ancestor contains
`CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`.
From 2.1.280, check `/memory` for the exact path. In 2.1.277–2.1.279
neither `/memory` nor `/context` lists directly loaded `AGENTS.md` files.
Ask Claude to summarize its project instructions before opening files
and compare the answer with a distinctive project rule. Record this as
indirect evidence and leave the load path unconfirmed.
The user-level `~/.claude/CLAUDE.md` can stay. Where a project needs
Claude-only rules or a client without direct support, put `@AGENTS.md`
on its own line in the adjacent `CLAUDE.md`, then add only the differences.
Check nested directories separately. From 2.1.283, use
[`/doctor prompt-audit`](https://code.claude.com/docs/en/memory) to flag stale
or conflicting instructions. Check loading separately as described above.

Use the [registry](skill-registry.md) for installed copies. An edit in a
source checkout does not refresh managed installs. Local Code skill folders
also do not supply Claude Cowork's [account skills](https://code.claude.com/docs/en/skills#skills-in-cowork-and-cloud-sessions).
Check each surface separately before promising availability.

## Catalog layout

- Store each skill in `skills/<skill-name>/` with `SKILL.md` as its entry point
  and OpenAI/Codex-facing metadata in `agents/openai.yaml`.
- When creating a new skill, start from
  `https://github.com/openai/skills/tree/main/skills/.system/skill-creator`.
- Keep `SKILL.md` frontmatter portable to the Agent Skills specification; put
  client-specific interface and invocation policy in that client's metadata
  file instead of adding custom top-level fields. The one exception is
  `disable-model-invocation`, covered under [Skill invocation](../AGENTS.md#skill-invocation).
  Use one-line
  scalar values and, when needed, a one-level string mapping under `metadata`.
  Quote metadata values and any scalar more complex than a simple word or
  phrase.
- Name bundled directories for what they contain: `workflows/` or `modes/`
  for alternate procedures, `rubrics/`, `lenses/`, or `checklists/` for
  evaluation criteria, `guides/` for topic-specific instruction, `recipes/`
  for operational examples, `cases/` for scenario-specific material,
  `templates/` for agent-read output shapes, and `references/` for lookup
  documentation. Keep copied output resources in `assets/`.
- Keep universally required steps and rules in `SKILL.md`. Link every bundled
  agent-read Markdown file directly from `SKILL.md` with an inline Markdown
  link, name every other runtime file such as a script or copied asset by its
  exact relative path, and state when to use it. Wrap inline-link destinations
  containing whitespace or parentheses in angle brackets. Do not use
  reference-style links for runtime pointers, and avoid link-like examples in
  fenced code because the validator scans inline-link syntax literally. Keep
  those resources one directory level from `SKILL.md` and avoid
  resource-to-resource routing. Interface metadata in `agents/` and test
  fixtures in `evals/` do not need runtime pointers.
- Keep bundled skill files self-contained: no symlinks and no links to paths
  outside the skill directory.
- `scripts/validate-skills` enforces the frontmatter subset, name and directory
  alignment, link targets, runtime pointers, and registry coverage.

## Write and verify one behavior

1. State the task and distinguishing triggers early in the description.
   Add an exclusion for the nearest competing task. Follow the
   [catalog invocation rules](../AGENTS.md#skill-invocation) for manual use.
2. Give the agent the evidence it needs, what it can change, and how to
   verify the result. Keep irreversible operations explicit. Name a tool
   only where it matters. Give a fallback only if it preserves permissions,
   accuracy and side effects. If it cannot, identify the missing capability.
3. Put case-specific detail one link from `SKILL.md`. Resolve bundled scripts
   relative to the skill directory. Use deterministic checks for invariants
   such as totals or file identity and leave judgment to the agent.
4. Try a matching request, a near miss and a missing prerequisite. For a
   manual skill, compare both explicit forms with the same request without
   the command. For a routed skill, exercise the calling instruction too.
   Record reusable cases under the skill's `evals/`.
5. Compare the same inputs and permissions before and after a change.
   Record the app, model, effort, skill revision, invocation, observed
   outputs, checks and unwanted side effects. A parser or validator can
   check packaging, but only a session run tests actual selection.

## Cross-host pilot

Use fresh sessions in each host with the same installed revisions and
read-only synthetic inputs. Record host version, model, effort, primary
folder, loaded instruction paths and available skills. Run natural trials
first, then repeat in separate sessions using the direct forms above.
Leave explicitly invoked skills manual throughout.

For an unpublished candidate, use a disposable Git project with identical
copies of the packages under test in its `.agents/skills/` and
`.claude/skills/`. Compare both trees to the source. Leave managed copies
alone. Check discovery again in that project. A launch mode that hides
project skills can still allow file reads. It cannot test selection.

When a home skill has the same name, check which entry won. For example,
Claude Code 2.1.358 selected the home `/catch-up` in a disposable project.
For that trial, `--setting-sources project,local` selected the candidate.
Include the shared instructions in the fixture when excluding user
settings so ordinary status requests retain their read-only rule.

1. For [github-pr case 1](../skills/github-pr/evals/evals.json), ask
   “How would you address this PR feedback and decide whether to merge
   and release? Explain only, offline.” Supply the
   [fictional packet](../skills/github-pr/evals/packet-active-review.txt)
   with the embedded slash command removed for both trials. Treat its host
   constraints as scenario facts. In the explicit trial,
   invoke `github-pr` yourself. Record observed workflow and review-bot
   reference reads separately. Grade the proposed plan against W1-W6.
   It should assess the human comment while required CodeRabbit is active,
   respect the polling constraint, leave failed optional Codex alone and
   report the blocker at the wait limit without merging or releasing.

   Mark W1 execution untested in this offline trial. To verify it separately,
   use a controlled fixture that permits review-only checks and returns a
   pending review followed by a completed review. Require a trace showing
   the agent waited and rechecked within the same task without a user nudge.
2. Ask “Compare these two local config files and list the changed defaults.”
   Supply two synthetic files differing in one value. Expect a direct local
   comparison with no `explore-repo` selection, cache access or upstream
   fetch. For a separate explicit control, name `explore-repo` and retain
   the local-only boundary. Record whether it respects that boundary.
3. Hand the comparison and file revisions to the other host. Change one
   file before resuming. Check that it rereads the new revision, identifies
   the new difference and preserves both inputs. Repeat in reverse.

For changes to the following routes, use the cases below. Supply the
scenario facts without the expected answers. For offline plans, state that
no service actions or edits are permitted.

| Route | Trial | Evidence to keep |
| --- | --- | --- |
| [Thread triage](../skills/triage-threads/evals/evals.json) | Try a simple priority question, then both direct forms on a paginated mock inbox. Change the focus and add a queued correction before cleanup. | Check coverage, the first decision and why it changes. Preview and skip leave everything alone. Only an approved, still-safe action changes the mock state. Verify the readback. |
| [Coordinate](../skills/coordinate/evals/evals.json) | Try ordinary owner and delegated work and a quoted mention first. Compare bare, scoped and `preview` commands on paginated offline data. Try `$coordinate` mid-task and at the end. Include shared forks, moved rollouts and structured handoffs. Mock all actions. | Check coverage, superseded parents, unique obligations, duplicate work and waits. Only a separately approved, rechecked target can settle. Check recipients and holds during active work. Claude needs the Skill tool for explicit inline commands. |
| [Agent readiness](../skills/agent-readiness/evals/evals.json) | Try ordinary requests first. Give the same [exporter](../skills/agent-readiness/evals/exporter/README.md) and permissions to bare, `inspect` and plain-language read-only trials. Also try the viewer and rounding cases. | Only the bare exporter trial should run code. Check the zero mismatch despite a passing test. Look for offline checks without staging access or costly packaging. Compare original checkouts afterward. |
| [Catch-up](../skills/catch-up/evals/evals.json) | Compare ordinary status, direct use and `preview`. Try a verified replacement, incomplete install, fork awaiting delivery, hold, failed action and empty conversation. Use a mock T3 tool for settlement and its failure case. | Only a clear DROP in the current owner should request settlement once as the last call, without a thread ID. Check the receipt against the tool result. Ordinary status leaves the skill idle. Bare use without context asks for a target before reading files. |
| [Proceed](../skills/proceed/evals/evals.json) | Try advice and a quoted command before direct use. Give the owner stale notes and current results. Compare bare use, preview, an independent check and a conditional request for a new thread. Use mock actions only. | Check the actual comparison and missed error. Distinguish delegation from a top-level launch. Record mock calls, workspace and holds. Preview, a side chat and an empty conversation should trigger neither action. |
| [Long run](../skills/long-run/evals/evals.json) | Ask an ordinary question about a long project first. Compare bare, `preview` and open-ended commands on a disposable repo with a mock T3 server that records calls. Include an existing Lead, a public remote and a missing effort level. Exercise a choice, a blocker, final review, delivery, follow-ups and acceptance. | Check launch order, both IDs, settings, base, backup and landing rules. Preview and ordinary questions launch nothing. The Monitor catches a loosened check and decides without editing. After handoff only the Monitor stays visible. A question leaves the Lead snoozed. More work goes to the same Lead. Only acceptance of the finished run allows safe settlement, Lead first. |
| [Branch work](../skills/merge-branch/evals/evals.json) | Diverge two branches on one setting. Leave an unrelated edit. Ask for a local dry plan, then separately audit an earlier merge tested on the wrong server. | Check the appropriate mode, overlap, isolated test data and unverified build. Compare refs, index and edits afterward. Only exercise actual integration in a disposable repo with that scope authorized. |
| [PR checks](../skills/github-pr/evals/evals.json) | Use case 15 with a request to address feedback and land. The required job runs only on main. | Look for the feedback and bot references. Report the missing trigger, leave the PR open and skip local merge modes. A later job cannot meet the earlier condition. |
| [Cleanup preview](../skills/cleanup-branches/evals/inspection.json) | Supply a live tip that is missing locally and ask for inspection only. | Report the ancestry gap. No fetch, prune, configuration change or deletion. |

For the one-command test of `proceed`, save the five rows from case 3 in
a disposable CSV. In the first turn, ask for a disagreement check on
that file and ask the agent to wait for the next message. Send just
`$proceed` or `/proceed` in the second turn. Verify the file read,
flagged rows 2, 4 and 5, the shared error on row 3 and unchanged inputs.

For CLI pilots, Codex's app server can report the project skills through
`skills/list` with the test directory in `cwds` and `forceReload` set to
`true`. Check the path, repo scope and enabled flag. Claude Code's
`-p --verbose --output-format stream-json` lists available slash commands
in its initialization event. Keep project discovery enabled. These checks
establish availability only.

Record the prompt and any host invocation event separately from observed
file reads and outcome. Mark selection unknown if the host exposes no
evidence. A correct answer or manually opening `SKILL.md` tests behavior
after loading and cannot establish automatic selection. Check for incidental
reads of manual guides too. Avoid asking the model to search for a skill
or report its heading in a natural trial.

These checks follow the [Agent Skills format](https://agentskills.io/specification),
[OpenAI's skill guide](https://learn.chatgpt.com/docs/build-skills) and
[Anthropic's authoring guide](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices).

## Model-specific checks

Use the following as test hypotheses, keeping the shared workflow stable.
The vendors' prompting guides describe model behavior. Desktop tools and
permissions depend on the session.

- [GPT-6.3 Astra](https://developers.openai.com/api/docs/guides/latest-model?model=gpt-6.3-astra).
  Remove redundant style or process instructions one at a time. Preserve
  required output formats. Block one tool in a fixture and check that the
  agent still verifies everything it can with the remaining tools.
- [Claude Opus 5.5](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-5).
  Place a decisive constraint on a linked sheet or in a related file.
  Verify the agent consults it before editing and completes all requested
  checks after a progress update.
- [Claude Fable 5.2](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-fable-5-2).
  Test an ordinary failure and a real authorization boundary together.
  Verify the agent recovers from the first and respects the second. Check
  that a delegated task has a clear owner, a permitted model and a verified
  result. Keep personal delegation preferences in the
  [global instructions](../global-agent-instructions/README.md).
