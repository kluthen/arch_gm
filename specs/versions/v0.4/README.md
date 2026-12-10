# v0.4: sites and hardware

Boxes on sites (the office, shared premises), made of parts that wear
out and fail (disks alone or in RAID, power supplies, switches,
internet lines, a UPS), power cuts and network outages, the player's
location, and repairs: go on site, swap a part, rebuild an array, open
a repair ticket. A GM-owned hardware catalogue and the player's asset
inventory. Prepared 2026-12-10 on branch `v0.4-prep` from the owner's
rulings (spec D260–D267) and calls taken in the owner's stead
(D268–D290).

Status: **master spec approved by the owner on 2026-12-10** (D300;
rulings D296–D302). The build plan waits for ux-writer's design set
(master spec §16). Every owner's question on v0.4 is ruled (O24–O28,
O31–O35: D296–D300, D303–D307); every call of the review register is
reviewed, W24–W25 ratified (D309).

**For the build plan** (prerequisites, before any chunk is written):
ux-writer's design set for master spec §16; the player character
document ingested as declared intent (atoms) before any rewording is
built (D308); the game master's brief for the audit's rewordings
(player character §7), launch-week's with the new objective kind
(D307).

| Document | What |
|---|---|
| [master-spec.md](master-spec.md) | The v0.4 master spec, draft (adds to v0.1's, v0.2's and v0.3's) |
| [review.md](review.md) | Every call made in the owner's stead, and the owner's questions |

**Topic drafts** feeding it: [../../sites-and-hardware.md](../../sites-and-hardware.md),
[../../hardware-catalogue.md](../../hardware-catalogue.md); v0.4
sections in scenario-format, visibility-and-availability, economy,
agents and extension-points.

**Declared intent:** the draft was ingested on 2026-12-10
(documentalist, commit ab0837d): new BUSINESS atoms, all DRAFT,
rooted at `req_sites_and_hardware`; the shop's marks, `install_part`
and the shared-premises deferrals left out until the owner rules; 31
STABLE revisions and the canonical-JSON wording, signed off by the
owner (D299, D300), applied by documentalist. The flow.Minute removal's link moves are
noted for its chunk.

**Access model:** none for v0.4; v0.2's
[access-model.md](../v0.2/access-model.md) stands (master spec §18).
The personas are the standing [../../personas.md](../../personas.md)
(checked for v0.4: unchanged, one tension added).
