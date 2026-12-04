package main

func highpass(low []float64) []float64 {
	high := make([]float64, len(low))
	for i, v := range low {
		high[i] = -v
	}
	high[len(low)/2] += 1
	return high
}
