package detmath

import (
	"fmt"
	"math"
)

// NonFiniteError reports a NaN or an infinity in a layer's output: a bug,
// which aborts the run (MS §6.5, rule 5).
type NonFiniteError struct {
	Tick     int64
	Layer    string
	Quantity string
	Value    float64
}

func (e *NonFiniteError) Error() string {
	return fmt.Sprintf("non-finite value at tick %d: layer %s, quantity %s is %v", e.Tick, e.Layer, e.Quantity, e.Value)
}

// IsFinite reports whether v is neither a NaN nor an infinity. A hot loop
// tests it before building a quantity's name for CheckFinite, so the name
// is only built when the check fails.
// @spec-link [[module_detmath]]
func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// CheckFinite returns a *NonFiniteError naming the tick, the layer and the
// quantity when v is a NaN or an infinity, and nil otherwise. Each layer
// calls it on its outputs and returns the error, which ends the run.
// @spec-link [[module_detmath]]
func CheckFinite(tick int64, layer, quantity string, v float64) error {
	if !IsFinite(v) {
		return &NonFiniteError{Tick: tick, Layer: layer, Quantity: quantity, Value: v}
	}
	return nil
}
