---
id: rule_ui_shows_refusals_in_words
status: STABLE
human_name: The UI shows every refusal in words
tags: [v0.2, ui, errors]
parents:
  - [[req_browser_ui]]
type: RULE
layer: BUSINESS
version: 0.2
priority: 2
dependents:
  - [[module_ui_api_client]]
  - [[module_ui_words]]
  - [[specification_ui_v05_durability_slices]]
  - [[specification_ui_v05_store_slices]]
---

# The UI shows every refusal in words

## INTENT
A refused player knows what was refused and why, where it happened.

## THE RULE / LOGIC
Every refusal the server sends is shown in plain words, chosen by its stable error code, near what caused it; an unknown code shows the server's own message. The UI never retries a refused operation by itself.

## TECHNICAL INTERFACE
The API's error documents and their stable codes.

## EXPECTATION
Each error code the server can send has its words in the UI; a refused operation is sent once.
