# v0.6 phase 1: the map

Status: the architect's map, 2026-12-23, on `main` at 4ee5aff7. It covers
only what [design.md](design.md) rests on; the wider review is
[pre-spec-review/architecture.md](pre-spec-review/architecture.md) (A1–A19).
Written in one go with the design, on the owner's instruction: the one stop
is at the design's end. `sim/` stands for `internal/sim/`.

## What it found

1. **No rule contradicts the rulings**, and v0.6 fits as ruled. The
   package `monitoring` is clean: it imports no other system, and no
   dependency runs in a circle.
2. **What the player may see is decided in seven places**, and three of
   them really decide. Rules are judged without asking whether the figure
   is still theirs.
3. **The figures to sell are not in the saved game.** Per box, only busy
   share and memory are added up over the minute.
4. **New: the history file is nearly full.** It is refused above 64 MiB,
   about 194 figures; the largest test scenario has 183 today. Past the
   limit the game still loads, but by replaying it from the start.
5. **New: backup storage has no line on the map.** "Connected" read as
   "joined by lines" leaves it unwatched, in `api-gateway` as elsewhere.

**Measured** below means run or counted; **read** means seen in the code.

## 1. Who does what today

| Part | Its job | State it owns | Who else touches it |
|---|---|---|---|
| `sim/monitoring` (about 680 lines) | the list of figures; conditions; the rules and their state | rules, alert states, "a minute has run" | written by `Game` only, through commands; read through its `View` |
| `sim/monitoring_sources.go`, `sim/observables.go` (379 and 340 lines) | seven adapters from a figure to the system that knows it; the list, built once | none | none |
| `sim/boxes` (the fleet) | the boxes; **also** the box sensors, their readings, the busy and memory minute sums | save section 3 (readings), section 5 (sums) | the sums are fed by `Game.meterBox` and `Game.addMinute` |
| `sim/traffic` | every request on the network, per tick | the plan; the last tick's results, outside the saved state | read by five systems and the author's figures |
| `session` (`history.go`) | 14 days of one reading a minute, per figure the player holds or may hold | the ring, written in the snapshot | the snapshot refuses a different list |
| `live` | pacing; **also** which alerts hold the speed | acknowledgements accepted during the tick | reads "some alert fired" from the engine |
| `web/` | screens; **also** sorts figures by the shape of their names, in 7 places | none | A14 |

Calls into `monitoring` from the coordinator: 14 (counted), all commands or
save steps. Its only call out is to a source, one interface (`Source`).

## 2. The dependency graph

`monitoring` → `calendar`, `money`, `clock`, `codec` (the test
`internal/deps_test.go` holds this). `sim` builds the adapters, so no
system knows `monitoring` and it knows none. **No cycle to break.**

Three responsibilities sit in the wrong place:

| What | Where it is | Kind |
|---|---|---|
| whether a box counts as up for its minute sums (`meterBox`, A15) | the coordinator | a helper in the wrong place |
| which alerts hold the speed (`holding()`, A11) | the live server | a rule above the engine |
| hiding a figure the player cannot reach | three of the seven adapters | one rule, copied |

## 3. Who reads a figure for the player

Counted in the code outside tests: the public `Game.Value`, `view` (box
metrics, `cpu` and `mem` by name), `session` (observe, history,
conditions), `avail`, and `monitoring` itself (judging a rule,
acknowledging, deleting). Only the history, the observation list and the
check of a new rule ask whether the figure is the player's. The validator
and the scenario's conditional events read the omniscient value, and must
go on doing so.

## 4. What is added up over a minute

| Figure | Today |
|---|---|
| box: busy share, memory | summed, saved |
| journey: requests, errors, Apdex | summed, saved |
| box: requests, errors, response time | last tick only, not saved |
| box: disk busy share | last tick only, not saved, not capped at 100 % |
| response time of a journey | last tick only, not saved |
| slow requests **per box** | **does not exist**: the flow knows slow and very slow only for a whole journey |

The last line matters to O99: a "warning" logged by a box cannot be read
from the flow today.

## 5. Orders to keep

| Order | Where it shows | Pinned by a test? |
|---|---|---|
| Groups of requests in `traffic`: journeys, pushes, workloads, transfers | the last digits of sums, so the saved state | **Yes** for these four. **No** for a fifth: with a tool installed, putting its group before the transfers instead of last changed the saved state after 3 days, and the golden, order, layout, section and transfer tests still passed (measured) |
| A box's minute sums: the server before the database | same | yes (goldens) |
| Optional save parts, in list order, a new one last | the saved bytes | yes (goldens) |
| Rules judged after the minute closes | when an alert fires | yes (goldens) |
| Checking the rules after every part is read | whether a snapshot loads | yes, for rules on figures that never go away |

## 6. Cost and size

Measured in the scratch copy, 12 cores, other work running (load about 4
to 5), so compare within a line only.

| Scenario | Cost per tick today | Budget |
|---|---|---|
| `first-server` | 0.38–0.43 µs | 2 µs |
| `api-gateway` | 1.77–1.90 µs | 10 µs |
| caps (64 boxes, the largest allowed) | 84 µs; 139 µs in one run on a busier machine | 100 µs |

No interface call is allowed per tick on the flow's path. Figures are read
once a minute, where an interface is harmless.

History: 17 bytes per reading in the snapshot, 24 in memory. The caps
scenario with 14 full days: 183 figures, 60.1 MiB, read in 75 ms. With four
more figures on each of its 64 boxes: 439 figures, 143.8 MiB, **written
without complaint, then refused at load**. In memory that is about 212 MB
(computed), above the 200 MB budget for a whole game.

## 7. "Connected" on today's maps

Boxes joined by the map's lines, following any path (measured; three
hardware scenarios not read by the probe):

| Scenario | Boxes | Groups | Left alone | Most direct neighbours |
|---|---|---|---|---|
| `first-server`, `launch-week`, `big-deal`, `two-time-zones` | 2 | 1 | none | 1 |
| `api-gateway` | 7 | 2 | `backups-1` | 4 |
| caps | 64 | 8 | its 7 backup boxes | 40 |

## 8. Tests on private state

Two test files reach `monitoring` through `Game` (8 uses); outside changes go
through its two `Force…` helpers. Small: no obstacle.

## 9. Records that are wrong

- `specs/visibility-and-availability.md:87-91`: monitoring as "new
  sensors", "the view code does not change" (A1, A5).
- `specs/extension-points.md:26`: latency "from the minute integrals"
  (A3).
- `specs/architecture.md:949`: "a source answers no data where the player
  cannot reach the figure", true of three sources in seven (A2).
- The snapshot's 64 MiB is checked when read and not when written, so
  going past it is silent. No game reaches it today.

## 10. Questions for the design

1. Where is it decided, once, what the player may see?
2. Who owns bought monitoring, and who adds up what it measures?
3. How does a figure come and go without breaking rules, history, snapshot?
4. How does a tool load its box without moving any existing game?
5. Who says which alert holds the speed?
6. How is a figure named and described so that no screen reads its name?
7. How many figures can a game afford?
