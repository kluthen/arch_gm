# Playtest report: The big deal

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: won (end). Result at 2027-05-08: all three objectives met (survive,
  at least 66 shops, MRR at least $7,500). Final cash $19,131.85, lowest balance
  $212.85. Shops went from 70 to 72 (7 won, 5 lost for other reasons, 0 unhappy).
  Chains went from 0 to 1 (Kestrel Foods, $6,000 MRR, in term). Total MRR $9,528.
- Plan: The shops' MRR ($3,430) is far below $7,500, so I expected a large
  customer to be offered, with two dangers: load on the single app server, and
  cash, since the slow invoice and the bigger hosting bill would hit a company
  that started with $450 and pays $3,000 payroll. Alert rules, set at x1 before
  any speed: `app.cpu=nodata`, `db.cpu=nodata`, `app.cpu>80`, `app.mem>85`,
  `db.cpu>80`, `db.mem>85`, `customers<70`, `cash<200.00`, `shops.tickets>=3`.
  I added `chains.tickets>=3` once the chains segment opened.
- Play:
  - Mar 1 00:00, x1: I looked at the state and the actions, set the alert
    rules, then set x1000.
  - Mar 3 08:06, x1 (the offer dropped the speed): offer `kestrel-deal`. It
    paid $72k a year ($6,000 MRR), invoiced quarterly at net 60, and its staff
    would load about 9 vCPUs at their busiest hour. History showed the shops
    using 56% of the app's 2 vCPUs (about 1.1 vCPU), flat from 08:00 to 15:00
    UTC. So the app needed about 10+ vCPUs, which meant vm-16. My cash forecast
    with vm-16 at $640 a month went negative on May 1, before the invoice paid
    (due May 3). I accepted anyway: without this deal the MRR goal cannot be met.
  - Mar 3 13:02, x1: offer `cloud-commit`, vm-16c at $320 a month for $150 up
    front. Accepted: this is what makes the May 1 hosting bill payable.
  - Mar 3 20:00 UTC (shops closed), I resized the app to vm-16c. It booted in
    1 minute and no alert fired. The database stayed at db-2.
  - Mar 4 12:00: MRR $9,430. The app was at 63% and the database at 34%. An
    $18,000 receivable showed, due May 3. Through Mar 4 no CPU or ticket alert
    fired, so I ran at max speed to month ends.
  - Mar 31: payroll took cash to $730. Apr 1: hosting $417.15 and tools $100,
    leaving cash at $310.85. Apr 30: payroll, $838.85. May 1: hosting $440 and
    tools, leaving $396.85. May 3: the $18,000 invoice paid. The game ended won
    on May 8.
  - No alert fired during the game. The churn was low ("other reasons"), offset
    by new sign-ups.
- What a player could see, and what they could not: the offers gave clear
  terms, deadlines and effects. Receivables showed the invoice's due date once
  the account joined. Upcoming showed payroll, tools and the hosting estimates.
  The box catalogue in `state --json` already listed vm-16c before the commit
  offer came. The engineer's estimate was "9 vCPUs at the busiest hour"; I did
  not see the actual peak-hour figure, as I only sampled the app at 14:00 SAST
  (63%), but no `app.cpu>80` alert fired. Hosting estimates in upcoming are
  month-to-date only, so the player has to work out the full bill.
- Anything that looked broken: nothing in the game. Shell loops and pipes in
  my own commands were refused by my session's permissions (not by the game),
  so I made a few history queries one by one or not at all.

## Summary

The winning line was to accept the Kestrel deal, which alone lifts MRR above
$7,500. Then take the committed-use offer and resize the app to vm-16c at
night, before Kestrel's staff arrive. At list price (vm-16, $640) the May 1
hosting bill would come before the net-60 invoice and overdraw the account.
At $320 cash bottoms out around $200–$400 and the invoice lands on May 3. A
player who reads the offers, the receivables and the upcoming payments can
win, so the scenario is viable.
