---
id: domain_personas_and_goals
status: STABLE
type: DOMAIN
layer: BUSINESS
version: 0.2
priority: 2
tags: [v0.2, ui, personas]
parents:
  - [[req_browser_ui]]
human_name: Who the game is for
dependents: []
---

# Who the game is for

## INTENT
Who the game is designed for, in which context, and what each of them wants from it, so that every screen and rule can be checked against a real need.

## THE RULE / LOGIC
Three personas, in this order; when their needs conflict, the Learner's win.
- The Learner (primary): a computing student or junior developer who has never run a service in production. Plays on their own laptop, in a browser, alone or in a class led by a teacher, for 30 to 90 minutes with interruptions; one game spreads over several sessions. Goals: see why a service fails, both the cause and what customers felt; practise trade-offs under real constraints (money, time, incomplete information); learn from a finished game.
- The Teacher-Author: knows site reliability engineering well; writes scenarios through the game master at a terminal, and projects a game to a class, on a projector washed out by room light, the class reading from the back. Among their goals: show a game to a group, live or afterwards. Their other goals, getting a scenario for a stated lesson by describing it rather than programming it, and trusting a scenario before students see it (well-formed, its events land as intended, it can be won), are served by the game master, the validator and the playtest, which the UI leaves unchanged.
- The Curious Player: a member of the public who likes management games, alone at home, with no teacher, who leaves when lost. Goal: a game with stakes that explains itself as it goes.
The playtester and the game master are actors, not personas.
How far the game serves these goals today: seeing why a service fails and practising trade-offs, fully for the current mechanics; learning from a finished game, partially (the result is shown; the post-mortem is not built); showing a game to a group, partially (a local game projected, or watched while another client plays it; no replay viewer); a game that explains itself, partially (every game term defined on screen, notices that say why customers left; no post-mortem).

## TECHNICAL INTERFACE
Context for the UI's design and for every player-facing rule; no direct interface.

## EXPECTATION
No player-facing rule serves a persona's need against the Learner's when the two conflict.
