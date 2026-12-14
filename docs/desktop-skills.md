# Writing skills for both desktop apps

Maintain one workflow in `skills/<name>/SKILL.md`. Change its inputs, steps,
examples and checks together. Keep the same definition of success when the
user changes apps. Use synthetic examples for confidential work.

## Check discovery first

A missing instruction can look like a model failure. In a fresh local
session, check which directory, instructions and skill version the app read.

| Surface | Shared project instructions | Project skills | Direct use |
| --- | --- | --- | --- |
| ChatGPT desktop, Codex | `AGENTS.md` along the path from project root to working directory | `.agents/skills/` | `$name` |
| Claude desktop, local Code | `AGENTS.md` when supported and no project Claude file shadows it | `.claude/skills/` | `/name` |

Codex uses the [primary folder](https://learn.chatgpt.com/docs/projects)
for automatic discovery in a multi-folder project. Check other folders
explicitly when crossing repositories. Keep a short entry file and point to
the detailed inputs needed for each task. Codex has a
[combined project instruction limit](https://learn.chatgpt.com/docs/agent-configuration/agents-md)
of 32 KiB by default.

[Claude Code's default lookup](https://code.claude.com/docs/en/memory#agents-md)
can skip `AGENTS.md` if the working directory or an ancestor contains
`CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`. Check `/memory`.
The user-level `~/.claude/CLAUDE.md` can stay. Where a project needs
Claude-only rules or a client without direct support, put `@AGENTS.md`
on its own line in the adjacent `CLAUDE.md`, then add only the differences.
Check nested directories separately.

Use the [registry](skill-registry.md) for installed copies. An edit in a
source checkout does not refresh managed installs. Local Code skill folders
also do not supply Claude Cowork's [account skills](https://code.claude.com/docs/en/skills#skills-in-cowork-and-cloud-sessions).
Check each surface separately before promising availability.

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

For example, ask one session to review a synthetic spreadsheet with a known
variance. Resume in the other app after changing the source revision. Check
that it reopens the relevant sheet, cites the changed evidence, rechecks the
variance and leaves the original intact. Use the same handoff for a code
review by changing the branch tip between sessions.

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
  [global overlay](../global-agent-instructions/README.md).
