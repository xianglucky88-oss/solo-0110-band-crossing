package main

import "math"

func lowpass(in Input) []float64 {
	h := make([]float64, in.Taps)
	fc := in.Cutoff / float64(in.SampleRate)
	delay := in.Taps / 2
	sum := 0.0
	for i := range h {
		h[i] = 2 * fc * sinc(2*fc*float64(i-delay)) * windowValue(in.Window, i, in.Taps)
		sum += h[i]
	}
	if math.Abs(sum) < 1e-12 {
		return h
	}
	for i := range h {
		h[i] /= sum
	}
	return h
}
