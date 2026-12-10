---
id: rule_playtest_records_its_cost
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
parents:
  - [[req_playtest_launcher]]
dependents:
  - [[entity_playtest_summary]]
version: 0.2
human_name: A playtest records what its session cost
tags: [v0.2, playtest]
---

# A playtest records what its session cost

## INTENT
An author knows what each playtest cost to run, as the agent platform reports it, beside its outcome.

## THE RULE / LOGIC
A playtest's summary.json carries cost_usd: the total cost in US dollars that Claude Code reports in the playtester session's closing record, exactly as given. When the session leaves no closing record, or one without that figure (a session cut by the time limit, a crash), cost_usd is null and the launcher says so on its output. The cost is an author-side figure: the playtester never sees it, and recording it changes nothing of the session's prompt, sandbox, tools or settings.

## TECHNICAL INTERFACE
scenarios/<id>/playtest/summary.json: cost_usd, a number or null; the launcher's output line when it is null.

## EXPECTATION
With a stub session printing a closing record, summary.json carries the record's total cost exactly; with no record, or a record without the figure, cost_usd is null and the launcher says so.
