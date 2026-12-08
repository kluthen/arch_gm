package fixture

import m "math"

func apdex(x float64) float64 { return 1 - m.Exp(-x) }
