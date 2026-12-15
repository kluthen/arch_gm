# Growth: what the engine's structure absorbs

Status: draft v1 (2026-12-15), seeded by v0.5.2's
[design](versions/v0.5.2/design.md) §8 and §10, on the owner's ruling
(D582). It says, for the structure v0.5.2 builds, which kinds of new
system join as a local change and which have to open an existing
package. It is read when a version is scoped, and corrected when a
version finds it wrong. Settled items are stated as fact; tentative
ones are tagged (proposed).

## 1. A new system that fits without opening another

A system fits when everything it adds is load, storage, cost, notices,
figures or state of its own. It:

| It needs to | It uses | Existing package changed |
|---|---|---|
| own its state | its own package under `internal/sim/`, with its types and tests | none |
| load the network and the boxes | `traffic`'s handles: `Add` for its call trees, `Ask` and `Result` each tick | none (its group of trees comes after the existing ones, segments, pushes, workloads, transfers: (proposed), see §4) |
| take up disk space | implements `disks.Holder` | none |
| know whether a box serves | `boxlife`, by concrete pointer | none |
| charge money, send a notice | `books`, `notice` | none |
| show a figure and alert on it | implements `monitoring.Source` | none |
| be saved | its own encode and decode, as one part, appended last | none |
| let the player act on it | an action in `content`, through a registry port of its own | `registry`: one new port |

It is handed at build its block of the scenario and pointers to the
subsystems it uses (never the game). It enters the tick at the phases it
needs: the flow phase ("ask" after the existing sources, "take results"
after theirs), the minute.

Existing files that change, all lists or wiring: in `sim`, the build
(one field, one constructor), the tick's calls, the save's list of parts
(one part, last), the adapter for its port; `internal/deps_test.go`'s
list and the ownership table; outside the engine, `scenario` for its
block, `content` for its action, `view` for what the screen shows.

The worked example in the design: log collection (boxes send logs to a
collector box that stores them for some days, charged per GB, dropping
logs with a notice when full) touches no existing subsystem.

## 2. What does not fit: a new reason for a box not to run

A system that adds a **new reason for a box not to run or serve** (an
expired certificate, say) must add that reason to `boxlife`, because
deciding that is `boxlife`'s one job. One known place is preferred over
a mechanism that lets any system veto a box: no system needs one today.
When a second such reason arrives, that choice is reconsidered.

By the same logic (proposed, not yet tested by a version):

- a new **kind of fact** from the site (a new kind of equipment change)
  adds a row to the coordinator's fixed table of facts;
- a new **transition of a box's state** adds a row to `boxlife`'s table
  of transitions.

## 3. The roadmap's next versions

| Version | What the structure gives it |
|---|---|
| v0.6 monitoring | a monitoring option is a `monitoring.Source` |
| v0.6.1 the tick cost | `traffic` is the only writer of the flow's input; layout, marks and per-tick filling are separate steps, each skippable when nothing it depends on changed; `site`'s and `boxlife`'s revision numbers are that signal |
| v0.7.1 moving boxes | a move is one command of `site` that reports facts like any other: the box settled, reach recomputed, the plan laid out again at its one place; nothing else stores where a box is |
| v0.7.2 expandability | a new hardware kind meets one package and one registry port of a few methods, not the whole game; it can fail or replace a part and cannot reach a copy or an account |
| v0.8 the service's architecture | `traffic` already holds call trees apart from boxes, and `boxes`, `site`, `disks` and `boxlife` are the machine; placement becomes the map between the two, used where a tree is laid out |

## 4. Open points

- Where a new source's group of call trees sits in `traffic`'s fixed
  order, and whether adding a group changes `traffic` (a list there) or
  only the new package: the design fixes today's four groups and walks a
  new system through as "no existing package changed". Settled when the
  first new source joins; the order matters because the flow's classes
  are summed in group order.
