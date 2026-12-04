package main

import "math"

func sharedExportGain(s Split) float64 {
	return 1 / math.Max(1, math.Max(s.LowPeak, math.Max(s.HighPeak, s.SumPeak)))
}
func gainSamples(in []float64, g float64) []float64 {
	out := make([]float64, len(in))
	for i, v := range in {
		out[i] = v * g
	}
	return out
}
