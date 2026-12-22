# Issue: Removable disks and NAS enclosures cannot be ordered in the browser

**ID:** `ISS-007_20261215_shop_cannot_order_removable_disk_or_nas`
**Ref:** `ISS-007`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Open
**Component:** `web/src/components/rail/ShopSection.vue`
**Affects:** the Site tab's shop; `order_part`; scenarios that sell removable disks or enclosures (off-site copies by courier, MS v0.5)
**Seen on:** not seen yet (read in the code at main 7bf43ef)
**Reported by:** found by the v0.5 global review (capacity to expand part), checked by the driver
**Parallel to v0.6:** no, waits for v0.7.2, as the roadmap says (the owner, 2026-12-22). Then: after a decision — the roadmap puts it in v0.7.2 (expandability) unless fixed earlier, and ux-writer must first place the two kinds in the shop's design (`ui_ux/screens/site/handoff.md`); the short term then touches only `web/src/components/rail/ShopSection.vue`, its messages and an E2E parity check, and can run in parallel; the medium term (the view gives each kind's group) changes the API schema and `web/src/api/types.gen.ts`, which v0.6 also regenerates: not in parallel

---

## Summary

The shop groups models by a hand-kept list of five kinds and drops every
other kind. Removable disks and NAS enclosures, which `order_part`
offers and the command line can buy, never appear, and the shop is the
UI's only ordering path. A browser player cannot buy what a CLI player
can.

---

## What happens

### Expected

The UI offers exactly what the listing offers (rule_ui_offers_exactly_the_listing);
the v0.5 master spec says v0.4's hardware actions buy disks, removable
disks and a NAS.

### Observed

```ts
// web/src/components/rail/ShopSection.vue:66
const GROUPS = ["disk", "psu", "switch", "ups", "isp_line"] as const;
// models and "more" are both filtered to these kinds
```

### How to reproduce

1. (guessed) A scenario whose listing offers a removable disk model
   (`order_part`, e.g. one of the v0.5 courier fixtures in
   `web/tests/ui-backups.ts`).
2. Open the site's tab, its shop.
3. The removable disk is absent; `archgm game act order_part …` accepts it.

---

## Cause

**Confirmed**: the kind list above. The site screen's design
(`ui_ux/screens/site/handoff.md`) predates those kinds in the shop and
does not place them.

---

## Spec and intent

- `rule_ui_offers_exactly_the_listing`, `rule_shop_lists_what_can_be_bought_now`,
  `specification_part_kind_removable_disk`, `specification_part_kind_enclosure`.
- Verdict: **spec gap** in the design (ux-writer places the two kinds'
  groups and wording), then a code change.

---

## Recommended fix

**Short term:** ux-writer adds the two groups to the shop's design.
**Medium term:** the view supplies each kind's group, label and order,
so the UI holds no kind list (global review, UI 8 / expand 1).
**Test:** a parity check that every kind the listing's `order_part`
offers is orderable in the UI (`web/tests/e2e/parity.spec.ts`).

---

## References

- `web/src/components/rail/ShopSection.vue:66-80`
- `specs/versions/v0.5/master-spec.md` (the resize section: "v0.4's hardware actions buy disks, removable disks and a NAS")
- Global review, bug 2

---

## Change log

- **2026-12-15**: filed.
- **2026-12-22**: triage: still real at main e2a43d36: `GROUPS` at `web/src/components/rail/ShopSection.vue:66` still lists five kinds. Parallel to v0.6 annotated: after a decision.
- **2026-12-22**: the owner's word: waits for v0.7.2 (expandability), as the roadmap says.
