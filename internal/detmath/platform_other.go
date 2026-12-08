//go:build !linux || !amd64 || amd64.v2

package detmath

// @spec-link [[module_detmath]]

// A build for another system, architecture or GOAMD64 level stops here, and
// the compiler's message quotes the requirement (MS §5.5, §6.5).
var _ int = "arch_gm builds only for linux/amd64 at GOAMD64=v1 (MS §6.5): set GOOS=linux GOARCH=amd64 GOAMD64=v1, or build through make"
