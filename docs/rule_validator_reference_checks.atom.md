---
id: rule_validator_reference_checks
status: STABLE
type: RULE
version: 0.4
priority: 2
human_name: Validator: references and semantics
dependents:
  - [[rule_validator_references_for_offers_and_segments]]
layer: BUSINESS
tags: [v0.1, validator]
parents:
  - [[req_validator]]
---

# Validator: references and semantics

## INTENT
A scenario that names things inconsistently never reaches a run.

## THE RULE / LOGIC
The references and semantics stage checks: ids unique and well-formed; every reference resolves (box sizes and their for, line ends, journey steps, event targets, availability entries); start before end, span at most 366 days; instants within [start, end) (an objective's on may equal end); window.from not after window.to; timeout at least 4 × apdex_t; rise_time at least fall_time; each box's base_mem_mb, after defaults, at most the ram_mb of its size and of every size in its availability list (finding base_mem_above_ram); a crash's recover_after given when its recovery is auto, and only then, so manual with a recover_after is refused too (finding recover_after_with_auto_only); each segment's market_size, when given, at least its initial_customers, equal allowed (finding market_size_below_initial_customers); the currency has two decimals; each box's current size is in its availability list when resize is available; at least one objective; the supported topology; and, when the file is read as a folder's scenario.yaml, its id equals the folder's name. A scenario with several segments, contract accounts or offers gets the further checks on them (their references, event targets and expect by kind, objectives' on and during, the input limits), each with its finding. A scenario with sites and hardware gets the further checks on them, as rule_validator_hardware_checks states.

## TECHNICAL INTERFACE
Validator findings with path, line and code.

## EXPECTATION
Each check has an invalid fixture rejected with its expected finding; a folder's scenario.yaml whose id is not the folder's name is rejected, and the same content under another file name is not; a box whose base_mem_mb equals the RAM of its size loads, and one above the RAM of a size it may be resized to is refused; a segment whose market_size is below its initial_customers is refused, and one equal to them, or without market_size, loads.
