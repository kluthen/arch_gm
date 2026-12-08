---
id: module_availability
status: REVIEW
version: 0.1
priority: 2
human_name: avail: the actions listing
parents:
  - [[req_visibility_and_availability]]
  - [[rule_availability_three_layers]]
  - [[rule_preconditions_depend_on_visible_state]]
  - [[rule_resize_action]]
  - [[rule_unavailable_actions_absent]]
type: MODULE
layer: ARCHITECTURE
tags: [v0.1, architecture, availability]
dependents: []
---

# avail: the actions listing

## INTENT
The player is offered exactly what they can do now, computed one way for every client and from nothing the player cannot see.

## THE RULE / LOGIC
- List(g *sim.Game, sc *scenario.Scenario, set *registry.Set) Listing gives the actions listing (entity_actions_listing) at the tick the game is at.
- The three layers: an action kind is offered on a box only if the build's action registry has it, the scenario's availability.actions lists it, and its precondition, Available(g.OwnActionInProgress(box)), holds. Nothing else of the state is read, so a box that is up, down, or restarting after running out of memory is listed alike.
- Order: boxes in scenario order; on each box, the kinds in availability.actions' order.
- Parameters are recognised by their names. A parameter named size, an identifier, is the enum of the sizes availability.sizes allows for that box, in that list's order, without the box's current size; an action whose size enum would be empty is absent. Any other parameter is described by its registry type's name. registry.Action gains no method: resize's size, the one parameter of the current actions, is found by its name, as the scenario loader's checks find theirs.
- The label: the kind's name with its first letter in upper case, a space, then the box's label (Restart App server).
- more_locked is true when the build's action registry has a kind the scenario's availability.actions does not list.
- Availability is game state initialised from the scenario and unchanged during play in this engine, so it is read from the scenario and not encoded; the change that lets play alter it moves it into the state and its encoding.
- Listing.Find(kind, target) gives the listed action, or false. The session refuses with action_unavailable an action the current listing lacks, and checks a size parameter against the listed enum, so the listing and the submission check never disagree.
- The alert actions are never listed: they are the engine's, always available.

## TECHNICAL INTERFACE
internal/avail/avail.go: Listing, ListedAction, ParamChoice, the List function and Listing.Find. avail imports sim, scenario, registry and money, never session or anything above it.

## EXPECTATION
- An action kind absent from availability.actions is never listed, and more_locked is then true.
- The listing is the same for a box that is up, down after a crash, or restarting after running out of memory; it lacks both actions on a box while the player's own restart or resize runs.
- A resize's size enum never holds the box's current size.
