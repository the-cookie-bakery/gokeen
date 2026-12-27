package fx

import "math"

func f64Frac(v float64) float64 { return v - math.Floor(v) }
