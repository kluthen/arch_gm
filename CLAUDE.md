# arch_gm

A teaching game about service architecture and SRE: see README.md.

## Words

Use the terms in [docs/lexicon.md](docs/lexicon.md), in discussion,
docs, specs, code, API and game text. When a new idea gets a name, or
the owner (not an SRE) uses an everyday word for something the trade
names differently, say the right term once, gently, and add or correct
the lexicon entry in the same change. The spec's glossary follows the
lexicon.

## Declared intent

This project records its declared intent with ATD: atoms in
`docs/*.atom.md`, linked from code by `@spec-link` / `@test-link`, managed
with the `atd` tool. `documentalist` owns it; leaders gate every change
through it (skill `intent-gating-protocol`).
