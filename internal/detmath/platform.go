//go:build linux && amd64 && !amd64.v2

// Package detmath holds what keeps the engine's arithmetic the same on every
// run (MS §6.5): the exponential the models call, the check that stops a
// run on a non-finite value, and the platform constraint. The engine is
// built for one platform, linux/amd64 at GOAMD64=v1, where the compiler
// never fuses a multiply and an add; this file builds only there, and
// platform_other.go, which fails to compile, everywhere else. Every engine
// build includes this package, so the engine cannot be built elsewhere.
package detmath

// @spec-link [[module_detmath]]

// Platform is the one target the engine builds for.
const Platform = "linux/amd64 at GOAMD64=v1"
