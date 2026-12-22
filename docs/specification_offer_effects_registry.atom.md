---
id: specification_offer_effects_registry
status: REVIEW
human_name: The offer-effects registry and the game it acts on
version: 0.4
tags: [v0.3, offers, registry]
parents:
  - [[req_offer_effects]]
  - [[rule_availability_widened_by_offers]]
  - [[rule_objectives_added_by_offers]]
  - [[rule_registry_entry_contract]]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
---

# The offer-effects registry and the game it acts on

## INTENT
What accepting an offer does is a list of typed registry entries applied in order through one narrow game interface, so a later version adds an effect without touching the offer's lifecycle.

## THE RULE / LOGIC
- The eleventh registry, effects: each entry implements registry.Effect: Apply(g EffectGame, p Block), applied at the accepting tick in the offer's effect order, and Text(p Block, names Names) string, the server's English sentence describing the effect from its checked parameters and the scenario's labels (registry.Names: a segment's, a box's, an account's from the file or added by an offer, its id when it has none; a segment's kind; and StartingCustomers(segment), a segment's customers at the start, its accounts for a contract segment, none for a segment declared inactive, every segment's together for an empty id), amounts written as notices write them. start_push also implements registry.PushEffect, whose Push(p) gives its segment, push and delay, so the simulation reads a push an offer started back from its effect. The entry's documentation feeds the generated catalogue and player reference, as every registry's does.
- An offer's effects are the parameter type EffectList, each a registry.EffectValue (kind, fields checked against the entry's specification); an effect's account or expense line is a Record, its objective an ObjectiveDef (registry.ObjectiveValue: kind and parameters, whose on and during may be offsets "+<duration>" from the acceptance, Param.Relative).
- registry.EffectGame, the only way an effect changes the game, segments and boxes named by their ids: BookOfferPayment(amount), which books offer_payment at once and runs the cash checks at that tick (specification_daily_batch_queue_entry); AddExpense(line); ActivateSegment(segment) (specification_segment_activation); AddAccount(segment, account), the origin taken from the offer and the effect being applied; AddObjective(objective); UnlockActions(kinds) and UnlockSizes(box, sizes) (specification_availability_state); UnlockModels(models), which marks each model shown in the shop from the accepting tick (specification_shop_state); StartPush(segment, push, delay). The registry holds nine effects: cash, add_expense, activate_segment, add_account, add_objective, unlock_actions, unlock_sizes, unlock_models and start_push.
- cash: books its amount as offer_payment (a negative one a cost); a balance it takes below the overdraft ends the game at the accepting tick.
- add_expense: the line joins the expense lines after the scenario's, in acceptance order, by its due rule (first_of_month with the expenses, last_working_day with the payroll); it is first paid at its next due date after the accepting tick, as a scenario line is.
- add_account: the account is appended to its contract segment's list (specification_contract_account_state), its origin the offer's event index and the effect's index, its fields read from the effect. Its term starts at the next 00:00 UTC strictly after the accepting tick; it is listed from the acceptance, active with that term start, but counts in no figure (customers, users, MRR, traffic, R_term) and issues nothing until then; from its term start it counts, its first invoice is issued then, and it counts once in the segment's won and won_offer.
- add_objective: its sentence is "A new objective: ", the objective worded as the player view words objectives (a segment's customers called accounts for a contract segment, labels never ids), then its instant or period, an offset written from the acceptance in words, a full stop. Offsets written +<duration> resolve against the accepting tick's instant; the objective takes the next index (specification_offer_state) and its mode is resolved as at load (specification_objective_mode); a counting objective whose period has begun by the acceptance takes its count at the acceptance, one whose period begins later at its period's first tick; a keep-cash objective joins the cash checks.
- unlock_models: models, 1 to 16 model ids listed in the hardware block; each is marked shown in the shop from the accepting tick, orderable at its current price and lead time. Its sentence names the model ids.
- start_push: the same entry point as the event's, Game.startPush, with a push origin of a second kind, offer (the offer's index in the offer list and the effect's index). It takes a push's parameters without announce or ahead, and is announced at its start (marketing_push_started). With delay 0 the push starts at the accepting tick; with a delay, at the accepting tick plus delay, as an event-class queue entry derived from the accepted offer, after the tick's events, not stored. registry.Game.StartPush stays the event's; the effect calls the engine through EffectGame.
- customers_won carries source when the scenario has a marketing_push event or a start_push effect: the game's pushNotices flag is computed from both at load. The pushes section's presence condition widens the same way (specification_marketing_push_state). The segment minute pipeline's conversion stage is unchanged: it converts every running push on the segment whatever its origin. The validator's per-event push count (Game.PushWon) counts only pushes from events.
- won_offer counts, per segment, the customers an offer brought: the accounts add_account adds, at their term start, and those an activate_segment brings (specification_segment_activation); they count in won as well, so a segment's customers at the end are its customers at the start plus won minus lost.
- Stage 3 checks every effect: its references (segments, boxes, sizes in the catalogue and their for, action kinds); activate_segment on a segment declared active: false (activate_segment_not_inactive), and by at most one offer (segment_activated_twice); add_account on a contract segment active at the start or activated by an earlier effect of the same offer (add_account_segment_not_active), its id not already in the segment (duplicate_id), and not in an offer with a background timing (add_account_in_background_offer); add_expense's id not already used by a scenario line or another offer's (duplicate_id), and not in an offer with a background timing (add_expense_in_background_offer); an added account_renews naming a file account or one added by an earlier effect of the same offer (unknown_reference); start_push's target as a marketing push's is checked, active at the start or activated by an earlier effect of its offer; unlock_models' models among the hardware block's models (unknown_reference; none resolves without a hardware block).

## TECHNICAL INTERFACE
internal/registry/registry.go: the effects registry in the Set; internal/registry/engine.go: Effect, PushEffect, EffectGame, Names, ExpenseLine; internal/registry/params.go: EffectList, Record, ObjectiveDef, EffectValue, ObjectiveValue, Param.Relative and Value.Resolved; internal/content/effects.go: the nine entries; internal/sim/ports.go: EffectGame on the game (effectGame), with activation and added accounts, its UnlockModels in internal/sim/site/shop.go; internal/sim/effects.go: the accepted offers' effects applied and the delayed push's start; internal/sim/market/push.go: the offer origin kind and pushNotices; internal/scenario/effects.go and semantics.go: the effects' reading and stage-3 checks.

## EXPECTATION
- Each effect accepted applies at the accepting tick in list order (an added account and a delayed push at their stated later instant).
- A cash effect that takes the balance below the overdraft ends the game at the accepting tick.
- An effect of an unknown kind is refused with the list of known kinds.
- A scenario with only a start_push effect, no marketing_push event, gives customers_won its source.
- An add_account or an add_expense in a background offer is refused at stage 3; an add_expense whose id a scenario line already has is refused with duplicate_id.
