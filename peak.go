package main

import "math"

func peak(x []float64) float64 {
	v := 0.0
	for _, a := range x {
		v = math.Max(v, math.Abs(a))
	}
	return v
}
func maxResidual(a, b []float64) float64 {
	v := 0.0
	for i, x := range a {
		v = math.Max(v, math.Abs(x-b[i]))
	}
	return v
}
