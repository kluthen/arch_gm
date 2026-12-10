---
name: scenario-catalog
description: Use whenever an arch_gm scenario names a kind, a model or a parameter — choosing a box's component, a segment's kind and trait models, the actions, an event kind and its timing, an objective — or checks a parameter's unit, range, default or meaning, or wonders whether the engine has a mechanic at all. Holds the game master's catalogue, catalog.md, generated from the engine's registries.
---

# Scenario catalogue

Everything a scenario can name, as the engine running it knows it: every
registry and every entry, with its parameters, their units, ranges and
defaults, and guidance for the game master. It is in `catalog.md`, beside
this file.

## Where it comes from

`catalog.md` is generated from the engine's registries by `archgm catalog
--audience gm --format md`, which `make generate` runs; never edit it by
hand. So it describes exactly the engine it was generated from: an entry
missing from it does not exist in the engine. The same content, as JSON,
is `archgm catalog --audience gm --format json`. The scenario file's
machine-readable form is `schema/scenario-v1.schema.json`, printed by
`archgm schema scenario`.

## How it is laid out

- `## <Registry>`, one section per registry, in this order: Components,
  Segment kinds, Segment trait models, Actions, Event kinds, Event
  timings, Objectives, Sensors, Notice kinds, Ledger entry kinds, Offer
  effects, Part kinds, Array levels, Site kinds, Supplier kinds.
- `### <entry>`, one per entry, under its registry, headed by the name a
  scenario writes: `### server`, `### crash`, `### customer_count`.
- Under each entry: one line saying what it is, then
  - **Teaches:** the lesson it carries;
  - **When to use:** when a scenario names it, and how;
  - **Typical values:** values to start from;
  - **A player sees:** what of it reaches the player;
  - its parameters, as a table (parameter, type, unit, range, default,
    required, meaning), or "Takes no parameter."

To look an entry up, find its `### <entry>` heading; to see what a
registry offers, read its `## <Registry>` section.

## Where each registry is named in a scenario

| Registry | Named in `scenario.yaml` by |
|---|---|
| Components | `architecture.boxes[].kind`, parameters under the box's `params` |
| Segment kinds | `customers.segments[].kind`, parameters inline in the segment |
| Segment trait models | the `model` of a segment's `activity`, `journey`, `satisfaction`, `churn`, `acquisition` and `billing` blocks, parameters inline in the block; `satisfaction`, `churn`, `acquisition` and `billing` may be left out to take their v0.1 model with its defaults |
| Actions | `availability.actions`; a resize's sizes in `availability.sizes` |
| Event kinds | `events[].kind`, parameters under the event's `params` |
| Event timings | `events[].timing`: `{at: <instant>}` or `{window: {from: <instant>, to: <instant>}}` |
| Objectives | `objectives[].kind`, parameters under the objective's `params` |
| Sensors | never for a box: the engine provides them; `hardware_health` by its name in a site's `sensors` (`hardware.sites[].sensors`) |
| Notice kinds, ledger entry kinds | never: the engine provides them; read their entries to know what the player will see and what the ledger will book |
| Part kinds | the `kind` of a hardware model; the models themselves, under `hardware/`, are the `hardware-catalogue` skill's, named by `use` in `hardware.models` |
| Array levels | a site box's `hardware.array.level` |
| Site kinds | `hardware.sites[].kind` |
| Supplier kinds | never: the engine derives the suppliers from the scenario |

## Using it

- A parameter left out takes its default; a required one (Required: yes)
  must be written. Write a value in the unit and within the range the
  table gives: the validator rejects anything else, naming the path.
- Values follow the format's rules (master spec section 10.3): money as
  a string (`"49.00"`), durations as strings (`"25m"`, `"500ms"` only for
  a latency), instants in UTC to the second.
- **A mechanic the catalogue lacks** (a kind of box, event, action or
  objective, a parameter) is a request to the owner, not something to
  imitate with the entries there are, and never a change to the engine.
  Say what is missing and what the scenario needs it for.
- When the engine gains an entry, `make generate` rewrites `catalog.md`;
  if a command named here disagrees with `archgm help`, the help wins:
  tell the owner.
