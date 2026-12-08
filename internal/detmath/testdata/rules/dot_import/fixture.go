package fixture

import (
	. "math"
	. "time"
)

func apdex(x float64) float64 { return 1 - Exp(-x) }

func stamp() Time { return Now() }
