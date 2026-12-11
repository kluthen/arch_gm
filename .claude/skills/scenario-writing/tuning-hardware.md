# Tuning notes: hardware

Sites, parts and their failures: the preset, the shop, travel and
hands, repair delays, arrays, the sensor and the hardware events. One
of the tuning notes: `tuning.md` is their index. The figures are the
starting catalogue's (`hardware-catalogue`'s `models.md`) and the v0.4
example's (`example-v04.yaml`); the rules are v0.4's master spec
sections 6 to 13. Every figure here is an estimate to aim with: the
validation report and the author path give the real ones, and they
decide.

## Presets

- `hardware.preset` picks one failure curve per model for the whole
  game: `modern` (the default, the research's rates) or `harsh` (a
  rough lesson: worn parts, a bad batch). Every model the scenario lists
  must cover the preset.
- A part's failure is drawn once, when it is installed, from its age
  then: a part installed years before the start fails at its age's
  rate, so `installed` is how a scenario makes hardware old. A part
  older than its model's `life` at the start draws `hw_past_retirement`:
  confirm in `gm_notes` that it is meant to be old.
- Background failures are rare over a game. A 4 TB NAS drive at 1.3% a
  year fails within eight weeks about once in 500 draws; `harsh`'s 6%
  (from one year old) about once in 100. A pro internet line at one
  outage a year goes down within eight weeks about one game in seven
  (`harsh`: one in four). A UPS is the exception: `modern` gives 10% a
  year from three years old and 30% from five, `harsh` 20% from two and
  40% from four.
- So the preset sets the background, and the lesson comes from a
  scripted `part_failure` ("Hardware events"). The idle run lists every
  failure drawn; with a different `seed` the background changes, the
  scripted failures do not.
- To make a model fail more for one scenario, override its `failure`
  under `use` rather than switch the preset: the override replaces both
  presets' curves for that model only.

## The shop and shortages

- Each model is `shown` (the default: orderable, with its price and lead
  time), `more` (listed under "more" with the `reason` it cannot be
  bought) or `hidden` (nothing until unlocked). A `hidden` model no
  offer's `unlock_models` nor any `catalogue_change` shows draws
  `hw_hidden_model`.
- A parts shortage is two `catalogue_change` events: one raising the
  price and lead time (twice the price and 21 days is a hard shortage)
  or marking the model `more` with its reason, one weeks later setting
  them back. Orders placed keep their price and delivery.
- A lead time is calendar time: a disk at 3 days ordered on a Friday
  arrives on the Monday. A spare on the shelf (`spares`) makes a failure
  a repair of minutes; an order makes it one of days. Give a site a
  spare when the lesson is the swap, none when it is buying ahead.
- An internet line installed in play takes its provider's lead time (10
  days for the pro and consumer lines, 30 for the enterprise line) and
  pays its fee from the first 1st after that.

## Travel and hands

- A site's `travel` is from wherever the player is: `time` and `cost`.
  The player's own time costs nothing; the trip's cost is booked when it
  starts. Out of the example: 40 minutes and 6.00 to the office, 25
  minutes and 4.00 to the coworking space.
- A swap or an install needs hands: the player on site at once, else
  the site's `remote_hands` at once at their cost, else the player
  travels and acts on arrival; or the site's `contractor`, at once, at
  its cost. A site with neither makes every repair wait the travel time.
- Set the travel time against what the outage costs while the player is
  on the road: a box down 40 minutes in business hours is felt, a mirror
  degraded 40 minutes is not. A contractor's fee is worth it when the
  travel time costs more customers than the fee costs cash: 180.00
  against 40 minutes is a choice; 180.00 against 4 hours is not one.
- `player_at` sets where the player starts: `elsewhere` (the default)
  makes the first repair a trip; a site puts the player there, swapping
  at once, until they travel elsewhere.
- A site's `business_hours` (default 09:00 to 18:00, Monday to Friday,
  in its `utc_offset`) are its suppliers' clocks, not when the player
  may travel.

## Repair delays

- A supplier's wait is `{clock, hours}`. `business` counts the site's
  business hours, Monday to Friday; `always` counts every hour. Next
  business day is `{business, 9}`; best effort is `{business, 27}`,
  three business days; the enterprise line's is `{always, 4}`.
- The same clock gives very different waits: `{business, 9}` opened on
  a Monday at 10:00 ends Tuesday at 10:00; opened on a Friday at 17:00,
  Monday at 17:00. A failure late on a Friday is the strongest case for
  a spare or a contract.
