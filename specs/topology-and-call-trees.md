# v0.5: more boxes — any map of boxes and lines, journeys as call trees

Status: draft v1 (2026-12-12, spec D415–D417). Feeds the v0.5 master
spec, which does not exist yet; its open point is O56. Settled items
are stated as fact, the rest tagged *(proposed)*.

## 1. What it is, and why first in v0.5

By the owner's ruling (D415), "more boxes" is part of v0.5 (data
durability), on the hardware layer only, as its own part of the
version and the first one built: v0.5's backups to "another box" need
a map with more than two boxes. It lifts the topology limit every
version since v0.1 has kept (exactly one server and one database, two
boxes: `internal/scenario/semantics.go` `topology()`, atoms
`rule_supported_topology`, `rule_topology_several_segments`). Load
balancers and instances stay v0.9's; modules, placement and splitting
the app stay v0.8's.

At v0.5 one box **is** one service part: a box of kind `server` (the
owner's "service A") runs one thing, as today. No new component kind:
an **API gateway** is a `server` box whose role in the journeys is to
pass requests on.

## 2. The owner's worked example

```
customers ──▶ api-gateway-1 ──▶ service-a-1 ──┐
                   │      ├───▶ service-b-1 ──┼──▶ db-main-1
                   │      └───▶ service-c-1 ──┘
                   └──────────▶ db-auth-1 ◀── service-a-1 (the auth service)
```

Six boxes: the gateway, three services (each a `server` box), a main
database connected to the three services, and an auth database
connected to the gateway and to service A.

**"If the API gateway is down, do A, B, C still show usage?"** No.
Every journey enters through the gateway, and a box that does not
serve admits nothing (`rule_down_box_fails_every_request`), so the
arrivals downstream are 0. A, B, C and both databases stay up but
idle: busy 0, memory at its base. Customers see Apdex 0 and an error
rate of 1 on every journey. The lesson: a **single point of failure**
at the entry, and everything behind it looking healthy and quiet. A
good first scenario for v0.5's part.

Caveats for later versions: work that does not enter through the
gateway (scheduled, per active customer, fed by another module) is
v0.8's; retries storming the gateway when it comes back are v0.9's.

## 3. Any map of boxes and lines

- Several servers, several databases, any lines between them, within
  limits the master spec sets *(proposed: a box count cap in the order
  of v0.3's caps, set by `make bench` against the performance budget)*.
- Boxes already carry `id` and `label` in the scenario format
  (`{id: app, kind: server, label: "App server"}`), so ids such as
  `api-gateway-1`, `db-auth-1`, `service-a-1` work as soon as the
  topology limit goes. The `-1` suffix anticipates v0.9's instances
  (`service-a-2` beside it). Such a naming convention is guidance for
  the game master, never a rule the engine or the validator enforces
  (D416); it lands in the `scenario-writing` skill at v0.5's build.
- A segment's line goes to the box its journeys enter by *(proposed:
  a segment may have lines to more than one box; each journey's root
  is one of them)*.

## 4. Journeys as call trees

Today a journey is a chain: `steps` is a flat list, step k+1 called
`calls` times per call of step k; `internal/flow/flow.go` takes a
`Path []Class` whose box indices increase, each box once; flow-model
§2's `R_tot` and `hold` are nested along the chain.

At v0.5 a journey is a **call tree**: a call may make calls to several
boxes, one after the other (the gateway calls the auth database, then
service B, which calls the main database).

- **Response time and hold generalise:** a call's response time is its
  own time at its box plus, for each child, the child's `calls` times
  the child's response time, summed: children called sequentially.
  `hold` the same. The chain is the one-child case, so every earlier
  scenario computes bit for bit as before *(proposed)*.
- **Parallel fan-out** (calls to children at once, the slowest
  counting) is not in v0.5 *(proposed)*.
- **A box may appear more than once in a tree** (the auth database
  called by the gateway and by service A), each appearance its own
  call class at that box, sharing its one FIFO queue as v0.3's classes
  do *(proposed)*.
- **Each call follows a line** of the map, and the box-to-box lines
  have no cycle, so one pass per tick in a fixed box order (callers
  before callees) computes every box once *(proposed)*.
- The rest of the flow core is already general: any number of boxes,
  one FIFO queue per box, classes shared across journeys.

How the tree is written in the scenario file, as an addition that
keeps format 1, is O56.

## 5. Failure follows the tree

A box down fails the journeys whose tree reaches it, and only those:
service B down fails only the journeys through B; the gateway down
fails all. The customer model already sees this per journey
(`journey_mix` weights), so no customer-model change is needed. v0.8's
"partial failure" item narrows accordingly to a module's failure
(D415).

## 6. What else stops assuming "the server, then the database"

To be scoped by the v0.5 master spec (each read in the code before it
is specified):

- the simulation's layout and metering order (`internal/sim/state.go`,
  `meterOrder`: "the server before the database"; `segments.go`);
- the validator's topology check and its findings;
- the map's layout (`rule_map_laid_out_from_architecture`) and the
  player view;
- hardware placement (v0.4's sites and their boxes);
- the generated catalogues (`scenario-catalog`, `player-cli`
  references);
- the performance budget per tick (quality.md) for larger maps.

## 7. Forward compatibility with v0.8

A v0.5 box-as-service reads at v0.8 as one module placed on one box
(D407's spirit: nothing built at v0.5 is thrown away). A call tree
over boxes becomes a call tree over modules, with placement resolving
each to its machine.

## 8. Cost and sequencing

v0.5 grows noticeably: the topology and the call trees are likely
comparable in size to the backups themselves. Sequenced first in
v0.5's build plan, since "another box" as a backup destination needs
it.
