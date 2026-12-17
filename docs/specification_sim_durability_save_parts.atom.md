---
id: specification_sim_durability_save_parts
status: DRAFT
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
parents:
  - [[rule_saves_resume_with_backups_in_flight]]
  - [[rule_state_encoded_only_when_present]]
priority: 2
version: 0.5
human_name: Durability: each type saves its own part
tags: [v0.5.2]
---

# Durability: each type saves its own part

## INTENT
A save keeps every backup item in flight as it did, while each durability type writes and reads only its own part of the durability section, so a type changes its saved fields without touching another type's.

## THE RULE / LOGIC
- The durability section keeps its one name, its presence condition and its place after the data section (specification_state_durability_section). Its encoder and decoder become a list of parts, each written and read by the type that owns what it holds, in the order of the section's groups, so the bytes are today's where that costs nothing; a part's bytes may move where keeping them does not, the golden replays then moving by the golden procedure.
- The parts of the six types of this chunk: policies, group 1 (each policy's fields, its last save tick and its last 32 run reports); copies, group 2; transfers, group 3 (the next sequence number), group 4 (the transfers in progress, in the visiting order) and group 9 (the month's egress used, which only transfers read, charge and reset); shipping, group 6 (a continuous policy's standing log); media, group 7 (the removable disks and the courier trips). estimates keeps no saved state: it is derived from the scenario and the game, and writes no part.
- The parts of the three types left in the coordinator's hands until later chunks, listed and not split: losses, group 5 and group 8; restore choices and restores, group 10 and the restores' in-progress state, still written by the coordinator.
- Each part's decode keeps the section's checks: a count above its cap, a value negative or not finite, a reference to a policy, data, box or copy the scenario or the section does not hold, all refused; a group with nothing in it is a zero count. The decode check on a box decoded up while encrypted, or restoring with no restore in progress, stays with the section.
- Transfers own the layout flag they raise: a transfer's start and end ask for the tick's layout through one method of the transfers type or through traffic's NeedsLayout, the chunk owner's choice, and no code outside transfers names the flag.

## TECHNICAL INTERFACE
internal/sim/durability.go (the section: presence condition and the list of parts), internal/sim/encode.go and decode.go (its place in optionalSections); each type's part in its own file: policies.go, copies.go, transfers.go, continuous.go (shipping), couriers.go or media.go (media). Called by sim's section registration.

## EXPECTATION
- A scenario with none of the presence conditions has no durability section and the bytes it had.
- A save taken with a run mid-transfer, a continuous policy behind, a disk on a courier's way or a box encrypted resumes to the same state and the same checkpoints as the uninterrupted game, for each type's part.
- Each part is written and read by one type; no type reads another's saved fields.
