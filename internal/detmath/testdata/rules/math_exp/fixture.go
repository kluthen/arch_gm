package fixture

import "math"

func apdex(x float64) float64 { return 1 - math.Exp(-x) }

var curve = math.Exp

func floor(x float64) float64 { return math.Floor(x) }
