---
id: rule_whole_game_checks_by_hand
status: STABLE
priority: 2
human_name: Whole-game checks run by hand
tags: [v0.1, quality]
parents:
  - [[req_quality]]
type: RULE
layer: BUSINESS
version: 0.1
dependents:
  - [[specification_whole_game_ui_step]]
---

# Whole-game checks run by hand

## INTENT
Whole games are checked thoroughly but deliberately, not on every push.

## THE RULE / LOGIC
The whole-game checks run: archgm validate on every scenario; archgm replay --verify on every reference solution and playtest game; the whole-game golden set; loader fuzzing for a fixed time; archgm bench; the game image builds from the Dockerfile, starts with one command, and serves a game joined, played and left through the client against it, its save then on the volume and reloaded by a new container; the UI step: the first scenario played to its end in the browser on the image, on Chromium and Firefox. They run by hand: every few milestones as the owner decides, once for each version's acceptance, and after a model change (which also re-records the reference solutions).

## TECHNICAL INTERFACE
archgm validate; archgm replay --verify; archgm bench; the whole-game golden set; the game image; the UI step's browser run on Chromium and Firefox.

## EXPECTATION
A whole-game check run covers every step above and reports each one's outcome.
