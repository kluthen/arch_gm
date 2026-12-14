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
- set_policy's target is the policy's id, and its parameters are the same fields, method among them. A new id creates the policy; an existing id replaces its settings whole. A delete is params: {delete: true} alone, refused invalid_params when it carries any setting or names an unknown id. policy_exists (creating a policy whose id is taken) and too_many_policies (creating one past 16) are each refused on path target; other malformed parameters are invalid_params. A deleted policy stops its runs and its copies are kept to their retention and any lock. Re-saving a policy is also what ends a revealed broken backup.
- The estimate request takes set_policy's parameters and is refused as set_policy would be for invalid ones.

## TECHNICAL INTERFACE
internal/scenario/policies.go (the type, its decoding and stage-3 checks), types.go, decode.go, semantics.go, canonical.go; internal/content/set_policy.go (the action and its parameter specification, in internal/registry/params.go's terms); internal/content/database.go and server.go (image_gb); schema regenerated.

## EXPECTATION
- A policy saved with every field round-trips through the canonical JSON, and a defaulted field is left out.
- A seventeenth policy is refused too_many_policies and a repeated id policy_exists, each on path target.
- A delete carrying a setting, or naming an unknown id, is refused invalid_params.
- A policy deleted keeps its copies to their retention.
