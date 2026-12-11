# Playtest report: The office server

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

Game `office-server-1`.

- Outcome: won (end). Both objectives met: survive until 12 Apr 2027,
  and at most 3 practices lost to poor service (0 lost unhappy, 2 lost for
  other reasons, 3 won). Cash 2,375.00 at the end; lowest balance 166.00.
- Plan: the briefing points at the two 2021 drives in RAID 1, bought
  together, with no spare on the shelf and a next-business-day vendor.
  I expected one disk and then the other to fail. Plan: keep a spare
  4 TB drive on the shelf from day one, and on a failure go on site, swap
  and rebuild. Cash is tight: 2,500 at the start, payroll −2,000 on 31 Mar,
  revenue only on 1 Apr. Alert rules set at x1 before any speed:
  `app.cpu=nodata`, `db.cpu=nodata`, cpu>80 / mem>85 on app and db,
  `customers<40`, `cash<800` (later `<150`), `app.array>=1`,
  `office.power>=1`, `d1/d2/psu1/line1.status>=1`, `practices.tickets>=2`.
- Play:
  - 1 Mar 00:00Z, x1: set the rules and ordered 1 × hdd-4tb-nas (110.00,
    3 days of lead time). Then x1000.
  - 4 Mar: the spare was delivered. 9 Mar: one customer joined (41).
  - 12 Mar 13:36Z (Friday, business hours): `d1` and `array` fired, so d1
    had failed and the array was degraded. The app kept serving. I ran
    `swap_part d1 by=self` (travel 40 min, 4.00) and ordered a second spare.
    Speed x10. I arrived at 14:16, the swap applied, and I ran
    `rebuild_array app`. The rebuild ran 14:16 to 21:40 and finished OK.
    During it the app box showed cpu 8 and "rebuild, up at 21:40", but
    there was no nodata alert and no customer complaints. I moved the
    cash alert to <150, because payroll leaves about 166.
  - 13 Mar: one customer left, "other reasons".
  - 16 Mar 10:14Z: `d2` failed, 4 days after d1. I had stayed on site
    and the second spare had arrived on 15 Mar, so I swapped at once and
    rebuilt (10:14 to 17:38, OK). I ordered a third spare (arrived 19 Mar).
  - 31 Mar: payroll, balance 166.00. 1 Apr: revenue 3,239, balance
    2,375.00. 7 Apr: one customer left (other reasons). 8 Apr: one joined.
  - 12 Apr 00:00Z: game ended, won.
- What a player could see, and what they could not: the hardware sensor
  showed disk status and array state from afar, and its alerts fired at
  the minute of failure. The shop, lead times, the swap doer and the
  rebuild end time were all shown. I never needed to tell "down" from
  "unreachable": no nodata alert fired. I could not see how close the
  surviving disk was to failing, or whether a rebuild could hit an
  unreadable sector. The rebuild was a gamble I could not price.
- Anything that looked broken: nothing. One small oddity: during the
  rebuild, `state` said the app box was "up at <rebuild end>", which
  reads as if the box were down, yet it reported cpu/mem and no customer
  left unhappy.

## Game 2

Game `office-server-2`. I created it by mistake after game 1 was won.
Since an unfinished game must not be left, I played it to its end, and
used it to try a cheaper, more naive line: no spare bought, rely on the
vendor's support contract.

- Outcome: won (end). Both objectives met (0 lost unhappy, 2 lost for
  other reasons, 3 won). Cash 2,709.00 at the end; lowest balance 500.00.
- Plan: the same alert rules as game 1 (without db cpu/mem). No spare
  ordered. On a disk failure, open a vendor ticket, then rebuild from afar
  when it closes.
- Play:
  - 1 Mar, x1: rules set, then x1000.
  - 12 Mar 13:36Z: d1 failed, at the same instant as game 1. Opened
    `open_ticket d1` with Tessaro, due Mon 15 Mar 13:36 (9 business
    hours). Ran at x1000, then `speed max --until 15 Mar 13:37`.
  - 15 Mar 13:36: ticket resolved, "fixed by Tessaro Systems". I ran
    `rebuild_array app` from afar (the console answered), which ran 13:37
    to 21:01 and finished OK, about 13 h before d2 failed.
  - 16 Mar 10:14Z: d2 failed. Ticket opened, due 17 Mar 10:14. It
    resolved then; I rebuilt from afar 10:15 to 17:39, OK.
  - Rest of the game at max: payroll left 500.00, revenue on 1 Apr; won.
- What a player could see, and what they could not: as in game 1. The
  ticket's expected-by instant was shown before it was opened, which made
  the timing against a second failure readable. A player could not know
  in advance that d2 would wait four days.
- Anything that looked broken: nothing. Note: the array stayed degraded
  for about 3 days with no customer impact; in this run the vendor-only
  line was not punished. With only one more weekend between the
  failures it would have been, since the array would have been lost.

## Summary

The scenario is two same-age disks failing four days apart (12 and
16 March). I won both games, which were played to their end. What wins:
alert on the hardware sensor (`app.array`, disk status). Then replace
each failed disk and rebuild before the second one fails. That can be
done with a spare bought on day one and swapped by yourself on site
(game 1, the array degraded for about 8 h each time), or with the vendor's
next-business-day tickets and a rebuild from afar (game 2, degraded for
about 3 days and then 1 day). The first line is safer, and costs 110.00
per drive plus 4.00 per trip. Both rebuilds came through in both games.

