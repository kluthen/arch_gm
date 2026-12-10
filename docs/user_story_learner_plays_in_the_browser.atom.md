---
id: user_story_learner_plays_in_the_browser
status: STABLE
tags: [v0.2, ui, player]
type: USER_STORY
layer: BUSINESS
version: 0.2
parents:
  - [[req_browser_ui]]
dependents:
  - [[specification_whole_game_ui_step]]
priority: 1
human_name: The learner plays a game in the browser
---

# The learner plays a game in the browser

## INTENT
As a student who has never used a terminal, I play a scenario to its end in the browser and understand from the screen what happened: the crash I could not see, the "no data" that hinted at it, the customers who left and why.

## THE RULE / LOGIC
1. Open the address the server printed; pick a scenario and read its briefing and objectives.
2. Start the game: it is created and joined in one step, and the clock runs at x1.
3. Read the map: the boxes and lines of the service, each box's gauges, the clock in UTC and in the customers' local time.
4. Set alert rules on what I can see (a box metric going blank, CPU or memory high, customers or cash low), then raise the speed.
5. When an alert fires, the game drops to x1 and tells me at once which rule fired; I look at the box, its history, the costs, the customers and the notices, act (restart, resize after seeing the new price), and acknowledge.
6. Leave when I must stop, or close the browser; come back later from the games list and resume.
7. At the end, read the result: won or lost and why, the objectives, the customers lost by cause and those not won, MRR and cash.
Every game term on screen has its definition one action away.

## TECHNICAL INTERFACE
The browser UI served by archgm serve.

## EXPECTATION
A person other than the scenario's author plays the first scenario to its end in the UI and can say afterwards why customers left.
