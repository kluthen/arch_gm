---
id: rule_no_data_never_looks_like_zero
status: STABLE
type: RULE
layer: BUSINESS
version: 0.2
tags: [v0.2, ui, game-screen, sensors]
parents:
  - [[req_ui_game_screen]]
dependents: []
priority: 2
human_name: No data never looks like zero
---

# No data never looks like zero

## INTENT
A box that has gone blank must look blank, because that is the one hint of a crash the player gets.

## THE RULE / LOGIC
Wherever the UI shows a metric (a gauge, a history, an alert's observed value), "no data" has its own marking and words, distinct from 0%; in a history, a gap is drawn as a gap.

## TECHNICAL INTERFACE
The player view's null metric values and the history's gaps.

## EXPECTATION
A crashed box's gauges and history show "no data", never a zero value.
