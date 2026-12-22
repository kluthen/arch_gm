# Sites and hardware (v0.4)

Status: draft v1 (2026-12-10), written on branch `v0.4-prep` from the
owner's rulings of 2026-12-10 (spec D260–D267) and the calls taken in
the owner's stead (D268–D288). Feeds the v0.4 master spec §5–§9; the
master spec is authoritative. The hardware catalogue (the part models'
data, where it lives, how a game master adds to it) is
[hardware-catalogue.md](hardware-catalogue.md).

Grounded on the engine as built at v0.3 (read 2026-12-10): box states
`up/down/restarting/resizing` (`internal/registry/engine.go`), the
flow seeing only whether each box serves (`internal/flow/flow.go`),
completions re-derived each tick from box state (`internal/sim/queue.go`),
state sections encoded only when present (`internal/sim/encode.go`),
streams keyed by name (`internal/rng`), hosting metered per second for
every box in every state (`internal/ledger`). No notion of site,
location, travel or business hours exists yet.

## 1. What v0.4 teaches

- **Hardware fails, and you are the remote hands.** A disk, a power
  supply, the switch, the internet line or the UPS fails on a seeded
  draw that rises with age. Somebody has to go there with a part.
- **Redundancy buys time, not immunity.** A mirrored disk keeps the
  server up, but nobody notices the array is degraded without
  something watching it; the rebuild is a window of risk.
- **Repair time is the real cost:** travel, the part (a spare on the
  shelf, a support contract's next business day, an order's lead
  time), the rebuild.
- **The landlord's network is not yours** (shared premises): when it
  fails you open a ticket and wait.
- **The power goes out;** a UPS covers short cuts, and its battery
  ages too.

