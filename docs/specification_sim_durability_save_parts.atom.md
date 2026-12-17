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
- The durability section keeps its one name, its presence condition and its place after the data section (specification_state_durability_section). Its encoder and decoder are a list of parts, durabilityParts, each an encode and a decode function written and read by the type that owns what it holds, in the section's byte order (each part named with its owner and its group), so the bytes are today's; a part's bytes may move where keeping them does not, the golden replays then moving by the golden procedure. The section's decode runs the parts in that order, stops at the first that refuses the save, then derives what the parts do not hold: the transfers' trees in the flow's plan and the stored totals.
- The parts of the six types of this chunk: policies, group 1 (each policy's fields, its last save tick and its last 32 run reports); copies, group 2; transfers, group 3 (the next sequence number) and group 9 (the month's egress used, which only transfers read, charge and reset), both methods of the transfer book (transferBook), and group 4 (the transfers in progress, in the visiting order); shipping, group 6 (a continuous policy's standing log); media, group 7 (the removable disks and the courier trips). estimates keeps no saved state: it is derived from the scenario and the game, and writes no part.
- The parts of the three types left in the coordinator's hands until later chunks, listed and not split: losses, group 5 and group 8; restore choices and restores, group 10 and the restores' in-progress state, still written by the coordinator.
- Two parts are the boxlife package's, written and read by it: the region's outage and the recovery records, the first after the losses' group 8 and the second last.
- Each part's decode keeps the section's checks: a count above its cap, a value negative or not finite, a reference to a policy, data, box or copy the scenario or the section does not hold, all refused; a group with nothing in it is a zero count. The decode check on a box decoded up while encrypted, or restoring with no restore in progress, stays with the section.
- The transfer book owns the layout flag a transfer raises at its start and its end: the flag is the book's relayout field, read and cleared by takeRelayout and read without clearing by layoutPending; the coordinator asks for the tick's layout through takeRelayout and traffic's NeedsLayout, and no code outside the book names the field.

## TECHNICAL INTERFACE
internal/sim/durability.go (the section's registration, its presence condition and its calls into the front), internal/sim/durability/parts.go (durabilityParts and the loops that run them, EncodeParts and DecodeParts) and internal/sim/durability/presence.go (the presence condition), internal/sim/encode.go and decode.go (its place in optionalSections); each type's part in its own file under internal/sim/durability/: policies.go (policies), copies.go (copies), transfers.go (the transfer book's group 3 and group 9 and its layout flag), transfer_codec.go (the transfers in progress, group 4), continuous.go (shipping) and couriers.go (media, whose records and reads are in media.go). Called by sim's section registration.

## EXPECTATION
- A scenario with none of the presence conditions has no durability section and the bytes it had.
- A save taken with a run mid-transfer, a continuous policy behind, a disk on a courier's way or a box encrypted resumes to the same state and the same checkpoints as the uninterrupted game, for each type's part.
- Each part is written and read by one type; no type reads another's saved fields.
