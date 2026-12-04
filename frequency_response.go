package main

import (
	"math"
	"math/cmplx"
)

func frequency(h []float64, f float64, rate int) complex128 {
	s := complex(0, 0)
	for i, v := range h {
		a := -2 * math.Pi * f * float64(i) / float64(rate)
		s += complex(v, 0) * cmplx.Rect(1, a)
	}
	return s
}
func response(low, high []float64, rate int) []Response {
	out := make([]Response, 65)
	for i := range out {
		f := float64(rate) * float64(i) / 128
		l, h := frequency(low, f, rate), frequency(high, f, rate)
		out[i] = Response{f, cmplx.Abs(l), cmplx.Abs(h), cmplx.Abs(l + h)}
	}
	return out
}
