---
id: specification_scenario_policies
status: DRAFT
tags: [v0.5,architecture,scenario-format,durability]
human_name: The policy as the scenario and set_policy write it
layer: ARCHITECTURE
parents:
  - [[rule_backup_policy]]
  - [[rule_backup_throttle]]
  - [[rule_dump_or_image_method]]
  - [[rule_policy_kinds]]
  - [[rule_policy_targets]]
  - [[rule_retention_and_lock]]
  - [[rule_set_policy_action]]
dependents: []
type: SPECIFICATION
version: 0.5
priority: 2
---

# The policy as the scenario and set_policy write it

## INTENT
A policy has one format in the scenario's starting state, in set_policy's parameters and in the estimate request, so a policy the author wrote and one the player writes are the same thing.

## THE RULE / LOGIC
- A policy has: id (the policy's identity; in set_policy it is the target); what (a data.<id>, a box's image.<box>, or copies.<policy>); kind (full, incremental or continuous; an image is always full); method for a database's data (image or dump, default image); full_every (incremental: a full copy every so many days); every (full and incremental, from 1 hour to 7 days); at (a UTC time); where (one to three targets: an object storage box, another database box, the source's own box, or removable.<box>); retention; optional object_lock (object storage targets only); optional throttle_mb_s (default the source disk's mb_s); optional test_every and test_into (a restore test of the latest copy, into that box); optional carry_to (a site id; removable targets only). A box of a server or database kind has image_gb, its image's size, 20 GB by default.
- The scenario's policies are a list, at most 16, and may be given with existing copies in the starting state: a policy's copies are a list of {at, target, gb}, at most 400 a policy, at before the game's start and within the retention, target one of the policy's targets, gb optional (the protected thing's size at the start); each is a full copy and a chain of its own, numbered negatively. Defaults are left out of the canonical JSON.
- The settings that go together, refused alike in the file and in set_policy: an image or copies.<policy> is full; a continuous policy needs a full or incremental policy on the same data, takes no every, and has one target (the single target is not yet enforced: a continuous policy with more than one target is not yet refused); full_every only with incremental; dump only of a data; object_lock needs an object storage target; carry_to needs a removable target; test_into is a box of the source's kind, not the source.
- Retention is kept on each copy as its expiry, set when the copy is made. Changing a policy recomputes its copies' expiry under the new retention, so a shorter retention removes older copies sooner (a locked copy excepted); deleting a policy keeps its copies' expiry as it was.
- set_policy's target is the policy's id, and its parameters are the same fields, method among them. A creation sends create: true and is refused policy_exists (path target) on an id that already has a policy; creating one past 16 is refused too_many_policies (path target). Without create, an existing policy is changed, its settings replaced whole; a change or a delete on an id with no policy is refused invalid_params (path target). A delete is params: {delete: true} alone; delete with a setting or with create is refused invalid_params (path params.delete). Other malformed parameters are invalid_params. A changed or deleted policy stops its run in progress, a changed one reporting it stopped; a deleted policy's copies are kept to their retention and any lock, and a changed policy keeps its run reports. Re-saving a policy is also what ends a revealed broken backup.
- The estimate request takes set_policy's parameters and is refused as set_policy would be for invalid ones; it takes no delete, and create in it changes nothing.

## TECHNICAL INTERFACE
internal/scenario/policies.go (the type, its decoding and stage-3 checks), types.go, decode.go, semantics.go, canonical.go; internal/content/set_policy.go (the action and its parameter specification, in internal/registry/params.go's terms); internal/content/database.go and server.go (image_gb); schema regenerated.

## EXPECTATION
- A policy saved with every field round-trips through the canonical JSON, and a defaulted field is left out.
- A seventeenth policy is refused too_many_policies, and a create on an id that has a policy policy_exists, each on path target.
- A change or delete on an id with no policy is refused invalid_params on target; a delete with a setting or with create, on params.delete.
- A policy deleted keeps its copies to their retention.
- A policy changed to a shorter retention loses its older unlocked copies at once.
- A starting copy with an at after the game's start, or a target the policy does not name, is refused.
