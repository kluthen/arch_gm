---
id: user_story_learner_resumes_a_game
status: STABLE
version: 0.2
tags: [v0.2, ui, player]
priority: 2
human_name: The learner returns to the games list
parents:
  - [[req_browser_ui]]
dependents:
  - [[entity_ui_home_store]]
  - [[ui_app_routes]]
type: USER_STORY
layer: BUSINESS
---

# The learner returns to the games list

## INTENT
As a learner whose game spans several sessions, I start each session from the list of the server's games and pick up where I was.

## THE RULE / LOGIC
- The UI opens on the games list when the server has games.
- Each game shows its scenario's title, its status in words (waiting for its player, being played, ended), the game time it has reached and, once ended, won or lost.
- From the list I can: resume a game nobody is playing (I join it, and it resumes at x1); watch a game another client is playing, read-only; review an ended game, its result and its final screen, read-only; delete a game nobody is playing, after confirming. A game being played cannot be deleted from the UI.

## TECHNICAL INTERFACE
The UI's games list, fed by the server's games listing.

## EXPECTATION
Resume, watch, review and delete are each offered exactly for the games the rules above allow, and a deletion asks for confirmation first.
