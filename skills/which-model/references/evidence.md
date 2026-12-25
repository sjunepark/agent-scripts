# Claude Opus 5.6 and GPT-6.3 Astra

## Matched benchmarks

December 21, 2026. Use the closest applicable row. Scores are
percentages. Times and USD costs are per test in that setup. They cannot
predict an individual job's duration or subscription usage.

| Task and source | Opus | Astra |
| --- | --- | --- |
| [Vals Excel financial modeling](https://www.vals.ai/benchmarks/emb-v1-1) | 76.48%, 8m32s, $2.13 | 78.23%, 26m58s, $5.03 |
| [Vals new app builds, OpenHands](https://www.vals.ai/benchmarks/vibe-code-v1-1-1) | 80.47%, 16m51s, $5.53 | 85.22%, 1h03m, $16.01 |
| [Vals Terminal-Bench 4.1, Mini-SWE-agent](https://www.vals.ai/benchmarks/terminal-bench-4-1) | 67.17%, 20m00s, $2.56 | 71.72%, 32m31s, $5.53 |
| [Vals Index, cross-language migration](https://www.vals.ai/benchmarks/vals_index) | 85.7% | 89.6% |
| [Anthropic, FrontierCode 2.0 Main](https://www.anthropic.com/claude-opus-5-6-and-sonnet-5-6) | 57.6% | 44.1% |
| [Anthropic, AutomationBench 1.5](https://www.anthropic.com/claude-opus-5-6-and-sonnet-5-6) | 63% | 45% |

- **Excel.** For models built from scratch, Vals formula scores tied at 89%.
  Presentation favored Astra 89% to 78%, numerical checks 67% to 64%.
  The full-model timing and cost do not apply to isolated formula questions.
- **Software.** [FrontierCode](https://cognition.com/blog/frontier-code-2.0)
  tests changes against repository standards. Use it as a proxy for fixes,
  features and refactors in existing code. Architecture planning alone has
  weaker evidence. Terminal results depend on setup. Anthropic reports the
  opposite ranking, 73.0% for Opus and 67.3% for Astra.
- **Automation.** Use AutomationBench for business workflows. For writing a
  reusable automation script, judge the coding task. Check connector access
  before recommending an agent to run a scheduled workflow.
- **Video.** [Astra](https://openai.com/index/introducing-gpt-6-3-astra/)
  supports native synchronized audio and video analysis. Favor it when
  inspecting footage is decisive. Editing scripts, rendering and timeline
  access depend on the available tools. No matched editing scores here.

Standard uncached API rates per million input / output tokens at release
were [$4 / $20 for Opus](https://www.anthropic.com/claude-opus-5-6-and-sonnet-5-6)
and [$8 / $40 for Astra](https://openai.com/index/introducing-gpt-6-3-astra/).
Use only for API comparisons at equal token counts. Verify live prices for
current budgets. Omit API rates for subscription-only decisions.

## Interactive and delegated work

These are Theo and Ben Davis's experiences, reviewed December 26, 2026.
Use them for workflow fit when matched tests are missing. The podcast
revisits their own projects. Count repeated anecdotes once. Prefer a
matched full-task measurement over a general impression of speed.

| What determines success | Starting pick | Basis |
| --- | --- | --- |
| Fast triage, locating code, iterative questions | Astra Medium | [Both hosts](https://www.youtube.com/watch?v=EQF75BPLQkA&t=488s) found Astra quicker to interact with. Opus often waited for extra checks. |
| Clear instructions, skills, concise summaries | Astra | [Ben](https://www.youtube.com/watch?v=lsEJcimkcTo&t=435s) preferred its prompts and explanations. [Theo](https://www.youtube.com/watch?v=ezKv7ToxU60&t=2140s) saw Opus bury a decisive caveat. |
| Routine coding with frequent feedback | Astra High | A practical default for iteration. For a difficult repository change, weigh FrontierCode above conversational speed. |
| Diagnosing elusive regressions, optimizing measured performance | Opus High | [Theo's compiler work](https://www.youtube.com/watch?v=ezKv7ToxU60&t=970s) progressed after Astra stalled. Escalate to XHigh for unresolved hypotheses. |
| Creative direction vs. implementing a settled design | Opus for concepts, Astra for consistency | [Theo](https://www.youtube.com/watch?v=ezKv7ToxU60&t=2104s) proposed combining them but hadn't tested that workflow. |

[Theo](https://www.youtube.com/watch?v=ezKv7ToxU60&t=2204s) generally used
Opus High and occasionally XHigh. The [podcast](https://www.youtube.com/watch?v=EQF75BPLQkA&t=3270s)
discussed Medium for quick replies and avoiding Opus Max because of long
checks. Fast mode may shorten generation while leaving tool waits intact.
[Ben's long run](https://www.youtube.com/watch?v=lsEJcimkcTo&t=1150s)
used Astra persistence and different starting context for Opus. Check the
host's continuation controls if sustained execution matters.

These sources don't isolate the gains from Medium to High to XHigh.
For an effort-only comparison, explain the likely tradeoff briefly.
Leave the quality gap and cost unknown without comparable measurements.
