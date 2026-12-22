# Issue: The alerts listing shows values the player's sensors should hide

**ID:** `ISS-006_20261215_alerts_listing_reads_omniscient_values`
**Ref:** `ISS-006`
**Date:** 2026-12-15
**Severity:** High
**Status:** Resolved (v0.5.1 chunk 4, dc09a354)
**Component:** `internal/httpapi/documents.go`
**Affects:** `GET /games/{id}/alerts` (player view), `archgm game alerts`, the UI's Alerts tab ("Observed", `web/src/condition.ts:379`)
**Seen on:** not seen yet (read in the code at main 7bf43ef)
**Reported by:** found by the v0.5 global review (objectives part), checked by the driver

---

## Summary

The player's alerts listing gives, for each rule, the observable's value
now ("Observed"). It reads that value as the omniscient view holds it,
without the masks that hide a site box's or a site sensor's readings
while the player cannot reach them. A player can therefore tell an
unreachable box from a down one through the alerts listing, which v0.4
says cannot be done from afar.

---

## What happens

### Expected

The listing reads every value in the request's view: for the player,
"no data" for a box's sensors while the player cannot reach its site
(rule_player_reaches_site_box), and for a hardware sensor while its
site cannot be reached (rule_hardware_health_sensor).

### Observed

`Observed` holds the real reading.

### How to reproduce

1. (guessed) A scenario with a site box behind a site network (e.g.
   coworking-space), the player away from the site.
2. Set an alert rule on `<box>.cpu`; cut the site's line (the landlord's
   outage) so the box is unreachable.
3. `GET /games/{id}/alerts`: `observed` shows a figure while
   `GET /games/{id}/state` shows the box's cpu as no data.

---

## Cause

**Confirmed** (read in the code):

```go
// internal/httpapi/documents.go:295-313
for _, o := range s.Observables(view.Omniscient) {   // omni: true
    observables[o.Name] = o
}
...
if f, data := s.Read(o); data {                      // session/observe.go:61-62
// o.omni → s.g.OmniscientValue(i)                    // sim/observables.go:367
// which skips playerValue's masks                    // sim/observables.go:374-382
```

The omniscient observables were used so that conditions on
omniscient-only names parse (`CheckCondition(view.Omniscient, …)`); the
value should still be read as the request's view `v` holds it.

### Where this pattern exists today

`CheckCondition(view.Omniscient, …)` in the same function only parses;
no other player route was seen reading `OmniscientValue`.

---

## Spec and intent

- Rules: `rule_player_reaches_site_box`, `rule_hardware_health_sensor`,
  `rule_hardware_status_known_only_where_someone_looks`,
  `rule_two_views`, `rule_alerts_listing_fields`.
- Verdict: **code bug**.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Medium: any v0.4+ scenario with a site and an alert rule on a site box |
| Impact | Medium: hides nothing it should; gives away what the lesson withholds |
| Detectability | Low: no test covers it; the value looks plausible |
| Current mitigation | none |

---

## Recommended fix

**Short term:** in `Alerts`, look the observable up in the request's
view `v` (`s.Observables(v)`), falling back to no value when the name is
not in that view.

**Test:** an httpapi test with a site box unreachable: the player's
alerts listing has no `observed` for its cpu rule, the omniscient one
has it.

---

## References

- `internal/httpapi/documents.go:295-313`, `internal/httpapi/routes.go:467`
- `internal/session/observe.go:47, 58-70`
- `internal/sim/observables.go:360-382`
- Global review: `specs/versions/v0.5/global-review.md`, bug 1

---

## Change log

- **2026-12-15**: filed.
- **2026-12-15**: fixed in v0.5.1 chunk 4: `Alerts` reads each observable
  in the request's view; `TestAlertsReadInTheRequestsView` covers it.
- **2026-12-22**: status set to Resolved (it said Closed; the index still said Open).
