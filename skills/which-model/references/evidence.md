# Claude Opus 5.6 and GPT-6.3 Astra

## Workflow observations

Theo and Ben Davis described their own projects in three videos reviewed
December 26, 2026. The podcast revisits the individual reviews. Count each
experience once. The defaults in the skill reflect practical judgments.

- **Interaction.** [Both hosts](https://www.youtube.com/watch?v=EQF75BPLQkA&t=488s)
  found Astra quicker for back-and-forth work. Opus often waited for extra
  checks. That can help when the deliverable is a verified fix.
- **Writing.** [Ben](https://www.youtube.com/watch?v=lsEJcimkcTo&t=435s)
  preferred Astra's prompts and explanations. [Theo](https://www.youtube.com/watch?v=ezKv7ToxU60&t=2140s)
  saw Opus bury a decisive caveat.
- **Performance.** [Theo's compiler work](https://www.youtube.com/watch?v=ezKv7ToxU60&t=970s)
  progressed with Opus after Astra stalled.
- **Design.** [Theo](https://www.youtube.com/watch?v=ezKv7ToxU60&t=2104s)
  preferred Opus for creative direction and Astra for consistent implementation.
  He hadn't tested combining them.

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

## Capabilities and pricing

- **Video.** [Astra](https://openai.com/index/introducing-gpt-6-3-astra/)
  supports native synchronized audio and video analysis. Favor it when
  inspecting footage is decisive. Editing scripts, rendering and timeline
  access depend on the available tools. No matched editing scores here.

Standard uncached API rates per million input / output tokens at release
were [$4 / $20 for Opus](https://www.anthropic.com/claude-opus-5-6-and-sonnet-5-6)
and [$8 / $40 for Astra](https://openai.com/index/introducing-gpt-6-3-astra/).
Use only for API comparisons at equal token counts. Verify live prices for
current budgets. Omit API rates for subscription-only decisions.

## Benchmarks for close calls and explicit comparisons

December 21, 2026. Use only a row that matches the deliverable and setup.
These scores carry less weight than the user's own results and workflow fit.
Times and USD costs are per test in that setup. They cannot predict
an individual job's duration or subscription usage.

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
  tests changes against repository standards. It gives little insight into live
  iteration or architecture planning. Terminal results depend on setup.
  Anthropic reports the opposite ranking, 73.0% for Opus and 67.3% for Astra.
- **Automation.** AutomationBench covers business workflows. For writing a
  reusable automation script, judge the coding task. Check connector access
  before recommending an agent to run a scheduled workflow.
