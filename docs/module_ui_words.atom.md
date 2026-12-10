---
id: module_ui_words
status: REVIEW
layer: ARCHITECTURE
version: 0.2
priority: 2
human_name: The UI's words: messages and refusals
parents:
  - [[req_ui_browsers_and_screens]]
  - [[rule_ui_shows_refusals_in_words]]
dependents:
  - [[specification_ui_notice_wording]]
type: MODULE
tags: [v0.2, architecture, ui, words, errors]
---

# The UI's words: messages and refusals

## INTENT
Every word the UI shows is in one place, in the lexicon's English, and every refusal is turned into words the same way on every screen.

## THE RULE / LOGIC
- web/src/messages.ts holds every string the UI shows, in English and in the lexicon's terms, so that a translation is possible later and no component writes a sentence of its own. A value placed in a message (a rule id, a box's label, the server's message) is filled in as text, never as markup. Each screen's strings are added there by the work that builds the screen (a shared list).
- web/src/refusals.ts turns a refusal (the client's ApiError, with what the request concerned when the words depend on it) into the words to show, taken from messages.ts. The words are chosen by the error's code and, for invalid_params, by its path; an unknown code, or an error without a code, gets the words of an unknown refusal, which show the server's own message and the code when there is one. no_such_lease is not worded: it routes the game screen to its game-left state.
- Every code in the API's error list is mapped by refusals.ts, to its own words or to the unknown refusal's, and a test enumerates the list.
- refusals.ts decides words only: where they are shown, and any read that follows a refusal, are the screen's. Nothing in it resends a request.

## TECHNICAL INTERFACE
web/src/messages.ts (every UI string); web/src/refusals.ts (an ApiError and its context to words); web/tests/refusals.test.ts (every code of the API's error list mapped).

## EXPECTATION
- Each code of the API's error list has words in the UI, its own or the unknown refusal's; an unknown code shows the server's message.
- No component holds a user-facing sentence outside messages.ts.
