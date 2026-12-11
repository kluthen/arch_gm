# power-cut

## The brief, as given

> ## Brief: the power cut (scenario id `power-cut`)
>
> Source: v0.4 master spec §15.2 (`specs/versions/v0.4/master-spec.md`,
> read it with `doc-get spec 15.2`; §8.4 on power cuts) and the lessons
> atom `docs/domain_hardware_lessons.atom.md`.
>
> - The company: a small online service hosted on its own hardware on a
>   site of its own (an office), paying customers, one segment is enough.
> - The hardware: the servers sit behind a UPS whose battery is past its
>   life (installed long enough ago that its age shows:
>   `hw_past_retirement` is expected and must be confirmed in gm_notes).
> - The lesson: the power goes out; a UPS covers short cuts, and its
>   battery wears out silently. A worn UPS that fails (or no longer
>   covers the cut) turns a short power cut into an outage. A player who
>   reads the signals (the UPS's age and retirement date, the hardware
>   sensor if the scenario offers it) replaces the UPS (or its battery, if
>   the catalogue models that) before the cut, or reacts well when it
>   comes; one who does nothing feels the cut as an outage and loses
>   customers.
> - Power cuts: at least one scripted short cut the healthy UPS would
>   cover; consider a first early cut the old UPS still covers (or
>   barely), then a later one it does not, so the signal precedes the
>   consequence. Your call, within the catalogue.
> - Length, economy, objectives: yours, within the tuning notes. Winnable
>   by a player who reads the signals and acts in time; lost (or the
>   lesson clearly felt) by one who does nothing.

## Design notes

### The lesson

A UPS covers short power cuts, and its battery wears out silently: a UPS
past its service life gives out, and the next short cut, one a working
UPS would carry without anyone noticing, is an outage. Replace a UPS by
its expected retirement date, not after the cut that shows it was dead.

### The business

Kinebook, online booking and patient notes for physiotherapy practices:
40 practices in France at EUR 59 a month, billed on the 1st
(`monthly_calendar`), used on weekdays from 08:00 to 19:00 local
(UTC+01:00, fixed: a segment's offset does not move, so the practices'
hours stay on winter time after France changes clocks on 28 March, an
accepted simplification; every event falls before or well inside office
hours either way). The player is the technical co-founder.

- **Site:** one office in Lyon (`office`), the company's own network: a
  switch (2024), a pro internet line, and the UPS `ups1`
  (`ups-1500va`, 50 minutes of runtime) installed on 1 September 2021,
  past its expected retirement date (31 August 2025). The office is
  watched by the hardware sensor (`hardware_health`). The player starts
  at home (`elsewhere`), 45 minutes and 8.00 away; a local IT contractor
  acts at once for 120.00. One spare 4 TB NAS drive on the shelf.
- **Boxes:** the app server (`tower-4`, 4 vCPUs, RAID 1 of two NAS
  drives, boot 3 minutes) and the database server (`dbtower-2`, 2 vCPUs,
  RAID 1 of two SSDs, boot 5 minutes), both in the office, sizes at 0.00
  (site boxes book no hosting). Both slower to boot than cloud machines:
  towers coming back after losing power.
- **Journey:** 0.4 requests per second per active practice, 20 ms on the
  server, 2 × 3 ms on the database, `apdex_t` 300 ms, timeout 10 s. The
  healthy mean response time is 26 ms (`apdex_t` over ten times it);
  about 8% of the server at the peak. Not a capacity scenario: no resize.
- **Customer model:** `peak_end`, `remembered_hazard`, `bass` (market of
  300), `delayed_signals`: practices remember the worst morning and count
  incidents, so the second outage costs more than the first, and their
  support tickets arrive half an hour after the lights go out (7 tickets
  for cut-2).

### The events

