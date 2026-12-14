# Scenario format and registries

Status: draft v6 (2026-12-14: `workload` reserved, §3, spec D506); v5 (2026-12-10: a site's `sensors`, §9, spec D366); v4 (2026-12-09: v0.3's additions, §8, spec D201–D211); v3 (2026-12-08: input limits, D64). Feeds the master
spec §10; the master spec is authoritative.

The scenario file is the only contract between the game master and the
engine. It is self-contained: seed, company, customers, architecture,
catalogue, economy, availability, objectives, events. A game is that file
plus the player's action log.

## 1. Authoring format and schema — D5

- **Authored in YAML**, one file, `scenarios/<id>/scenario.yaml`. YAML
  because an LLM writes it and a human reviews it: multi-line text for the
  briefing and notes, comments, less punctuation.
- **A strict subset of YAML.** The loader reads the YAML node tree and
  rejects anchors, aliases, merge keys, explicit tags, duplicate keys and
  multi-document files before decoding; decoding rejects unknown fields.
  Every rejection names the line and the path (`events[1].timing.window.to`).
- **Bounded before it is parsed** (D64). A scenario is untrusted input
  (an LLM writes it, and the online stage will take uploads): a file
  over 1 MiB is refused before parsing, and nesting deeper than 32 is
  refused (`go.yaml.in/yaml/v4`'s `loaderlimits` plugin stops the
  parser there; should it prove unsuitable, the loader checks the
  depth itself while it walks the node tree, the size cap bounding
  what the parser builds; a v0.1 scenario nests about six deep). A scenario given as JSON is
  decoded with unknown fields refused and anything after the document
  rejected.
- **Canonical form is JSON.** After loading, the engine works on a typed
  Go value. Its canonical JSON encoding (keys in schema order, defaults
  filled in, numbers as decimal strings) is what saves embed and what the
  scenario hash (SHA-256) is taken over. A scenario can also be given as
  that JSON. One exception (spec D234): a recurring expense's `due` is
  written only when it is `last_working_day`, so v0.1 scenarios keep
  their hash; loading fills the default back.
- **The schema is defined in Go** (types plus each registry entry's
  parameter specification) and is the authority. `archgm schema` emits a
  JSON Schema (draft 2020-12) from it, committed at
  `schema/scenario-v1.schema.json` for editors and for the GM's reference;
  CI fails if the committed file differs from the generated one.

## 2. Format version — D5

- Every file starts with `format: archgm/scenario` and `version: 1`.
- **The version changes only on an incompatible change:** a field
  renamed, removed, or given another meaning. Additions do not change it:
  a new registry entry (an event kind, a component), a new optional field
  or block. An older engine meets an addition as an unknown kind or field
  and rejects the file loudly, which is the behaviour wanted.
- An engine accepts the versions it knows and rejects any other loudly:
  "scenario format version 2 is newer than this engine (archgm 0.1.0)
  supports (1)". It never guesses.
- An unknown `kind`, model, field or reference is rejected with the list
  of what this engine knows, so a scenario written for a newer engine fails
  loudly on an older one.

## 3. Values — D6

| Value | Syntax | Notes |
|---|---|---|
| Identifier | `[a-z][a-z0-9-]{0,39}` | unique within its block; boxes and segments share one namespace (from v0.4, parts and sites too: v0.4 master spec §6.3); `customers`, `mrr`, `cash`, `unbilled`, `time`, `journey` are reserved (observable names), joined by `social` (v0.3) and `workload` (v0.5, spec D506) |
| Decimal | a YAML number or string, read from its **text** into an exact decimal, then converted once to the engine's type | `0.5`, `"0.03"`; no exponents, no `.inf`/`.nan` |
| Money | a string, at most six decimals | `"49.00"`; converted to micro-units, within the field's range ([economy.md](economy.md) §1) |
| Integer | a YAML integer | within the parameter's range |
| Duration | a string of integer-and-unit parts, units `ms`, `s`, `m`, `h`, `d` | `"90s"`, `"1h30m"`, `"3d"`; `ms` only where the parameter is a latency; otherwise whole seconds |
| Instant | RFC 3339, UTC (`Z`), whole seconds | `"2027-01-20T10:30:00Z"`; must lie in `[start, end)` unless stated; `start` and `end` themselves on whole minutes |
| Text | a string (block scalars allowed) | `briefing`, labels, notes |

## 4. Structure

