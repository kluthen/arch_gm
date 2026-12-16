---
id: specification_state_data_section
status: REVIEW
type: SPECIFICATION
version: 0.5
priority: 2
human_name: The data section of the state
dependents: []
layer: ARCHITECTURE
tags: [v0.5
parents:
  - [[rule_cloud_storage_billing]]
  - [[rule_data_and_box_are_separate]]
  - [[rule_disk_full_rejects_writes]]
  - [[rule_state_encoded_only_when_present]]
---

# The data section of the state

## INTENT
A save keeps each data's size and the writes of the minute under way, and the month's stored size of cloud object storage, so growth, a full disk and the storage bill replay across a save.

## THE RULE / LOGIC
- An optional section named data, registered right after the I/O backlog section; the durability section of the later chunks follows it. Present when a box declares data or an object storage box exists; decided from the scenario alone.
- It holds, as float64s: first, for each data in the order of the boxes that declare them, its size in GB and its writes summed in the current minute (KB); then, for each cloud object storage box in scenario order, the month's stored GB-days so far.
- The sizes are the minute's own: the data is capped at its disk's capacity at the minute's end, and a write class at a box whose data has reached capacity is rejected from the next tick, derived from the size and the capacity, not stored.
- The counts are fixed by the scenario, so nothing is prefixed. Decoding refuses a value negative or not finite.

## TECHNICAL INTERFACE
internal/sim/disks/codec.go (EncodeData, DecodeData and AnyData, the data part's encoder, decoder and presence condition), internal/sim/disks/disks.go (growth at the minute's end, GrowData), internal/sim/disk.go (the section's registration); internal/ledger/storage.go (the month's GB-days read for the booking on the 1st); internal/sim/encode.go and decode.go (its place in optionalSections).

## EXPECTATION
- A scenario with no data and no object storage has no data section and the bytes it had.
- A database saved mid-minute restores with its writes so far and grows by the same amount at the minute's end.
- Object storage's month saved before the 1st and restored books the same storage line on the 1st.
