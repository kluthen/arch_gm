---
id: specification_offer_effects_registry
status: DRAFT
human_name: The offer-effects registry and the game it acts on
version: 0.3
tags: [v0.3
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
- The eleventh registry, effects: each entry implements registry.Effect: Apply(g EffectGame, p Block), applied at the accepting tick in the offer's effect order, and Text(p Block, names Names) string, the server's English sentence describing the effect from its checked parameters and the scenario's labels. The entry's documentation feeds the generated catalogue and player reference, as every registry's does.
- registry.EffectGame, the only way an effect changes the game: BookOfferPayment(amount), which books offer_payment at once and runs the cash checks at that tick (specification_daily_batch_queue_entry); AddExpense(line); ActivateSegment(segment) (specification_segment_activation); AddAccount(segment, account, origin); AddObjective(objective) with its offsets resolved; UnlockActions(kinds) and UnlockSizes(box, sizes) (specification_availability_state); StartPush(segment, push, delay).
- add_expense: the line joins the expense lines after the scenario's, in acceptance order; it is first paid at its next due date after the accepting tick, as a scenario line is.
- add_account: the account is appended to its contract segment's list (specification_contract_account_state), its origin the offer's event index and the effect's index, its fields read from the effect. Delegated (spec silent on figures before the term): its term starts at the next 00:00 UTC strictly after the accepting tick; until then it is listed active with that term start but counts in no figure (customers, users, MRR, traffic, R_term) and issues nothing; from its term start it counts, its first invoice is issued then, and it counts once in the segment's won and won_offer. An active-at-start or earlier-activated segment is guaranteed by stage 3.
- add_objective: offsets written +<duration> resolve against the accepting tick's instant; the objective takes the next index (specification_offer_state) and its mode is resolved as at load (specification_objective_mode), a customers_lost_at_most whose period starts after the acceptance taking its count at its period's first tick.
- start_push (spec D242): the same entry point as the event's, Game.startPush, with a push origin of a second kind, offer (the offer's index in the offer list and the effect's index), read back from the offer's effect when a push is restored. With delay 0 the push starts at the accepting tick; with a delay, at the accepting tick plus delay, as an event-class queue entry derived from the accepted offer, not stored; it is announced at its start (marketing_push_started). registry.Game.StartPush stays the event's; the effect calls the engine through EffectGame.
- customers_won carries source (spec D242) when the scenario has a marketing_push event or a start_push effect: the game's pushNotices flag is computed from both at load. The pushes section's presence condition widens the same way (specification_marketing_push_state). The segment minute pipeline's conversion stage (segmentPipeline) is unchanged: it converts every running push on the segment whatever its origin.
- won_offer counts, per segment, the customers an offer brought: the accounts add_account adds, at their term start, and those an activate_segment brings (specification_segment_activation); they count in won as well, so a segment's customers at the end are its customers at the start plus won minus lost.
- Stage 3 checks every effect's references (MS 8.1), refuses an add_account's segment that is neither active at the start nor activated by an earlier effect of the same offer, and refuses add_account in an offer with a background timing (spec D238).

## TECHNICAL INTERFACE
internal/registry/registry.go: the effects registry in the Set; internal/registry/engine.go: Effect, EffectGame, Names; internal/content/effects.go: the eight entries; internal/sim/offers.go: EffectGame on the game, the delayed push's queue entry; internal/sim/push.go: the offer origin kind and pushNotices; internal/scenario/types.go and semantics.go: the effects' parameters and stage-3 checks.

## EXPECTATION
- Each effect accepted applies at the accepting tick in list order (an added account and a delayed push at their stated later instant).
- A cash effect that takes the balance below the overdraft ends the game at the accepting tick.
- An effect of an unknown kind is refused with the list of known kinds.
- A scenario with only a start_push effect, no marketing_push event, gives customers_won its source.
- An add_account in a background offer is refused at stage 3.
