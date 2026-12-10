# Validator

Status: draft v3 (2026-12-09: v0.3, §5, spec D213); v2 (2026-12-08: healthy run, money and teaching
warnings). Feeds the master spec §12; the master spec is authoritative.

`archgm validate <scenario>` is the deterministic gate every scenario
passes before anyone plays it: the GM's, and later an online GM's. It
checks that the file is well-formed, that it runs, that every event fires,
and that each event is felt or goes unnoticed as the GM declared (D20).
Whether the scenario can be won is the playtest's job, not the
validator's ([agents.md](agents.md) §3).

## 1. Stages

Each stage runs only if the previous one passed. All findings of a stage
are reported together, each with its path and, for the file stages, its
line.

| # | Stage | Checks |
|---|---|---|
| 1 | Parse | the YAML subset ([scenario-format.md](scenario-format.md) §1); `format` and `version` known |
| 2 | Schema | every field known and typed; required fields present; values in range; every `kind` and `model` in the engine's registries |
| 3 | References and semantics | ids unique and well-formed; every reference resolves (box sizes and their `for`, line ends, journey steps, event targets, availability entries); `start < end`, span ≤ 366 days; instants in `[start, end)` (`on` may equal `end`); `window.from ≤ window.to`; `timeout ≥ 4 × apdex_t`; `rise_time ≥ fall_time`; each box's `base_mem_mb` at most the `ram_mb` of its size and of every size in its availability list (D99); a crash's `recover_after` given when its `recovery` is `auto`, and only then (D101); each segment's `market_size`, when given, at least its `initial_customers` (D102); the currency has two decimals; each box's size is in its availability list when `resize` is available; at least one objective; the v0.1 topology rule ([scenario-format.md](scenario-format.md) §6) |
| 4 | Idle and healthy runs | two full deterministic runs with no player action, each to the end or to a loss, without an engine error (NaN, infinity, invariant breach): the **idle run**, with every event, and the **healthy run**, with no event at all |
| 5 | Events fire | in the idle run, every event's tick is before the game ended, and the event fired with effect (a crash found its target up) |
| 6 | Felt or unnoticed | for each event, an ablation run: the idle run without that event; the two runs are compared (§2) against the event's `expect` |
| 7 | Determinism | the idle run, repeated, ends on the same state hash |

## 2. Felt and unnoticed

For an event `e`, compare the idle run (all events) with the ablation run
(all events but `e`), minute by minute:

- **unnoticed** holds when the two runs have bit-identical satisfaction at
  every minute, the same customer count at every minute, and the same
  ledger. Exact equality is meaningful because the engine is
  deterministic: an event no customer was exposed to leaves the customer
  state untouched.
- **felt** holds when satisfaction differs by at least 0.01 at some
  minute, or the customer count differs at some minute.
- A difference smaller than that, with identical customer counts, is
  **neither**: the validator rejects it ("the crash at 08:58 is barely
  felt: move it, or declare it unnoticed and move it out of active
  hours"). An ambiguous event teaches nothing.

The comparison is made up to the earlier of the two runs' ends.

## 3. Report

- Human-readable text by default; `--json` gives the same content as a
  JSON document (schema committed under `schema/`).
- **The JSON keeps full precision; the text rounds** (D116): the text
  form and every warning's and finding's message print a measure
  rounded half away from zero, four decimals for a fraction of one,
  three for seconds, one for months and customer-minutes; a nonzero
  measure that rounds to zero prints as `< 0.0001` (its smallest step),
  or `> -0.0001` below zero (D142).
  Warnings and verdicts compare the full values.
- On success: the idle run's summary (outcome, reason, end cash, the
  lowest balance and when it was reached, customers, bad
  customer-minutes); the **runway at zero customers** (the starting cash
  divided by the monthly costs at the start: hosting at the starting
  sizes plus the recurring expenses, in months; from v0.4, the cloud
  boxes' hosting only, plus the service fees, D382); the healthy run's
  summary (outcome, customers at the end, the lowest minute Apdex in
  active time, the mean response time, and the **settle level** of
  satisfaction: its mean over the run's last seven days,
  [customer-model.md](customer-model.md) §2); each event's drawn tick
  (for windowed events), its fired status and its felt measurement
  (maximum satisfaction difference, customers lost to it) (D50).
- **Warnings** do not fail validation; the GM decides:
  - the idle run is already won (the scenario may need no player
    action); an objective is already met at start;
  - the server's utilisation in the idle run never exceeds 50% while
    `resize` is available (resize is pointless);
  - the healthy run has an active minute whose Apdex is below
    `adequacy`, or settles below the churn threshold: customers suffer
    with no incident at all;
  - the Apdex threshold `apdex_t` is less than five times the healthy
    run's mean response time: a healthy service already loses score;
  - the runway at zero customers is longer than the game: bankruptcy
    cannot happen;
  - a felt event fires after the game's last 1st: the customers it costs
    cost no cash within the game (only MRR shows them).
- `--write` stores the JSON report as `scenarios/<id>/validation.json`.
- Exit status: 0 valid, 1 invalid, 2 usage or I/O error.

## 4. Cost

One idle run, one repeat, one healthy run and one ablation run per
event: for the simplest scenario (six weeks, two events) five runs of
about 3.6 million ticks.
Budget in [quality.md](quality.md) §4.

## 5. v0.3: the whole customer state, offers, new warnings (D213)

- **Stage 3** gains the references and rules of v0.3's additions
  (scenario-format §8, the effects' references, offer actions listed
  when an offer exists, renewals inside the game for
  `account_renews`, a push's target a `self_serve` segment).
- **Stage 5, events fire:** a background event fires at least once; a
  conditional event that does not fire in the idle run is a
  **warning** (`conditional_never_fired`), not a finding; an offer
  fires when it opens.
- **Stage 6, felt or unnoticed, on each segment's whole customer
  state.** *Unnoticed*: at every minute, every segment's state is bit
  for bit the same in both runs (satisfaction stocks and memories,
  accumulators, customers, accounts and their term means, the signals'
  delay lines), reputation too, and the ledger is the same. *Felt*:
  some segment's remembered satisfaction `R` differs by at least 0.01
  at some minute, or some customer count, account or ledger entry
  differs. In between: rejected, as v0.1. For v0.1's models `R = S`, so
  v0.1's verdicts do not change.
- **`expect: offered`:** the offer opens in the idle run (stage 5), and
  an **accept run** (the idle run with the offer accepted at the tick
  it opens, at each occurrence for a background offer) runs to its end
  without an engine error. The report gives the accept run's outcome
  and customers beside the idle run's.
- **New warnings:** a felt event that raises no support ticket and no
  social mention in the idle run while some segment has
  `delayed_signals` (the player hears nothing); a contract account that
  does not renew in the healthy run; a push that converts nobody in the
  idle run; a segment's healthy settle level of `R` below its churn
  threshold (per segment now); a segment never active during the game;
  an offer whose accept run ends lost while the idle run does not.
- **Report:** per segment where v0.1 gave one; each renewal's drawn
  `u` and its `p` in the healthy and idle runs (the JSON only, for the
  GM).
- **Cost:** one more run per offer (its accept run). The runs are
  independent and may run in parallel, each on its own goroutine:
  nothing is shared between runs, so determinism holds.
