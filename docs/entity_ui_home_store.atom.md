---
id: entity_ui_home_store
status: DRAFT
type: ENTITY
priority: 2
human_name: The UI's home store
tags: [v0.2, architecture, ui, player]
layer: ARCHITECTURE
version: 0.2
parents:
  - [[rule_game_created_only_on_start]]
  - [[user_story_learner_resumes_a_game]]
dependents: []
---

# The UI's home store

## INTENT
Home shows the server's games and scenarios as the server lists them, kept current without the player asking.

## THE RULE / LOGIC
- web/src/stores/home.ts, built on Vue's own reactivity, holds the games listing and the scenarios listing as the server gives them, each with its own status (loading, loaded, failed with its error).
- The games listing is read on entering home, then every 5 seconds while the page is visible, and at once when it becomes visible again; never while the page is hidden, and not while home retries a server it cannot reach (each of those attempts is itself the listing's read). A refresh replaces games in place by their id, never emptying the list.
- The scenarios listing is read once on entering home, and again only on demand (a read the player asks for after a failure, or after a game's creation is refused because its scenario is gone or no longer loads); never on the 5-second cycle.
- The games are ordered being played first, then waiting for their player, then ended; within each, by the listing's created, latest first, then by game id.
- Whether this tab holds a game's lease comes from the tab's session storage, never from the listing. Home shows a game as played from this tab when it is being played, the listing says a lease holds it (leased) and this tab holds its lease; the leased flag alone never makes a game this tab's.

## TECHNICAL INTERFACE
web/src/stores/home.ts: games and scenarios with their statuses; refresh of the games every 5 s while visible; reading the scenarios on demand. Reads GET /v1/games and GET /v1/scenarios through web/src/api/client.ts.

## EXPECTATION
- While home is visible the games listing is read every 5 seconds, and not while hidden; the scenarios listing is not re-read on that cycle.
- The games show in the order above, and a refresh keeps each game in place by id.
