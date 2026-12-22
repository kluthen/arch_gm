---
id: specification_sim_boxlife
status: REVIEW
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: boxlife: a box's state decided in one place
tags: [v0.5.2]
parents:
  - [[req_box_states]]
dependents: []
type: SPECIFICATION
---

# boxlife: a box's state decided in one place

## INTENT
Every change of a box's state goes through one owner that knows the guard of each transition, so a box cannot reach a state by a route the table does not allow, and what a box can run, serve and be reached for is answered in one place.

## THE RULE / LOGIC
- A boxlife package under internal/sim holds the boxlife type, which owns the recovery records (a box's encryption, and the reinstall or image restore in progress on it, with the state the box had before) and the cloud region's outage; it takes them from durability, which no longer holds them. Each is saved by boxlife, as its part of the durability section, in the order the section had.
- boxlife takes five commands, one per row of the box-state table: a change by command or fault (from any state but restoring, to down, restarting or resizing; ends a boot; empties the box's queues; does not check that it can run); a completion (from down, a crash's auto-recovery, from restarting or resizing, when due, to up; ends a boot; does not empty the queues; checks that the box can run, else it takes the first row to down); the start of a recovery (from any state but restoring, to restoring; empties the queues; does not end a boot); the end of a recovery (from restoring, to down or the state before; empties the queues; for up, checks that the box can run, else down); the end of a data restore (from restoring to up; does not empty the queues; does not check that it can run). Each command gives the box a new generation, so a completion scheduled before it is dropped.
- A command from a state its row does not allow panics. The guard is new on the rows that had none, behind refusals that already prevent the case; the last row's two exceptions are today's behaviour, kept.
- boxlife answers the questions: whether a box runs (an encrypted box does not, and that is read before a box with no site always runs), whether it serves, whether it serves in the flow, whether every one of its callers reaches it, whether a cloud region's outage blocks it, its box side of whether it has power, and whether it is encrypted and whether the player reaches it (PlayerReaches: not while a cloud region's outage cuts it off, then the site's say). boxlife answers the site's Reacher with it, which the site asks once a minute.
- boxlife calls the boxes, the site and the disks downward in the order today's change uses: the hardware's end of boot (the site's AwaitBoot), the box, its disk's queue (the disks' DropIO). It also asks the site whether the player reaches a box (the site's PlayerReaches). Nothing below calls boxlife; what the hardware has to say it returns as facts, and the coordinator hands them on, boxlife receiving those that concern a box: a box's equipment changed (Settle, which returns a fact of its own when a restoring box changed, for durability to judge, or when the player's swap booted the box, for the site to mark), power back and a reinstall's end.
- The ownership table marks boxlife split, with its files.

## TECHNICAL INTERFACE
internal/sim/boxlife/boxlife.go: the boxlife type, held in the field boxlife of the embedded durability struct (reached as g.boxlife); its five commands Change, Complete, StartRecovery, EndRecovery and EndDataRestore; the facts it receives Settle, PowerBack and ReinstallEnded; its questions Runs, Serves, FlowServes, ReachedByCallers, RegionBlocks, HasPower (the box side), Encrypted and PlayerReaches (the site's Reacher); and the recovery records. internal/sim/boxes.go, durability.go, site_joins.go, facts.go and tick.go, internal/sim/durability/recovery.go, restore.go and losses.go, and the encode and decode of the two parts it owns call it; it calls the disks (internal/sim/disks, DropIO) and the site hardware (internal/sim/site, AwaitBoot and PlayerReaches). sim's boxlife.go keeps the names sim gives its constants and its settled result.

## EXPECTATION
- Each row of the table is tested with its guard: a command from a disallowed state panics.
- A box's change, a restore's start and its end happen in the order they did before, and the order tests pass unchanged; the golden replays move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- A saved game in the middle of a recovery or a region outage resumes to the same run.
- The ownership check passes with boxlife marked split.
