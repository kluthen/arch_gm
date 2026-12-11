# arch_gm UI/UX: v0.4, frozen

v0.4, "Sites and hardware", adds sites, owned hardware, the player's
location, repairs and the suppliers to the browser UI that v0.2
introduced and v0.3 extended. This folder is its design as built and
checked at v0.4's release gate on 2026-12-11. It is frozen: nothing
here is edited, except a correction that makes it match what v0.4
actually shipped. The work in progress for the next version is at the
`ui_ux/` root.

v0.4's design was prepared under the owner's delegation, from the
master spec the owner approved on 2026-12-10. The owner reviewed and
approved its specimens with no change asked; the calls made in the
owner's stead, and those the build settled, wait for the owner's end
review. A call the owner changes becomes a correction, at the root and
here, and is listed below.

The behaviour it serves is the
[v0.4 master spec](../../../specs/versions/v0.4/master-spec.md)
(section 16 for the UI), for the
[personas](../../../specs/personas.md) and as the
[player character](../../../specs/player-character.md) speaks; the
words are the [lexicon](../../../docs/lexicon.md)'s.

## What Is Here

| Document | What |
|---|---|
| [strategy.md](strategy.md) | Tier 1: problem, context of use, mental models, trade-offs, edge-case policy, flow index, growth ahead |
| [ui_common.css](ui_common.css) | Tier 2: tokens and component classes, at the freeze |
| [motion.md](motion.md) | Tier 2: what moves and what must not |
| `flows/<name>/` | Tier 3: each flow's `intent.md` and `handoff.md`; Repair hardware is new |
| `screens/<name>/` | Tier 3: each screen's `intent.md` and `handoff.md`; Site and Suppliers are new |
| [specimens/](specimens/index.html) | Review material, not design source: the five `-v04` pages and their index, as the owner approved them, drawn with this folder's `ui_common.css` |

**Marked against v0.3.** Each document that v0.4 changed opens with a
"Changes since v0.3" block, and its changed items carry `[v0.4 new]` or
`[v0.4 changed]`; each removal links to the wording in
[versions/v0.3/](../v0.3/README.md). A document new in v0.4 says so
under its title. The token source marks its v0.4 blocks in comments.

**Links.** The documents' links into `specs/` and `docs/` were repaired
for this folder's depth at the freeze; every other link points into
this folder, so the design reads whole from here.

**The token source.** The build imports the live `ui_ux/ui_common.css`
at the root (Tailwind reads it). The copy here is its state at the
freeze; v0.4's release tag holds the state that shipped.

**The specimens.** v0.4's specimens moved here from `ui_ux/specimens/`
at the freeze, with the index's v0.4 part; v0.3's stay at the root for
their own review. The pages were touched up after the design's
corrections up to the specimen review; the handoffs and `ui_common.css`
here are authoritative where the two differ, the build's later calls
among them. A known flaw, left as drawn: in Chromium, the map page's
whole-screen frame, scaled to 0.75, draws its boxes at the drawing's
origin. Only the review page scales the screen that way; the build does
not. The
pages also draw the View menu inside the top bar, under a firing
alert's strip; the design and the build draw it over the strip (see
the corrections below).

## Decisions Worth Keeping

