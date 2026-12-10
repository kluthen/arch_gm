---
id: specification_whole_game_ui_step
status: STABLE
layer: ARCHITECTURE
version: 0.2
human_name: The whole-game UI step
tags: [v0.2, architecture, quality, ui, image]
type: SPECIFICATION
priority: 2
parents:
  - [[req_game_image]]
  - [[req_ui_browsers_and_screens]]
  - [[rule_whole_game_checks_by_hand]]
  - [[user_story_learner_plays_in_the_browser]]
dependents: []
---

# The whole-game UI step

## INTENT
The whole-game checks prove, once per version and by hand, that a learner can play the first scenario to its end in the browser, on the game image as a learner would run it, in both supported browser engines.

## THE RULE / LOGIC
- The UI step is a step of make whole-game, run by hand and never on a push. It runs on the game image as built from the Dockerfile and started with its one command, on a free port of the host's loopback with ARCHGM_PUBLIC_ADDR set to it, and plays the image's own first scenario, first-server.
- The browser run is one Playwright spec, web/tests/e2e/whole-game.spec.ts, run on Chromium and on Firefox against the image's address. It uses the E2E fixtures' checks (no Content-Security-Policy violation) but not their own server. make e2e and CI's every-push job never run it.
- The run, as a learner plays it: open the address the image serves; open first-server's briefing and start the game; in the Alerts tab, set a no-data rule on the app server's CPU through the new rule form; raise the speed (Run until, then x10,000); each time the alert fires, acknowledge it from the alert strip and restart the app server from its Box tab, since the player cannot see whether the crash recovers by itself; first-server crashes its app server twice, so the rule fires twice; run to the game's end at x10,000; read the result.
- What the run drives is found by accessible role and name, as every E2E spec does, and stays stable: the briefing's "Start the game"; the rule form's fields labelled Watch, Condition (with its "has no data" option), Value and Rule id, and its "Set rule" button; the alert-strip region, its rows and each row's "Acknowledge" button; the Box tab's "Restart"; the speed control's Run until and x10,000; the result page's outcome heading (h1) and its sections headed Objectives, Customers and Money, and "See the final game screen". The work that builds the alert rules and the alert strip, and the work that builds the result screen, keep these names and roles; a change to one changes this step's spec in the same change.

## TECHNICAL INTERFACE
web/tests/e2e/whole-game.spec.ts (Chromium and Firefox, against the image's address); make whole-game (tools/whole-game.sh), its UI step on the image started as tools/image-check.sh starts it; the image: docker build -t arch_gm ., docker run with ARCHGM_PUBLIC_ADDR on a free loopback port; the scenario first-server. Hooks: "Start the game"; Watch, Condition, Value, Rule id, "Set rule"; data-region alert-strip and its rows' "Acknowledge"; "Restart"; Run until, x10,000; the result's h1 and h2 Objectives, Customers, Money, "See the final game screen".

## EXPECTATION
- make whole-game reports the UI step's outcome, passed or failed, on Chromium and on Firefox.
- On the image, the step plays first-server from its briefing to its end: the no-data rule fires at each of its two crashes, each firing is acknowledged from the alert strip and the app server restarted, and the result shows its outcome, objectives, customers and money.
- make e2e does not run the whole-game spec.
- Renaming or re-roling one of the hooks above without changing the spec makes the step fail.
