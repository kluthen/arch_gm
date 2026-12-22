---
id: specification_sim_site_facts
status: DRAFT
layer: ARCHITECTURE
human_name: site facts - the hardware reports what happened
dependents:
  - [[specification_sim_fact_routing]]
type: SPECIFICATION
version: 0.5
priority: 2
tags: [v0.5.2]
parents:
  - [[req_parts_and_failures]]
---

# site facts - the hardware reports what happened

## INTENT
A change of the equipment finishes before anything is told about it, so the hardware never calls what is above it in the middle of changing a part, a restore is never aborted while the hardware's own state is half updated, and durability never reads hardware state in that moment.

## THE RULE / LOGIC
- Each command of the site hardware changes the equipment and records facts, in the order they happened, in one slice that is reused: a quiet tick allocates nothing. The site hardware calls nothing above it; its fourteen ports are gone.
- A fact is a small value with a kind and the indices it concerns. The kinds: a box's equipment changed (with whether the player's own swap made it boot); power is back for a box; an array's data is lost; a reinstall has ended; a notice; the player arrived, carrying the actions waiting for it; a part failure to record for the validator. Seven kinds are recorded, held by the site package (FactBoxChanged, FactPowerBack, FactDataLost, FactReinstallEnded, FactNotice, FactArrived, FactFailure); boxlife, when it receives a fact, returns a result of its own type, settled (nothing, a restoring box changed, or the swap booted the box), which the coordinator hands on by its own table. No kind stands for the entry an action resolves to: the arrival carries the waiting actions, the coordinator applies each through the player's entry for its kind, and a delivery that installs a line calls the site's installPart inside the site.
- After a command, the coordinator takes the facts in order and hands each on (specification_sim_fact_routing); when all are handed on, the site replans once (Replan): its reach flags, then its next instant.
- What the ports answered is decided elsewhere: whether a box runs and whether it is encrypted by boxlife when it receives the fact; whether an action came from the player's own swap inside the site; the part ids from the ids the scenario uses given at build; a console answer and an action's failure checked before the site is called, the site returning its own reason; reach, by the site's own Reacher answered by boxlife.
- Facts are values, not callbacks: the same commands in the same state record the same facts in the same order.

## TECHNICAL INTERFACE
internal/sim/site/facts.go (the fact type and its kinds, the reused slice); internal/sim/site/facts.go (Facts on Hardware) and front.go (Replan on Hardware), parts.go, arrays.go, power.go, rebuild.go, reach.go, tickets.go, orders.go, location.go, shop.go (the commands recording facts); internal/sim/facts.go (the coordinator's table of what each fact goes to and the table of what boxlife returns); internal/sim/boxlife/boxlife.go answers site.Reacher; internal/sim/tick.go calls the coordinator's routing after a command.

## EXPECTATION
- The site hardware imports and calls nothing above it; hwPorts does not exist.
- The order tests and the golden replays pass unchanged.
- A quiet tick with the hardware allocates nothing for facts.
- A part failure, a power cut and back, a swap, a reinstall's end and a rebuild each give their facts in a fixed order; an array lost, by a part's failure or a rebuild's unreadable sector, records the box's equipment changed, then the array's data lost.
