---
name: scenario-writing
description: Use whenever an arch_gm scenario is written from a brief, changed, or tuned — writing scenarios/<id>/scenario.yaml and brief.md, choosing the lesson and its events, setting the customers, capacity, Apdex threshold and economy, the sites and their hardware, the boxes' call trees, gates and workloads, the data, its growth, backups, tiers and loss events, running archgm validate until it passes and its warnings are understood, and checking a player's line of play on the author path. Holds the procedure, the template scenario (template.yaml), a v0.3 example (example-v03.yaml), a v0.4 example with sites and hardware (example-v04.yaml), a v0.5 example with more boxes and data durability (example-v05.yaml) and the tuning notes, one file per topic (tuning-capacity.md, tuning-money.md, tuning-customers.md, tuning-hardware.md, tuning-data.md), indexed by tuning.md.
---

# Scenario writing

The procedure for writing a scenario from a brief, and for handing it
over only once the validator passes. The kinds, models and their
parameters are in the `scenario-catalog` skill's `catalog.md`; the
format is master spec section 10; the part models are in the
`hardware-catalogue` skill's `models.md`. The numbers are set with this
skill's tuning notes, one file per topic: `tuning-capacity.md` (load,
the Apdex threshold, time zones, a heavy journey), `tuning-money.md`
(the reference P&L, the end, cash timing), `tuning-customers.md` (what
outages cost, memory and word of mouth, signals, contracts, pushes,
offers) and `tuning-hardware.md` (presets, the shop, travel and repair
delays, arrays, the sensor, hardware events) and `tuning-data.md` (box
names, data growth, tiers, loss rates, backups' money, policies);
`tuning.md` is their
index, naming each section's file, and holds "Tuning on the author
path". `template.yaml` is the scenario to copy; `example-v03.yaml`,
beside it, shows v0.3's mechanics written out (several segments, a
journey mix, the full customer model, signals, contracts, cash timing,
a marketing push, an offer), and `example-v04.yaml` v0.4's (two sites,
mirrored disks, a UPS, spares, a support contract, the hardware sensor
on one site, the hardware events, a shortage) and `example-v05.yaml`
v0.5's (six boxes, call trees, a gate, workloads, a heavy journey, data
with a tier and policies, a data-loss event): take from them the blocks
a brief needs.

`archgm` below is the engine's command line, `bin/archgm` from the
repository root, built by `make build`. Every command named here is
listed by `archgm help`, and `archgm <command> --help` gives its flags.

## What a scenario folder holds

```
scenarios/<id>/
  scenario.yaml      the scenario: the only file the engine reads
  brief.md           the brief as given, and the design notes
  validation.json    the last validation report (archgm validate --write)
```

The id is the folder's name, lowercase letters, digits and dashes,
starting with a letter, at most 40 characters. The playtest adds a
`playtest/` folder later; the game master never writes in it. There is
no briefing file: the player's briefing is `scenario.yaml`'s `title`
and `briefing`, the text the player sees when the game starts.

## The procedure

1. **Read the brief.** Note what it fixes (the business, the customers,
   the architecture, the length, the objectives, the events) and what it
   leaves to you. If it needs something the catalogue lacks (a kind of
   box, event, action or objective, a parameter), stop: report it to the
   owner as a request, naming what is missing and what the scenario
   would use it for. Never work around a missing mechanic, and never
   change engine code.

