---
id: ui_app_routes
status: STABLE
tags: [v0.2, architecture, ui]
dependents: []
priority: 2
human_name: The UI's routes
parents:
  - [[req_browser_ui]]
  - [[user_story_learner_resumes_a_game]]
type: UI
layer: ARCHITECTURE
version: 0.2
---

# The UI's routes

## INTENT
Each of the UI's screens has its own address, which can be opened directly, reloaded and shared on the same machine.

## THE RULE / LOGIC
- web/src/router.ts is the UI's own router over the browser's History API, built on Vue alone (the UI ships no router library). Its routes: / home (the games and the scenarios); /scenarios/{id} that scenario's briefing; /games/{id} the game screen, playing when this tab holds a lease for the game that the server accepts, otherwise watching or showing the ended game read-only; /games/{id}/result the game's result. Any other path shows Page not found, which reads nothing from the server and offers the way back to the games.
- Every route can be opened directly and survives a reload: the server answers any path outside /v1/ that names none of the UI's files with the UI's page, and the router then shows that path's screen. In-app moves push a history entry, and the browser's Back and Forward follow them.
- The router table is a shared list: each screen's view is registered there by the work that builds that screen.
- A forbidden_origin refusal on any request replaces the whole app with the Wrong address page, its words alone with no retry, since every request from that address would be refused.

## TECHNICAL INTERFACE
web/src/router.ts: routes /, /scenarios/{id}, /games/{id}, /games/{id}/result, and Page not found for any other path; navigation by the History API; the Wrong address page on forbidden_origin. web/src/App.vue (the route's view, or Wrong address); web/src/views/NotFoundView.vue, web/src/views/WrongAddressView.vue.

## EXPECTATION
- Reloading on each of the four routes shows the same screen.
- Back and Forward move between the screens visited in the app.
- A forbidden_origin refusal shows the Wrong address page and nothing is retried.
