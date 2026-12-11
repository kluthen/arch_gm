# Playtest report: The power cut

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: won (end), 2027-04-12T00:00Z. Both objectives met (survive; at most four customers lost to poor service). Customers went from 40 to 40: 2 won, 2 lost for other reasons, 0 lost unhappy. Final cash 2331.00, lowest 342.00.
- Plan: from the briefing I expected a mains power cut at the Lyon office. Both boxes sit there on a UPS, so I expected the UPS to carry them for a while and then the boxes to drop, and that I would have to go on site (45 min) or pay the contractor (120.00) to get them back. Cash: 2500.00 against 1700.00 of salaries on 31 March. At x1, before any other speed, I set these alert rules: `app/db.cpu=nodata`, cpu>80, mem>85, `customers<40`, `cash<800.00` (later `<300.00`), `app/db.array>=1`, `office.power>=1`, `office.power=nodata`, `practices.tickets>=1`, and status>=1 on ups1, line1 and sw1.
- Play:
  - 03-01, x1000 after the rules were set.
  - 03-03 13:29Z (14:29 local, a weekday in working hours): the `power` alert fired. The state showed "battery until 14:18Z". I set out for the office and played at x10. Mains came back at 13:54Z. I arrived at 14:14Z and found everything working, with nothing lost. I stayed on site for the rest of the game and went back to x1000.
  - 03-07 22:46Z: the `ups` alert fired; ups1 had failed while on mains, and the boxes stayed up. I ordered a spare ups-1500va (450.00, 5-day lead time). I lowered the cash alert to <300 because 2042 − 1700 = 342 at the end of the month.
  - 03-12: the UPS was delivered. On 03-13 13:39Z I swapped ups1 myself (on site, free), and the `ups` alert resolved.
  - 03-17 09:30Z: second power cut. The new UPS held (battery until 10:19Z); mains came back at 09:48Z, with no impact.
  - 03-30 09:24Z: third power cut, battery until 10:13Z. Mains came back at 10:09Z, 4 minutes before the battery would have run out. No impact.
  - 03-31: salaries paid, balance 342.00. 04-01: revenue 2419.00, balance 2331.00. The game ran to its end with no further events.
- What a player could see: `office.power` and its "battery until" time, and the UPS status (failed) from afar through `hardware_health`. Replacing the UPS was a clear path: order the part, then `swap_part` once it arrived. What a player could not see: when a cut would end. Whether the boxes would have come back by themselves after the battery ran out was never tested, because the battery never ran out.
- Anything that looked broken: nothing. One note: a failed UPS with mains still on raised no other alarm; without a rule on `ups1.status` a player would not have known it had failed until the next cut.

## Summary

A player wins by noticing the UPS failure (the `hardware_health` status code on ups1) and replacing it before the later power cuts. With a working UPS, every cut in this game ended before the battery ran out. If ups1 had not been replaced, the cuts on 03-17 and 03-30 would most likely have taken both boxes down during working hours. Cash was tight but enough to pay for the new UPS (lowest balance 342.00). One game played and won; I tried no second game, since it was won.
