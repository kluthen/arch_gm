# Issue: The state view panics on a Boolean parameter

**ID:** `ISS-008_20261215_view_param_value_panics_on_boolean`
**Ref:** `ISS-008`
**Date:** 2026-12-15
**Severity:** Low
**Status:** Resolved (v0.5.1 chunk 3, 83a9f6fd)
**Component:** `internal/view/view.go`
**Affects:** the state document's objectives and offer effects; any registry entry that adds a Boolean parameter where `paramValue` reads
**Seen on:** not seen yet (latent)
**Reported by:** found by the v0.5 global review (engine part), checked by the driver

---

## Summary

`paramValue` writes a registry parameter into the view. It has a case
for every parameter type except `registry.Boolean`, and ends in
`panic`. Boolean parameters exist today on actions and events
(`set_policy`'s `create`, a data-loss event's flag), where `paramValue`
does not read; the first Boolean on an objective or an offer effect will
crash the state view (and, with ISS-009, the server).

---

## Cause

**Confirmed**: `internal/view/view.go:1085-1140`, the switch's cases
(Decimal, Money, Duration, Instant, Identifier/Enum/Text, UTCOffset,
DurationOrRange, Period, Record, ObjectiveDef, EffectList, List), then
`panic(fmt.Sprintf("view: a parameter of type %v", v.Type))`.
`registry.Boolean` is at `internal/registry/params.go:40`.

The parameter-type switch is repeated in about ten places (global
review, engine D2); the others were not all checked for Boolean.

---

## Spec and intent

- `entity_parameter_specification`, `module_view`.
- Verdict: **code bug** (latent).

---

## Recommended fix

**Short term:** a `registry.Boolean` case returning `v.Bool`.
**Long term:** one parameter writer shared by `view` and `scenario`.
**Test:** a table test over every `registry` parameter type through
`paramValue`, failing when a type is added without a case.

---

## References

- `internal/view/view.go:1085-1140`, `internal/registry/params.go:40,172`
- Global review, bug 3

---

## Change log

- **2026-12-15**: filed.
- **2026-12-15**: closed by the commit "v0.5.1 chunk 3: a panic ends its game, not the server; a Boolean in the view" (v0.5.1, wave 1): `paramValue` has its `registry.Boolean` case; `sim/location.go` (arrival action parameters, encode and decode) and `cli`'s `hwValue` gained theirs; `registry.Types()` and the every-type tests (`registry/types_test.go`, `view`, `sim`) fail when a type has no case.
- **2026-12-22**: status set to Resolved (it said Closed; the index still said Open).
