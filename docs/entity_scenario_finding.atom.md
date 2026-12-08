---
id: entity_scenario_finding
status: DRAFT
type: ENTITY
tags: [v0.1, architecture, scenario-format, validator]
parents:
  - [[req_validator]]
  - [[rule_scenario_yaml_strict_subset]]
dependents: []
layer: ARCHITECTURE
version: 0.1
priority: 2
human_name: A finding of the file stages
---

# A finding of the file stages

## INTENT
Every reason a scenario file is refused before any run (parse, schema, references and semantics) has one shape, with a stable code a test or a program can match and the place in the file a person can go to.

## THE RULE / LOGIC
- A finding carries: its stage (1 parse, 2 schema, 3 references and semantics); a code, a stable snake_case word naming the rule broken; the path of the offending node (events[1].timing.window.to), empty for the document as a whole; its line and column from 1, 0 when the finding is about the whole file or when no line is known; and a message for people, which for an unknown name lists every name the engine knows.
- The strict YAML reader's refusals are stage 1 findings with their codes unchanged: too_large, too_deep, yaml_syntax, yaml_empty, yaml_multiple_documents, yaml_anchor, yaml_alias, yaml_merge_key, yaml_explicit_tag, yaml_duplicate_key, yaml_too_many_refusals.
- Stages 2 and 3 add one code per rule in the same style. A code, once given, is never reused for another rule.
- All findings of a stage are reported together, in document order, and a stage runs only if the one before it gave none.
- A plain << in value position is not a merge key: the YAML library tags it !!merge, and the decoder reads it as the text << where text is expected (and as a type error elsewhere), never as a refusal.
- Each rule has an invalid fixture, testdata/scenarios/invalid/<rule>.yaml, whose expected finding is its path, line and code.

## TECHNICAL INTERFACE
internal/scenario: the finding type and the code constants beside the reader's; the loader returns the findings of the first stage that has any.

## EXPECTATION
- Every rule of stages 1 to 3 has a fixture refused with its expected path, line and code.
- The reader's fixtures keep their codes.
