package main

func reference(x []float64, taps int) []float64 {
	y := make([]float64, len(x)+taps-1)
	copy(y[taps/2:], x)
	return y
}
func merge(a, b []float64) []float64 {
	y := make([]float64, len(a))
	for i := range y {
		y[i] = a[i] + b[i]
	}
	return y
}