- The ISP's clock is its line model's `repair`, the vendor's its
  support contract's `response`, the landlord's the shared site's
  `landlord.repair` (default `{business, 9}`). A ticket on a part that
  has not failed closes as "no fault found", or, during a network
  outage at its site, waits for the outage to end.
- A support contract (`support` on a box, 25.00 a month for
  `support-nbd`) has the vendor replace any failed part of the box, on a
  ticket and on its clock, with no spare and no hands: it is the
  alternative to a shelf of spares and someone to swap them. A disk it
  replaces still needs `rebuild_array`.
- On a `shared` site the landlord's network is repaired on a ticket
  only: the player can neither swap nor install network gear there.
  That wait is the lesson of shared premises.
- `reinstall_time` (default 4 h, 10 min to 7 d) is how long a lost
  array keeps its box down once every failed disk is swapped and the
  rebuild started: with the boot after it, the price of losing the
  array.

## Arrays and rebuilds

- `single` tolerates no failure: its disk failing is a lost array and
  the box down. `raid1` tolerates all its disks but one; `raid5` one.
  A degraded array serves as before: nobody feels a first failure.
- A rebuild lasts the new disk's capacity over its rebuild rate: about
  7.4 hours for the 4 TB NAS drive (150 MB/s), 6.2 for the pro drive
  (180 MB/s), 42 minutes for the 1 TB SSD (400 MB/s). A second failure
  beyond tolerance during it loses the array.
- At its start, a rebuild may meet an unreadable sector and lose the
  array at its end: reading one 4 TB disk of URE class 14, about 27%;
  of class 15, about 3%; a 4-disk RAID 5 of class 14, about 62%; a 1 TB
  SSD of class 15, under 1%. The URE class is the lesson's lever: the
  cheap drive's rebuild is a gamble, the pro drive's is not.
- `hw_unrepairable` warns when a part fails in the idle run and nothing
  replaces it: no spare of its kind on its site, nothing of its kind in
  the shop, no supplier to open a ticket with. Give the site a spare,
  show a model, or cover the box with a contract, unless the lesson is
  exactly that.

## The sensor

- `sensors: [hardware_health]` on a site lets the player watch its
  parts' status, its boxes' arrays and its power. Without it, a mirror's
  first failure is silent and the second is the outage: grant it when
  the lesson is what monitoring the hardware buys, withhold it when the
  lesson is that an unwatched array fails in silence. One scenario may
  do both, a watched office beside an unwatched rack.
- It covers the scenario's own parts: a part installed in play has no
  `<part>.status`.
- A site the player cannot reach reads no data, sensor or not, exactly
  as a dead box does. That is v0.4's lesson about reachability; the
  briefing never says which it is.

## Hardware events

- `part_failure` fails one part at its timing, on top of the background
  draws. A mirror's disk alone is unnoticed when it fails; it is felt
  by ablation when a later failure would have been covered without it
  (the example's `d1-fails`). Felt or unnoticed is judged by removing
  the event, as for a crash.
- `power_cut` is covered by a working UPS for its `runtime` (50 minutes
  for `ups-1500va`): a 20-minute cut is unnoticed, a 2-hour one felt.
  A UPS past its life (installed five years before the start, 30% a
  year under `modern`) may fail before the cut, silently on a site
  without the sensor. To make "the battery was dead" likely, raise the
  model's failure rate for the scenario (a use-level failure override)
  and choose the seed on the author path: a scripted `part_failure`
  strikes the slot, so it also fails a UPS the player swapped in
  before it fires, and punishes the replacement the lesson rewards
  (spec O53). Script one only where no replacement can be in place by
  then.
  Background cuts on a site with no UPS draw `hw_cuts_no_ups`.
- `network_outage` cuts a site off without touching its gear: felt when
  a segment's requests cross it in business hours. A short outage goes
  a long way: in the example, 20 to 40 minutes at the coworking space
  in the morning cost three customers out of sixty. No ticket ends an
  outage; a ticket opened during one waits for it.
- Prefer `window` timings for scripted failures, so that the seed
  places them; keep the window inside business hours when the event
  must be felt, outside when it must not.
- A site box's size should cost 0.00: it books no hosting, and a price
  draws `hw_priced_size`. Rent, electricity or a rack's fee are
  recurring expenses.
