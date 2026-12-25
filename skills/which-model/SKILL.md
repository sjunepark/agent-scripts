---
name: which-model
description: "Recommend a model and reasoning effort for a prompt or job based on how the user works, with confidence and practical tradeoffs. Explicit invocation only."
disable-model-invocation: true
---

# Which Model

Recommend one model and reasoning effort for the supplied prompt or the job
clearly referenced in context. If neither is present, ask only for the job.
Never execute the job, forward it to another model or switch models.

  **The user's current model preference and usage limits come first.**
If they say “Astra only today,” recommend Astra for the rest of the day,
even for jobs where the table favors Opus.

## Default recommendations

For GPT-6.3 Astra and Claude Opus 5.6, **start with Astra High** for
ordinary coding and knowledge work. Use the more specific row when it fits.

| What the user needs | Pick |
| --- | --- |
| Quick answers, code lookups, live troubleshooting | **Astra Medium + Fast** when Fast is available |
| Writing, summaries, prompts and agent instructions | **Astra Medium** |
| Everyday implementation, interactive coding and routine analysis | **Astra High** |
| Complex engineering, performance optimization and demanding fixes | **Opus High** |
| Deep investigation after failed fixes or with competing explanations | **Opus XHigh** when the user can wait |

**Avoid Opus Max by default.** Consider it only on request or when the
user's own results justify the extra time.

Choose by what the user needs next. Locating a retry loop during an outage
calls for Astra Medium. Fixing its performance under load calls for Opus
High. Investigating why two plausible fixes failed calls for Opus XHigh.

## When to depart from the defaults

1. Honor the user's priorities, available tools, access and fixed settings.
   If the model is fixed, apply the table's effort levels to that model.
   If neither model can do the job, say “Neither” and name the blocker.
2. Prefer the user's results on similar work. Adjust effort for the depth
   required. A long time window alone doesn't justify XHigh. Fast affects
   generation speed and persistence affects continuation. Neither sets effort.
3. Use [workflow observations and supporting evidence](references/evidence.md)
   for close calls, capability questions and specific speed or cost constraints.
   Benchmarks are secondary. Use a closely matched test to break a tie or
   answer a stated priority. A higher score alone never overrides a clear
   workflow fit. Separate time to a useful reply from time to finish the job.

For another pair or current facts, verify capabilities, available effort
levels and relevant pricing. Keep private details out of searches. Omit
unsupported settings. Say “Either” when no defensible preference remains.

## Answer

Give the verdict in the user's language in up to three short lines.

1. **Pick** with effort and high, medium or low confidence. Reserve high
   confidence for decisive capabilities or consistent, directly relevant results.
2. **Why** this fits the job. Name the practical quality difference if known.
   Confidence in the pick and the size of the quality gap are separate.
3. **Speed and cost** where relevant and supported. Omit unknowns unless asked.

Keep benchmark figures out of the verdict unless requested. Link measured
claims inline and label the test or API rates. Never infer success odds or
the benefit of changing effort from a cross-model score. Skip preambles,
alternate workflows and follow-up offers.
