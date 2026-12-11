---
id: rule_ui_account_renews_words
status: DRAFT
type: RULE
priority: 2
parents:
  - [[req_objective_wording]]
  - [[req_ui_game_screen]]
dependents: []
human_name: The UI's words for an account's renewal
layer: BUSINESS
version: 0.4
tags: [v0.4, player-character, objectives, ui]
---

# The UI's words for an account's renewal

## INTENT
The UI words an account's renewal as an account to keep.

## THE RULE / LOGIC
The UI words an account_renews objective "Keep {account} ({segment}) at its renewal", as the briefings say it. {account} is the objective's account_label, the account's label from the scenario whether the account is held or not yet, never its id.

## TECHNICAL INTERFACE
The UI's objective words for account_renews.

## EXPECTATION
An account_renews objective on the account Hartley Group in Accounting firms reads "Keep Hartley Group (Accounting firms) at its renewal".
