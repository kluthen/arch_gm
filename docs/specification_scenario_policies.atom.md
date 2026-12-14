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
- The scenario's policies are a list, at most 16, and may be given with existing copies in the starting state. Defaults are left out of the canonical JSON.
- set_policy's target is the policy's id, and its parameters are the same fields, method among them. A creation sends create: true and is refused policy_exists (path target) on an id that already has a policy; creating one past 16 is refused too_many_policies (path target). Without create, an existing policy is changed, its settings replaced whole; a change or a delete on an id with no policy is refused invalid_params (path target). A delete is params: {delete: true} alone; delete with a setting or with create is refused invalid_params (path params.delete). Other malformed parameters are invalid_params. A deleted policy stops its runs and its copies are kept to their retention and any lock. Re-saving a policy is also what ends a revealed broken backup.
- The estimate request takes set_policy's parameters and is refused as set_policy would be for invalid ones; it takes no delete, and create in it changes nothing.

## TECHNICAL INTERFACE
internal/scenario/policies.go (the type, its decoding and stage-3 checks), types.go, decode.go, semantics.go, canonical.go; internal/content/set_policy.go (the action and its parameter specification, in internal/registry/params.go's terms); internal/content/database.go and server.go (image_gb); schema regenerated.

## EXPECTATION
- A policy saved with every field round-trips through the canonical JSON, and a defaulted field is left out.
- A seventeenth policy is refused too_many_policies, and a create on an id that has a policy policy_exists, each on path target.
- A change or delete on an id with no policy is refused invalid_params on target; a delete with a setting or with create, on params.delete.
- A policy deleted keeps its copies to their retention.
