---
id: module_detmath
status: REVIEW
version: 0.1
tags: [v0.1, architecture, determinism]
parents:
  - [[req_deterministic_simulation]]
type: MODULE
layer: ARCHITECTURE
priority: 2
human_name: detmath: the exponential
dependents: []
---

# detmath: the exponential

## INTENT
The engine computes every float the same way on every x86-64 processor, cannot be built for any other platform, and stops loudly on a non-finite value.

## THE RULE / LOGIC
- detmath.Exp is a copy of the standard library's portable exp from the pinned toolchain's source, with its licence notice. It is plain Go, so it returns the same bits on every x86-64 processor, whatever extensions the processor has. The simulation and presentation packages call it, never math.Exp.
- No other math function gives a result that depends on the processor on amd64 in the pinned toolchain (a few pick their code by processor, but every path gives the exact result), so the models may use them; this holds as long as a check of the pinned toolchain's math source finds Exp the only function whose result depends on the processor, and the check is repeated when the toolchain pin moves.
- The platform constraint: detmath's files carry build constraints under which a build for any system, architecture or GOAMD64 level other than linux/amd64 at v1 fails, with a message naming the requirement. Every engine build includes detmath, so the engine cannot be built elsewhere.
- The finite-value check: a helper each layer calls on its outputs; a NaN or an infinity aborts the run with the tick, the layer and the quantity.

## TECHNICAL INTERFACE
internal/detmath: Exp(x float64) float64; exp.go; platform.go and platform_other.go (the build constraint); the finite-value check.

## EXPECTATION
- Exp is within one unit in the last place of e^x computed in high precision, and within two units in the last place of math.Exp, over a sweep of the models' range, and returns fixed expected bits on a fixed sample of inputs.
- A build at GOAMD64=v3, or for GOARCH=arm64, fails with the requirement's message.
