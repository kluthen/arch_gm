# The hardware catalogue, the shop, and the game master's skill (v0.4)

Status: draft v1 (2026-12-10), branch `v0.4-prep`; owner's rulings
D260, D262, D264, D265, D267; calls D270, D277, D281, D282 (the shop's
marks ruled by the owner, D296; ids and corrections D302). Feeds the v0.4 master spec §4,
§10, §13; the master spec is authoritative. The mechanics the models
feed are in [sites-and-hardware.md](sites-and-hardware.md).

## 1. What it is, and who owns it

The **hardware catalogue** lists every part model the game knows, with
its own data: prices, lead time, service life, failure curve by age
band for each preset, and its kind's parameters. The game master owns
it and grows it; a scenario picks models from it, and may change their
price, lead time and availability for itself (a parts shortage).

It is data, not code: adding a model needs no engine change, only a
file, a check and the regenerated reference (§6). Adding a *kind* (a
memory module, an air conditioner) is engine work, a registry entry
(sites-and-hardware.md §3).

## 2. Where it lives

- One YAML file per model under `hardware/` at the repository root,
  beside `scenarios/`: `hardware/<model id>.yaml`. The id is the file
  name, lowercase kebab-case.
- The loader reads it from disk wherever it reads scenarios (the
  validator, the server, the author path), so a new model is usable at
  once, without rebuilding `archgm`; the game image copies `hardware/`
  beside `scenarios/`.