```yaml
format: archgm/scenario
version: 1
id: first-server                 # same as the folder name
title: "Ten customers, one server"
seed: 4242
start: "2027-01-04T00:00:00Z"
end:   "2027-02-15T00:00:00Z"
currency: USD

briefing: |                      # shown to the player at start
  You run Ledgerly, invoicing for small bakeries...
gm_notes: |                      # never shown to the player
  The night crash teaches that only perceived failures count...

catalogue:                       # what can be bought, with prices
  sizes:
    - {id: vm-1, for: server,   vcpu: 1, ram_mb: 2048, disk_gb: 40, price_per_month: "15.00"}
    - {id: vm-2, for: server,   vcpu: 2, ram_mb: 4096, disk_gb: 80, price_per_month: "30.00"}
    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}

architecture:
  boxes:
    - {id: app, kind: server,   label: "App server", size: vm-1}
    - {id: db,  kind: database, label: "Database",   size: db-1}
  lines:
    - {from: bakeries, to: app}
    - {from: app, to: db}

customers:
  segments:
    - id: bakeries
      kind: self_serve
      label: "Bakeries"
      initial_customers: 10
      price_per_month: "49.00"
      utc_offset: "+01:00"
      activity:      {model: weekly_table, weekdays: [0,0,0,0,0,0,0,0,0.3,1,1,1,0.8,1,1,1,1,1,0.3,0,0,0,0,0],
                      weekend: [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]}
      journey:       {model: request_response, requests_per_customer_per_second: 0.5,
                      apdex_t: "500ms", timeout: "30s",
                      steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]}
      satisfaction:  {model: asymmetric_stock}          # all defaults
      churn:         {model: linear_hazard}
      acquisition:   {model: steady_rate, per_month: 4}

economy:
  starting_cash: "800.00"
  overdraft: "0.00"
  recurring_expenses:
    - {id: tools, label: "Domain, e-mail, accounting", amount: "40.00"}

availability:
  actions: [restart, resize]
  sizes: {app: [vm-1, vm-2], db: [db-1]}

objectives:
  - {kind: survive}
  - {kind: customer_count, params: {at_least: 8}}

events:
  - id: night-crash
    kind: crash
    target: app
    timing: {at: "2027-01-12T02:00:00Z"}
    params: {recovery: auto, recover_after: "25m"}
    expect: unnoticed
  - id: day-crash
    kind: crash
    target: app
    timing: {window: {from: "2027-01-20T09:00:00Z", to: "2027-01-20T14:00:00Z"}}
    params: {recovery: manual}
    expect: felt
```

Component parameters (`boot_time`, `base_mem_mb`, `mem_per_inflight_mb`,
`max_queue`) are optional per box under `params:`, with the component's
defaults ([catalogue.md](catalogue.md) §1).

### Typed entries

Everything that varies by type has the same shape: an `id` where it can be
referenced, a `kind` (or, for a segment trait, a `model`) naming a
registry entry, and that entry's parameters, either inline (a segment's
kind parameters, segment traits) or under `params:` (boxes, events,
objectives). A `params:` block may be left out: an absent block is an
empty one, so every parameter takes its default and a required one is
reported missing. The schema of the parameters is the registry entry's.

### Activity tables

`weekly_table` takes two 24-value lists, `weekdays` (Monday to Friday)
and `weekend`, one value per local hour `00`–`23`, each in `[0, 1]`. The
value applies for the whole hour (no interpolation in v0.1).

## 5. Registries — D21

Every type the format can name is an entry in a registry. v0.1's
registries and their entries are in [catalogue.md](catalogue.md):

| Registry | v0.1 entries | Named in the file by |
|---|---|---|
| components | `server`, `database` | box `kind` |
| segment kinds | `self_serve` | segment `kind` |
| segment trait models | `activity: weekly_table`, `journey: request_response`, `satisfaction: asymmetric_stock`, `churn: linear_hazard`, `acquisition: steady_rate`, `billing: monthly_calendar` | trait `model` |
| actions | `restart`, `resize` | `availability.actions` |
| event kinds | `crash` | event `kind` |
| event timings | `at` (fixed), `window` (windowed) | the key under `timing` |
| objectives | `survive`, `customer_count`, `keep_cash_above` | objective `kind` |
| sensors | `host_metrics_basic`; `hardware_health` (v0.4) | `host_metrics_basic` implicit on every box; a hardware sensor by a site's `sensors` (v0.4) |
| notice kinds | see [catalogue.md](catalogue.md) §7 | (engine output) |
| ledger entry kinds | `subscription_revenue`, `hosting_charge`, `recurring_expense` | (engine output) |

**Each registry entry carries** (the extensible-registry rule):

1. a name, unique in its registry, never reused with another meaning;
2. a typed parameter specification: name, type, unit, range, default,
   whether required;
3. its engine implementation, behind the registry's Go interface;
4. its documentation: a one-line summary, what it teaches, guidance for
   the GM (when to use it, typical values), and what a player sees of it.
   A unit test fails on any entry missing one of these.

From (2) the schema is generated; from (4) the GM's catalogue and the
player's reference are generated ([agents.md](agents.md) §4).

**Changing an entry incompatibly means a new entry** with a new name
(`churn: peak_end_hazard` beside `linear_hazard`), never a silent change of
meaning. Old scenarios keep working, or fail loudly when an entry is
retired.

