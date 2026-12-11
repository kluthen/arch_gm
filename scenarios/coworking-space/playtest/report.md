# Playtest report: The coworking space

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: won (end). Both objectives were met: the company stayed in business until 15 March, and 3 practices were lost unhappy (the limit was 5). Cash went from 1,500.00 to 2,565.00, and the lowest balance was 1,492.00. Customers went from 40 to 37: 2 won, 3 lost unhappy, 2 lost for other reasons.
- Plan: the briefing pointed to network failures at the coworking space: its switch and line belong to the landlord, the landlord fixes them within one business day, and I could see no hardware health there. My plan was:
  - go on site whenever the boxes showed no data;
  - open a ticket with the landlord for a failed switch or line;
  - restart a box that hung.

  Alert rules, set at x1 before any other speed:
  - `app.cpu=nodata`, `db.cpu=nodata`
  - `app.cpu>80`, `app.mem>85`, `db.cpu>80`, `db.mem>85`
  - `customers<40`
  - `practices.tickets>=2`
  - `cash<300.00`
  - `social>=3`
- Play (game time, speed):
  1. **02-03 08:21 (x1000).** Both boxes showed no data, and the office line and switch showed working. I went to the coworking space at x10. The outage ended on its own at 08:46. On arrival at 08:51, every part there was working and both arrays were ok. It looked like a passing network outage. A ticket alert followed it, which I acknowledged. I stayed on site.
  2. **02-10 11:52.** Only `app` showed no data; `db` was fine, and on site all of app's parts were working. I restarted `app`, and it was up 1 minute later.
  3. **02-25 15:35.** The `practices.tickets` alert fired, but both boxes still had readings. On site I saw that line2 (the coworking internet line) had failed at about 15:00. Because I was on site, the boxes kept reporting, with CPU at 0, so the no-data alert stayed silent. Only the ticket alert caught it, about 35 minutes late. I opened a ticket with the landlord on line2, expected by 02-26 15:35. No action could make it faster: installing a line or anything else was locked. The landlord fixed the line at 02-26 15:35, an outage of about 24 hours over a business day.
  4. **02-26 21:01.** I tried an alert on `app.cpu<1`, but it fired at night on normal evening idle, so I deleted it. I went back to the office, where a network failure shows as no data.
  5. **After the outage, the losses lagged.** Practices cancelled unhappy on 02-26, 02-27 and 03-01, and refunds followed. After that the service ran quietly at x1000 until the game ended.
- **What a player could see, and what they could not.**
  - From the office, any loss of reach shows only as no data on both boxes. You have to go on site to tell a network failure from a crash.
  - On site, the failed line shows plainly in the part status. But the boxes keep reporting, so the no-data rules no longer catch a network outage. The tickets signal did catch it.
  - Nothing showed whether the first short outage was the switch or the line, because it had cleared before I arrived.
- **Anything that looked broken:** nothing. Some shell pipelines and loops around the commands were refused by my environment, not by the game, so I ran the commands one by one.

## Summary

The scenario can be won by:
- setting no-data and ticket alerts;
- going on site to find out what failed;
- restarting a box that hangs;
- opening a repair ticket with the landlord as soon as the coworking line fails.

The 24-hour landlord outage cost 3 practices. That stayed inside the limit of 5, and cash never came under pressure. The game was won on the first try.
