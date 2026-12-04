package main

import "math"

func demo() Input {
	x := make([]float64, 256)
	for i := range x {
		t := float64(i) / 8000
		x[i] = .42*math.Sin(2*math.Pi*250*t) + .34*math.Sin(2*math.Pi*2100*t)
	}
	return Input{8000, 1000, 63, "hann", x, ""}
}
