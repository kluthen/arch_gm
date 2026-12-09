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

## Dependency security

This project lists the technologies it runs on in `.tech` (platforms,
versions, accepted risks); package dependencies are read from the
lockfiles. Known vulnerabilities land in `SECURITY_TODO.md` from the daily
`cve-watch` sweep. `security-advisor` keeps both; leaders call it before
and after any dependency change.

## Developer sessions

- A developer session works on the engine, its tools and its documents;
  it is not a game. The game master and the playtester are their own
  agents (`.claude/agents/`).
- Read [specs/README.md](specs/README.md) first: it says where the spec,
  the build plan and the decisions are.
- Build and test through `make` on the host: `make check-env`, `build`,
  `test`, `lint`, `generate`. Every target runs `check-env` first.
- `.devcontainer/` describes the one toolchain (Go 1.27.5, linux/amd64,
  `GOAMD64=v1`); `make check-env` holds the host to it, where
  `GOTOOLCHAIN=auto` fetches the toolchain named in `go.mod`. Claude Code
  runs on the host, never inside the container. Moving the Go version
  moves `go.mod`'s `toolchain` line and every Dockerfile's `FROM golang`
  line in one change.
- Generated files are never edited by hand: change their source and run
  `make generate`. The generated files: `schema/api-v1.schema.json`,
  `schema/scenario-v1.schema.json`, `schema/save-v1.schema.json`,
  `schema/stream-v1.schema.json`, `schema/validation-report-v1.schema.json`,
  `.claude/skills/scenario-catalog/catalog.md` (the game master's
  catalogue), `.claude/skills/player-cli/reference.md` (the player
  reference).