What v0.4 leaves for later (owner's ruling D260): air conditioning and
heat, correlated disk failures, theft and fire, RAM and RAID
controllers, colocation and the other sites (v0.11); and, by D278, the
shared premises' carrier-grade NAT, static IP, contended bandwidth and
blocklisted shared IP.

## 2. Sites

A **site** is where hardware physically stands. v0.4 has two kinds of
site (a registry, so later versions add kinds):

| Kind | Network | Who repairs the network |
|---|---|---|
| `office` | the player's own switch(es) and internet line(s) | the player (swap) and the ISP (ticket) |
| `shared` | shared premises (incubator, coworking): the landlord's switch and line | the landlord, through a ticket only |

**A box with no site is hosted by a provider,** exactly as in v0.1–v0.3:
billed by its size's monthly price, no parts, no hardware failure. The
engine core assumes nothing else: "billed in every state" is the cloud
rate card's rule, not every box's (extension points).

**A box on a site is owned hardware:** its `size` still gives its
capacity (vCPUs, memory, disk) for the flow model, but it is not billed
hosting; it cannot be resized in v0.4 (a bigger machine is new
hardware, later). A size used only by site boxes should carry price 0
(a warning otherwise).

Site traits, set by the game master per site:

| Trait | Meaning | Default |
|---|---|---|
| `kind` | `office` or `shared` | required |
| `label` | shown name | required |
| `utc_offset` | the site's local time | required |
| `business_hours` | `{from, to}` local, Monday–Friday | 09:00–18:00 |
| `travel` | `{time, cost}`: how long the player takes to get there, from wherever they are, and what the trip costs | required |
| `remote_hands` | an on-site technician who acts for the player: absent, or `{cost}` per intervention | absent |
| `contractor` | a break-fix contractor the player may hire: absent, or `{cost}` per intervention | absent |
| `landlord` | `shared` only: `{label, repair}`, the landlord as a supplier and its repair clock (§8) | the site's label + "'s landlord", 9 business hours |
| `parts` | the site's own gear: switches, internet lines, a UPS | none |
| `spares` | spare parts on the shelf, by model | none |
| `sensors` | the hardware sensors watching the site: `[hardware_health]` (spec D366) | none |

One travel time per site, from anywhere, is the v0.4 simplification
(D263): the GM sets distance through it. A matrix between sites is a
later addition, not a format change.

## 3. Parts, the asset inventory, and what each part does

The **hardware catalogue** (GM-owned) lists part **models**; the
**asset inventory** (the player's) is the parts actually installed, per
site. A part is an instance: an id, a model, where it is installed, an
install date and an expected retirement date (install date plus the
model's service life).

**Part kinds** are engine registry entries (each kind has an effect the
engine implements); **models** are data (hardware-catalogue.md). v0.4's
kinds:

| Kind | Installed in | Failure effect | Redundancy |
|---|---|---|---|
| `disk` | a box's array | see arrays below | the array level |
| `psu` | a box (1 or 2) | the box is down when every PSU has failed | a second PSU |
| `switch` | a site (0–2) | every box at the site is unreachable when every switch has failed | a second switch |
| `isp_line` | a site (0–2) | the site is offline (unreachable from outside) when every line has failed | a second line, from another ISP |
| `ups` | a site (0–1) | none at once; the next power cut is not covered | — |

A fifth kind of model, `support_contract`, is a service, not a part:
a box covered by one has its failed parts replaced by the vendor on a
ticket (§6).

**Arrays.** A box's disks form one array, with a level from the
`array levels` registry:

| Level | Disks | Tolerates | Rebuild reads |
|---|---|---|---|
| `single` | 1 | 0 failures | — |
| `raid1` | 2–4 | n − 1 failures | one disk |
| `raid5` | 3–8 | 1 failure | n − 1 disks |

Array states: `ok`; `degraded` (some members failed, within tolerance:
the box serves as before; no performance penalty in v0.4); `rebuilding`;
`lost` (failures beyond tolerance, or a rebuild hit by an unreadable
sector, §5): the box is down. **A lost array is an outage only in v0.4**
(owner's ruling D261): no data-loss cost; v0.5 prices it with backups.

Later kinds (memory, RAID controller, the machine itself, air
conditioning) and levels (`raid6`, `raid10`) are new registry entries.

## 4. Failures

**Background failures.** Each installed part draws its failure instant
once, when it is installed (at the game's start for the parts present
then, or when installed or swapped in during play):

- Its stream is `part:<part id>:<generation>`; the generation counts
  the replacements of that slot, so a swap never reshuffles another
  part's draws.
- One uniform `u` gives `E = −ln(1 − u)`, as the background timing
  already draws. The engine walks the model's failure curve (the
  annualised failure rate, AFR, by age band, for the scenario's preset)
  from the part's current age: each band's hazard is
  `h = −ln(1 − AFR) / year`, and the failure lands where the
  accumulated hazard reaches `E`. A failure past the game's end is
  never reached.
- The instant is kept in the part's state; each tick compares the
  clock with the earliest pending hardware instant only (one
  comparison).
- Nothing in v0.4 changes a hazard during play (no heat), so nothing
  redraws. **Every repair starts a new generation with a new draw:** a
  swap, an install, and every resolved ticket that fixes something
  (a replaced part at age 0; a restored line or landlord device from
  its current age). An internet line's curve is in outages a year
  (`per_year`), used directly as the hazard.
- Within a tick, hardware instants are completions; their order is in
  the master spec (§8.2).

**The preset** (owner's ruling D262): every model carries a curve for
each preset, `modern` (Backblaze 2025, the default) and `harsh` (the
2007 field studies); the scenario picks one for the whole game.

**Scripted failures.** Event kind `part_failure` (target: a part id)
fails that part at its timing (fixed, windowed, background,
conditional), with `expect` felt or unnoticed like any event. It is in
addition to the background draw; a part already failed is unaffected
(fired without effect).

## 5. Rebuilding an array

- After a failed member is swapped, the array stays degraded until the
  player starts a **rebuild** (`rebuild_array`). It can be started
  remotely: it needs the box reachable from the player (§7) or someone
  on site.
- Duration: the disk model's capacity ÷ its rebuild rate.
- At its start, one draw on `rebuild:<box>:<n>` decides whether an
  **unrecoverable read error** (URE) hits: `p = 1 − exp(−bits · 10^−k)`,
  `bits` the bits read (raid1: one member; raid5: n − 1 members), `k`
  the disk model's URE class (14 or 15). A hit loses the array at the
  rebuild's end. Any other member failing during the rebuild beyond the
  tolerance loses it at once (that comes from the members' own draws;
  no correlated-failure mechanic in v0.4) and halts the rebuild: on
  that tick `rebuild_failed` (`member_failed`) is sent, after any
  `data_lost`, wherever the site. A disk the rebuild copies onto (a
  replaced member, not yet in sync) failing without losing the array
  halts it on that tick too, wherever the site: `rebuild_failed`
  (`replacement_failed`), no `data_lost`; the array stays degraded, the
  box serves on, and the player swaps the disk and rebuilds again. With
  two replacements copied onto at once (3- and 4-disk raid1), either
  one's failure halts the whole rebuild (proposed: O94).
  A member in sync failing within the tolerance leaves the rebuild
  running (proposed: O94).
- **A lost array** needs every failed member swapped, then
  `rebuild_array` reinstalls the box: the box's `reinstall_time`
  (default 4 h), then its boot time. (v0.5 turns this into a restore
  from backup.)

## 6. Power cuts and network outages

**Event kind `power_cut`** (target: a site; `duration` fixed, or
`{from, to}` drawn uniformly per occurrence on `power:<event id>:<n>`).
A background timing gives a rate of cuts (the research's about one a
year, two hours on average).

- Everything at an office runs through its UPS, if it has one: boxes,
  switches, internet lines. On shared premises the player's UPS covers
  the player's boxes only; the landlord's gear is off for the whole
  cut.
- No UPS, or a failed UPS: everything at the site is off from the cut's
  start. A working UPS: on battery for its model's runtime; off at
  `start + runtime` if the cut lasts longer.
- When power returns: switches and lines are back at once; each box
  boots (`restarting`, its boot time). A box with a failed part goes
  back down once booted.

**Event kind `network_outage`** (target: a site; `duration`): the site
is offline for the duration (its line works but the ISP's, or the
landlord's, network does not): the landlord's unannounced router
reboot, an ISP incident.

## 7. Reachability: who can reach a box

A box on a site **serves** when it is up, its site is powered, and the
callers reach it:

- `internal(S)`: site S has a working, powered switch (or none at all,
  a box plugged straight into the router).
- `online(S)`: `internal(S)`, a working, powered internet line, and no
  network outage at S.
- A box's callers: the segments (outside every site) need
  `online(site)`; a box on the same site needs `internal(site)`; a box
  on another site needs both sites online.

The flow model needs no change: an unreachable box is one that does not
serve (`Serves` false), so every request through it fails (v0.1's
rule). The box itself keeps running (its state is `up`); the omniscient
view shows why it does not serve.

**The player reaches a box** (to see its metrics, and to act on it
remotely) when on its site and `internal(site)`, or when away and
`online(site)` (and, from another site T, `online(T)`). A box the
player cannot reach shows **no data**, as a crashed one does: the
player cannot tell a dead server from a dead switch from afar. That is
the lesson.

## 8. The player's location, and who acts

**Where the player is** (owner's ruling D263): on one site, travelling
to one, or elsewhere (the scenario's `player_at`, default elsewhere).
The player's time costs nothing in v0.4; a later version may make it
cost the company (extension point).

**Who acts on a repair** that needs hands (a swap, an install), in the
owner's order:

1. the player, on site: at once;
2. else the site's remote hands, if it has them: at once, at their cost;
3. else the player travels (the site's travel time and cost), then acts
   on arrival, and is then on that site;
4. or, the player's choice, a contractor, if the site has one: at
   once, at its cost.

The action's `by` parameter names the doer: `self`, `remote_hands`,
`contractor`; the listing offers only the doers the site has, each with
its delay and cost computed by the server; the default is the owner's
order.

**Repair clocks** (a ticket's wait): `{clock, hours}`, `clock` being
`business` (the site's business hours, Monday–Friday) or `always`.
"Next business day" is 9 business hours; an enterprise line's 4-hour
restoration guarantee is `{business, 4}` or `{always, 4}`.

## 9. Actions

Every action keeps v0.1's rule: a precondition depends only on what the
player can see. A failed part does not change the listing until a
failure is announced: one that halts the player's rebuild sends
`rebuild_failed`, and `rebuild_array` is listed again (§5). Any part may
be swapped (a preventive replacement is legitimate), and an action
whose effect depends on hidden state reports its outcome in a notice.

| Action | Target | Parameters | Effect |
|---|---|---|---|
| `go_on_site` | a site | — | travel cost booked now; the player is travelling, then on site after the travel time |
| `order_part` | a site | `model` (from the shop), `count` 1–10 | price × count booked now; the parts reach the site's spares after the model's lead time |
| `swap_part` | a part | `model` (a spare of the same kind at the site; a disk at least the capacity of the one it replaces), `by` | the spare replaces the part: a new generation, install date now, a new draw. A PSU swap on a box down for want of power supply boots it; a disk swap leaves the array degraded (or lost) until a rebuild |
| `install_part` (proposed, owner's question) | a box (a PSU into a free bay) or a site (a switch, a UPS, a second line) | `model`, `by` | adds a part from the spares; an internet line is not a spare: ordering one subscribes, and the ISP installs it after its lead time, no hands needed |
| `rebuild_array` | a box on a site | — | §5; on a healthy array, nothing (a notice says so); on a degraded array with no replaced member, nothing (a notice says a disk is needed) |
| `open_ticket` | a part | — | for an internet line: the ISP restores it on the line model's repair clock; for the landlord's gear on shared premises: the landlord, on the site's landlord clock; for a part of a box with a support contract: the vendor replaces it on the contract's clock, part and labour included. A part found working: "no fault found", or "known incident" during a network outage at its site. Through the supplier interface (master spec §12.2, owner's ruling D298) |

`restart` on a site box, from afar: needs the box reachable and able to
answer (powered, a working PSU, its array not lost); otherwise it fails
with "could not reach", whatever the reason, so it never tells a dead
server from a dead switch. The player on site restarts by hand: a box
down for a failed part boots and goes back down. `rebuild_array` is
available while no rebuild of the player's is in progress, which runs
to its scheduled end, unless a disk failure halts it: one that loses its
array, or that of a disk it copies onto (§5).
`order_part` never orders a line or a contract.

v0.4 keeps an array's level fixed (the GM's choice at start): changing
RAID level during play is deferred.

## 10. What the player sees

- **Sites:** each site's kind, label, local time, travel time and cost,
  remote hands and contractor (with their costs); where the player is.
- **The asset inventory**, per site: every part with its model, kind,
  where it is installed, its install date and expected retirement date
  (owner's ruling D264: always in the data, shown on demand in the UI);
  the spares; orders in transit with their expected dates (repair
  tickets are in the supplier interface, master spec §12.2).
- **A part's status** (working, failed), an array's state and a site's
  power (on, on battery, off) are known only where the site is
  **attended** (the player is there, or it has remote hands), or
  through the `hardware_health` sensor on the sites the GM grants it
  (a site's `sensors`, spec D366; the RAID
  controller's and the UPS's own alerts): observables
  `<part>.status`, `<box>.array`, `<site>.power`, which alert rules may
  watch, with no data while unreachable. Otherwise the status is "not
  known", never "working".
- **The shop:** the models the player can buy now, and the others
  under "more" (hardware-catalogue.md §5).
- **Further data at the GM's discretion** (`disclose`): a model's
  failure curve.
- **Hidden:** every drawn failure instant, the URE draws, the event
  schedule.

## 11. Money

- `hardware_purchase`: an order, booked when placed (cash out in full;
  no depreciation in v0.4: the game is lost on cash).
- `travel`, `remote_hands_fee`, `contractor_fee`: booked when the
  action is taken.
- `service_fee`: internet lines and support contracts, monthly, on the
  1st for the month starting, beside the recurring expenses. A line on
  a `shared` site is the landlord's and the rent covers it: no
  `service_fee`, no cost row, its `monthly` null (D349).
- Site boxes are not billed hosting.

## 12. Determinism and state

- Every v0.4 state (sites, parts and their generations and failure
  instants, arrays, spares, orders, tickets, the player's location,
  power, the shop's models) lives in one optional state section, present only in a
  scenario with a `hardware` block: v0.1–v0.3 games hash as before.
- Box section unchanged; why a site box does not serve is derived from
  the hardware section.
- Stream keys: `part:<id>:<gen>`, `rebuild:<box>:<n>`,
  `power:<event>:<n>`; all new keys, so no existing draw moves.
