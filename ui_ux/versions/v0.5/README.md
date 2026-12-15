# arch_gm UI/UX: v0.5, frozen

v0.5 adds two parts to the browser UI that v0.2 introduced and v0.3
and v0.4 extended. "More boxes": any map of boxes and lines, journeys
as call trees, third parties, cloud object storage, a box's disk and
its data. "Durability": backup policies, backups, restores and their
tests, a box's copies, removable disks and an encrypted box. This
folder is its design as built and released at v0.5's release gate on
2026-12-15, copied at the milestone archive the same day. It is
frozen: nothing here is edited, except a correction that makes it
match what v0.5 actually shipped. The work in progress for the next
version is at the `ui_ux/` root.

v0.5's design was prepared under the owner's delegation, from the
master spec the owner approved on 2026-12-14. The owner accepted the
more-boxes design, ruled its UI questions, and approved the specimens
of both parts; the calls made in the owner's stead, and those the
build settled, wait for the owner's end review. A call the owner
changes becomes a correction, at the root and here.

The behaviour it serves is the
[v0.5 master spec](../../../specs/versions/v0.5/master-spec.md), for
the [personas](../../../specs/personas.md) and as the
[player character](../../../specs/player-character.md) speaks; the
words are the [lexicon](../../../docs/lexicon.md)'s.

## What Is Here

| Document | What |
|---|---|
| [strategy.md](strategy.md) | Tier 1: problem, context of use, mental models, trade-offs, edge-case policy, flow index, growth ahead |
| [ui_common.css](ui_common.css) | Tier 2: tokens and component classes, at the freeze |
| [motion.md](motion.md) | Tier 2: what moves and what must not |
| `flows/<name>/` | Tier 3: each flow's `intent.md` and `handoff.md`; Read the lanes and Protect and restore are new |
| `screens/<name>/` | Tier 3: each screen's `intent.md` and `handoff.md`; Lanes, Backup policy and Restore are new |
| [specimens/](specimens/index.html) | Review material, not design source: the six `-v05` pages, their script and their index, as the owner approved them, drawn with this folder's `ui_common.css` |

**Marked against v0.4.** Each document that v0.5 changed opens with a
"Changes since v0.4" block, and its changed items carry `[v0.5 new]` or
`[v0.5 changed]`; each removal links to the wording in
[versions/v0.4/](../v0.4/README.md). A document new in v0.5 says so
under its title. The token source marks its v0.5 blocks in comments.

**Links.** The documents' links into `specs/` and `docs/` were repaired
for this folder's depth at the freeze; every other link points into
this folder, so the design reads whole from here.

**The token source.** The build imports the live `ui_ux/ui_common.css`
at the root (Tailwind reads it). The copy here is its state at the
freeze; v0.5's release tag holds the state that shipped.

**The specimens.** v0.5's specimens moved here from `ui_ux/specimens/`
at the freeze, with the index's v0.5 part; v0.3's stay at the root for
their own review. The handoffs and `ui_common.css` here are
authoritative where a page differs, the build's later calls among them.

## Decisions Worth Keeping

- **The map's columns are call depth.** A box sits one column right of
  its deepest caller; sites are frames packed in band rows, the cloud
  last; a line skipping columns passes waypoints; a call back over a
  line used no other way arcs over the map.
  [strategy.md](strategy.md#mental-models),
  [screens/game](screens/game/handoff.md#map).
- **A large map gets a compact form and scrolls; there is no zoom.**
  The fit chooses full or compact by the space; compact boxes keep
  their label and mini gauges.
  [strategy.md](strategy.md#trade-off-analysis),
  [screens/game](screens/game/handoff.md#map).
- **Lanes are a second view of the map, not a layer on it,** with a
  panel docked in the map region; three hues for customer groups, the
  rest grey, internal traffic and third parties told by their strand.
  [screens/lanes](screens/lanes/intent.md),
  [flows/read-the-lanes](flows/read-the-lanes/intent.md).
- **Third parties are not buttons:** drawn on the map, never acted on.
  [strategy.md](strategy.md#trade-off-analysis).
- **A box's disk and data:** the DISK gauge with its capacity, the
  Data part naming each data by label and id; a resize below the data
  is marked in the offer and refused by the server.
  [screens/box-details](screens/box-details/intent.md#disk-and-data),
  [screens/box-details](screens/box-details/handoff.md#resize-confirmation).
- **Cloud object storage is billed, not gauged:** a price per GB-month
  and a month-to-date estimate in the Costs tab.
  [screens/costs](screens/costs/handoff.md#components-and-content).
- **Backups live in the box's own tab,** on every box kind: the data's
  tier, its policies with their last run as reported, their copies
  proved or not, "Back up now" and "Restore…".
  [screens/box-details](screens/box-details/intent.md#backups),
  [screens/box-details](screens/box-details/handoff.md#backups),
  [flows/protect-and-restore](flows/protect-and-restore/intent.md).
- **A backup is worth its restore; reported is not proved.** A copy
  no test has restored says so; its restore is estimated longer.
  [strategy.md](strategy.md#mental-models).
- **The policy editor is a wide dialog** offering exactly the server's
  choices, its estimate the server's, beside the tier it must meet;
  settings that cannot apply are absent.
  [screens/backup-policy](screens/backup-policy/intent.md).
- **A restore is one form, not a wizard,** its consequence said in one
  sentence; a recovery is danger, a test is not.
  [screens/restore](screens/restore/intent.md).
- **A restoring and an encrypted box show on the map,** the restoring
  box with its bar and end, the encrypted box with its row: the
  ransomware lesson's only sign.
  [screens/game](screens/game/handoff.md#components-and-content),
  [screens/box-details](screens/box-details/intent.md#restoring-and-encrypted).
- **Each durability notice names what it re-reads,** and a restore's
  end is read from the state, so it moves with a pause.
  [screens/game](screens/game/handoff.md#notice-wording),
  [screens/game](screens/game/handoff.md#stream-to-screen).

## Open at the Freeze

The release gate's keyboard-only pass found three focus points the
design does not settle (the policy editor's prefilled Name on focus;
which focus trap the two native-modal dialogs mean; where focus goes
after a policy row's "Back up now" once the player has moved on), and
the global review found the shop does not offer removable disks and
NAS enclosures. They are open at the root; a change they bring is made
there and, if v0.5 ships it, here as a correction.
