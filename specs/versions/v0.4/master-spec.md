# arch_gm v0.4 — master spec: sites and hardware

**Approved by the owner on 2026-12-10** (consolidated that day on
branch `v0.4-prep`; the owner agreed with every proposal and ruled the
open questions of the draft). Written from the owner's rulings and, for
everything they left open, from calls taken in the owner's stead, each
listed in the [review register](review.md); the questions still the
owner's (on the player character) are named in section 21.
Companions: the standing [personas document](../../personas.md); the
[player character](../../player-character.md), as of v0.4 (section 3);
v0.2's [access model](../v0.2/access-model.md), which v0.4 keeps
(section 18); the UI/UX design set in [`ui_ux/`](../../../ui_ux/README.md),
which ux-writer extends for v0.4 from section 16. The build plan waits
for ux-writer's design set.

**This document adds to the [v0.1](../v0.1/master-spec.md),
[v0.2](../v0.2/master-spec.md) and [v0.3](../v0.3/master-spec.md)
master specs, which stay authoritative for everything this document
does not change.** "v0.1 §n" means that section of v0.1's document,
and so on. Every earlier model, kind and rule keeps its meaning: v0.4
adds entries beside them. It carries no reference into the spec tree's
registers.

## 1. Purpose and objective

arch_gm is a teaching game about service architecture and site
reliability engineering. Up to v0.3 every box is rented from a
provider: it can crash, but no part of it ever breaks. A ten-customer
business, though, often starts on a server in its office, and failing
hardware is its first real incident. **v0.4 puts boxes on sites, made
of parts that wear out and fail, and makes the player the one who goes
there to fix them.**

The objective: **a player runs a service from an office or a shared
workspace, keeps it up through dying disks, a dead power supply, a
failed switch, an internet line down and power cuts, and chooses what
to pay for in advance (spares, redundancy, a UPS, a support contract)
against what it costs to repair without.** A teacher-author gets
hardware, sites, failure presets and repair routes as levers, and a
game master can grow the hardware catalogue without engine work.

What the player learns:

- **Hardware fails, and failure rates rise with age.** Old disks die
  more often; every part shows when it was installed and when it
  should be retired.
- **You are the remote hands.** A server in the office is repaired by
  whoever goes there: travel time, a part, the work.
- **Repair time is the real cost of owning hardware:** a spare on the
  shelf is immediate, a support contract answers the next business day,
  an order takes days (weeks in a shortage).
- **Redundancy buys time, not immunity.** A mirrored disk keeps the
  server up; if nobody watches the array, the second failure is the
  first anyone hears of it. A rebuild is a window of risk, and on big
  disks an unreadable sector can lose the array.
- **Every box behind one switch or one internet line shares its fate**
  (a failure domain); from afar, an unreachable server looks exactly
  like a dead one.
- **The power goes out;** a UPS covers short cuts, and its battery
  wears out silently.
- **The landlord's network is not yours:** on shared premises, when it
  fails, you open a ticket and wait.

## 2. Scope

