---
id: req_browser_ui
status: STABLE
tags: [v0.2, ui]
dependents:
  - [[api_http_server]]
  - [[domain_personas_and_goals]]
  - [[domain_ui_design_tensions]]
  - [[module_ui_api_client]]
  - [[module_webui]]
  - [[req_observability_window]]
  - [[req_ui_alert_rules]]
  - [[req_ui_browsers_and_screens]]
  - [[req_ui_game_screen]]
  - [[req_ui_performance_targets]]
  - [[req_ui_sites_and_hardware]]
  - [[rule_closing_the_browser_leaves_the_game]]
  - [[rule_game_created_only_on_start]]
  - [[rule_on_screen_definitions_from_lexicon]]
  - [[rule_tab_holds_its_game_by_lease]]
  - [[rule_ui_accessibility]]
  - [[rule_ui_forbids_framing]]
  - [[rule_ui_holds_no_rule]]
  - [[rule_ui_legible_when_projected]]
  - [[rule_ui_offers_exactly_the_listing]]
  - [[rule_ui_reads_player_view_only]]
  - [[rule_ui_rereads_journals_on_connect]]
  - [[rule_ui_shows_connection_loss]]
  - [[rule_ui_shows_refusals_in_words]]
  - [[rule_ui_shows_result_at_end]]
  - [[rule_watching_is_read_only]]
  - [[ui_app_routes]]
  - [[user_story_learner_plays_in_the_browser]]
  - [[user_story_learner_resumes_a_game]]
  - [[user_story_teacher_projects_a_game]]
version: 0.2
human_name: The game in a browser
parents:
  - [[req_engine_api]]
type: REQUIREMENT
layer: BUSINESS
priority: 1
---

# The game in a browser

## INTENT
The same game is playable in a browser, by a student who has never used a terminal: the browser UI is one more client of the local server, served by it and offering exactly what its API offers.

## THE RULE / LOGIC
- archgm serve serves the UI at / and its files under it, answering GET and HEAD only, beside the API under /v1/, from the server's own origin: no separate web server and no list of allowed origins, so the server's Host and Origin checks guard every API request the UI sends exactly as the command line's. The UI's files themselves, the same public, read-only bytes for every visitor, are served at any address, so a page opened at an address the server does not accept still loads and explains the wrong address in words. Any path that is neither one of the UI's files nor under /v1/ returns the UI's page, so the UI's own screens survive a reload.
- The UI's files are built into the archgm program itself: the game stays one program, started with one command, and the game image runs no second process.
- On start, the server prints the address to open in the browser.
- The UI is a client like the command line: it holds no game rule, reads only the player view, and offers exactly the actions, speeds and alert operations the API offers.
- Its screens: the games list, a scenario's briefing, the game screen, a watched game, an ended game's result.
- The UI offers no new mechanic, action, event, component or sensor (each comes to the API first, then to the UI); no editing of the architecture; no omniscient view; no post-mortem; no replay viewer and no observer over a network; no phone, tablet or touch-first layout; no language but English; no sound and no desktop notification; no accounts.

## TECHNICAL INTERFACE
archgm serve (prints the address to open); GET and HEAD of / and the UI's files under it, beside /v1/.

## EXPECTATION
- archgm serve prints its address and serves the UI there; a reload on any of the UI's screens shows the same screen.
- In the UI a player can choose a scenario and start it, resume, watch, review and delete games, play the game screen, set and handle alert rules, leave, see the result, recover from a lost connection and read every refusal in words; and nothing the API does not offer.
- Every screen has its empty, loading, error, no-data, held, watching and ended states where they apply.
