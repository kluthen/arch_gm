---
id: entity_actions_listing
status: STABLE
human_name: The actions listing document
tags: [v0.1, architecture, availability, api]
dependents: []
type: ENTITY
version: 0.1
parents:
  - [[req_engine_api]]
  - [[rule_availability_three_layers]]
  - [[rule_unavailable_actions_absent]]
layer: ARCHITECTURE
priority: 2
---

# The actions listing document

## INTENT
A client learns what the player may do now, with every choice an action takes, from one document it can render without knowing the engine.

## THE RULE / LOGIC
- The listing's fields, in this order: api, 1; tick, the tick the game is at; actions; more_locked.
- Each action: kind; target, a box id or an offer id; target_kind, box or offer, as the kind's registry entry says (specification_offer_answer_actions); label; params, an object keyed by parameter name ({} for none): an enum is {type: "enum", values: [...]}, the values of a size enum being size objects (id, vcpu, ram_mb, disk_gb, price_per_month as a money string); any other parameter is {type: <its registry type's name>}.
- The box entries come first, then the answers on each open offer (accept_offer and decline_offer, params {}, label the kind then the offer's title).
- The listing never holds an alert action.
- Once the game has ended, the listing is empty: actions [], more_locked false.

## TECHNICAL INTERFACE
The actions operation's document in the CLI's --json output and the HTTP bodies; internal/avail/avail.go's document types, from which the API schema (schema/api-v1.schema.json) is generated with the other API documents; an ended game's empty listing is built by internal/session's Actions, avail.List left to the running game.

## EXPECTATION
- The first scenario's listing at tick 0 offers restart on app and on db, resize on app with the size enum [vm-2], no resize on db (db-1 is its only size), and more_locked false.
- An ended game's listing has no action and more_locked false.
- Every box entry carries target_kind box; an open offer's two answers carry target_kind offer and its id as target, and a closed offer has none.
