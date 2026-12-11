# v0.4: sites and hardware

Boxes on sites (the office, shared premises), made of parts that wear
out and fail (disks alone or in RAID, power supplies, switches,
internet lines, a UPS), power cuts and network outages, the player's
location, and repairs: go on site, swap a part, rebuild an array, open
a repair ticket. A GM-owned hardware catalogue and the player's asset
inventory. Prepared 2026-12-10 on branch `v0.4-prep` from the owner's
rulings (spec D260–D267) and calls taken in the owner's stead
(D268–D290).

Status: **built: all six waves merged into `main` (5dac27c,
2026-12-11); the release gate under way on `v0.4-rg`.** What was
already closed is archived in
[../../archive/v0.4-built/](../../archive/v0.4-built/README.md)
(D259–D309, O24–O28, O31–O36; D414); the review register, D310
onwards and every document here stay live for G8. The
**master spec was approved by the owner on 2026-12-10** (D300;
rulings D296–D302). The design set for master spec §16 is validated
and its specimens approved by the owner (ux D185). **The build plan is
approved by the owner** (D314): 24 chunks in six waves. Every owner's question on the master spec is
ruled (O24–O28, O31–O35: D296–D300, D303–D307); every call of the
review register up to W25 is reviewed (D309); W26–W29 (D310–D313),
W30 (D315–D317), W31–W33 (the roadmap's v0.7, D319, D322,
D331–D335) and W34 (wave 1's preflight, D324–D326) wait for the
owner's end review with ux D144–D183 (the plan's G8).
O36 (ux Q66, the landlord's internet line) is ruled: the rent covers
it, no service fee (D349); wave 2's two meaning changes signed off
(G14, D350). Wave 2's chunk owners' calls are confirmed or corrected
(W37, D353–D359; fixes in chunks 9, 12, 13, 14); chunk 12's stop
settled (W39, D366–D369); wave 3's chunk owners' calls confirmed or
corrected (W40, D371–D376; actions encoded by name in chunk 14, three
fixes in chunk 13). Wave 4's preflight cleared G3 (ATD e46bb88); its
corrections are in chunks 13–15, its capture's calls ratified, MS
§12.3 items 4, 6, 11 worded as built, the contract kept at 0.2.0
(W41, D377–D380). Wave 4's chunk owners' calls are confirmed or
corrected (W42, D381–D385; the runway, the CLI's actions text and a
skill test in chunk 16, which chunk 24 now waits for; `ui-hardware`'s
office remote hands in chunk 17; a tuning cross-reference in chunk 23).
Wave 5's preflight corrections are in chunks 17–22 (W43, D386–D389):
six STABLE revisions forced for G8, the support tickets' words in
chunk 17, the office known even offline, a connection's first frame
calling for a read. Wave 5's calls and spec points are ruled (W44,
D390–D397): chunk 16 fixes the reinstall's kind and words every
listing label; a new chunk 25 in wave 6 carries the objectives' push
and account names, the push's read, the ticket form's read and the
Site tab's parity, behind ux-writer's gate G15.

**The build plan's prerequisites are gates now:** the player
character document ingested as atoms before any rewording is built
(D308) is G2, gating chunks 4, 22 and 23; the game master's brief for
the audit's rewordings (D307) is G7, gating chunk 23.

| Document | What |
|---|---|
| [master-spec.md](master-spec.md) | The v0.4 master spec, approved (adds to v0.1's, v0.2's and v0.3's) |
| [review.md](review.md) | Every call made in the owner's stead, and the owner's questions |
| [build-plan.md](build-plan.md) | The build plan: chunks, waves, gates; approved (D314) |
| [release-notes.md](release-notes.md) | What v0.4 does, its figures, what is not done (the release gate, 2026-12-11) |
| [gm-brief-player-character.md](gm-brief-player-character.md) | G7: the game master's brief for the player character's rewordings, chunk 23's input (D402, D404) |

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
