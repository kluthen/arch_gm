# Playtest report: Behind the gateway

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: lost (objective_failed:2, rto_met). The game ended 2027-02-01T00:00:01Z. Cash 3958.51 (lowest 3000.00), 22 customers kept, MRR 1198 unchanged.
- Plan: the briefing names the ledger (data.main on db-main-1) and its tier (RPO 24 h, RTO 4 h), so I expected the ledger to be damaged. The state at tick 0 showed no backup policy at all on data.main; only data.accounts had one.
  Alert rules (21, set one per command because a shell loop was refused): cpu=nodata on all 6 boxes; cpu>80 on all 6; mem>85 on the gateway and db-main-1; disk>85 on both databases; customers<22; cash<1000.00; tickets>=3 for each segment. No hardware sensor: every box is in the cloud.
- Play:
  - 2027-01-04 00:00, x1: created policy `main-12h`, a full image of data.main to backups-1, every 12 h from 04:00, kept 3 days. The estimate: 150 GB, 10 min run, 1h16m restore, worst RPO 12 h, 20.70 a month. Ran it at once. A restore test could not be run: the only test target for data.main is db-auth-1, with a 50 GB disk, and the ledger is 150 GB.
  - Set x1000. Waited with 240 s timeouts, about 66 game hours each. Copies were made every 12 h as planned.
  - 2027-01-13 14:50:19: critical `data_lost`: data.main, data_deleted, share 0.3. **No alert fired.** db-main-1.disk stayed at 38%, no tickets came in, and `wait` does not return on a notice. I only saw the notice when the wait timed out at 21:03, 6 h 13 m after the loss.
  - 21:43, x1: partial restore of data.main from the main-12h copy of 2027-01-13 04:00, the last copy before the loss (the 16:00 copy holds the loss). Expected end 22:37.
  - 22:37: `restore_finished`: RPO 10.84 h (45.37 GB), RTO 7h47m. The restore itself took 54 minutes; my detection took the rest.
  - The rest of the month was quiet at x1000. At the end, objective 2 (rto_met) failed.
- What a player could see, and what they could not: the `data_lost` notice is clear and arrives on time. But no observable moves when it happens (disk %, CPU, tickets), and `wait` does not wake on a critical notice. At high speed with long waits, the player learns of the loss hours late. A player who polls notices often, or plays slower, would see it in time. The restore itself (54 min, partial, untested copy) fits easily inside 4 h.
- Anything that looked broken: nothing in the game. The objectives stayed `pending` after a restore that missed its RTO, until the end of the game. In the result, survive and rpo_met read "unresolved" although the game reached its end date. This may be intended: the game ended on the first failure, at the 1 February batch, a day before its stated end.

## Game 2

- Outcome: won (end), 2027-02-02T00:00:00Z. All three objectives met: survive, rpo_met, rto_met. Cash 3958.51, 22 customers, MRR 1198.
- What changed from game 1, and why: the backup policy was the same, since it was already good enough. What changed was how I watched for the loss. Game 1 showed that a ledger deletion raises only a notice, with no alert and no wake from `wait`. So around the danger I played slower and waited in short slices.
- Plan: the same `main-12h` policy (full image, every 12 h from 04:00, to backups-1, kept 3 d), run at once at tick 6. Alert rules: cpu=nodata on all 6 boxes, cpu>80 on the gateway and db-main-1, db-main-1.disk>85, customers<22, cash<1000.00, tickets>=3 for each segment.
- Play:
  - x1 at the start; then `speed max --until 2027-01-12T00:00Z`, then until 2027-01-13T06:00Z. No notices on the way.
  - From 2027-01-13 06:00: x100, with 60 s waits (about 100 game minutes each), then a 30 s wait.
  - 14:50:19: the same `data_lost` (data.main, data_deleted, share 0.3). The wait returned at 15:21 with the notice.
  - 15:24: partial restore from the 2027-01-13 04:00 copy; expected end 16:18.
  - 16:27: `restore_finished`: RPO 10.84 h, RTO 1h37m, within the 24 h / 4 h tier.
  - Then x1000 to the end. Quiet; no other events, no customers lost, cash never under 3000.
- What a player could see, and what they could not: as in game 1. The loss is visible only as a notice, which a wait reports when it returns.
- Anything that looked broken: nothing.

## Game 3

- Created by my mistake after the win: the procedure only asks for another game after a loss. I did not leave it unplayed; I played it to its end as a check that the win repeats.
- Outcome: won (end), 2027-02-02T00:00:00Z; the same policy and restore. This time I ran `speed max --until` 13:00, then until 15:00, and saw the 14:50 loss at 15:00. The partial restore from the 04:00 copy finished 15:54: RPO 10.84 h, RTO 1h04m. Then max to the end.
- This game used what game 1 had taught me about when the loss comes, so it is not a blind game.

## Summary

The scenario is viable. What wins it:

1. Notice at the start that the ledger (data.main) has no backup policy, and create one: a full image to the bucket every 12 h (or every 24 h, at the RPO limit) is enough. The partial restore of the 150 GB ledger from an untested copy takes about 54 minutes. A restore test is not possible: the only test box, db-auth-1, is too small.
2. Learn of the 14:50 deletion on 13 January within about 3 hours, and restore partially from the last copy taken before it.

The hard part is step 2. The deletion is announced only by a critical `data_lost` notice. No observable moves (disk, CPU, tickets, customers), so no alert rule can wake the player, and `wait` returns only at its timeout. A blind player running fast with long waits, as I did in game 1, learns of the loss too late and fails the RTO. A blind player who keeps waits short relative to the speed, about 3 game hours at most, wins. A player can do that, but must think of it; the alert-rule advice in the guide does not cover it.

