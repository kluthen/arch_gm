---
id: user_story_teacher_projects_a_game
status: STABLE
layer: BUSINESS
priority: 2
human_name: The teacher shows a game to a class
parents:
  - [[req_browser_ui]]
type: USER_STORY
version: 0.2
tags: [v0.2, ui, teacher]
dependents: []
---

# The teacher shows a game to a class

## INTENT
As a teacher, I show a game to my class on a projector, live, so the class can follow what happens to the service and its customers.

## THE RULE / LOGIC
- I project a game I play myself in the browser, or I watch, read-only, a game played from another client on the same machine (the command line, an agent, another tab).
- The game screen is legible on a classroom projector in a lit room, read from the back of the room.
- Every term on screen is defined on screen, so I can point at it rather than explain it from memory.

## TECHNICAL INTERFACE
The browser UI served by archgm serve; watching a game.

## EXPECTATION
A game played from the command line can be projected from the UI, read-only, while it runs.
