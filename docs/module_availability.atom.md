---
id: module_availability
status: STABLE
version: 0.4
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
- The three layers: an action kind is offered on a box only if the build's action registry has it, the game's availability lists it (Game.AvailableActions: the scenario's availability.actions, widened by accepted offers), and its precondition holds: Available(g.OwnActionInProgress(box)) for a box action; for an array action, on site boxes only, Available(g.OwnWorkInProgress(box)), the player's own rebuild or reinstall; for a hardware action, on a site box, a site or a part, AvailableOn over what the player can see (api_hardware_action_entries), with a doer available when it needs hands and a model it may use when it takes one. Nothing else of the state is read, so a box that is up, down, or restarting after running out of memory is listed alike, and nothing listed depends on a part's status.
- Order: boxes in scenario order; on each box, the box kinds in the game's availability order; then, with a hardware block, the sites in file order and the parts in the part list's order, each with its hardware kinds in the availability's order (api_hardware_listing_options); then the open offers in opening order, each with the answer kinds (the entries implementing registry.OfferAction) in the availability's order, their precondition the offer's being open (specification_offer_answer_actions).
- Parameters are recognised by their names. A parameter named size, an identifier, is the enum of the sizes the game's availability allows for that box (Game.AvailableSizes: availability.sizes, widened by accepted offers), in that list's order, without the box's current size; a size marked more or hidden in the catalogue is not in a box's list unless an accepted unlock_sizes added a hidden one for that box, and a more one never is (specification_availability_state); an action whose size enum would be empty is absent. Any other parameter is described by its registry type's name. resize's size, the one parameter of the current box actions, is found by its name, as the scenario loader's checks find theirs.
- The label: the action's words, kept with its registry entry (for the target's kind where the entry gives that kind its own words, install_part's "Install a part at" on a site and "Install a part in" on a box), a space, then the target's label: a box's label (Restart App server, Rebuild array of App server), a site's or a part's as api_hardware_listing_options gives it (Swap Disk d1 of App server), or an offer's title (Accept offer: …). No label holds an action's id or an underscore.
- more_locked is true when the build's action registry has a kind, other than an answer to an offer, that the game's availability does not list; in a scenario without a hardware block, an array action or a hardware action never counts, having nothing to act on, and in a game without the durability section a policy action (set_policy, backup) and the restore never count either, nor are they listed.
- A policy action, listed once with an empty target (the policy's id is the player's to name) and each parameter optional, is found by Listing.Find on any target; a resize's entry on a box with a disk gauge carries the disk in use, and each of its sizes whether its disk is too small to hold it.
- Availability is game state, initialised from the scenario and only widened by accepted offers; a scenario that no offer can widen keeps it as the file's and encodes nothing for it (specification_availability_state).
- Listing.Find(kind, target) gives the listed action, or false. The session refuses with action_unavailable an action the current listing lacks, and checks every parameter against the listed entry (an enum's value among the listed ids, a count at most its model's max_count), so the listing and the submission check never disagree.
- The alert actions are never listed: they are the engine's, always available.

## TECHNICAL INTERFACE
internal/avail/avail.go: Listing, ListedAction (with TargetKind), the target kinds TargetBox, TargetSite, TargetPart and TargetOffer, ParamChoice and Option, the List function and Listing.Find. avail imports sim, scenario, registry and money, never session or anything above it.

## EXPECTATION
- An action kind absent from availability.actions is never listed, and more_locked is then true.
- The listing is the same for a box that is up, down after a crash, or restarting after running out of memory; it lacks both actions on a box while the player's own restart or resize runs.
- A resize's size enum never holds the box's current size.
