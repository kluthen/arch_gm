---
id: specification_sim_durability_seam
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: Durability front: the test seam
tags: [v0.5.2]
parents:
  - [[req_data_durability]]
dependents: []
---

# Durability front: the test seam

## INTENT
The tests reach durability's states and force its effects through one seam, so the front stays small enough to read and a change to what a test may touch is made in one place.

## THE RULE / LOGIC
- The front declares no test accessor and no force. One method, Front.Seam(), returns the seam, a type of its own (Seam), and every accessor and force the tests used on the front is a method of the seam: the ten accessors (policies, copies, estimates, transfers, media, shipping, the restore choices, restores, losses, recovery; each returning what it returned, among them the transfers', restores' and losses' own seams) and the two forces, one starting a run of a policy on the tick and one having the disks recompute the stored totals from the holders.
- The seam holds the front and nothing else: no state of its own, no pointer to the site, the boxes or the disks, so a later change of what durability reads below it never reaches the seam. A test calls Seam().X() where it called X on the front, and nothing else in a test changes.
- The seam is a test seam: each force is a plain write that only test files call, and the guard that no game code calls a Force still holds.
- Front keeps at most 29 declared methods: 40 less the twelve moved, plus Seam.

## TECHNICAL INTERFACE
internal/sim/durability/front_seam.go (Front.Seam and the Seam type), restore_seam.go, transfers_seam.go and the other types' seam files; the tests' calls in internal/sim (continuous, estimate, transfers, losses, durability, order_flow, order_durability, recovery, durability_view and restore tests) and internal/sim/durability/restore_seam_test.go; the guard TestNoGameCodeCallsAForce.

## EXPECTATION
- Front declares no accessor or force; front_seam.go holds Seam and its type.
- Every test's call of an accessor or a force goes through Seam() and expects what it expected.
- TestNoGameCodeCallsAForce passes.
