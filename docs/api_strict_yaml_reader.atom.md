---
id: api_strict_yaml_reader
status: STABLE
layer: ARCHITECTURE
version: 0.4
priority: 2
human_name: The strict YAML reader
tags: [v0.1, architecture, scenario-format, loader, guards]
dependents: []
type: API
parents:
  - [[rule_scenario_input_bounded]]
  - [[rule_scenario_yaml_strict_subset]]
---

# The strict YAML reader

## INTENT
Untrusted scenario YAML is bounded and reduced to the safe subset before anything decodes it, and hands the decoder a tree in which every node knows where it came from.

## THE RULE / LOGIC
- Input: a scenario file's bytes. A file over 1 MiB is refused before the parser sees it.
- Parsing uses go.yaml.in/yaml/v4 v4.0.0 through its node API.
- Nesting deeper than 32 is refused, in block style, in flow style and in any mix of the two, without a crash or a stack overflow. The reader checks the depth while it walks the node tree, the size cap bounding what the parser builds. The parser's loaderlimits plugin stays on as an outer limit that stops the parse once a single style nests past 64; it counts flow and block nesting apart, so it cannot enforce 32 on a file that mixes them.
- Refused before any decoding: anchors, aliases, merge keys, explicit tags, duplicate keys, and more than one document.
- Output: the YAML node tree, each node carrying its line and its path (events[1].timing.window.to), which the scenario decoder consumes; or a refusal that names the line and the path of the offending node.
- ReadRaw(bytes) reads a document other than a scenario (a hardware model file) under the same rules and gives it as the registry reads a parameter block, a registry.Raw with every value's line; a key that is not a scalar is refused.
- The reader does no typed decoding and knows no field names: typed decoding and the refusal of unknown fields belong to the scenario decoder.

## TECHNICAL INTERFACE
internal/scenario/reader.go: read(bytes) gives the node tree with each node's line and path, or the refusals (Read and ReadFrom exported); internal/scenario/raw.go: ReadRaw; a fuzz target with its seed corpus; fixtures testdata/scenarios/invalid/yaml-*.yaml.

## EXPECTATION
- Each refused construct has a fixture whose refusal names its line and path.
- A file of 1 MiB plus one byte is refused without being parsed; nesting 33 deep is refused in block, flow and mixed style; a file just under 1 MiB nested as deep as it can be is refused without a crash.
- The fuzz target's seed corpus passes.
