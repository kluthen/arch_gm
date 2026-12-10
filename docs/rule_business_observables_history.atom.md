---
id: rule_business_observables_history
status: STABLE
type: RULE
version: 0.2
tags: [v0.2, api, http, history]
dependents:
  - [[api_session]]
  - [[specification_added_observable_names]]
  - [[specification_segment_activation]]
  - [[specification_signal_observables]]
  - [[specification_v03_stream_additions]]
layer: BUSINESS
priority: 2
human_name: The business figures have a history
parents:
  - [[req_http_api]]
---

# The business figures have a history

## INTENT
The player can look back at how customers, revenue and cash moved, as they can for a box's metrics.

## THE RULE / LOGIC
The history read serves the business observables (customers in total, each segment's customers, MRR in total and each segment's MRR, cash, unbilled hosting, each segment's tickets and the company's social mentions) at one-minute resolution over the last 14 game days, like the box metrics. Each segment's MRR is carried in the stream's frames as MRR in total is.

## TECHNICAL INTERFACE
GET /v1/games/{id}/history/{observable} with customers, <segment>.customers, mrr, <segment>.mrr, cash, unbilled, <segment>.tickets, social; stream frames with <segment>.mrr.

## EXPECTATION
A history read of each business observable returns its one-minute series over 14 game days.