- **Sites are frames on the map.** Each site box sits in its site's
  frame, cloud boxes in a dotted "Cloud" frame; a site's network gear
  and power are chips in the frame's head, never nodes; a game without
  sites draws v0.3's map.
  [screens/game](screens/game/handoff.md#map).
- **The first rail tab follows the map's selection, "Box" or "Site".**
  One thing selected at a time; no sixth tab, and a site's parts are
  never repeated in each box's tab.
  [screens/game](screens/game/handoff.md#tab-switching),
  [screens/site](screens/site/handoff.md).
- **Where the player is, always on the map:** a location chip ("You:
  elsewhere", "You: at The office", "You: travelling to …") and a "You
  are here" mark on the site's frame; going on site is one press with
  its time and cost under the button.
  [screens/game](screens/game/handoff.md#map),
  [screens/site](screens/site/handoff.md#where-you-are).
- **Not known is never working.** Three part statuses, "● WORKING",
  "◆ FAILED", "? NOT KNOWN" (dashed, neutral); the map shows known
  trouble only; an unreachable box and a down box look the same.
  [screens/site](screens/site/intent.md#not-known-is-not-working),
  [strategy.md](strategy.md#edge-case-mapping).
- **The asset inventory lives in the Site tab,** grouped by where each
  part is installed, each row's model facts behind a closed "More
  info"; a site box's Box tab shows the same rows for that box, its
  Hardware part before the actions.
  [screens/site](screens/site/handoff.md#part-row),
  [screens/box-details](screens/box-details/handoff.md#components-and-content).
- **A repair opens inline on its part row:** the doers (you, remote
  hands, the contractor) as a radio group with each one's delay and
  cost, one sentence restating the choice, one confirm. Rebuild is one
  press, from the Box tab only.
  [screens/site](screens/site/handoff.md#repair-form),
  [screens/site](screens/site/intent.md#repairs-inline),
  [flows/repair-hardware](flows/repair-hardware/intent.md).
- **Repair tickets go through the Suppliers drawer,** non-modal, one
  card per supplier; the Site tab lists only its site's open repair
  tickets, each with "Open in Suppliers". A repair ticket and a
  customer's support ticket never share a word: neither is ever a bare
  "ticket". "No fault found" is neutral.
  [screens/suppliers](screens/suppliers/intent.md),
  [screens/suppliers](screens/suppliers/intent.md#apart-from-support-tickets),
  [screens/suppliers](screens/suppliers/intent.md#no-fault-found-is-neutral).
- **The shop is the Site tab's "Buy parts",** each model with its price,
  lead time and figures, and a "More" list of models not available now
  with their reason and no order control.
  [screens/site](screens/site/handoff.md#shop).
- **One wording for every wait:** on the map the verb and the clock time
  ("ends 18:20"), in the rail the instant then the time left ("· 7 h 38
  min left").
  [flows/repair-hardware](flows/repair-hardware/intent.md#every-wait-shows-its-end),
  [screens/game](screens/game/handoff.md#formats).
- **Each hardware element has one source in the view:** the array's
  state from the inventory, a rebuild's or reinstall's bar and end from
  the box's action; a known loss outranks a running rebuild.
  [screens/box-details](screens/box-details/handoff.md#components-and-content).
- **Hardware notices name their site or box and carry "Open site" or
  "Open box";** "could not reach" never says why. A cross-tab link
  focuses the rail's tab panel.
  [screens/game](screens/game/handoff.md#notice-wording),
  [screens/site](screens/site/handoff.md#focus-and-keyboard).
- **The UI words its hardware buttons itself** ("Rebuild array",
  "Swap…", "Install a part…"), never the server's action label.
  [screens/box-details](screens/box-details/handoff.md#components-and-content).
- **Objectives speak as the player character:** "Keep at least 8
  customers …", "Reach at least …" when the start is not a floor, an
  account by its label, a marketing push by its segment; never an id.
  [screens/briefing](screens/briefing/handoff.md#objective-wording).
- **The briefing shows each site's travel, remote hands and
  contractor** before a game. [screens/briefing](screens/briefing/handoff.md#the-sites-part).
- **The top bar folds below wide** in a game with a supplier:
  "Suppliers", "Terms" and "Projection" go into "View".
  [screens/game](screens/game/handoff.md#top-bar).
- **Hardware disclosures and forms open at once, unanimated.**
  [motion.md](motion.md#never-animated).

## Checked Against the Build

At the release gate (2026-12-11), against `web/src`. The build's own
calls were settled while it was built, chunk by chunk, and the root's
documents (so this copy) state the words it kept or the corrections it
made. Spot checks at the freeze:

- **"Rebuild array"** (`BoxTab.vue`, `messages.ts`): the UI's words,
  not the server's label, as
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  states.
- **The objectives' names** (`messages.ts`): "Keep {account}
  ({segment}) at its renewal" and "Lose at most {n} of the {segment}
  marketing push's prospects to poor service", as
  [screens/briefing](screens/briefing/handoff.md#objective-wording)
  states.
- **A part's Watch option** (`messages.ts`): "{part} status", as
  [screens/alert-rules](screens/alert-rules/handoff.md) states.

The keyboard-only pass of v0.4's new screens (the Site tab, the repair
form, the Suppliers drawer, the shop's order form) and the hand check
of an unreachable box against a down one are the release gate's, not
this freeze's; a finding that changes the design becomes a correction
below. The keyboard pass found two focus points the design did not
settle, now corrected below; it also had a notice's "Open site" and
"Open box" move focus to the tab's heading, as the design already said.

## Corrections Since the Freeze

Each makes the design match what v0.4 ships, at the root and here alike.

- **Escape's deselection from a tab moves focus to the map**
  (2026-12-11, the release gate's keyboard pass): from the Box or Site
  tab, focus moves to that box or that site's head on the map, as
  Deselect does, never to the page.
  [screens/game](screens/game/handoff.md#focus-and-keyboard),
  [screens/site](screens/site/handoff.md#focus-and-keyboard),
  [screens/box-details](screens/box-details/handoff.md#focus-and-keyboard).
- **Joining from a banner moves focus to the speed** (2026-12-11, the
  release gate's keyboard pass): an accepted Join game or Join again
  moves focus to the speed control's pressed option, "x1".
  [screens/game](screens/game/handoff.md#focus-and-keyboard).
- **Menus, popovers and tips draw over the alert strip while open**
  (2026-12-11), drawn from the page's top layer, as the build does;
  drawers and the dialog still never cover it.
  [strategy.md](strategy.md#trade-off-analysis),
  [ui_common.css](ui_common.css) (1.8).
