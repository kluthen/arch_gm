---
id: specification_scenario_canonical_json
status: STABLE
type: SPECIFICATION
version: 0.5
priority: 2
human_name: The scenario canonical JSON text and hash
parents:
  - [[rule_scenario_canonical_json]]
layer: ARCHITECTURE
tags: [v0.1, architecture, scenario-format, loader]
dependents: []
---

# The scenario canonical JSON text and hash

## INTENT
A scenario has exactly one canonical byte sequence, so its SHA-256 identifies it whatever the formatting of the file it came from, and that text loads back to the same value.

## THE RULE / LOGIC
- The canonical text is the scenario Go value (entity_scenario) encoded as compact JSON: UTF-8, no whitespace between tokens, no trailing newline; strings escaped as Go's encoding/json escapes them with HTML escaping turned off.
- Keys come in schema order: the Go type's field order, which is the file structure's order; in a typed entry, its fixed fields (id, kind or model, label and the like) first, then its parameters in the order its registry entry's specification declares them, a segment trait's with its segment kind's own defaults in place of the model's; an objective's own parameters are followed by on and during, written only when the file gives them. The generated schema lists properties in the same order. availability.sizes lists its box keys in byte order.
- Defaults are filled in: every optional parameter with a default is written with it, and every omitted optional segment trait is written with its default model, except a field the format gained after scenarios could be written without it, which is left out at its default so that an earlier scenario keeps its canonical form and its hash: a segment's active when true, its signals trait when its model is none, a recurring expense's due when first_of_month, the customers' reputation block when the file does not give it, the hardware block when the file has none, a box's site and hardware when not given, a size's shop mark when not given or given as shown, and its reason when not given, and a model's shop mark when not given or given as shown, its default, so that a model marked shown has the same canonical text and hash as an unmarked one, and its reason when not given; inside the hardware block and a box's hardware, every field with a default is written only when it departs from it (the block's preset, disclose and player_at, a site's business hours and landlord, a site's sensors when none are given or the list is empty, a part's installed, a box's reinstall_time) (as an objective's on and during are written only when given); and the fields v0.5 added (specification_scenario_canonical_v05_defaults): a step's id when equal to its box id, its from when it names the step just before, its mem_mb, and its io_ops, io_kb and writes_kb at 0, 16 and 0; a journey's requires; a size's iops and mb_s at their component's defaults; an object storage box's latency_ms at 20; a database box's data; the architecture's third_parties and workloads when empty. An optional field without a default that the file omits is left out; null is never written.
- Integers (version, the seed, counts, sizes' vCPUs and memory) are JSON integers, exact since every integer of the format is below 2^53. Every other number is a decimal string: a decimal is the shortest text without exponent that reads back to the same float64; money is its exact amount with at least two decimals and no trailing zero beyond them (49.00, 0.0125, -3.50).
- Other values are their canonical strings: a duration as its parts in d, h, m, s and ms, largest first, zero parts left out (0s for zero; 90s is written 1m30s); an instant as RFC 3339 in UTC with whole seconds and Z, or, where an offset from the acceptance is allowed (an added objective's on and during) and written, as + and its canonical duration (+30d); a period as an object of from then to, each such an instant or offset; a duration range as its canonical duration when its two ends are equal, else an object of from then to, each a canonical duration; a UTC offset as +HH:MM or -HH:MM (+00:00 for zero); identifiers, enum words and text as written.
- An offer's effects are a list, each an object of kind then its fields in its effect entry's specification order; an effect's record (an account, an expense line) is an object of its fields in their specification's order; an added objective is an object of kind then params, its parameters in its objective kind's order with on and during after them.
- The hardware block's models are written resolved (specification_scenario_hardware_resolution): each in full, as an inline model with no use, its kind's fields in their part kind's specification order, then its shop mark when more or hidden and its reason when given; so the canonical text loads with no catalogue.
- Lists keep the file's order.
- The scenario hash is the SHA-256 of the canonical bytes, written as 64 lowercase hexadecimal digits. A save embeds the canonical document; a reader checks the hash by loading the embedded document and encoding it again, so indentation added around it does not matter.
- Given as JSON, a scenario is read with the same value rules as YAML, so the canonical text is itself a valid input: load(canonical(s)) = s, and canonical(load(canonical(s))) is byte-identical.

## TECHNICAL INTERFACE
internal/scenario/canonical.go: the canonical encoder and the hash; a Go fuzz target for the round trip with its seed corpus.

## EXPECTATION
- Two files that differ only in formatting, comments, key order, quoting or default values written out give the same canonical bytes and hash.
- load(canonical(s)) = s and the encoding is byte-stable over the fuzz seed corpus.