| Event | When (seed 4438) | Declared | What it teaches | What a good player does |
|---|---|---|---|---|
| `cut-1` | Wed 3 March, 14:28 local, 25 minutes (window 09:00 to 16:00, 15 to 30 minutes) | unnoticed | The office has power cuts; the UPS is all that carries the service through them (the sensor shows `office.power` at 1, on battery) | Reads it as a warning: an old UPS just did its job, once |
| ups1 fails | Sun 7 March, 23:45 local: the model's own draw, not an event | (not an event) | A worn battery gives out silently: nothing happens at once; the sensor shows `ups1.status` at 1 | Orders a UPS (450.00, 5 days) and swaps it in |
| `cut-2` | Wed 17 March, 10:29 local (window 09:00 to 15:00, 15 to 25 minutes) | felt | A short cut a working UPS covers, with no UPS, is an outage: about 37 minutes with the boots; 3 practices leave | Replaces the UPS now, before the next cut |
| `cut-3` | Tue 30 March, 10:23 local (window 09:00 to 15:00, 35 to 45 minutes) | felt | The second outage costs more than the first (grievances past the segment's patience) | Nothing, if the UPS was replaced: covered |

The validator's ablation, on the idle run that ends on 30 March: `cut-1`
unnoticed (no difference); `cut-2` felt, largest satisfaction difference
0.52, 5 customers; `cut-3` felt, 0.58, 2 customers (the idle run ends
that afternoon). The "3 practices leave" for `cut-2` is the line that
replaces the UPS after it, played to the end.

Every cut is shorter than the UPS's 50 minutes: a working UPS covers
each one. The windows keep every cut in business hours, so a cut on a
dead UPS is always felt.

**Why the UPS's failure is not a scripted `part_failure`.** A
`part_failure` targets a part's id; a UPS swapped in keeps the id
`ups1`, so a scripted failure would fail the new UPS too, and punish the
player who replaced the old one before it fired. The failure is
therefore the model's own background draw, made certain by overriding
`ups-1500va`'s `failure` for this scenario: the catalogue's curve with
its last band (from 1,825 days) at 95% a year instead of 30%, a battery
past five years being all but sure to give out within the year. A new
UPS starts at age 0, at 2% a year. The seed, 4438, was chosen so that
the draw falls on Sunday 7 March: after `cut-1`, ten days before
`cut-2`, giving the player who watches the sensor time for the 5-day
lead time. With another seed the draw moves (it may fall during the game
or not); the scenario's seed is part of its design. A scripted failure
that strikes only the original part is requested from the owner (see
the report).

### The objectives

`survive`, and `customers_lost_at_most` 4 (cause unhappy, the whole
game): "lose at most four of your forty practices to poor service". A
bound on losses, which sign-ups cannot offset (rule OW). It lets a
player who reacts after the first outage win (3 lost) and fails the one
who never replaces the UPS on the afternoon of the second outage.

### Reference P&L (one month at the start)

| Line | Amount |
|---|---|
| Revenue: 40 × 59.00 | 2,360.00 |
| Hosting (site boxes) | 0.00 |
| Internet line (`isp-pro`) | 70.00 |
| Domain, e-mail, accounting | 60.00 |
| Office rent and electricity | 300.00 |
| Founders' salaries (last working day) | 1,700.00 |
| Margin | 230.00 |
| Starting cash | 2,500.00 |
| Runway at zero customers (validator) | 1.2 months |

The margin is thin on purpose: the new UPS (450.00) and the contractor
(120.00) are a real share of the cushion. The lowest balance comes on
31 March, after payroll and before the 1st's revenue: 342.00 for a
player who replaced the UPS early by going to the office, 112.00 for
one who replaced it after `cut-2` by the contractor. No line goes
bankrupt; the stake is the practices.

### Lines of play (author path)

| Line | Result | Lost unhappy | Lowest balance |
|---|---|---|---|
| Idle (validator) | lost, 30 March 16:39 local | 5 (11 had it run on) | 2,382.00 |
| UPS ordered on day 1, swapped by the player on 6 March | won | 0 | 342.00 |
| UPS ordered on 8 March (sensor shows it failed), swapped 13 March | won | 0 | 342.00 |
| UPS ordered after `cut-2` (17 March), swapped by the contractor 23 March | won | 3 | 112.00 |
| UPS ordered after `cut-3` | lost, as idle | 5 | as idle |

The healthy run (no event) ends with 40 practices, Apdex 1.00 and a
settle level of 0.999.

### Warnings accepted

- `hw_past_retirement` on `ups1`: intended. Its age and expected
  retirement date are the lesson's first signal, visible in the asset
  inventory from the start.
