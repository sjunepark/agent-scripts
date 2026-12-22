# Claude Opus 5.6 and GPT-6.3 Astra

Snapshot from December 21, 2026. Use the closest row only. Scores are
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
