# v0.5 durability: spec-writer's and the owner's answers to Q78 to Q82

Closed on 2026-12-14 (spec D482 to spec D487, master spec §21.1,
§21.3, §21.4), applied by D491 in [decisions.md](../../decisions.md).
Kept verbatim as they were asked.

| Question | Answer | Where it now lives |
|---|---|---|
| Q78 | spec D483: `POST /v1/games/{id}/policies/estimate`, read-only, refused `invalid_params`; the delay is the design's | [screens/backup-policy](../../screens/backup-policy/handoff.md#estimate) (Request; Estimate refused) |
| Q79 | spec D484: the restore offer's choices, master spec §21.3; partial only for a loss the player was told of | [screens/restore](../../screens/restore/handoff.md#components-and-content) (Data sources) |
| Q80 | spec D485: the kinds accepted, plus `region_outage` (`until`); fields in §21.4; a deleted policy's copies kept until retention and lock end | [screens/game](../../screens/game/handoff.md#notice-wording); [screens/backup-policy](../../screens/backup-policy/handoff.md#components-and-content) (Delete) |
| Q81 | spec D482 (the owner): the overview of every policy moves to v0.6 | [strategy.md](../../strategy.md#trade-off-analysis) |
| Q82 | spec D486: `encrypted: true` in the player view from the ransom note; a run's progress share shown | [screens/game](../../screens/game/handoff.md#map) (Encrypted row); [screens/box-details](../../screens/box-details/handoff.md#backups) (Run in progress) |

The refusal codes and paths: spec D487, in
[flows/connection](../../flows/connection/handoff.md#refusals-in-words)
(Durability refusals).

The questions as asked: [open-questions-Q78-Q82.md](open-questions-Q78-Q82.md).
