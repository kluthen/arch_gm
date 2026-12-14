---
id: req_full_customer_model
status: DRAFT
layer: BUSINESS
priority: 1
dependents:
  - [[domain_customers_and_business_lessons]]
  - [[req_contract_segments]]
  - [[req_customer_scenarios]]
  - [[req_marketing_pushes]]
  - [[req_signals_without_monitoring]]
  - [[rule_bass_acquisition]]
  - [[rule_blocked_demand_is_failed_demand]]
  - [[rule_grievance_per_incident]]
  - [[rule_loss_shock_on_customers]]
  - [[rule_old_scenarios_play_unchanged]]
  - [[rule_omniscient_customer_observables]]
  - [[rule_remembered_hazard_churn]]
  - [[rule_remembered_satisfaction]]
  - [[rule_reputation]]
  - [[rule_segment_minute_order]]
  - [[rule_traits_renewal_and_signals]]
  - [[rule_worst_episode_remembered]]
type: REQUIREMENT
version: 0.3
human_name: The full customer model
tags: [v0.3, customer-model]
parents:
  - [[req_customer_model]]
---

# The full customer model

## INTENT
Customers behave plausibly enough that every later lesson lands on them: they remember how they were treated (the worst moment, the repeated incidents), business customers decide at renewal on a whole term, growth runs on word of mouth and the company's reputation, and a business hears about trouble through delayed signals. The roadmap names the customer model as the project's main risk: if it feels arbitrary, nothing else matters.

## THE RULE / LOGIC
- The customer model is extended by new registry entries chosen per segment, beside the simplest models, which keep their meaning: satisfaction peak_end (a remembered worst episode and grievances past a patience, combined with the satisfaction stock into a remembered satisfaction); churn remembered_hazard (churn on the remembered satisfaction); segment kind contract (accounts with users, which leave only at renewal); renewal logistic_renewal (a renewal decided by a seeded draw against a probability); acquisition bass (Bass diffusion with signed word of mouth and the company's reputation); signals delayed_signals (support tickets, social mentions and refund requests, each arriving after a delay).
- One remembered satisfaction per segment is what the new models (remembered_hazard, bass, logistic_renewal) and the validator read, whatever the satisfaction model; for the simplest satisfaction model it is the satisfaction stock itself. The simplest churn and acquisition models (linear_hazard, steady_rate) keep reading the satisfaction stock.
- Every new parameter is scenario data with an engine default; the defaults are first guesses awaiting calibration by playtests, chosen so that one outage costs about what it cost with the simplest models and repeated short incidents cost more.
- Hidden from the player: the satisfaction stock, the worst episode, the grievances, the remembered satisfaction, the reputation, the accumulators, the delay lines, the renewal probabilities and the prospects not yet converted.
- Left out: newcomer cohorts with their own satisfaction, a pool of churned customers who come back, free-to-paid conversion, a sales pipeline, surveys, noise on signals.

## TECHNICAL INTERFACE
Segment trait models peak_end, remembered_hazard, logistic_renewal, bass, delayed_signals and none; segment kind contract; the omniscient observables of the remembered satisfaction and its parts and the reputation.

## EXPECTATION
- A scenario naming only the simplest models plays exactly as before.
- With the default parameters, one outage of an hour costs about the customers it cost with the simplest models, and a short outage repeated on many days costs customers once the segment's patience is passed.