2. **Choose the lesson and the events that teach it.** One lesson, said
   in a sentence the player could repeat afterwards. For each event:
   what it teaches, when it fires (an `at` instant, or a `window` the
   seed draws from, a `background` rate, or a `when` condition), whether
   customers should feel it (`expect: felt`) or not (`expect:
   unnoticed`), or, for an offer, `expect: offered`, and what a good
   player does about it. Look each kind up in `catalog.md` (its "When to
   use" and "Typical values"), and the lesson in "v0.3's lessons" or
   "v0.4's lessons" below.

3. **Write `brief.md`:** the brief, quoted as given; then the design
   notes: the lesson, each event and its purpose, the line of play
   expected to win and the one expected to lose, the reference P&L
   (`tuning-money.md`), and anything the warnings will say and why it is
   accepted. Keep adding to the notes as you tune: they are your working
   notes, kept beside the scenario.

4. **Write `scenario.yaml` from the template.** Copy
   `template.yaml` to `scenarios/<id>/scenario.yaml`, set `id` to the
   folder's name, and change every value to fit the brief, block by
   block, with the tuning notes (each section named below is in the
   file `tuning.md`'s index gives for it):
   - `title` and `briefing`: spoken to the player character, the
     company's technical co-founder, "you": they built the platform,
     run it and pay for it, and approve the deals put to them
     (`specs/player-character.md` §1–§4). The business, its customers
     and what they expect, who brings the deals and campaigns the
     scenario puts to the player (sales, a co-founder, the customer, a
     vendor, marketing), and the objectives. Never the events, their
     times, or what the player should do. An offer's text names who
     brings it too: the player approves or declines, never negotiates,
     and never designs a campaign.
   - the objectives, worded by rule OW (`specs/player-character.md`
     §6): only what the player owns (staying in business, cash,
     customers kept, accounts renewed, revenue kept, a deal they
     approved carried); a customer count is a floor, "keep at least 8
     of your 10", and losses are better bounded with
     `customers_lost_at_most`; a figure above the start only when an
     offer in the scenario can bring it, the briefing saying who brings
     such deals (else the validator warns `customer_count_above_start`);
     someone else's target named as theirs, with the player's part
     stated ("Marketing aims at 75 shops by 15 March"); a launch judged
     by `push_prospects_lost_at_most`, never by a customer count reached
     through the push; the player's verbs: keep, stay, hold, renew.
   - `gm_notes`: the lesson and each event's purpose; never shown to the
     player.
   - `start` and `end`: whole minutes, UTC; mind "Ending after a 1st"
     in `tuning-money.md`.
   - the sizes, the boxes and their lines: 1 to 8 segments and the
     boxes the map needs (servers, databases, object storage), named
     as in the trade, `api-gateway-1`, `db-auth-1` ("Naming boxes", in
     `tuning-data.md`; guidance only), and a line wherever a call
     goes, from each segment to the box it enters at ("Segments and time
     zones"). Beyond the customers, a `third_parties` entry and
     `workloads` load the boxes with traffic of their own.
   - each journey's call tree: `steps` with `id` and `from`, `mem_mb`
     and `io_ops` where the lesson is a heavy call, `requires` for a
     gate ("A heavy journey", in `tuning-capacity.md`).
   - the data a database holds, `data: {id, label, gb, targets}`, its
     growth by `writes_kb` (about 100 MB per active user a year), the
     object storage and the `policies` that copy it, the tier it must
     meet ("Data growth", "Tiers: RPO and RTO", "What a backup costs",
     "Policies, tests and the policy editor", in `tuning-data.md`).
   - `hardware`, when a box stands on a site: the preset, where the
     player starts, the models and their shop marks, the sites; and on
     each site box its `site` and `hardware` (array, power supplies,
     support contract). See "The hardware block" below ("Presets", "The
     shop and shortages", "Travel and hands", "Repair delays", "Arrays
     and rebuilds", "The sensor").
   - each segment: its kind (`self_serve`, or `contract` with its
     accounts), customers, price and time zone, its activity table, its
     journey or journey mix ("Capacity", "The Apdex threshold", "A heavy
     journey"), its satisfaction, churn, acquisition, billing and
     signals models ("What outages cost", "Memory, word of mouth and
     reputation", "Signals", "Contracts and the renewal draw").
   - `economy` ("The reference P&L", "Backups' money", "Cash timing"),
     `availability` (`accept_offer` and `decline_offer` when there is
     an offer; the hardware actions when there are sites; `backup`,
     `set_policy` and `restore` when there is data to keep),
     `objectives` (`rpo_met` and `rto_met` for a tier), `events`
     ("Marketing pushes", "Offers", "Hardware events", "Loss rates").
   Leave a parameter out to take its default; set it only when the
   lesson needs another value, and say why in `gm_notes`.

5. **Validate, read the report, iterate.**

   ```
   archgm validate scenarios/<id>/scenario.yaml
   ```

   Exit 0 is valid, 1 invalid, 2 a usage or I/O error. An invalid
   scenario's findings each give a code, the path in the file and, for
   the file stages, the line: fix them all, then run it again. A valid
   one's report gives the idle run (every event, no player action), the
   runway at zero customers, the healthy run (no event, no action),
   each event's tick and how strongly it was felt, and the warnings.
   Iterate until it passes and every warning is either fixed or
   understood and explained in `brief.md`. Check in particular:
   - the idle run is lost when the lesson needs the player to act;
   - the healthy run is won, its settle level is above the churn
     threshold, and its lowest active Apdex is above `adequacy`;
   - each event fired with effect and is felt or unnoticed as declared,
     clearly (an event barely felt is rejected: move it);
   - each offer's accept run ends as the design notes say, beside the
     idle run's outcome;
   - each renewal's drawn value and probability, in the healthy and idle
     runs (`--json`), fit the lesson;
   - with sites, the hardware failures drawn in the idle run (the
     background, beside the scripted ones) and the `hw_` warnings
     (`tuning-hardware.md`).

6. **Tune on the author path.** Step a game with the `archgm author`
   commands, in the omniscient view, playing the line you expect to win
   and the line you expect to lose; read `archgm replay --stream` to see
   when satisfaction fell and customers left. Change the scenario and
   validate again until each line ends as the design notes say.
   `tuning.md`, "Tuning on the author path", has the commands.

7. **Stop.** Write the final report into the folder and hand it over:

   ```
   archgm validate scenarios/<id>/scenario.yaml --write
   ```

   It writes `scenarios/<id>/validation.json`. Hand over only a scenario
   whose last validation passed. Tell the owner the lesson, the events,
   the warnings left and why, and what the author path showed. The
   playtest comes next, and it is not yours: the owner starts it, and the
   playtester plays the scenario blind to check that it can be won.

## v0.3's lessons

Each lesson v0.3 can teach, the mechanic that teaches it, and its
tuning note:

| Lesson | Mechanic | Tuning note |
|---|---|---|
| A server's night is someone's office hours | several segments, each its `utc_offset` and activity table | `tuning-capacity.md` "Segments and time zones" |
| A rare, heavy operation is most of the load | `journey_mix` with a heavy journey | `tuning-capacity.md` "A heavy journey" |
| Customers judge by the worst moment and count incidents | `peak_end`, `remembered_hazard`, `bass` | `tuning-customers.md` "Memory, word of mouth and reputation" |
| A business hears of an outage late, before or without monitoring | `delayed_signals`: tickets, mentions, refunds | `tuning-customers.md` "Signals" |
| Contracts decide late, on the whole term | a `contract` segment, `logistic_renewal`, `account_renews` | `tuning-customers.md` "Contracts and the renewal draw" |
| Cash, not profit, decides survival | `anniversary`, `contract_invoice`, payroll on `last_working_day` | `tuning-money.md` "Cash timing" |
| A launch is a flash crowd on servers sized for normal days | `marketing_push`, announced ahead or not; judged by `push_prospects_lost_at_most` | `tuning-customers.md` "Marketing pushes" |
| A deal is a trade-off with a deadline | `opportunity`, its effects and an objective it attaches | `tuning-customers.md` "Offers" |

A scenario teaches one of them, or two that meet (a crash at night for
one segment and in office hours for another, heard through tickets).
Every v0.3 mechanic is off unless the scenario selects it: a scenario
that names only v0.1's models plays exactly as v0.1.

## v0.4's lessons

Each lesson v0.4's sites and hardware can teach, the mechanic that
teaches it, and its tuning note in `tuning-hardware.md`:

| Lesson | Mechanic | Tuning note |
|---|---|---|
| Hardware fails, and more often with age | `installed` dates, the preset, `part_failure` | "Presets", "Hardware events" |
| Whoever goes there repairs a server in the office | a site's `travel`, `remote_hands`, `contractor`; `player_at` | "Travel and hands" |
| Repair time is the real cost of owning hardware | `spares`, the shop's lead times, a `support` contract, a shortage | "The shop and shortages", "Repair delays" |
| A mirror buys time, not safety | `raid1` or `raid5`, the sensor granted or not, a rebuild's read errors | "Arrays and rebuilds", "The sensor" |
| From afar, an unreachable server looks like a dead one | one switch, one line, `network_outage` | "The sensor", "Hardware events" |
| A UPS covers short cuts, and its battery wears out silently | a UPS, its install date, `power_cut` | "Hardware events" |
| The landlord's network is not yours | a `shared` site, its `landlord`, `open_ticket` | "Repair delays" |

A scenario with no `hardware` block plays exactly as v0.3; every site,
part and hardware event is off until the scenario writes one.

## v0.5's lessons

Each lesson v0.5's boxes and data can teach, the mechanic that teaches
it, and its tuning note:

| Lesson | Mechanic | Tuning note |
|---|---|---|
| The gateway's failure takes down boxes that look healthy | a call tree through `api-gateway-1`; a box down while the others idle | `tuning-capacity.md` "A heavy journey" |
| Login is a tiny share of requests and the most critical | `requires`, a gate | `tuning-capacity.md` "A heavy journey" |
| A rare heavy call is the memory or the disk's whole load | `mem_mb`, `io_ops`, `io_kb` | `tuning-capacity.md` "A heavy journey" |
| A batch at night loads the database the day depends on | a `workload`, scheduled | `tuning-capacity.md` "A heavy journey" |
| A mirror is not a backup | `data_deleted`, a policy, a restore | `tuning-data.md` "Loss rates" |
| A copy never restored is a hope | `backup_broken`, `test_every` | `tuning-data.md` "Policies, tests and the policy editor" |
| A tier is what the business requires, not what you have | `targets`, `rpo_met`, `rto_met` | `tuning-data.md` "Tiers: RPO and RTO" |
| What the attacker cannot delete survives | `ransomware`, `object_lock`, carried disks | `tuning-data.md` "Loss rates" |
| Backups cost money and capacity | object storage, egress, courier | `tuning-data.md` "What a backup costs" |

A scenario with no workload, gate, data or policy plays as before: every
v0.5 mechanic is off until the scenario writes it.

## The hardware block

`example-v04.yaml` writes every piece out; master spec section 7.4 is
the format, `catalog.md` has the part kinds, array levels, site kinds,
the hardware actions and events, and `models.md` the models.

- **`hardware.models`** lists every model a part, a spare, an offer or
  an event names: `{use: <id>}` takes a catalogue model as it is, with
  any field overridden for this scenario (its price, lead time,
  failure, the shop's `shop` and `reason`). A model the catalogue lacks
  is added to `hardware/` with the `hardware-catalogue` skill, never
  written inline to avoid that work.
- **`hardware.sites`**, at most 4: an `office` (the company's own network)
  or a `shared` site (the landlord's network), each with its
  `utc_offset`, `travel`, optional `remote_hands`, `contractor`,
  `business_hours` and, for a shared site, `landlord`; its `parts`
  (switches, internet lines, a UPS), its `spares` and its `sensors`.
- **`sensors: [hardware_health]`** on a site lets the player watch its
  parts, arrays and power. Grant it when the lesson is what watching
  the hardware buys; leave it out when the lesson is that an unwatched
  mirror fails in silence. Coverage is per site, so one scenario can
  set a watched office beside an unwatched rack. None by default.
- **A site box** gains `site` and `hardware`: its array (`single`,
  `raid1`, `raid5`, the disks), one or two power supplies, an optional
  `support` contract and its `reinstall_time`. Its size costs 0.00 and
  is its only size in `availability.sizes`; a site box is not resized.
- **`availability.actions`** lists the hardware actions the lesson
  needs: `go_on_site`, `swap_part`, `rebuild_array`, `order_part`,
  `install_part`, `open_ticket`.
- **Part, site, box and segment ids share one namespace**, and
  `elsewhere` is reserved for `player_at`.

## Rules

- Write only in `scenarios/<id>/`, and in `hardware/` through the
  `hardware-catalogue` skill when a scenario needs a model the
  catalogue lacks. Read anything else (the spec, the catalogue, the
  engine's code, other scenarios), change nothing else.
- A scenario is untrusted input to the engine: at most 1 MiB, no YAML
  anchors, aliases, merge keys, tags or duplicate keys.
- Comments in `scenario.yaml` are welcome; they change nothing in the
  scenario hash.
- Use the terms of `docs/lexicon.md` in the briefing, the notes and
  `brief.md`: the player should leave knowing the words of the trade.
- Every value comes from the brief or from a reason written in
  `brief.md`; none is copied from the template because it was there.