**In v0.4** (the owner's lean scope, built roomy):

- **Sites:** the office and shared premises (an incubator or coworking
  space), with their traits (local time, business hours, travel,
  remote hands, a contractor).
- **Parts:** disks, alone or in an array (RAID 1, RAID 5); power
  supplies (one or two per server); switches; internet lines; a UPS.
  **Power cuts.** Network outages (the landlord's, the provider's).
- **Repairs:** go on site; swap a part (from spares, from an order,
  or by the vendor under a support contract); rebuild an array; open a
  repair ticket. Buying protection during play (a second power supply,
  a UPS, a second switch or line) from the spares (owner's ruling); the
  RAID level stays the GM's, fixed.
- **The supplier interface** (owner's ruling): one simple place where
  the player opens repair tickets with the company's suppliers (the
  landlord, the ISP, the vendor under a support contract) and follows
  them; the first form of what the cloud's support cases will build on
  (section 12.2).
- **The hardware catalogue,** GM-owned data, with a dedicated game
  master skill and generated references; **the asset inventory,** the
  player's; **the shop,** what the player may buy now.
- **The failure-rate presets** `modern` and `harsh`, the GM's choice.
- **Carry-overs:** v0.3's reference model set (the richest customer
  models in a reference scenario), the removal of dead flow code, and a
  correction to the recorded intent on canonical JSON (section 5).
- **The player character** (section 3): who the player plays, written
  down for the first time, and the rule objectives are worded by. The
  game is brought in line with it: the UI's objective words, the
  catalogue's guidance to the game master on objectives, offers and
  marketing pushes, a validator warning for a customer count asked
  above the start, and the briefings and offer texts of the existing
  scenarios and the game master's template (the player character
  document's audit). Launch-week's growth objective becomes a new
  objective kind judging the launch's service (section 15.1; owner's
  ruling), the 75-customer target named in its briefing as
  marketing's. The player character document becomes declared intent
  (atoms) with the build plan, before any rewording is built. The
  existing scenarios' briefings and offers may
  be reworded freely: the committed saves that carry the old words
  (whole-game test saves, playtest saves, reference solutions) are
  re-recorded or replaced, with no compatibility kept for them
  (owner's ruling).

**Not in v0.4:**

- Air conditioning and heat, correlated disk failures, theft and fire
  (owner's ruling: later).
- Memory, RAID controllers and the machine itself as failing parts;
  RAID 6 and RAID 10; changing an array's RAID level during play.
- Data loss as a cost: a lost array is an outage only (owner's
  ruling); v0.5 (backups) prices data loss.
- On shared premises: carrier-grade NAT and the static IP add-on,
  contended bandwidth, a blocklisted shared IP (deferred; the owner to
  confirm).
- Colocation, rented dedicated servers and the move between sites
  (v0.10); travel times between pairs of sites; travel longer at night.
- Depreciation and a P&L view; the player's own time as a cost (an
  extension point).
- A degraded array's slower input/output; a `diagnose` action.

v0.4 does not wait for v0.3's open owner items; a reversal there
becomes a ruling applied to v0.4 then.

## 3. Personas and goals served

The personas are unchanged (U1 Learner, U2 Teacher-Author, U3 Curious
Player).

| Goal | What v0.4 brings |
|---|---|
| U1.G1 see why a service fails | the cause is physical and local: a part, a switch, a line, the power; unreachable and dead look alike from afar, so the player learns to tell them apart by going there or by watching the hardware |
| U1.G2 practise trade-offs | spares, a support contract, redundancy and a UPS cost money now; repairs without them cost time and customers later |
| U1.G3 learn from a finished game | the result and the ledger show what was bought and what was spent on repairs; the post-mortem stays v1.0's |
| U2.G1 a scenario by describing it | a game master writes sites and hardware from the catalogue, and adds models to it by a dedicated skill, without engine code |
| U2.G2 trust a scenario | the validator lists every hardware failure the idle run draws and warns of failures nobody can repair |
| U3.G1 stakes that explain themselves | every new term on screen, from the lexicon |

**The player character.** Whoever plays, they play the same character,
described in the [player character document](../../player-character.md),
part of v0.4: the technical co-founder of a small software company.
They run the platform and pay for it; a deal that binds the company
needs their agreement as a founder and shareholder, so they approve or
decline every offer, and their answer binds: no offer only consults
them (owner's ruling). Sales, marketing, pricing and customers'
choices are not theirs, and they are not consulted on pricing (owner's
ruling); deals and campaigns reach them as offers, campaigns otherwise
as announcements. Telling the company how many customers the platform
can hold (a capacity estimate) arrives with monitoring, in v0.6;
pricing and consultation wait for a board meeting milestone. They are
judged on staying in business, customers kept, accounts renewed and
revenue kept; growth only when it comes from a deal they approved.
Objectives say only what is theirs, a customer count is a floor
("keep N of your M"), and others' targets are named as theirs.

One tension, added to the personas document: a disk failing by a draw
against randomness that feels unfair. Resolution: failures are fixed
by the scenario's seed and rise with age; each part's install date and
expected retirement are available to the player; the GM chooses the
preset and sees every drawn failure before students do.

## 4. Glossary (additions)

The [lexicon](../../../docs/lexicon.md) is authoritative; its section
"Sites and hardware" holds every v0.4 term. The main ones:

- **site**: where hardware stands: **office** or **shared premises**.
  A box with no site is rented from a provider (the cloud).
- **hardware catalogue** (the GM's list of **part models**) and
  **asset inventory** (the **parts** a company has installed, per
  site); the **shop** (what the player can buy now).
- **remote hands** (a technician on site acting for the player);
  **contractor** (break-fix, hired per repair).
- **spare**, **lead time**, **parts shortage** (never "availability",
  which is the service's).
- **failure rate (AFR)**, **failure curve**, **failure-rate preset**;
  **install date**, **expected retirement date**.
- **RAID**, **array**, **degraded**, **rebuild**, **unrecoverable read
  error (URE)**, **lost array**.
- **power supply (PSU)**, **switch**, **internet line**, **UPS**,
  **runtime**, **power cut**, **network outage**, **offline**,
  **unreachable**.
- **repair ticket** (to a supplier; not a customer's support ticket),
  **support contract**, **next business day**, **business hours**.
- **attended** site (the game's): the player is there, or it has
  remote hands.

## 5. What v0.4 builds on, and what stays identical

- **Saves owe nothing to the past until v1.0** (owner's ruling): a
  version may re-record, replace or drop any earlier save (players'
  saved games, committed test and playtest saves, golden replays'
  recordings) when a change needs it; each re-recording is logged with
  its reason. v0.4 still makes **additions only** where that is the
  better design on its own: scenario format 1 and `api` 1 (scenario
  files and clients keep working), save format 1 (nothing calls for a
  new one). Every v0.4 hardware state lives in one optional state
  section, present only when the scenario has a `hardware` block (the
  parts' failure instants included; an array's state and a box's
  `cause` are derived from it, not encoded; a size's shop mark is
  scenario data, never state); the
  launch objective's count (section 15.1) in its own,
  `push_prospects_lost`, present only when an objective is judged over
  a push (the scenario's own, or one its offers may add); the box
  section is unchanged, so v0.1's to v0.3's golden replays are expected
  to replay unchanged: that is kept as a cheap proof that v0.4 changes
  nothing for a game without hardware, not as a constraint; a chunk
  that finds it costly re-records them and says why. The engine reports
  version 0.4.0 from the release gate.
- **A kind in the state is encoded by its name,** never by its place
  in a registry: the availability section's actions too (v0.3 wrote
  each as its index among the action registry's sorted names), so a
  new action kind moves no game's hash. A size stays encoded by its
  index in the scenario's own catalogue, which a game never changes.
  The change moves, once, the checkpoint hashes of the games whose
  scenario can unlock actions or sizes; each is re-recorded and logged.
- **Two enumerations open up** (the extension points' warning against
  a closed set of box states): the box `state` in the API, the stream
  and the UI's types becomes a string whose known values are listed in
  the schema's description, not an enum; likewise the upcoming payment
  `kind`. v0.4 adds no box state: a site box down for a failed part or
  a power cut is `down`, then `restarting` when it boots. The
  omniscient view gains, per box, why it is down or not serving (a
  `cause`: `crash`, `part`, `power`, `unreachable`, `array_lost`).
  A down site box takes the first that holds of `array_lost`, `part`,
  `power`, `crash`; an up box its callers cannot reach, `unreachable`;
  a restarting box has none.
- **The engine core assumes no box is a cloud machine.** A box with no
  site is exactly v0.1's rented box (billed by size, in every state). A
  box on a site is owned hardware: not billed hosting, capacity still
  from its `size`.
- **The flow model is unchanged.** A box serves or does not; a site box
  that is down, unpowered or unreachable does not serve, and every
  request through it fails, as in v0.1.
- **Canonical JSON.** The code's rule stands: a field the format
  gained after scenarios could be written without it is written only
  when the scenario departs from its default (v0.3's `active: false`, a
  signals trait other than `none`, an expense's `due` other than
  `first_of_month`, the `reputation` block when given). Its reason
  stands on its own, saves aside: a scenario's identity (its hash, its
  validation report) should not move when the engine gains a feature the
  scenario does not use. The recorded intent's specification of
  canonical JSON says every omitted optional trait is written with its
  default model; it is corrected to name these exceptions (owner's
  sign-off), and the code does not change. Every v0.4 field
  follows the same rule; the models a scenario uses are written
  resolved, in full and inline, with no `use` (section 7.2). Left out
  at their defaults: the preset `modern`, an empty `disclose`,
  `player_at` elsewhere, business hours 09:00–18:00, the default
  landlord, empty `parts` and `spares`, `installed` at the start,
  `reinstall_time` 4 h, and a shop mark `shown`, a model's or a
  size's (read as no mark at load, so both write the same: a size
  marked `shown` keeps v0.3's behaviour, as an unmarked one does); a
  size's `more` or `hidden` and a `reason` are written when given; a
  drawn duration whose two ends are equal is written as the plain
  duration; `models`, `sites` and each site's `travel` are always
  written.
- **Dead code removed:** the flow package's unused minute integral type
  goes; the intent links it carries move to the simulation's minute
  sums, which do that work.

## 6. Sites

### 6.1 Kinds

Site kinds are a registry; v0.4 has two:

| Kind | Network | Repaired by |
|---|---|---|
| `office` | the company's own switches and internet lines | the player (a swap) and the ISP (a repair ticket) |
| `shared` | shared premises: every switch and line listed on the site is the landlord's, not in the player's asset inventory as owned | the landlord, on a repair ticket only; the player cannot swap, order or install network gear there. A UPS on shared premises is the player's own, for the player's boxes |

A ticket resolves at its clock's end. If the part it names has not
failed by then (a line working through a network outage, say), it
closes as "no fault found": an outage is the provider's and ends on its
own.

### 6.2 Traits

| Trait | Values | Default |
|---|---|---|
| `id`, `label` | as for boxes | required |
| `kind` | `office`, `shared` | required |
| `utc_offset` | `±HH:MM` | required |
| `business_hours` | `{from, to}`, local `HH:MM`, Monday–Friday | `{09:00, 18:00}` |
| `travel` | `{time, cost}`: from wherever the player is to this site; `time` 1 min–7 d | required |
| `remote_hands` | absent, or `{cost}` per intervention (money, may be 0) | absent |
| `contractor` | absent, or `{cost}` per intervention | absent |
| `landlord` | `shared` only: `{label, repair: {clock, hours}}`, the landlord as a supplier (sections 9.3, 12.2) | `{"<site label>'s landlord", {business, 9}}` |
| `parts` | the site's switches (0–2), internet lines (0–2), UPS (0–1) | none |
| `spares` | model → count (0–20) | none |
| `sensors` | the hardware sensors that cover the site: a list of registry names, `hardware_health` in v0.4, each at most once | none |

One travel time per site, from anywhere, is v0.4's simplification;
distances between sites are a later addition.

### 6.3 Boxes on sites

A box gains an optional `site`. With it comes an optional `hardware`
block:

| Field | Values | Default |
|---|---|---|
| `array` | `{level, disks: [part]}`: level `single` (1 disk), `raid1` (2–4), `raid5` (3–8) | required with `site` |
| `psus` | 1–2 parts | required with `site` |
| `support` | a `support_contract` model, or absent | absent |
| `reinstall_time` | duration, 10 min–7 d: reinstalling after a lost array | 4 h |

A part is `{id, model, installed}`; `installed` is an instant at or
before the start, default the start (new). **Box, segment, part and
site ids share one namespace:** an action names its target by id alone,
and one action (`install_part`) takes a box or a site. `elsewhere` is
reserved (it is `player_at`'s default). A box's `support` names a
`support_contract` model; a contract is placed nowhere else. A disk
array's disk count is bounded by its level.

A site box is not billed hosting; a size it uses should carry price 0
(a warning otherwise, since the price is not charged); it cannot be
resized in v0.4 (`availability.sizes` may list only its own size for
it). The topology rule stays v0.3's (one server, one database); the two
may stand on different sites, or one in the cloud.

## 7. The hardware catalogue

### 7.1 What it is

Every part model the game knows, with its data. **The game master owns
it.** A scenario picks models from it and may change them for itself.
A model is data: adding one needs a file, a check and a regenerated
reference, no engine change. A *part kind* (what a kind of part does)
is engine work, a registry entry.

### 7.2 Where it lives

- One YAML file per model under `hardware/` at the repository root,
  `hardware/<id>.yaml`, the id lowercase kebab-case.
- Read from disk at load, wherever scenarios are read (the validator,
  the server, the author path, the benchmark, the playtest launcher),
  through a `--hardware <dir>` option (default `hardware`): a new model
  is usable without rebuilding. The live server reads it again at each
  game creation and each scenarios listing. The game image carries
  `hardware/` beside `scenarios/` and names it.
- Only `*.yaml` files are models; a model's `id` is its file name.
  **A missing directory is an empty catalogue** (a scenario naming a
  catalogue model is then refused, `model_not_in_catalogue`); **an
  invalid model file is left out with a warning**; any other read
  error stops the command (exit 2).
- **A scenario's canonical JSON writes every model it uses in full,
  resolved** (the catalogue's data, then the scenario's overrides): a
  save replays exactly the hardware it was played with, whatever the
  catalogue became, and a scenario's hash names that hardware.
- **A model's id keeps its identity:** what it is (its kind, a disk's
  capacity and class) never changes; a different part is a new id. Its
  numbers (price, lead time, rates) may be corrected in place: the
  catalogue check lists the scenarios that use it, which are validated
  again; their saves are re-recorded as needed (saves owe nothing to
  the past until v1.0).
- Limits: at most 1,000 model files, each at most 64 KiB.

### 7.3 A model's fields

| Field | Meaning | Range |
|---|---|---|
| `id` | the file name, without `.yaml` | kebab-case, ≤ 64 characters |
| `kind` | `disk`, `psu`, `switch`, `isp_line`, `ups`, `support_contract` | |
| `label` | what the player sees | ≤ 80 characters |
| `price` | money: at order for a part; per month for `isp_line` and `support_contract` | ≥ 0 |
| `lead_time` | order to delivery (a part), or to installation (a line); absent for contracts | 0–365 d |
| `life` | service life; absent for lines and contracts | 30–10,950 d (1 month–30 y) |
| `failure` | `{modern: bands, harsh: bands}`, each preset optional, at least one; each band `{from, afr}`: `from` an age (first `0`, increasing), `afr` percent per year; for an `isp_line`, each band `{from, per_year}` instead: outages a year needing a ticket, used directly as the hazard; absent for contracts | 1–8 bands; `from` 0–10,950 d; afr 0–100 (exclusive of 100); per_year 0–52 |
| `sources` | the research note's references for its numbers | |
| `assumption` | text: what was assumed, for any number without a source | every model gives `sources` or `assumption` (the check); naming each unsourced number is the GM skill's procedure |
| `provider` | `isp_line`, `support_contract`: the supplier's name the player sees, e.g. "Orange Pro" | default: the label |
| `notes` | for the GM | |

Durations in a model file are written in days (`1825d`): a year is
365 days, a month 30.

By kind, every field required: `disk`: `capacity_gb` (a whole number,
1–100,000), `medium` (`hdd`, `ssd`), `ure_class` (14 or 15),
`rebuild_mb_s` (a whole number, 1–10,000); `isp_line`: `class`
(`consumer`, `pro`, `enterprise`, for the text), `repair` `{clock,
hours}`, its curve read as outages per year needing a ticket; `ups`:
`runtime` (1 min–24 h); `support_contract`: `response` `{clock, hours}`.
A clock's `hours` is a whole number, 1–720 (section 9.3).
An internet line's curve is in outages a year (`per_year`), not a
percentage: a line "fails" each time it goes down until restored.

Kinds and their fields are generated into the GM's reference from the
registry; a model file is checked against them.

### 7.4 In a scenario

```yaml
hardware:
  preset: modern                       # or harsh
  disclose: [failure_curve]            # optional
  player_at: elsewhere                 # or a site id
  models:
    - {use: hdd-4tb-nas}
    - {use: psu-550w}
    - {use: switch-8p}
    - {use: isp-pro}
    - {use: ups-1500va, price: "390.00", lead_time: 21d,
       shop: more, reason: "Out of stock at your supplier"}
    - {use: support-nbd, shop: hidden}
  sites:
    - id: office
      kind: office
      label: "The office"
      utc_offset: "+01:00"
      travel: {time: 40m, cost: "6.00"}
      contractor: {cost: "180.00"}
      parts:
        - {id: sw1, model: switch-8p, installed: "2023-09-01T00:00:00Z"}
        - {id: line1, model: isp-pro}
      spares: {hdd-4tb-nas: 1}
      sensors: [hardware_health]          # optional: the sensor covers this site

architecture:
  boxes:
    - id: app
      kind: server
      label: "App server"
      size: tower-1
      site: office
      hardware:
        array:
          level: raid1
          disks:
            - {id: d1, model: hdd-4tb-nas, installed: "2022-03-01T00:00:00Z"}
            - {id: d2, model: hdd-4tb-nas, installed: "2022-03-01T00:00:00Z"}
        psus: [{id: p1, model: psu-550w}]
```

- `use` names a catalogue model (a name of up to 64 characters); any
  field may be overridden for this scenario (`price`, `lead_time`,
  `life`, `failure`, kind fields, and the shop's `shop` and `reason`).
  An override replaces the catalogue's field whole: a `failure` given
  in the scenario replaces both presets' curves. A model without `use`
  is defined inline, in full, and checked as a catalogue file is.
  Resolution happens in the validator's stage 3.
- Sites have their own `id`s in the shared namespace (section 6.3).
  Every switch and line listed on a `shared` site is the landlord's.
- Every model a part, a spare, an offer or an event names is listed in
  `models`; every listed model covers the scenario's preset.
- At most 64 models per scenario, 4 sites, 8 disks and 2 power supplies
  per box.

### 7.5 Presets and parts shortages

The preset (`modern`, default; `harsh`) picks which curve every model
uses, for the whole game. A parts shortage is data: the scenario raises
a model's price and lead time, marks another `more` ("none in stock"),
and an event ends it (section 11).

### 7.6 The starting catalogue

Ten models, numbers from the research note on on-prem hardware, every
unsourced rate marked as a tuning assumption (owner's ruling). Prices
are game prices.

| Model | Kind | Price | Lead | Life | modern AFR | harsh AFR | Basis |
|---|---|---|---|---|---|---|---|
| `hdd-4tb-nas` | disk 4,000 GB, URE 14, 150 MB/s | 110.00 | 3 d | 5 y | 1.3% to 8 y, 2.5% to 10 y, 4.25% after | 3% year 1, 6% to 3 y, 9% after | Backblaze 2025, its bathtub revisit; Schroeder & Gibson, Pinheiro et al. 2007; datasheet URE |
| `hdd-4tb-pro` | disk 4,000 GB, URE 15, 180 MB/s | 160.00 | 3 d | 5 y | as above | as above | same |
| `ssd-1tb` | disk 1,000 GB, SSD, URE 15, 400 MB/s | 120.00 | 3 d | 5 y | 1% | 2.5% | Google's flash study (replacements over 4 years); rates an assumption |
| `psu-550w` | psu | 80.00 | 3 d | 7 y | 1% | 2% | assumption (no primary source) |
| `switch-8p` | switch | 60.00 | 2 d | 8 y | 2% | 5% | datacenter switches about 5%; office rate an assumption |
| `ups-1500va` | ups, 50 min | 450.00 | 5 d | 4 y | 2% to 3 y, 10% to 5 y, 30% after | 5% to 2 y, 20% to 4 y, 40% after | battery life 3–5 years, runtime from a datasheet; curve an assumption |
| `isp-consumer` | line, best effort, 27 business hours | 35.00 /mo | 10 d | — | 1 outage a year (`per_year`) | 2 a year | Arcep's guide; rates an assumption |
| `isp-pro` | line, next business day | 70.00 /mo | 10 d | — | 1 a year | 2 a year | same |
| `isp-enterprise` | line, 4 h, any time | 400.00 /mo | 30 d | — | 0.5 a year | 1 a year | same |
| `support-nbd` | contract, next business day | 25.00 /mo | — | — | — | — | Dell's support offers; price an assumption |

## 8. Parts and failures

### 8.1 Part kinds and the asset inventory

Part kinds are a registry (each with its effect); array levels another.

| Kind | Installed in | When failed |
|---|---|---|
| `disk` | a box's array | the array is degraded, or lost beyond its tolerance (8.3) |
| `psu` | a box (1–2) | the box goes down when every one of its PSUs has failed |
| `switch` | a site (0–2) | every box on the site is unreachable when every switch has failed |
| `isp_line` | a site (0–2) | the site is offline when every line has failed |
| `ups` | a site (0–1) | nothing at once; the next power cut is not covered |

The **asset inventory** is every installed part, per site: id, model,
kind, where installed (a box or the site), install date, expected
retirement date (install date plus the model's life), and its status
where known (section 12); plus spares and orders in transit. Repair
tickets are in the supplier interface (section 12.2).

### 8.2 Failure draws

- Each part draws its failure instant **once**, when installed (at the
  start for the parts present then; when swapped or installed during
  play), on its own stream `part:<id>:<generation>`; the generation
  counts that slot's replacements from 0, so a swap never shifts
  another draw. The parts are listed each site's first, then each
  box's disks, then its PSUs, in the scenario's order; a support
  contract is a service, not a part.
- One uniform `u` gives `E = −ln(1 − u)`; the engine walks the model's
  curve for the preset from the part's age at install, each band's
  hazard `h = −ln(1 − afr/100)` per year (for a line, `h = per_year`),
  until the accumulated hazard reaches `E`; that instant is the failure
  (none at or past the game's end), at least one second after the
  draw. A year is 365 days, as the catalogue writes ages. Arithmetic
  as the background timing's, under the engine's determinism rules.
- **Every repair starts a new generation with a new draw:** a swap, an
  install, and every resolved ticket that fixes something (the ISP
  restoring a line, the landlord their gear, the vendor replacing a
  part). A replaced part is installed at that instant (age 0); a
  restored line or landlord's device keeps its install date, its draw
  starting from its current age. A disk the vendor replaces leaves the
  array degraded until `rebuild_array`, like a swap.
- Each tick compares the clock with the earliest pending hardware
  instant (failures, deliveries, arrivals, rebuild ends, ticket
  resolutions, power returning, outages ending): one comparison on a
  quiet tick.
- **Order within a tick:** hardware instants are completions (v0.1's
  class order: billing, completions, events, actions), after v0.1's
  box completions. Among them: power returning, outages ending and
  UPS batteries running out, then ticket resolutions, then
  deliveries, then arrivals (and a travel-then-act repair applying on
  arrival), then rebuild and reinstall ends, then failures; ties in the
  order the scenario lists sites, boxes and parts. A power cut or a
  scripted failure is an event (after completions); a player's action
  comes last.
- No hazard changes during play in v0.4, so no redraw.
- **Scripted failures:** event kind `part_failure`, target a part,
  fails it at its timing, with `expect` felt or unnoticed; a part
  already failed is unaffected (fired without effect). It adds to the
  background draw, which continues.

### 8.3 Arrays, rebuilds and lost arrays

| Level | Disks | Tolerates | A rebuild reads |
|---|---|---|---|
| `single` | 1 | 0 | — |
| `raid1` | 2–4 | n − 1 | one disk |
| `raid5` | 3–8 | 1 | n − 1 disks |

- Array states: `ok`, `degraded` (failed members within tolerance; the
  box serves as before, no slowdown in v0.4), `rebuilding`, `lost`
  (beyond tolerance): the box goes down.
- A swapped-in disk leaves the array degraded until the player starts
  `rebuild_array`, remotely possible (the box reachable from the
  player, or the player on site; no hands needed). Duration: capacity ÷
  rebuild rate, of the replacement's model (4,000 GB at 150 MB/s ≈
  7.4 h).
- At a rebuild's start, one draw on `rebuild:<box>:<n>`: an
  unrecoverable read error hits with `p = 1 − exp(−bits · 10^−k)`,
  `bits` the bits read (8 × 10⁹ per GB, over the disks the level
  reads), `k` the lowest URE class among them. The disks read are the
  first in-sync members in the part list's order (one for `raid1`,
  every one for `raid5`); with several replaced members awaiting it,
  the rebuild syncs them together and lasts the longest one's sync. A
  hit loses the array at the rebuild's end. A further member failing
  during the rebuild beyond tolerance loses it at once (from the
  members' own draws): the box goes down then, and where the site is
  known (attended or sensed) the inventory shows the array `lost` at
  once. The `rebuild_failed` notice comes at the rebuild's scheduled
  end wherever the site is, and the rebuild counts as the player's
  work in progress until then, so the listing never moves early.
  (4 TB at class 14 read once: p ≈ 27%; a 4-disk RAID 5 of them:
  p ≈ 62%.)
- **A lost array is an outage only** (owner's ruling): no data-loss
  cost. It needs every failed member swapped, then `rebuild_array`
  reinstalls: the box's `reinstall_time` (the box `down`, cause
  `array_lost`), then its boot time (`restarting`), then up. A `single`
  disk that fails is a lost array. A reinstall ending on a box that
  cannot run (unpowered, a dead PSU) leaves it down with that cause. A
  restart by hand during a reinstall boots the box, which drops again
  (a restart clears a crash, not its cause); the reinstall runs on to
  its end.

### 8.4 Power cuts and network outages

**Event kind `power_cut`**, target a site; `duration` fixed (1 min–7
d), or `{from, to}` drawn uniformly per occurrence on
`power:<event id>:<n>`. A background timing gives a rate of cuts.

- Everything on an office runs through its UPS, if it has one: boxes,
  switches, internet lines. On shared premises, the player's UPS
  covers the player's boxes only; the landlord's switch and line are
  off for the whole cut and back when power returns.
- No UPS, or a failed UPS: the whole site is off from the cut's start.
  A working UPS: on battery for its runtime; off at start + runtime if
  the cut lasts longer.
- When power returns: switches and lines at once; on a site that was
  off, each box not up boots, a crashed one included (`restarting`, its boot time), and
  goes back down if a part it needs has failed.
- A UPS is full at each cut's start from mains power; a cut during a
  cut leaves its battery as it is. A cut during a cut, or an outage
  during an outage, moves the end to the later of the two, and has
  effect only when it moves it. A UPS failing while on battery turns
  the site off at once. A UPS swapped or installed during a cut acts
  from power's return: the site's power stays as it is until then.
- Boxes boot on power's return only where the site was off; a site
  that stayed on battery never lost power, so a box that crashed
  meanwhile stays down until restarted.
- A drawn duration is in whole seconds, both ends included; `n`
  counts the event's occurrences from 1. `from` after `to` is refused
  (`window_reversed`); equal ends are allowed.

**Event kind `network_outage`**, target a site, `duration` as above:
the site is offline for the duration (the landlord's router reboot,
the provider's incident).

Both are judged felt or unnoticed by ablation, like a crash.

### 8.5 Reachability

- `internal(S)`: site S has no switch at all, or one of its switches
  works (not failed, and powered). A site with no switch and no power
  counts as internal; nothing follows from it, its boxes being down
  and its lines dead.
- `online(S)`: `internal(S)`, a working line, no network outage at S.
- **A site box serves** when it is up, its site powered, and every
  one of its callers reaches it: a box on the same site needs
  `internal(S)`; any other caller (a segment, a cloud box, a box on
  another site) needs `online(S)`. Only the callee's site is checked:
  every journey starts outside, so a request from a box on a site cut
  off never exists (the first box of that site on its journey is
  itself unreached and fails it).
- **A cloud box** serves whenever it is up, as before: a caller on a
  site cut off never takes a cloud box down. A call crosses only the
  caller's site and the callee's.
- **A box's host metrics are measured from its own state,** not from
  whether it serves: an up box its callers cannot reach reads idle
  (CPU 0, memory at its base), as a box no journey reaches. What the
  player sees is then the player's reach: no data for a minute that
  ends while the player cannot reach the box; the omniscient view keeps
  the readings. The segments' Apdex and error rate count the failed
  requests, as for a down box.
- **The player reaches a site box** (its metrics, a remote action):
  on its site, `internal(S)`; elsewhere, `online(S)`; on another site
  T, `online(S)` and `online(T)`. A box the player cannot reach shows
  **no data**, as a crashed box does.

## 9. The player's location, and who acts

### 9.1 Location

The player is on one site, travelling to one, or elsewhere; at the
start, `player_at` (default elsewhere). Travelling is the player's own
action in progress; it ends on arrival. The player's time costs nothing
(owner's ruling; an extension point). An accepted `go_on_site` is
under way at once, so a second one the same tick is refused
(`already_pending`). An arrival stops a batch of ticks (the wait's
`arrived`), never the speed.

### 9.2 Who acts on a repair

Only a swap and an install need hands; `go_on_site`, `order_part`,
`rebuild_array` and `open_ticket` have no doer. A repair needing hands
is done, in the owner's order:

1. by the player on site: at once;
2. else by the site's remote hands: at once, at their cost;
3. else by the player, who travels (the site's time and cost) and acts
   on arrival, then stays on site;
4. or, the player's choice, by the site's contractor: at once, at its
   cost.

The action's `by` parameter (`self`, `remote_hands`, `contractor`)
names the doer; the listing offers the doers available for that site,
each with its delay and cost computed by the server; the default
follows the owner's order, and an action given no `by` takes it. While
the player is travelling, `self` is offered only for a part at the
trip's destination: the action joins the trip's `then`, applying at
arrival, its delay the travel time left and its cost 0.00 (the trip is
already paid); for a part elsewhere it is not offered, since a trip
cannot be redirected. A swap or an install for which no doer is
available is not offered. Remote hands are there all the time: the
site they serve is attended continuously, for free; their cost is per
intervention, a swap or an install they do. "At once" means the action applies at the
tick it lands on; what follows (a boot, a rebuild) takes its own time.

### 9.3 Repair clocks

A wait on a supplier is `{clock, hours}`: `business` counts the site's
business hours, Monday to Friday (no public holidays); `always` counts
every hour; `hours` is a whole number, 1–720. Next business day is
`{business, 9}`; best effort (a consumer line) is read as `{business,
27}`, three business days. A ticket's clock counts the business hours
and offset of its part's site. The landlord's, the
ISP's (by line model) and the vendor's (by contract model) clocks are
set by the GM.

## 10. Actions

Registry entries, made available per scenario through
`availability.actions` as before. **A precondition depends only on what
the player can see** (v0.1's rule): no listing change reveals a
failure; outcomes that depend on hidden state come back as notices.
Each new action targets a site or a part (the listing's `target_kind`
gains `site` and `part`). The listing gives the boxes' entries, then
the sites', then the parts', then the offers'.

| Action | Target | Parameters | Available when | Effect |
|---|---|---|---|---|
| `go_on_site` | a site | — | not travelling, not on that site | travel cost booked; travelling; on site after the travel time |
| `order_part` | a site | `model` (shop: `shown`; a part kind, never a line or a contract), `count` 1–10, at most the room left under 20 (the listing gives it per model, as `max_count`; a model with no room is not listed) | the site's spares plus its orders in transit stay ≤ 20 per model | price × count booked; the parts join the site's spares after the lead time, the price and lead time those of the shop when the order is placed |
| `swap_part` | a part the player owns | `model` (a spare at the site of the same kind; a disk at least as large), `by` | such a spare exists; no swap of this part in progress | the spare replaces the part: new generation, installed now, a new draw; a PSU swap boots a box that was down for want of one; a disk swap leaves the array degraded (or lost) until a rebuild |
| `install_part` | a box (a PSU into a free bay) or a site (a switch, a UPS, a line) | `model`, `by` (none for a line) | a free place; a spare of the model (a line: shown in the shop) | adds the part, with the id `part-<n>`, `n` the smallest from 1 no box, segment, part or site has; a line is a subscription, installed by the ISP after its lead time: `service_fee` from the first 1st after it is installed, at the shop's price on the day it was subscribed |
| `rebuild_array` | a site box | — | no rebuild or reinstall of the player's in progress (it runs to its scheduled end, whatever happens to the array) | starts a rebuild (8.3) if a replaced member awaits it, or a reinstall if the array is lost and every failed member replaced; otherwise nothing, with a notice saying why |
| `open_ticket` | a line, a part of the landlord's, or a part of a box under a support contract | `about` (optional: `down`, `slow`, `other`; recorded on the ticket, no effect in v0.4) | no ticket open on it | a repair ticket with the part's supplier (section 12.2), resolved on its clock: the ISP restores the line, the landlord their gear, the vendor replaces the part (part and labour included); at the clock's end, a part found working closes "no fault found", or, for the ISP's or the landlord's ticket, "known incident" if a network outage is running at its site, the ticket then closing when the outage ends (a vendor's ticket on a working part closes "no fault found", outage or not) |

- `restart` on a site box, from afar, needs the box reachable from the
  player **and able to answer**: powered, with a working PSU, its array
  not lost. Otherwise it is accepted and fails with the notice "could
  not reach App server" (`action_failed`, `unreachable`), whichever the
  reason, so a remote restart never tells a dead server from a dead
  switch. The player on site restarts by hand: a box down for a failed
  part boots and goes back down (a restart clears a crash, not its
  cause). Remote hands do not restart boxes in v0.4.
- `resize` is never offered for a site box.
- One action per target per tick, as before; v0.1's refusal codes.
- **A spare or a free place is held** by a swap or an install accepted,
  or waiting for the player's arrival: the listing no longer offers it
  to another action. A tick's deliveries apply in one instant, the
  orders first, then the lines.
- **`install_part` takes `by` only for a model that needs hands:** the
  listing gives `by` when one of its models does, and an action naming
  a line's model with a `by` is refused `invalid_params`, on any site
  (a line has no doer: its ISP installs it).
- A part's entries in the listing carry the part's label ("Disk d1 of
  App server"), as its notices do (§12.3 item 8).
- **An entry's `label` is words, never an action's id:** "Go to The
  office", "Order a part for The office", "Install a part in App
  server", "Install a part at The office", "Swap Disk d1 of App
  server", "Rebuild array of App server", "Open a repair ticket on
  Disk d1 of App server"; v0.1's "Restart App server" and "Resize App
  server" unchanged; an offer's "Accept offer: {title}" and "Decline
  offer: {title}". The CLI's text prints these labels.
- A ticket that became a known incident still counts as open: no
  second ticket on its part until it closes. An outage ending at the
  very tick a clock ends leaves the part working with no outage
  running: `no_fault_found`.

## 11. The shop: what the player may buy

The owner ruled the narrow reading: the player's catalogue lists what
can be bought or used now; a "more" control reveals further options,
under conditions. The GM marks each entry (owner's ruling):

| Mark | The player sees |
|---|---|
| `shown` (default) | the model, its price and lead time; orderable |
| `more` | under "more", with the GM's `reason` it cannot be bought; not orderable |
| `hidden` | nothing until unlocked |

- **Offer effect `unlock_models`**, parameter `models` (1–16 model
  ids listed in the scenario): those models become `shown`. The
  offer's text names them by their labels.
- **Event kind `catalogue_change`**, no target, `expect: unnoticed`,
  parameters `model` (a model id listed in the scenario) and at least
  one of `price`, `lead_time`, `shop`, `reason`: from its timing, sets
  them on that model (a shortage starting or ending), whatever its
  kind; a field with no use there (a contract's lead time, a reason on
  a model not under `more`) is kept, without effect. Orders already
  placed keep their price and delivery, a running line or contract its
  fee (§13). It always fires with effect, even setting
  a field to its current value; one setting none of the four is
  refused (`missing_field`).
- **Sizes** gain the same optional `shop` and `reason`. Without a mark,
  or marked `shown`, a size keeps v0.3's behaviour (one an offer
  unlocks hidden until accepted; the others listed). A size marked
  `more` or `hidden` starts out of every
  box's resize list, whatever `availability.sizes` gives: a `hidden`
  one joins a box's list when an accepted `unlock_sizes` names it for
  that box; a `more` one never does. A size's mark never changes in
  play (`unlock_models` and `catalogue_change` take models only).

## 12. The player view, observables and the API

**The player view gains:**

- **Sites:** id, label, kind, local time and offset, business hours,
  travel time and cost, remote hands and contractor (with cost) or
  none; whether the site is attended.
- **The player:** where they are (`site` or null), travelling to whom
  and arriving when.
- **The asset inventory,** per site: each part (id, model, label,
  kind, `box` or null, `installed`, `retires` or null) and its
  `status` (`working`, `failed`, or null: not known); each site box's
  array (`level`, `state` or null, rebuild progress and end when
  known); the site's `power` (`on`, `battery`, `off`, or null); spares
  by model; orders (model, count, arriving). Tickets are in the
  supplier interface (12.2).
- **The shop:** `shown` models with price, lead time and kind fields;
  `more` ones with their reason; the failure curve when disclosed.
- **Known** means: the site is attended (the player there, or remote
  hands), or the sensor `hardware_health` covers it and the player
  reaches it. **Never shown as working when not known.**

**Sensor `hardware_health`** (the RAID controller's and the UPS's own
alerts), granted by the GM site by site (a site's `sensors`, §6.2), so
one scenario may watch its office and leave a rack unwatched:
observables, on each site it covers, `<part>.status`
(0 working, 1 failed), `<box>.array` (0 ok, 1 degraded, 2 rebuilding,
3 lost), `<site>.power` (0 on, 1 on battery, 2 off), with no data while
unreachable; alert rules may watch them. They cover the scenario's own
parts, site boxes and sites: a part installed in play has no
`<part>.status` in v0.4 (its status still shows in the inventory where
the site is known; its box's array and its site's power stay watched).
A site the sensor does not cover has no hardware observable at all,
in the omniscient view and stream too: the omniscient view gives every
site's parts, arrays and power from the hardware state itself.

**Disclosure** (`disclose`): `failure_curve` adds each model's curve
for the preset to the shop and the inventory; the set of disclosure
keys is open for later (error counts, temperatures).

**Hidden:** every failure instant and URE draw; why a box does not
serve. **The omniscient view adds** them, each part's status, the
next failure instants, each box's `cause`, under its own `hardware`
key (the frames' boxes unchanged); its shop lists every model, hidden
ones too.

**Notices** (outcomes of the player's actions, worded by the UI from
their fields, as in v0.2): `arrived_on_site`, `parts_delivered`,
`part_swapped`, `part_installed`, `line_installed`, `rebuild_started`,
`rebuild_finished`, `rebuild_failed` (the array lost to an unreadable
sector), `reinstall_finished`, `ticket_opened`, `ticket_updated`
(a known incident), `ticket_resolved`
(fixed, or no fault found), `action_failed` (`unreachable`,
`no_replacement`, `array_ok`). A failure itself produces no notice:
nothing that happens to a box unprompted does (v0.1). Of the work
`rebuild_array` starts, a rebuild is announced by `rebuild_started`
(`box`, `ends`), a reinstall by v0.2's `action_started` (its `kind`
`reinstall`, the work started, not the action `rebuild_array`, with
`up_at`; its text "Reinstall of App server started; …"); no other
hardware action is announced by
`action_started`, each having its own notices or none (a trip shows on
the player).

**The wait** returns, beside its earlier reasons, on `arrived` (the
player reached a site), so the playtester and the CLI need not poll.

**The CLI's text** prints what the listing carries, as the UI shows it
(12.1 item 1): each option's figures (a size's, a model's price, lead
time and the most an order may take, a doer's delay and cost) and
`open_ticket`'s supplier, expected-by instant and cost; `--json` gives
the documents themselves. It has no command for the scenarios listing
in v0.4: `archgm game state` names the sites (travel, remote hands,
contractor) from the game's creation, before it is joined, and the
playtester has its brief.

### 12.1 Field-level additions (the UI reads, never derives)

1. Each action option in the listing carries, per `by` value, the
   server's `delay` (seconds) and `cost`, and per `model` its price and
   lead time; the UI shows them and computes nothing.
2. Every date (installed, retires, arriving, opened, expected by,
   closed) is an instant from the server; "in 3 days" wording is
   display only.
3. A part's `status: null` is "not known"; the UI never fills it.
4. The upcoming 30 days gain `service_fee` rows.
5. Every new notice's fields are listed in the API schema.
6. A supplier's clock comes in the server's words; the UI never
   computes an expected-by instant.
7. **A form showing an instant the listing computes from the time of
   asking** (`open_ticket`'s `expected_by`) reads the listing again
   when it opens and shows that read's figures; a listing read earlier
   may be minutes old on a running game. Durations (a delay, a lead
   time) do not age and need no read.

### 12.2 The supplier interface

A **supplier** is someone the company buys a service from and can open
a **repair ticket** with. A repair ticket is the company's request to a
supplier, never a customer's support ticket. v0.4's suppliers, derived
from the scenario (no new block):

| Supplier kind | One per | Label | Covers | Clock |
|---|---|---|---|---|
| `landlord` | shared site | the site's `landlord.label` | the site's switches and lines | `landlord.repair` |
| `isp` | internet line model in use | the model's `provider` (optional field, default its label) | the lines of that model | the model's `repair` |
| `vendor` | support contract model in use | the model's `provider` (default its label) | every part of the boxes it covers | the model's `response` |

Supplier kinds are a registry; the set the API names is an open
string.

**The player view gains `suppliers`:** each supplier's id, kind, label,
the sites and parts it covers, its clock in words from the server
("within 9 business hours", "best effort, 3 business days") and, when
its clock counts business hours, the business hours of each site it
covers (a ticket counts its part's site's); and `tickets`, every ticket
of the game: id, supplier, part, `about`, opened (instant), status
(`open`, `resolved`, `no_fault_found`, `known_incident`), expected by
(instant, from the clock), closed (instant or null). Statuses are an
open string. Opening one is the `open_ticket` action; the listing
offers it on each part a supplier covers, naming the supplier and the
expected-by instant. Notices `ticket_opened`, `ticket_updated` (a
known incident) and `ticket_resolved` (with the status).

A ticket keeps the supplier it was opened with until it closes (in
v0.4 a line or a contract never changes model in play: neither is a
spare, so neither is swapped).

A supplier's id is its kind and what it is one per, `<kind>:<id>`
(`landlord:office`, `isp:isp-pro`, `vendor:support-nbd`); a
ticket's is `ticket-<n>`, numbered from 1 in the order they are
opened. Neither is an action target, so neither joins the shared
namespace.

Simple on purpose: no messages, priorities, escalation or
cancellation in v0.4. It is the first form of the **supplier
interface** later versions build on: a cloud provider's support cases
and support plans (v0.10), a colocation's remote hands billed by time,
third parties' status pages (v0.13), SLA credit claims (v0.12).


### 12.3 What the view gives the design (settled with the design set)

Everything below comes from the server; the UI derives none of it.

**The inventory and the box**

1. **A part's model facts:** each part in the inventory carries its
   model's label, kind fields (a disk's capacity and medium, a UPS's
   runtime, a line's class, provider and repair clock in words) and
   price (`monthly` for lines and contracts: the fee that line or
   contract pays, §13; null for a line on a `shared` site, which the
   rent covers), whatever the model's shop mark.
2. **A site on battery** gives `battery_ends`, the instant its UPS's
   runtime runs out if the cut lasts, wherever its power is known.
3. **Work in progress on a box:** the box's `action` (v0.2) also takes
   the kinds `rebuild`, `reinstall` and `boot`, each with its end
   instant (`up_at`):
   - the player's own rebuild and reinstall always show;
   - the boot after a swap the player made always shows, whoever does
     it (the player, remote hands or a contractor);
   - a boot the player did not start (power returning) shows only
     where the site's state is known.
4. **Work waiting for the player's arrival** (each action needing
   hands asked of them from afar, a swap or an install) shows on the
   player's trip, as `then` (each action, its target, applying at
   arrival); a swap among it also shows on the part as `pending` with
   the same instant.
5. **The player stays on a site until they go to another.** No action
   returns them "elsewhere": being on a site costs nothing.
6. **A hardware change the player can know** (anything of the hardware
   the view shows: the player's place and trip, a status, an array
   state, power and `battery_ends`, a part swapped or installed,
   spares, an order placed or delivered, a line subscribed, a ticket's
   status) raises the frame's `hardware_rev`, a counter; the UI reads
   the state again when it moves. A change the player cannot know does not move it. The
   counter is kept with the game's state. It also
   moves whenever a box `action` the view shows starts or ends (a
   rebuild, a reinstall, a boot), so the end of every boot the player
   can see is followed by a state read; a boot the view does not show
   moves nothing.

**Actions and notices**

7. **`rebuild_array` from afar** needs the box reachable from the
   player and powered (its console, not its system): a lost array is
   reinstalled that way too. Otherwise the action is accepted and fails
   with `action_failed` `unreachable`. The listing never depends on it.
8. **Notice fields:**
   - `rebuild_failed` carries `cause`: `unreadable_sector` or
     `member_failed`;
   - every notice naming a model carries `model` and `model_label`;
   - every notice naming a supplier carries `supplier` (its id),
     `supplier_kind` and `supplier_label`;
   - every notice naming a part carries `part` and `part_label`.
9. **Alert rules** may watch a hardware observable's "no data", as they
   may a box metric's.

**The shop**

10. **One shop per game,** in two lists, `models` and `sizes`:
    - each model gives the `sites` where it may be ordered or installed
      (never network gear on shared premises);
    - sizes marked `more` appear with their reason and are never in the
      resize listing, which keeps only orderable sizes;
    - a size marked `hidden` appears only once it is in a box's resize
      list.

**Money**

11. **Costs:**
    - a site box shows in the costs block as owned (its hosting 0,
      labelled `owned`);
    - each internet line and support contract is a monthly cost row (a
      service fee), except a line on a `shared` site: the landlord's,
      covered by the rent, it has no row (§13);
    - the total monthly cost counts the service fees.
12. **The result's money totals:** hardware purchases, travel,
    interventions (remote hands and contractors together), service
    fees; absent without a `hardware` block.

**The supplier interface**

13. **The listing's `open_ticket`:**
    - it gives `cost` `0.00` and `cost_note` `included` (a ticket costs
      nothing: the line's and the contract's fees cover them, the
      landlord's rent too);
    - it declares `about` as an optional enum (`down`, `slow`, `other`),
      each value an object `{id}` as every enum's (the UI words them).
14. **Tickets and suppliers stay in the view for the whole game;** a
    supplier is never removed.
15. **A known incident:** at the clock's end, the ISP's or the
    landlord's ticket on a working part during a network outage at its
    site takes status `known_incident` (a vendor's closes
    `no_fault_found`), with
    `known_incident_at` (notice `ticket_updated`); it closes when the
    outage ends, with `ticket_resolved`.
16. **Ticket notices** (`ticket_opened`, `ticket_updated`,
    `ticket_resolved`) carry `ticket` (its id), the supplier's three
    fields, `part`, `part_label` and `status`; `ticket_opened` also
    carries `expected_by`. A known incident's `ticket_resolved` keeps
    status `known_incident`: a ticket's final status says how it ended
    (`resolved`, `no_fault_found`, `known_incident`), and `closed`
    gives when.

**The briefing and objectives**

17. **The scenarios listing** names each scenario's sites (id, label,
    kind, travel time and cost, remote hands and contractor each with
    its cost or null) and where the player starts, so the briefing
    shows them before the game.
18. **The game's state** names where the player started
    (`player.started_at`).
19. **Every segment, in the listing and the state,** carries its
    customers at the start, `customers_start` (accounts, for a contract
    segment), and a customer-count objective (only those) carries `of`,
    that figure, so the words
    "keep 8 of your 10" need no counting, and `floor`, whether its
    count is at most `of`: a count above the start (a deal's growth,
    the player character's rule OW3) reads "reach at least 8", never
    "keep".
20. **An objective names what it judges by words the state may not
    hold:** a `push_prospects_lost_at_most` objective carries
    `segment`, its push's target segment (the push itself has no
    label; the notices name it by its segment too), and an
    `account_renews` objective `account_label`, the account's label
    from the scenario, held or not yet; the scenarios listing's
    objectives carry both too, for the briefing before a game. The UI
    never shows the push's or the account's id.
21. **The push's notices change the objective's mode:**
    `marketing_push_announced` and `marketing_push_started` call for a
    state read, as the notices that change the state do, so "over the
    launch" turns into the push's dates when the server's does.

## 13. Money

| Ledger kind | When |
|---|---|
| `hardware_purchase` | an order placed: price × count, in full (no depreciation) |
| `travel` | a trip started |
| `remote_hands_fee`, `contractor_fee` | an intervention |
| `service_fee` | internet lines (not a `shared` site's) and support contracts, monthly on the 1st for the month starting, with the recurring expenses |

Site boxes are not billed hosting: never metered, they book no
`hosting_charge` at all. The GM may still set rent or
electricity as recurring expenses. Service fees follow the recurring
expenses' rule: what fell due at the start was settled before the
game, so the start's month is not charged; a line subscribed during
play pays from the first 1st after the ISP installs it, and the
upcoming 30 days show its fee from that 1st. They are booked after the recurring
expenses, one per line in use, then one per support contract, whether
the part works or not; the subject is the line, or the box a contract
covers. The upcoming 30 days list them in the same order, a line
subscribed and not yet installed between the lines in use and the
contracts, its subject its site (it has no part yet). The billing notice counts them in its `expenses`. A fee is
the price when subscribed: the scenario's for a line or contract
there at the start, the shop's on the day for a line installed in
play; a `catalogue_change` never reprices a running one. A line's fee
is labelled with its model's label and its site's, a contract's with
its model's and its box's.

The landlord's line is not billed: on a `shared` site every line is
the landlord's (§6.1), and the rent covers it as it covers the
landlord's repair tickets. It books no `service_fee`, has no row in
the upcoming 30 days nor in the costs block, and its part's `monthly`
is null. A game master who wants the player to pay for it sets a
recurring expense.

## 14. Validator

- **Stage 3** (references and semantics) gains: every model resolved
  and valid, covering the preset; every part, site, spare, offer and
  event naming known models, parts and sites; part ids unique; kinds in
  the right places (a disk in an array, a switch on a site), counts and
  levels consistent; network gear never on a `shared` site's player
  side; a site box's sizes (only its own); a segment reaching a box on
  a site with no internet line is a finding. A spare of a kind rented
  by the month (a line, a contract) is refused anywhere. Its codes:
  `model_not_in_catalogue`, `invalid_model`, `preset_not_covered`,
  `part_kind_misplaced`, `array_disks_for_level`,
  `installed_after_start`, `network_gear_on_shared_site`,
  `site_box_resized`, `site_without_line`, with v0.1's `duplicate_id`
  for a clash in the shared namespace and `reserved_id` for a site
  named `elsewhere`; `missing_field` for a `catalogue_change` setting
  nothing, `window_reversed` for a drawn duration whose `from` is
  after its `to`.
- **The healthy run** has no hardware failure and no power cut or
  outage (nothing goes wrong). **The idle run** has the background
  failures; the report lists each one drawn (instant, part, effect).
- **Felt or unnoticed** for `part_failure`, `power_cut`,
  `network_outage` by ablation, as for a crash; `catalogue_change` is
  `unnoticed` and judged only to fire.
- **New warnings:** a part fails in the idle run and no route can
  replace it (no spare, nothing orderable of its kind, no ticket); a
  site box's size has a price that is not charged; a part is past its
  expected retirement at the start (for the GM to confirm the intent);
  a `hidden` model nothing unlocks; a site with background power cuts
  and no UPS. Their codes: `hw_unrepairable`, `hw_priced_size`,
  `hw_past_retirement`, `hw_hidden_model`, `hw_cuts_no_ups`.
  Unrepairable reads the scenario's routes, not whether the actions
  are available (an offer may unlock them); past retirement is
  strictly before the start; a model counts as unlocked by an offer's
  `unlock_models` or a `catalogue_change`; the cuts are background
  `power_cut` events.
- **The report** gives `hardware` (each drawn failure's time, part and
  effect) after `renewals`, absent without a `hardware` block.
- **The runway at zero customers** divides the starting cash by what
  the start charges each month: the cloud boxes' hosting at their
  starting sizes, the recurring expenses and the service fees (the
  costs block's monthly total). A site box's size price is never
  counted, since it is never charged.

## 15. Scenarios, the game master and the playtester

### 15.1 Objective kind `push_prospects_lost_at_most` (owner's ruling)

Judges what the player owns in a launch: how the service met the
push's visitors, not how many marketing brought ("lose at most N of
the launch's prospects to poor service").

| Parameter | Values |
|---|---|
| `push` | the id of a `marketing_push` event with a fixed or windowed timing (a background or conditional push is refused, `push_objective_timing`) |
| `at_most` | whole prospects, 0–1,000,000 |

- It counts the prospects of that push not won (v0.3's
  `arrivals · conversion · (1 − q)`, summed over the push's minutes,
  rounded down), the push's own share of the segment's customers not
  won.
- **Failed** as soon as the count exceeds `at_most`; **met** at the
  push's end otherwise; **pending** before; **unresolved** if the game
  ends first. The push's end is its start plus its duration, judged at
  the end of the minute that converts its last arrivals. In a validator
  run that leaves the push out, it is met at the push's planned end.
  It refuses `on` and `during` (the push sets its period); the player
  view states its mode as `judged: "push"`, with `over: {from, to}`,
  the push's start and end instants from the server, once the push is
  announced, and without `over` before; the UI words it "from {from} to
  {to}", and "over the launch" before (ux D205), never a period it
  computes. Announced means: after the
  announcement's tick for a push announced `ahead`; once it fires for
  `at_start`; never for `none`, which reads "over the launch"
  throughout.
- Its count is kept in its own state section, `push_prospects_lost`
  (section 5).
- An offer may add one (`add_objective`), its words then "lose at most
  {N} of {push}'s prospects to poor service".
- Its words, by rule OW: "Lose at most {N} of {push}'s prospects to
  poor service", {push} named by its segment (§12.3 item 20), never by
  its id. The briefing names marketing's own target as theirs
  ("Marketing aims at 75 shops by 15 March").
- Validator: an idle run in which it is met with no player action is a
  warning, `push_objective_met_in_idle_run`, as for any objective
  already won. The audit's row A7 is the warning
  `customer_count_above_start`: a customer count above the segment's
  start when no offer can add customers to it (an offer can when it
  carries `activate_segment`, `add_account` or `start_push` on that
  segment).
- Until it is built, launch-week keeps a `customer_count` worded as
  marketing's target and the player's part (the audit's row A9).

### 15.2 Skills and scenarios


- **The game master's skill `hardware-catalogue`,** dedicated to adding
  catalogue entries, beside `scenario-catalog` and `scenario-writing`:
  `SKILL.md` (the procedure: start from a need, reuse a model if one
  fits, else copy the template, fill every field, cite the research's
  references or mark the assumption; never change what a model is (a
  different part is a new id), while its numbers may be corrected in
  place; run the check, regenerate, revalidate the scenarios that use
  it), `template.yaml`, and two generated files, `models.md`
  (every model by kind, with its numbers) and `kinds.md` (every kind's
  fields, units and ranges), from `archgm catalog --audience hardware`.
  `archgm hardware check` validates every file and lists the scenarios
  using each model. The game master may write `hardware/`, still never
  engine code. The generated files join CLAUDE.md's list.
- **`scenario-writing`** gains the hardware block, how to tune presets,
  travel and repair delays, and an example; **`scenario-catalog`** the
  new registries, by generation.
- **The player reference** gains the hardware actions, the sensor's
  observables and the notices: an action acts on a box, a site or a
  part; a technical observable's no data may mean the box is down or
  unreachable, which look the same; the alert form "hardware code"
  (`<part>.status`, `<box>.array` or `<site>.power` against an integer
  code, or no data). **The playtester** learns that "no data" may mean
  unreachable, and to go on site.
- **`scenario-writing`'s tuning notes** are one file per topic
  (capacity, money, customers, hardware) behind an index, each opening
  with a three-line header; its v0.4 example puts a watched office
  beside an unwatched shared rack. A Go test keeps the skill's YAML
  files (the template, each example) passing `archgm validate`, as the
  hardware template passes `archgm hardware check`.
- **Three new scenarios** from the game master's briefs: *the office
  server* (an aging mirrored pair, the first degraded array nobody
  sees without the sensor, spares against a support contract); *the
  power cut* (a UPS whose battery is past its life); *the coworking
  space* (the landlord's outage and ticket, a second site).

## 16. The UI: what v0.4 adds (for ux-writer)

The UI holds no rule: every date, delay, cost and status comes from the
server. **ux-writer designs these before any build chunk implements
them**, extending direction A (Control Room), with component specimens
for the owner's review:

1. **Sites on the map:** boxes grouped by site (and the cloud), each
   site's network gear (switches, lines, a UPS) shown as part of the
   site, not as boxes; the site's kind, local time, power when known.
2. **The player's location:** where the player is, a trip in progress
   and its arrival; going on site.
3. **The asset inventory,** per site: parts with model, kind and status
   ("not known" distinct from "working"); install date and expected
   retirement behind a "more info" control, not on display by default
   (owner's ruling); the failure curve when the GM discloses it;
   spares, orders in transit.
4. **Repairs:** swap, rebuild, ticket, install, each offering the doers
   with the server's delay and cost, the default first; the outcome
   notices.
5. **The shop:** what can be bought now, and a "more" control revealing
   the rest with each reason; ordering with a count; price changes
   from a shortage.
6. **Arrays:** degraded, rebuilding (progress, end), lost; the hardware
   sensor's observables in the alert rule form.
7. **Unreachable vs down:** both "no data" to the player; the design
   must not hint at which.
8. **Money:** the new ledger kinds; service fees in the upcoming 30
   days.
9. **The briefing and the result** naming sites; the result's ledger
   totals for hardware, travel and interventions.
9a. **Objectives:** the new kind `push_prospects_lost_at_most` in the
    player's words (section 15.1), with its progress where the server
    gives one.
10. **The supplier interface:** the company's suppliers (the landlord,
    the ISPs, the vendor), what each covers and its repair clock in the
    server's words; opening a repair ticket on a part with an optional
    "about"; every ticket with its status (open, resolved, no fault
    found, known incident), opened, expected by and closed. Simple
    options; the design should leave room for the cloud's support cases
    later. Worded as repair tickets to suppliers, never as customers'
    support tickets.
11. **Every new notice** worded from its fields, **every new term** in
    the on-screen glossary, from the lexicon.

The E2E parity tests extend to the new actions and their doers, on
each screen that offers them: the Box tab's and the Site tab's
entries, a site's parts' included. No new
runtime dependency is expected.

## 17. Quality, performance and limits

### 17.1 Tests

- Golden replays: v0.1's to v0.3's expected unchanged (section 5), a
  re-recording logged with its reason if a change needs one; new golden
  cases for a degraded array and its rebuild (with and without a URE),
  a power cut with and without a UPS, a switch failure, an internet
  line's ticket, travel and each doer, an order's delivery, a shortage
  event.
- Unit tests for the failure draw (the curve walk against hand-worked
  instants), reachability (every combination of power, switch, line,
  outage, site), the repair clocks across weekends.
- The catalogue: every starting model checked; a catalogue change
  test (a scenario's hash moves only with a model it uses). The
  supplier interface: tickets with each status, a known incident
  during a landlord's outage.
- **The fuzz of canonical JSON is seeded against the real registry**
  (the content package's registration, which the scenario package's
  tests can import without a cycle); the stand-in registry stays for
  the unit tests. The **v0.4 reference scenario** uses `bass`,
  `remembered_hazard`, anniversary billing and an offer with
  `requirements`, plus sites and hardware.

### 17.2 Limits (input)

As in sections 6–7: 4 sites, 64 models per scenario, 8 disks and 2
PSUs per box, 2 switches and 2 lines and 1 UPS per site, 20 spares per
model per site, orders of 1–10, 1,000 catalogue files of 64 KiB.

### 17.3 Performance budget

`first-server` keeps v0.1's budget; the v0.4 reference ticks in ≤ 5 µs
on average and validates in ≤ 3 minutes, as v0.3's. A quiet tick adds
one comparison.

## 18. Kinds of user, access and data

No new kind of user, no new permission: every hardware action is a
player action under v0.2's rules, refused to a watcher and to an ended
game with v0.2's codes; the omniscient view stays the author's. The
game master's new skill writes catalogue files in the repository, an
author-side capability, not a role in the application. v0.2's access
model stands. The project has no data register; v0.4 adds no personal
data.

## 19. Architectural decisions and their reasoning

- **Models are data, kinds are code.** A GM grows the catalogue without
  an engine change; only a new behaviour needs one. Rejected: every
  model a registry entry (each would need a build).
- **On disk, resolved into the scenario.** Reading `hardware/` at load
  spares the GM a rebuild; writing resolved models into canonical JSON
  keeps saves self-contained and hashes honest. Rejected: embedding the
  catalogue in the binary.
- **Reachability as "does not serve".** The flow already fails every
  request through a box that does not serve; network gear decides that,
  so the flow code does not change. Rejected: switches and lines as
  boxes on the map (the topology rule and the flow would widen for
  little).
- **One draw per part at install.** A tick costs one comparison;
  failures stay reproducible and independent. Rejected: a per-tick
  Bernoulli draw; integer hazard tables (float suffices on one
  platform, as the background timing does).
- **Status known only where someone looks.** The player's location and
  the hardware sensor decide what is known; the listing never changes
  with a hidden failure. Rejected: statuses always shown (no lesson in
  watching the hardware).
- **Rebuilds started by the player.** Makes the window of risk a
  decision and keeps the URE lesson visible. Rejected: automatic
  rebuilds on a swap.
- **Power and outages as events.** The background timing already gives
  rates; a site power profile would duplicate it.

## 20. Definition of done

1. Format and `api` stay at 1, saves at format 1; v0.1–v0.3 golden
   replays pass unchanged, or each re-recording is logged with its
   reason.
2. Sites, parts, arrays, power cuts, outages, reachability, location,
   doers, repair clocks and the six actions behave as sections 6–10
   say, each covered by a golden case or a unit test; the supplier
   interface as section 12.2 says.
3. The catalogue under `hardware/` holds the ten starting models; the
   check passes; the scenario's canonical JSON writes them resolved.
4. The shop's marks, `unlock_models` and `catalogue_change` work, for
   models and sizes.
5. The player view, the stream and the API schema carry section 12's
   fields; the box state and upcoming kind are open strings.
6. The validator's additions (section 14) with a fixture per finding.
7. The skill `hardware-catalogue`, its generated references, the GM's
   and the playtester's skills updated; CI's generated check covers the
   new files.
8. The UI's additions (section 16) built from ux-writer's design,
   specimens reviewed by the owner; E2E parity extended.
9. The three scenarios validated and playtested; the v0.4 reference
   within budget, with the richest customer models.
10. The canonical-JSON intent corrected (owner's sign-off, applied at
    preparation); the dead minute type removed with its links moved.
11. The player character document's audit applied: the UI's objective
    words, the catalogue's guidance and the validator's warning in the
    build; the four scenarios' briefings and offers and the game
    master's template and skill by the game master, each scenario
    validated again (launch-week with section 15.1's kind); every committed
    save carrying a reworded scenario re-recorded or replaced, not
    preserved.
12. The objective kind `push_prospects_lost_at_most` (section 15.1)
    built, with its UI words; launch-week uses it.
13. Before any rewording is built, the player character document is
    ingested as declared intent (atoms), with the build plan.

## 21. Known limits, deferred items and open questions

- **Ruled by the owner on 2026-12-10:** the shop's three marks; buying
  protection during play; shared premises lean, with the supplier
  interface; the canonical-JSON correction and v0.4's revisions of
  settled recorded intent (the contract a patch, 0.1.4); saves owe
  nothing to earlier versions until v1.0.
- **Deferred:** on shared premises, carrier-grade NAT and the static
  IP add-on, contended bandwidth, a blocklisted shared IP; in the
  supplier interface, messages, priorities, escalation; cooling and heat, correlated failures, theft and fire;
  memory, RAID controllers, the machine; RAID 6/10 and changing levels;
  slower degraded arrays; data loss (v0.5); other sites and moving
  between them (v0.10); a travel matrix; night and weekend travel; the
  player's time cost; depreciation and a P&L.
- **Ruled on the player character:** launch-week's objective (section
  15.1); pricing not the player's nor consulted on; every offer binds; the
  capacity estimate in v0.6; the board meeting milestone (roadmap,
  unscheduled) for pricing and consultation.
- **Carried, not v0.4's:** newcomer cohorts and a churned-customer pool;
  free basic alerts in v0.6; keeping scenarios from students (v1.0);
  the omniscient view in the UI; watching a playtest live.
