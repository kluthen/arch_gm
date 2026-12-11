# office-server: the brief and the design notes

## The brief, as given

> ## Brief: the office server (scenario id `office-server`)
>
> Source: v0.4 master spec §15.2 (`specs/versions/v0.4/master-spec.md`, read it with `doc-get spec 15.2`) and the lessons atom `docs/domain_hardware_lessons.atom.md`.
>
> - The company: a small online service hosted on one server in its own office (a site of kind office), the player working from that office or nearby (your call). Paying customers, one segment is enough.
> - The hardware: an aging mirrored pair (two disks in a mirror, RAID 1) in the server, several years old so the age shows in their failure rates and their retirement dates are near or passed. Use the catalogue's disk models.
> - The lesson: redundancy buys time, not immunity. The first disk failure degrades the array and nobody sees it unless they watch: without the hardware sensor, the degraded array is silent, and the second failure is the first anyone hears of it (an outage, the data lost means an outage in v0.4). A player who reads the signals (installs or uses the sensor, watches the array, keeps a spare or a support contract) replaces the dead disk and rebuilds in time; the rebuild is itself a window of risk.
> - The trade-off: spares on the shelf (immediate, bought up front) against a support contract (a monthly fee, next business day). Both should be viable lines with different costs; doing nothing should lose or come close to losing.
> - Length, economy, objectives: yours, within the tuning notes. It must be winnable by a player who reads the signals and acts in time, and lost (or the lesson clearly felt) by one who does nothing.
> - Scripted failures should make the lesson happen in every game (not left to background draws); background stays the preset's.

## Design notes

### The lesson

**A mirror buys time, not immunity: a degraded array works on with no
margin, and only someone watching it knows.** The player should leave
able to say: "the first disk died and nothing happened; I only knew
because I watched the array; I had four days to swap and rebuild before
its twin went too."

### The company

Kinebook, online booking for 40 physiotherapy practices in Belgium,
EUR 79 a month each, billed on the 1st (`monthly_calendar`). One
segment, UTC+01:00, busy 08:00 to 19:00 on weekdays, light on weekend
mornings. The application server is a tower in the office closet in
Ghent (a site of kind `office`), on two `hdd-4tb-nas` drives in RAID 1
with one power supply, behind the office's pro internet line; the
database is a small managed database in the cloud (the topology needs
one server and one database, and the lesson is the tower's). The player
works from home, forty minutes and EUR 4.00 by tram from the office
(`player_at: elsewhere`), with no remote hands and no contractor: every
swap is a trip.

### The hardware and its age

- Both drives, and the power supply and line, were installed on 1 June
  2021: five years and nine months old at the start, past the drives'
  five-year service life. The validator says so twice
  (`hw_past_retirement` on d1 and d2): **meant**, the brief asks for
  retirement dates near or passed.
- Preset `harsh` (worn parts, one batch): the drives' listed failure
  rate at their age is 9% a year against 3% new, so the age shows in the
  rates, as the brief asks. `modern` would list 1.3% a year until eight
  years, the same as new. The background stays the preset's: with this
  seed the idle run draws no background failure.
- The sensor `hardware_health` is granted on the office. Nothing
  announces a failure: the player sees `d1.status` and `app.array` only
  when they look at the tower or set an alert rule on them. A player who
  neither looks nor watches meets the first failure in silence and the
  second as the outage, as the brief's lesson says. (The brief's
  "installs the sensor" needs a mechanic v0.4 lacks: see the requests.)
- The tower is under `support-nbd`, labelled "Tessaro next-business-day
  support" from the vendor Tessaro Systems, EUR 25 a month: a repair
  ticket on a failed disk has it replaced within 9 business hours, the
  rebuild still the player's. The shelf starts empty; the shop sells the
  same `hdd-4tb-nas` at EUR 110, 3 days' lead time.
- `reinstall_time: 12h`: reinstalling the system and restoring the
  night's backup once the array is lost. With the boot, the price of
  losing the array is at least half a day down, after the disks are
  replaced.

### The events

Both are scripted `part_failure` events, so the lesson happens in every
game; their windows are in business hours.

| Event | When (this seed) | Felt? | Purpose |
|---|---|---|---|
| `d1-fails` | window Fri 12 March 14:00 to 17:00 local; drawn 14:35 | `felt` by ablation: nobody feels it when it fires, the mirror covering it; without it, d2's failure would be covered | The silent first failure, on a Friday afternoon so the next business day crosses a weekend |
| `d2-fails` | window Tue 16 March 11:00 to 15:00 local; drawn 11:13 | `felt` when the array is not whole again: lost, the tower down until a reinstall | The twin from the same batch: the end of the time the mirror bought |

The validation report gives each felt by 0.99 of satisfaction and 4
customers in the idle run.

### The lines of play (checked on the author path)