**Segment traits are models.** A segment is a kind plus one model per
trait (activity, journey, satisfaction, churn, acquisition, billing). The
segment kind lists which traits it requires and which models it accepts.
This is how v0.3 brings contract segments, peak-end satisfaction or Bass
acquisition: new models beside v0.1's, chosen per segment.

## 6. v0.1 topology rule — D37

The format describes boxes and lines in general (a **line** connects a
segment to a box, or two boxes; requests flow along it). The v0.1
engine accepts exactly: one segment, one `server` box, one `database`
box, lines `segment → server → database`, and a journey whose steps are
the server then the database. Any other topology is rejected by the validator with
"topology not supported by this engine version". Later versions widen the
rule without changing the format.

## 7. Scenario folder

```
scenarios/<id>/
  scenario.yaml            the scenario (authoritative)
  brief.md                 the brief the GM was given, and its design notes
  validation.json          the last validator report (written by archgm validate --write)
  playtest/
    report.md              the playtester's report
    summary.json           the launcher's author-side summary of every game played
    games/<n>.save.json    every game of the playtest, in order
    solution.save.json     the reference solution: a copy of the chosen won game
```

The id is the folder name. Everything here is versioned in git; there is
no sealed part in v0.1 (D31): the event schedule lives in `scenario.yaml`
and `gm_notes`, and keeping it from the player is the interface's job
([visibility-and-availability.md](visibility-and-availability.md)).

## 8. v0.3: what the format gains (D201, D202)

All additions: `format: archgm/scenario`, `version: 1` stays.

- **Segments:** 1 to 8; the `contract` kind with its `accounts`;
  optional `active: false` (a segment an offer activates); new trait
  models (`journey_mix`, `peak_end`, `remembered_hazard`, `bass`,
  `anniversary`, `contract_invoice`, `logistic_renewal`,
  `delayed_signals`, `none`) and two new traits, `renewal` and
  `signals` ([customer-model.md](customer-model.md) Part II).
- **`customers.reputation`**, optional: `initial`, `spike_damage`,
  `recovery_half_life`.
- **Economy:** a recurring expense's `due`.
- **Events:** `target` required or refused by kind; kinds
  `opportunity`, `marketing_push`; timings `background`, `when`;
  `expect: offered` ([opportunities-and-events.md](opportunities-and-events.md)).
- **Objectives:** `on` and `during` on every kind but `survive` and
  `account_renews`, which refuse both; kinds
  `mrr_at_least`, `customers_lost_at_most`, `account_renews`.
- **A new registry, offer effects**; the registry table grows to
  eleven.
- **The v0.3 topology rule** replaces v0.1's: 1 to 8 segments, exactly
  one `server` box and one `database` box, a line from every segment to
  the server and one from the server to the database; every journey's
  steps are the server, then optionally the database. Anything else:
  `topology_not_supported`, as before.
- **Limits:** 6 journeys per segment, 100 accounts per contract segment
  (those offers add included), 64 events, 1,000 background occurrences
  in all, 16 effects per offer, 32 objectives including those offers
  add. The file's 1 MiB and depth 32 caps stay (a v0.3 scenario nests
  about nine deep: an offer's inline objective).
- **Reserved identifiers** gain `social`.

## 9. v0.4: what the format gains (D268–D277)

All additions: `version: 1` stays. Details in
[sites-and-hardware.md](sites-and-hardware.md) and
[hardware-catalogue.md](hardware-catalogue.md).

- **`hardware`**, an optional top-level block: `preset`, `disclose`,
  `models` (catalogue models by `use`, with overrides, or inline),
  `sites` (kind, label, UTC offset, business hours, travel, remote
  hands, contractor, the site's parts, spares, `sensors`) and
  `player_at`.
- **A site's `sensors`** (spec D366): the hardware sensors that cover
  it, `hardware_health` in v0.4, e.g. `sensors: [hardware_health]`;
  none by default. Stage 3 refuses a name that is not a hardware
  sensor (an unknown one, or `host_metrics_basic`, which is every
  box's) and a name given twice. Canonical JSON: written after
  `spares`, in the file's order, only when the list is not empty, so a
  scenario without it keeps its hash.
- **A box's optional `site`** and, with it, `hardware`: its array
  (`level`, disks), its power supplies, its `support` contract, its
  `reinstall_time`. A box with a site keeps its `size` for capacity.
- **Sizes:** optional `shop` and `reason`.
- **Events:** kinds `part_failure` (target a part), `power_cut` and
  `network_outage` (target a site), `catalogue_change` (no target);
  an event's target may now name a part or a site, by kind.
- **Offer effects:** `unlock_models`.
- **New registries:** site kinds, part kinds, array levels, supplier
  kinds (fifteen in all). A shared site's `landlord` and a line or
  contract model's `provider` name its supplier (D298).
- Canonical JSON: every v0.4 field is written only when present or away
  from its default, so a v0.1–v0.3 scenario keeps its hash; the models a
  scenario uses are written resolved, in full.
- The topology rule is unchanged (one server, one database); the two
  may stand on different sites.
