package main

import "math"

func windowValue(kind string, i, n int) float64 {
	a := 2 * math.Pi * float64(i) / float64(n-1)
	switch kind {
	case "hann":
		return .5 - .5*math.Cos(a)
	case "blackman":
		return .42 - .5*math.Cos(a) + .08*math.Cos(2*a)
	default:
		return 1
	}
}
