# Playtest report: Launch week

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: won (end). Both objectives met: survived to 2027-03-15 and had 106 customers
  (target 75). Shops went from 50 to 106 (60 won, 0 lost unhappy, 4 lost for other reasons). MRR
  went from 1450.00 to 3074.00 and cash from 2000.00 to 5741.00. The lowest balance was 2000.00.
- Plan: going by the briefing, I expected the single small app server (vm-1) to fall behind under
  growth and the slow report exports. Slow service would drive away unhappy shops and fail
  trial shops, and then the 75-customer target would be missed. Money did not look like the risk:
  GBP 2,000 in the bank and MRR 1,450. The database cannot be resized, only restarted. I set these
  alert rules at x1 before any other speed:
  - `app.cpu=nodata` and `db.cpu=nodata`;
  - `app.cpu>80`, `app.mem>85`, `db.cpu>80` and `db.mem>85`;
  - `customers<50` and `cash<800.00`;
  - `shops.tickets>=3` and `social>=5`.
- Play:
  - 2027-02-01 00:00, x1: I resized the app server from vm-1 to vm-4 (4 vCPU, 8 GB, GBP 60 a
    month). I did it at once, at midnight when traffic was low, to have headroom before any
    growth. The box was down for 60 s and came back at 00:01:10.
  - 2027-02-01, x1000: I watched the first business days. On Feb 2, app CPU was 4% overnight and
    11–13% from 09:00 to 17:00. The database showed CPU 0 and memory 25% off-hours.
  - 2027-02-06, x10000: everything was calm, so I trusted the alert rules and ran fast.
  - 2027-02-15 08:00: a `marketing_push_announced` notice said a push to shops starts Feb 17
    08:00. No alert fired, so the game ran on at x10000.
  - 2027-02-17, 08:06 to 19:53: the push brought one shop roughly every 13 minutes, 56 shops in
    all. No alert fired: no CPU or memory alert, no tickets, no social mentions.
  - Later, word of mouth added about one shop a week, and churn "for other reasons" took about
    one a week.
  - No alert fired in the whole game, and I took no other action. The game ended on
    2027-03-15 00:00 and was won.
- What a player could see, and what they could not:
  - A player could see:
    - the marketing push, announced two days ahead;
    - each sign-up, as a notice;
    - billing;
    - cpu and mem for each box.
  - A player could not see in advance that a push was coming: it was announced only on Feb 15.
  - The briefing implies two failure modes I never met, so I cannot say how they would show:
    - the report exports overloading the server;
    - trial shops failing to sign up when the service is slow.
  - I resized early, so I never saw how vm-1 would have coped with the push.
- Anything that looked broken:
  - After the game ended, `archgm game history app.cpu` and `history db.cpu` printed nothing for
    2027-02-17 12:00–12:05, a range in the past. `history db.mem` did print samples for
    2027-03-14. This may be a retention limit on minute samples rather than a defect, and it did
    not affect play.
  - Nothing else looked broken.

## Summary

The scenario is viable. Upgrading the app server early to vm-4 cost about GBP 60 a month, which
the account could easily afford. The service then handled the marketing push on Feb 17 without a
single alert. The push alone took the shops from about 51 to about 107, well over the target
of 75. Cash grew all game long. I played only one game; I did not test whether a player who keeps
vm-1 also wins, or what happens when the push is served by vm-1.
