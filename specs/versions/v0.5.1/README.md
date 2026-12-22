# v0.5.1: code quality

A refactor before v0.6, the first of four point releases (spec D548):
the game object split into subsystems, one route per action, typed
closed vocabularies, one implementation per format and conversion,
the UI's copies and two largest files, the project's coding rules and
their checks. Behaviour unchanged, but one fix: the alerts listing
reads in the request's view (ISS-006, spec D549). Also fixed: ISS-008,
ISS-009.

Status: **built** (2026-12-15): six waves merged into `main` (1dcb6ea3)
and pushed; the owner closed its building with chunk 22b, 22a dropped
(spec D576), its structural debt to v0.5.2 (spec D577). **Closed**
(2026-12-22): the owner waived its release gate, which has no record of
a run (spec D654), and closed O87 (spec D655). Its closed decisions and
questions are archived in
[../../archive/v0.5.1/](../../archive/v0.5.1/README.md) (spec D660). The
[master spec](master-spec.md), the [build plan](build-plan.md) and the
[review register](review.md) are approved (spec D563); what happened is
in the [wave log](wave-log.md).
