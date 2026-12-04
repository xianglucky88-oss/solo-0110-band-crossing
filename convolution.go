package main

func convolve(x, h []float64) []float64 {
	out := make([]float64, len(x)+len(h)-1)
	for i, v := range x {
		for j, k := range h {
			out[i+j] += v * k
		}
	}
	return out
}
