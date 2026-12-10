---
id: user_story_playtester_plays_a_scenario
status: STABLE
type: USER_STORY
version: 0.4
tags: [v0.1, playtest]
dependents: []
layer: BUSINESS
priority: 1
human_name: The playtester plays a scenario like a player
parents:
  - [[req_playtest]]
---

# The playtester plays a scenario like a player

## INTENT
As the playtester, I play a scenario I know only from its briefing, as a person running the service would, to find out whether it can be won.

## THE RULE / LOGIC
1. Read briefing.md and form a plan.
2. Create a game and join it: the clock starts at x1.
3. Set the alert rules first, at x1: what would wake a person running this service (no data on each box's metrics, CPU or memory high, customers below their count, cash low, customers' signals where the game has them, and the hardware sensor's observables where the game grants it).
4. Then set the speed: a ladder speed or run until.
5. Then wait in a loop (archgm game wait --timeout 240s under a longer shell timeout); each wait reports what happened since the previous one returned, so nothing that fired in between is missed. On alert: look (state, history, notices), act, acknowledge the alert or delete its rule, set the speed again. On offer: read the offer, accept or decline it or let it lapse, set the speed again. On arrived: act on site, set the speed again. On until_reached: set the speed again. On timeout: wait again, or look first. On ended: read the result.
6. Note each decision, what I saw, the game time and the speed. No data from a box may mean it is unreachable rather than dead; going on site tells them apart.
7. Never leave mid-game; if the session must end before the game does, say so in the report.
8. After a game, write its part of the report; if games remain and the game was lost, or a better line of play is visible, start another game.
The report gives the proposed verdict (viable or not viable), the first game told separately (it was played blind), then each later game: the actions taken and why, what the player could and could not see, and anything that looked broken.

## TECHNICAL INTERFACE
The archgm game commands under ARCHGM_PLAYER_ONLY=1; the report, report.md in the scenario folder's playtest/ subfolder.

## EXPECTATION
The playtester sets its alert rules before raising the speed, plays every game to its end or the time limit, and reports the first game separately.