- **A scenario's canonical JSON writes every model it uses in full,
  resolved** (catalogue data, then the scenario's overrides). A save
  therefore never depends on the catalogue: changing the catalogue later
  changes no recorded game, and the scenario hash names exactly the
  hardware that was played.
- **A model's id keeps its identity** (D302): what it is (its kind, a
  disk's capacity and class) never changes, a different part is a new
  id; its numbers may be corrected in place, and the scenarios using it
  (`archgm hardware check` lists them) are validated again, their saves
  re-recorded as needed (saves owe nothing to earlier versions until
  v1.0, owner's ruling).

## 3. A model's fields

Every model:

| Field | Meaning |
|---|---|
| `id` | the file name |
| `kind` | a part kind (`disk`, `psu`, `switch`, `isp_line`, `ups`) or `support_contract` |
| `label` | the name the player sees, e.g. "4 TB NAS hard drive" |
| `price` | money, paid at order (a part); per month (`isp_line`, `support_contract`) |
| `lead_time` | from order to delivery at the site (a part), or to installation (a line) |
| `life` | expected service life: install date + life = expected retirement date |
| `failure` | `{modern: [...], harsh: [...]}`: each a list of `{from, afr}` age bands, `from` a duration of age (the first `0`), `afr` an annual failure rate in percent; absent for a contract |
| `sources` | the research references the numbers come from |
| `assumption` | text saying what was assumed, required for any unsourced number: a **tuning assumption**, marked as such (owner's ruling D265) |
| `notes` | for the GM: when to use it |

By kind:

| Kind | Fields |
|---|---|
| `disk` | `capacity_gb`, `medium` (`hdd`, `ssd`), `ure_class` (14 or 15: one unreadable bit per 10^k read), `rebuild_mb_s` |
| `psu` | none beyond the common ones |
| `switch` | none beyond the common ones |
| `isp_line` | `repair` `{clock, hours}`; `class` (`consumer`, `pro`, `enterprise`), for the text; its `failure` bands are `{from, per_year}`: outages a year needing a ticket, not a percentage |

| `ups` | `runtime` (minutes the battery holds the site's load; one figure in v0.4) |
| `support_contract` | `response` `{clock, hours}`; covers every part of the box it is attached to; no `lead_time`, `life` or `failure` |

A failure curve's bands are whole: a part older than the last band's
`from` keeps that band's rate.

## 4. In a scenario

```yaml
hardware:
  preset: modern              # or harsh (owner's ruling D262)
  disclose: [failure_curve]   # extra data the player sees (default: none)
  models:                     # the scenario's price list
    - {use: hdd-4tb-nas}
    - {use: ups-1500va, price: "390.00", lead_time: 21d,
       shop: more, reason: "Out of stock at your supplier"}
    - {use: psu-550w, shop: hidden}          # unlocked by an offer or an event
    - id: isp-fibre-local                     # an inline model, for this scenario only
      kind: isp_line
      label: "Local fibre, pro"
      price: "60.00"
      ...
```

- `use` names a catalogue model; any field may be overridden
  (`price`, `lead_time`, `life`, `failure`, kind fields) for this
  scenario. An inline model (no `use`) is a full model, checked as a
  catalogue file is.
- Every model a part, a spare or the shop names must be listed here.
- Every model needs a curve for the scenario's preset (a finding
  otherwise).

## 5. The shop: what the player may buy (O23, O24, ruled)

Owner's ruling D267: the player's catalogue lists only what can be
bought or used now; a "more" control reveals further options under
conditions. The owner confirmed this form (D296): **the GM marks
each entry** with `shop`:

| Mark | The player sees |
|---|---|
| `shown` (default) | the model, its price and lead time; it can be ordered |
| `more` | under "more", with the GM's `reason` it cannot be bought ("out of stock", "your landlord forbids it"); not orderable |
| `hidden` | nothing, until unlocked |

- An offer's new effect `unlock_models` (models → `shown`) and the
  event kind `catalogue_change` (a model's price, lead time or mark,
  from its timing on: a shortage starting or ending) change marks
  during play.
- The same marks apply to sizes (`catalogue.sizes[].shop`, `reason`).
  Without a mark, sizes keep v0.3's reading: a size an offer unlocks is
  hidden until accepted, every other one shown.

A parts-shortage scenario (owner's example) is then data only: the
scenario raises a model's price and lead time, marks another `more`
("none in stock"), and a `catalogue_change` event ends the shortage.

## 6. The game master's skill `hardware-catalogue`

A skill dedicated to adding catalogue entries (owner's ruling D260),
beside `scenario-catalog` and `scenario-writing`:

```
.claude/skills/hardware-catalogue/
  SKILL.md      the procedure (hand-written)
  models.md     every model, by kind, with its numbers (generated)
  kinds.md      every part kind's fields, units, ranges (generated)
  template.yaml a model to copy, one per kind in comments
```

The procedure: start from a need (a scenario wants a cheaper disk, an
enterprise line); look for an existing model in `models.md`; if none
fits, copy the template, fill every field, cite the research note's
references in `sources` or mark `assumption` with what was assumed;
never change what a model is (a different part is a new id), while its
numbers may be corrected in place (D302); run
`archgm hardware check` (every file valid, every curve covering both
presets, the scenarios using each model); `make generate`; validate
every scenario that uses the model.

`models.md` and `kinds.md` are generated by `archgm catalog --audience
hardware` (the kinds from the registries, the models from `hardware/`)
and checked by CI's generated job like the other references; they join
CLAUDE.md's list of generated files. The game master's agent definition
names the skill and allows it to write `hardware/`, still never engine
code.

## 7. The starting catalogue (D282)

Numbers from the research note on on-prem hardware (§1–§6, references
`HW-*`); every unsourced one marked `assumption` (D265). Prices are
game prices, rounded, labelled as such.

| Model | Kind | Price | Lead time | Life | modern AFR | harsh AFR | Source |
|---|---|---|---|---|---|---|---|
| `hdd-4tb-nas` | disk, 4,000 GB, URE 14, 150 MB/s | 110.00 | 3 d | 5 y | 1.3% to 8 y, 2.5% to 10 y, 4.25% after | 3% year 1, 6% to 3 y, 9% after | HW-01, HW-02, HW-03, HW-04, HW-08 |
| `hdd-4tb-pro` | disk, 4,000 GB, URE 15, 180 MB/s | 160.00 | 3 d | 5 y | as above | as above | same |
| `ssd-1tb` | disk, 1,000 GB, ssd, URE 15, 400 MB/s | 120.00 | 3 d | 5 y | 1% flat | 2.5% flat | HW-05 (replacement over 4 years); rates an assumption |
| `psu-550w` | psu | 80.00 | 3 d | 7 y | 1% | 2% | assumption (no primary source, HW-07 "other") |
| `switch-8p` | switch | 60.00 | 2 d | 8 y | 2% | 5% | HW-19 (datacenter floor); office rate an assumption |
| `ups-1500va` | ups, 50 min | 450.00 | 5 d | 4 y | 2% to 3 y, 10% to 5 y, 30% after | 5% to 2 y, 20% to 4 y, 40% after | HW-14, HW-15; curve an assumption |
| `isp-consumer` | isp_line, best effort `{business, 27}` | 35.00 / month | 10 d | — | 1 outage a year | 2 a year | HW-17; rates an assumption |
| `isp-pro` | isp_line, `{business, 9}` | 70.00 / month | 10 d | — | 1 | 2 | HW-17; rates an assumption |
| `isp-enterprise` | isp_line, `{always, 4}` | 400.00 / month | 30 d | — | 0.5 | 1 | HW-17; rates an assumption |
| `support-nbd` | support_contract, `{business, 9}` | 25.00 / month | — | — | — | — | HW-27; price an assumption |

An internet line's "life" does not apply (no expected retirement); its
curve is flat. Repair hours: best effort as three business days is an
assumption.