| Line | What the player does | Ends |
|---|---|---|
| Idle | nothing | **lost** Wed 17 March 09:29 local: the array lost Tuesday 11:13, the tower down, the fourth practice lost unhappy (`customers_lost_at_most` failed); 36 practices left |
| Support contract, in time | alert rule `app.array>0`; at the alert (Fri 14:36) a repair ticket on d1; resolved Mon 15 March 14:35; `rebuild_array` at once, done about 22:00 | **won**, 41 practices, none lost unhappy, cash 2,709.00, lowest 500.00 |
| Spare, in time | orders one drive at the start (EUR 110); same alert; swaps d1 itself (40 min trip, EUR 4); rebuild Friday evening | **won**, 41 practices, cash 2,595.00, lowest 386.00 |
| Spare, late | the drive bought at the start, but no alert: notices the degraded array Monday 09:00, swaps and rebuilds, done 17:05 | **won**, same as the spare in time: the spare bought slack |
| Order after the alert | no spare: orders a drive at Friday's alert; delivered Monday 14:36; swap and rebuild, done about 23:00 | **won**, cash 2,595.00 |
| Contract, late | notices the degraded array Monday 09:00; ticket on d1 resolved Tuesday 09:00; rebuild started 09:01, due 16:25 | **lost** Wed 09:29: d2 fails at 11:13 mid-rebuild, the array is lost (the rebuild is the window of risk); a ticket on d2 resolves Wednesday 11:20, too late |
| Outage only | an alert on `app.cpu` no data, nothing on the array: hears of it Tuesday 11:15 when the tower stops; tickets on both disks | **lost** Wed 09:29, as idle |

So the two routes the brief asks for are both viable, at different
costs: the contract's line costs nothing beyond its fee but needs the
signal read at once (the next business day already eats the weekend);
the spare costs EUR 114 up front and leaves the player slack. Ordering
after the failure also works here, the 3-day lead time over a weekend
matching the next business day; it would not survive a later reaction.

### The rebuild and the read error

The rebuild reads d2, a URE class 14 drive of 4 TB: about a 27% chance
of an unreadable sector, which loses the array at the rebuild's end.
The draw is one per rebuild (`rebuild:app:<n>`, from the seed), the same
whoever starts it and when. Across seeds 20270301 to 20270312 it hit on
seven of the ten where a rebuild was reached (on two more, 20270304 and
20270305, a background failure under `harsh` ended the game before
d1's: the background matters, and this seed draws none). The seed
**20270302** is chosen so that the first rebuild
passes: a player who does everything right must win. Changing the seed
must re-check this on the author path (`author state --view omniscient`
shows "read error drawn").

### The reference P&L (one month)

| Line | Amount |
|---|---|
| Revenue: 40 × 79.00 | 3,160.00 |
| Hosting: the managed database (the tower's size costs 0.00) | 25.00 |
| Service fees: pro line 70.00, support contract 25.00 | 95.00 |
| Recurring: rent 850.00, tools 60.00 | 910.00 |
| Payroll, last working day | 2,000.00 |
| Margin | 130.00 |
| Starting cash | 2,500.00 |
| Runway at zero customers | about 0.8 months (the validator's) |

The month is tight on purpose: payroll on 31 March takes the balance to
500.00 before the 1 April billing (386.00 with a spare bought), so a
spare is a real expense and an outage that costs practices would be felt
in cash on 1 April. The objective that decides is the customers': the
game ends at the fourth practice lost unhappy, before any cash runs out.

### Objectives

- `survive` to 12 April 2027.
- `customers_lost_at_most` 3, cause unhappy: "lose no more than three
  practices to poor service". Any loss of the array costs more than
  three within a day; acquisition cannot offset it.

The game ends on 12 April, after the 1 April billing day, so the felt
events (16 March) come before a billing (`felt_event_after_last_billing`
is not raised).

### Warnings left

- `hw_past_retirement` on d1 and d2: meant, the brief's aging pair (see
  "The hardware and its age").

### What the engine lacks (requests)

- **Taking out or cancelling a support contract in play.** v0.4 places
  a support contract only from the scenario (`support` on a site box,
  spec D390): no action and no offer effect adds one. The brief's
  trade-off, spares bought up front against a monthly contract, would
  be a choice at the start: buy a drive or subscribe. Without it, the
  tower is under contract from the start, and the choice is how to
  repair: the contract's ticket (free, next business day) or a spare
  (EUR 110 up front, at once). An offer whose effect only adds a monthly
  expense would imitate a contract without its vendor and tickets, so it
  is not used.
- **Adding the hardware sensor in play.** The brief's "installs the
  sensor" needs a way to add `hardware_health` to a site during the game
  (an action, or an offer's effect). Without it the sensor is granted
  from the start, and the lesson is in watching it: nothing announces a
  failure, only a look or an alert rule shows it.
