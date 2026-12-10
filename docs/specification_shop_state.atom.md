---
id: specification_shop_state
status: REVIEW
version: 0.4
parents:
  - [[rule_catalogue_change_event]]
  - [[rule_shop_lists_what_can_be_bought_now]]
  - [[rule_state_encoded_only_when_present]]
  - [[rule_unlock_models_offer_effect]]
type: SPECIFICATION
tags: [v0.4, architecture, hardware, shop, state-encoding]
dependents: []
human_name: The shop's state
layer: ARCHITECTURE
priority: 2
---

# The shop's state

## INTENT
What the player may buy now changes with offers and events, and is state that replays exactly.

## THE RULE / LOGIC
- The game holds the shop: per model of the scenario's hardware block, in its order, its current price, lead time, mark (shown, more or hidden; an unmarked model is shown) and reason. It starts as the scenario's resolved models.
- An accepted unlock_models marks each model it names shown, from the accepting tick. A catalogue_change sets, at its tick, each of price, lead time, mark and reason it gives on its model, and fires with effect whenever it fires. Nothing else changes the shop. An order placed keeps its own price and delivery tick, never read back from the shop.
- Encoded inside the hardware section, after the sites' power and network state (specification_hardware_state_section): per model its price in micro-units, its lead time in seconds, its mark as one byte (shown, more, hidden) and its reason. A scenario without a hardware block has no shop of models and encodes nothing for it.
- A size's mark and reason are the scenario's, never changed in play: they are not state. A size marked more or hidden starts out of every box's resize list (Game.AvailableSizes), whatever availability.sizes gives; an accepted unlock_sizes adds a hidden one for its box, a more one never (specification_availability_state); an unmarked size keeps its earlier behaviour, through the game's availability.
- Where a model may be ordered or installed: every site, except network gear (a switch or an internet line) on a site whose kind does not own its network.
- registry.EffectGame gains UnlockModels(models []string); registry.Game gains ChangeModel(model string, c ModelChange), ModelChange holding the optional price, lead time, mark and reason.

## TECHNICAL INTERFACE
internal/sim/shop.go: the shop, its part of the hardware section, UnlockModels, ChangeModel, Game.Shop() and the size marks read; internal/sim/offers.go and effects.go: the starting resize lists and unlock_sizes through the marks; internal/registry/engine.go: EffectGame.UnlockModels, Game.ChangeModel, ModelChange; internal/content/catalogue_change.go and the unlock_models effect.

## EXPECTATION
- A hidden model is shown from the tick an offer naming it in unlock_models is accepted.
- A catalogue_change raises a model's price and marks it more at its tick; a later one ends the shortage.
- A size marked more never appears in the resize listing.
- A scenario with a marked size and no hardware block encodes byte for byte as before.
