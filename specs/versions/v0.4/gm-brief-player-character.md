# The game master's brief: the player character's rewordings (G7)

Status: v1 (2026-12-11), gate G7 of the v0.4 [build plan](build-plan.md),
for chunk 23. Written by spec-writer in the owner's stead (spec D402,
D404; call W45 for the owner's end review, G8).

**For:** the `game-master` agent (Part A), and chunk 23's owner (Part B
and Part C). Part A changes scenario files only, as the game master's
stance requires; Part B changes the game master's own skill files,
which the game master may not write, so chunk 23's owner applies it as
given here, word for word; Part C is the chunk owner's housekeeping.

**Why.** v0.4 writes down who the player plays: the technical
co-founder of a small software company, who owns the platform and what
it costs and approves the deals put to them, but not sales, marketing
or pricing ([player-character.md](../../player-character.md) §1–§5).
Objectives follow rule OW (§6, read it). The audit (§7, rows A8–A13)
found four places where the scenarios and your template put to the
player a target that is not theirs, or word a floor as a reach. This
brief fixes those, and only those.

**What does not change.** Every scenario's lesson, events, timings,
seed, sizes, customers, prices, economy and availability stay as they
are. In first-server and big-deal, only text changes (briefing, offer
text) and the scenario plays exactly as before. Launch-week alone
changes its objectives (spec D307, D404). `two-time-zones` has no row:
leave it untouched. Keep each briefing's paragraphs and their count
(launch-week's gains one); change only the sentences given. The
openings "You run …" stay: a founder runs the company, and the audit
found no departure there.

## Part A: the scenarios (the game master)

For each scenario: edit `scenario.yaml` as given; in `brief.md`, update
"The objectives" (and any design note the change makes wrong), and add
at the end a short section "v0.4 rewording (player character)" citing
this file, saying what changed and why (rule OW, the audit row);
"The brief, as given" stays as it was. Then `bin/archgm validate --write
scenarios/<id>/scenario.yaml` until it passes, every warning understood
in `brief.md`.

### A1. first-server (audit row A8; OW2, OW5)

Briefing, last paragraph, now:

> Objectives: stay in business until 22 March 2027, and have at least
> eight customers then.

becomes:

> Objectives: stay in business until 22 March 2027, and keep at least
> eight of your ten practices.

Nothing else changes; the objectives' YAML stays
(`customer_count` `at_least: 8`, 8 of the segment's 10 at the start, a
floor). Validation: the same report as before but for the scenario's
hash; it becomes the validator's reference report (chunk 23 says so).

### A2. launch-week (audit row A9; spec D307, D404; OW3, OW4)

**Briefing.** The last paragraph, now:

> This is the quarter Stockroom grows. Objectives: stay in business
> until 15 March 2027, and have at least 75 customers then.

becomes two paragraphs (numbers as words; put in the values you settle
below, five and fifteen being the starting point):

> Marketing launches Stockroom nationally this quarter and aims at 75
> shops by 15 March. The campaign is theirs; the service the shops try
> is yours.
>
> Objectives: stay in business until 15 March 2027; lose at most five of
> the launch's prospects to poor service; and lose at most fifteen shops
> unhappy with the service.

No date for the launch: the push's announcement, two days ahead, stays
the only time the player learns it. The briefing already says a shop
that tries Stockroom signs up if it works well while they try it: keep
that sentence.

**Objectives.** Replace `customer_count` 75 with:

```yaml
objectives:
  - {kind: survive}
  - {kind: push_prospects_lost_at_most, params: {push: launch, at_most: 5}}
  - {kind: customers_lost_at_most, params: {segment: shops, cause: unhappy, count: 15}}
```

- `push_prospects_lost_at_most` judges the player's part in the launch:
  the prospects the push would have converted but did not, for poor
  service (catalogue: `push_prospects_lost_at_most`). The push converts
  at most 54 (3,600 × 0.015); `at_most` about a tenth of that is the
  catalogue's guidance, hence 5.
- `customers_lost_at_most` keeps the lesson's second half, "stay sized
  for the customers it brings", which the 75 used to carry: a player
  who sizes back down after the push loses 53 shops unhappy and must
  lose. A `customer_count` floor cannot (that line still ends with 53,
  above the 50 at the start). 15 sits between the 11 lost by the line
  35 minutes late and the 24 of the line 1 h 40 late (`brief.md`, "Lines
  of play").
- The UI words them "Lose at most 5 of the Independent shops marketing
  push's prospects to poor service", with the push's dates once it is
  announced and "over the launch" before (ux D207, spec D393, D399): you
  write no label for the push.

**Tune on the author path.** Settle `at_most` and `count` so that these
lines end as the table says, then write the table, with each line's
prospects not won and shops lost unhappy, into `brief.md`'s "Lines of
play" (replacing the 75-customer outcomes):

| Line | Must end |
|---|---|
| Resized to `vm-2` the night before the push | won |
| Resized on the announcement | won |
| Alert rule `app.cpu>80`, resized when it fires (09:01 on the push day) | won |
| Resized at 09:35 on the push day (35 minutes late) | won, as before |
| Resized at 10:40 (1 h 40 late) | lost |
| Sized for the push, back to `vm-1` the night after | lost (by the shops lost) |
| Idle run | lost |

If no pair of values gives this table, stop and report the counts you
measured for each line: the boundary between 35 minutes and 1 h 40 late
is a ruling, not yours to move.

**Expected in the validation.** The A7 warning
(`customer_count_above_start`) is gone. The healthy run, with no push,
now meets the push objective at its planned end and loses no shop: it
wins, where it used to lose by design; say so in `brief.md`. No
`push_objective_met_in_idle_run`: the idle run fails the push objective.
`runway_longer_than_game` stays expected.

**`gm_notes`.** Rewrite the paragraph "customer_count 75: …" to the new
objectives (what each judges, the author path's lines), and the
sentence on `conversion 0.015` ("so the push's winnings, not organic
growth, decide the objective") to say the push's lost prospects decide
the launch's objective.

### A3. big-deal (audit rows A10, A11; OW2, OW3, OW4, OW6)

**Briefing.** In the second paragraph, now:

> … the bank allows no overdraft. Your investors want to see the
> business grow beyond the shops: at least $7,500 of MRR by 8 May.
> Keep at least 66 shops, stay in business until 8 May, and reach that
> MRR.

becomes:

> … the bank allows no overdraft. Your co-founder is chasing bigger
> accounts: your investors want $7,500 of MRR by 8 May. Any deal is
> yours to approve, and the platform yours to make carry it. Keep at
> least 66 of your 70 shops, stay in business until 8 May, and reach
> that MRR.

The MRR above the start (about $3,430) is allowed by OW3: an offer in
the scenario brings it, and the briefing now says who brings such deals.

**The Kestrel offer** (`kestrel-deal`). Its `offer` text opens by
saying who brings it (OW6, the player's decision rights, §4):

> Your co-founder brings a deal for your approval. Kestrel Foods, a
> supermarket chain, will roll Rosterly out to its 3,000 store staff: a
> 12-month contract at $72,000 a year, invoiced quarterly ($18,000 at
> the start of each quarter) at net 60. Their staff start using
> Rosterly the day after you sign, weekends included.

Its `requirements`, now "… From their two-store pilot, your engineer
estimates that their staff will keep about 9 vCPUs busy …" (the player
is the engineer), becomes:

> Their staff check and swap shifts all day: Rosterly must stay quick
> for them and for your shops. From their two-store pilot, Kestrel's IT
> team estimates that their staff will keep about 9 vCPUs busy at their
> busiest hour, on top of your shops' load.

`cloud-commit` already names its provider: unchanged. Objectives,
effects and every figure: unchanged; the scenario plays as before.

## Part B: the game master's skill files (chunk 23's owner, as given)

### B1. `template.yaml` (audit row A12; OW2)

The briefing's last sentence, "Keep the business going until 12 April
with at least eight customers.", becomes "Keep the business going until
12 April, and keep at least eight of your ten shops." The file must
still validate (`archgm validate`; chunk 16's test keeps it so).

### B2. `example-v04.yaml` (the same defect as A12; spec D402)

"Stay in business until 26 April with at least fifty bakeries." becomes
"Stay in business until 26 April, and keep at least fifty of your sixty
bakeries." An example the game master copies from must follow the rule
it teaches.

### B3. `SKILL.md`, step 4 (audit row A13; OW, §4)

Replace the bullet "`title` and `briefing`: …" with these two bullets:

```markdown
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
```

And in "v0.3's lessons", the launch row's mechanic becomes
"`marketing_push`, announced ahead or not; judged by
`push_prospects_lost_at_most`".

### B4. `tuning-customers.md`, "Marketing pushes" (spec D402)

Add a last bullet:

```markdown
- The launch's objective is the player's part in it,
  `push_prospects_lost_at_most`, `at_most` about a tenth of what the
  push converts with the service holding (`prospects × conversion`);
  marketing's own target goes in the briefing as theirs. A customer
  count reached through the push is never an objective (rule OW3).
```

### B5. `tuning-money.md` (spec D385)

"(section \"Capacity\" above)" becomes "(`tuning-capacity.md`
\"Capacity\")".

## Part C: what follows the rewording (chunk 23's owner)

- **Saves.** Every committed save carrying a reworded scenario is
  re-recorded or replaced, each logged with its reason in the wave log:
  the playtest folders' `solution.save.json` and `games/` of
  first-server, launch-week and big-deal; the whole-game cases
  `first-server` (the idle case: its `scenario.yaml` is a copy of the
  scenario, kept identical), `first-server-solution`,
  `launch-week-solution`, `big-deal-solution`. Record them only with
  `go test -tags wholegame ./internal/save -run
  '^TestWholeGame$/^(first-server|first-server-solution|launch-week-solution|big-deal-solution)$'
  -update-golden`, never `make golden`. Launch-week's reference
  solution must still win under its new objectives; if it does not, the
  scenario goes back to the game master, not the solution.
- **The UI's test on first-server's briefing,**
  `web/tests/briefing-text.test.ts`, expects the old last paragraph: it
  follows A1 (four paragraphs still).
- **No new playtest.** The lines of play are unchanged and checked on
  the author path (A2's table); launch-week's last playtest stands as
  the scenario's acceptance (spec D404).
- **The audit's rows** A8–A13 leave
  [player-character.md](../../player-character.md) §7 on the chunk's
  report, by spec-writer.
