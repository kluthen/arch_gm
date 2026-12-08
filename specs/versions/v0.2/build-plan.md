# v0.2 — Build plan

Status: v1 (2026-12-08): first draft, written under the owner's
delegation of v0.2's preparation. Not yet approved (G1).
Written from: [master-spec.md](master-spec.md) as consolidated
2026-12-08, with its [access model](access-model.md), the standing
[personas](../../personas.md), and the UI/UX design set in
[`ui_ux/`](../../../ui_ux/README.md) as validated by ux-critic
(DESIGN-VERSION).

The model this plan follows is `~/.local/share/dev_team/references/build-plan-model.md`;
this page states only its deltas. "Items" in a chunk are those of the
master spec's [definition of done](master-spec.md#14-definition-of-done).
v0.1's plan ([../v0.1/build-plan.md](../v0.1/build-plan.md)) sets the
conventions this one keeps (branches, chunk checks, the reference
machine).

## Read first

- **v0.2 starts after v0.1's release gate** (G4): its first wave is cut
  from `main` once v0.1's release branch has merged. Nothing here may
  start earlier, and no chunk edits `specs/versions/v0.1/`.
- **The v0.1 master spec stays authoritative** for the engine, the
  models, the API, the saves and the agents; v0.2 changes none of their
  rules. v0.2's server additions are all additive (MS §8): the API stays
  `"api": 1`, and **the golden replays pass unchanged through every
  chunk** (a change to them is a defect, not a regeneration).
- **v0.2 was specified against v0.1's spec, not its code** (MS §5). Each
  chunk's **Files** line for a v0.1 package is the path v0.1's master
  spec (§5.1) gives it; the wave 1 preflight confirms them against the
  shipped code (G5), and where the code and this plan disagree on a v0.1
  point, the code wins and spec-writer corrects the plan.
- **The UI holds no rule** (MS §13): a chunk that finds itself computing
  a game figure, an availability or a condition in the browser stops and
  asks spec-writer for a server addition instead.
- **Design is cited, not restated.** A chunk that builds a screen builds
  what the design documents it names say; a gap in them goes to
  `ux-writer` (a design gate), never to a guess.
- **Where builds run:** on the host, in the chunk's worktree, as in
  v0.1; `make check-env` holds the host to the pins (Go and, from chunk 1,
  Node).
- **Tests stay to the point** (v0.1's rule): no chunk and no wave gate
  plays a whole scenario; the whole-game checks, with their new UI
  steps, run at the release gate.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | **This plan's review and approval.** An independent `reviewer` pass over the plan against the master spec and the design set; spec-writer applies what it finds; the plan is then approved under the owner's delegation of v0.2's preparation, recorded in `decisions.md`. | reviewer, spec-writer | wave 1 | open |
| G2 | **Intent ingestion.** `documentalist` ingests the v0.2 master spec and its access model into ATD (skill `atd-spec-ingestion`); wave 1's preflight needs the atoms. | documentalist | wave 1 | open |
| G3 | **Dependency preflight** of the UI stack (skill `dependency-check`). Done on 2026-12-08 (versions below); **re-run when wave 1 starts**, since the build is months away: every pin below, the Node 26 patch and the node image digest first. | security-advisor | chunk 1 | preflight done (2026-12-08, spec D95); re-check open |
| G4 | **v0.1's release gate passed and merged into `main`.** v0.2's first wave branch is cut from that `main`. | the v0.1 wave driver, owner | wave 1 | open |
| G5 | **v0.1's shipped code read against MS §5 and §8**: does the stream resume from `Last-Event-ID`; does the player view carry the recurring expense lines and the overdraft; does `history` serve the business observables; what does the games listing give. Done by `codebase-explorer` at wave 1's preflight; spec-writer then trims chunk 3 to what is missing and fixes every **Files** line that names a v0.1 path the code does not have. | wave driver, spec-writer | chunk 3, every chunk's **Files** | open |
| G6 | **The design set validated** by ux-critic (ALIGNED) and frozen for v0.2 (`ui_ux/versions/v0.2/` once the owner approves it, or the root tier documents at the validated commit). | ux-writer, ux-critic | waves 2–4 | open |
| G7 | **Host prerequisites on the reference machine** (`armenelos`): Node 26 (the pinned patch) and npm 12.2.3 on the host (the owner's host-wide change, review.md §4), Playwright's Chromium and Firefox at the pinned version (`npx playwright install chromium firefox`, no root), and the system libraries `npx playwright install-deps --dry-run chromium firefox` lists, installed by the owner if any are missing. | owner | chunk 1 (Node), chunk 7 (browsers) | open |
| G8 | **Dependency post-change check** after wave 1, which creates `web/package-lock.json` and the Node pins (skill `dependency-check`, post-change): the resolved tree against G3's pins, the lockfile diff listed, the built bundle shipping only Vue, `.tech` brought up to date (the lockfile, Node as a platform, the node image, `actions/setup-node`), and the owner's answer on watching the Playwright browsers recorded. Any later dependency change gets its own preflight and post-change check. | security-advisor | wave 1's merge into `main` | open |
| G9 | **CI runs on GitHub** with the UI jobs, after the owner pushes `main` once wave 1 has merged; each later wave's run is noted in the wave log. | owner | the release gate (items 6, 9) | open |
| G10 | **A first-time player plays v0.1's first scenario to its end in the UI** (MS §14 item 10): someone other than its author, without help, then says why customers left. The owner arranges it once wave 4 has merged; the wave log records who, how long, and what they said. | owner | the release gate | open |
| G11 | **The owner's end review of the delegated calls** ([review.md](review.md)). A call the owner changes becomes a ruling and a plan revision; nothing waits on it before the release gate. | owner | the release gate | open |

**G3's pins** (2026-12-08; re-checked at G3's re-run, then written into
`web/package.json`, `web/.npmrc`, the Node pin file and `.tech` by
chunk 1):

| What | Pin |
|---|---|
| Node.js | 26.x LTS, the patch of the 2026-12-09 security release or later (not 26.14.0); `node:26.x.y-trixie-slim` by digest for the development container's copy and the image's `web` stage |
| npm | 12.2.3 (`npm install -g npm@12.2.3` over Node 26's bundled 11) |
| Runtime dependency | `vue` 3.5.47 (3.5.x unless 3.6 is released and needed) |
| Build | `vite` 8.4.2, `@vitejs/plugin-vue` 6.1.1, `tailwindcss` and `@tailwindcss/vite` 4.3.5 |
| Types | `typescript` 6.0.3 (not 7: vue-tsc and typescript-eslint need 6.x), `vue-tsc` 3.4.1, `json-schema-to-typescript` 16.0.0 (its `js-yaml` resolved ≥ 5.4.1), `@types/node` 26.6.11 |
| Tests | `vitest` 5.1.2, `@vue/test-utils` 2.6.0 and `happy-dom` 21.0.4 if a DOM is needed, `@playwright/test` 1.65.2 (Chromium 159 rev 1255, Firefox 159 rev 1572), `@axe-core/playwright` (its version vetted at G3's re-run) |
| Lint | `eslint` 10.16.0, `@eslint/js` 10.0.1, `globals` 17.15.0, `eslint-plugin-vue` 10.13.0, `typescript-eslint` 8.75.0, `@vue/eslint-config-typescript` 14.9.0, `prettier` 3.10.2; **not** `eslint-config-prettier` or `@vue/eslint-config-prettier` |
| CI | `actions/setup-node` v7.2.0 at `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce`, `package-manager-cache: false` or `cache: npm` with `cache-dependency-path: web/package-lock.json` |
