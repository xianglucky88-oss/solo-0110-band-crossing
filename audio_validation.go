package main

import "fmt"

func validate(in Input) error {
	if in.SampleRate < 8000 || in.SampleRate > 96000 || !finite(in.Cutoff) || in.Cutoff <= 0 || in.Cutoff >= float64(in.SampleRate)/2 || in.Taps < 3 || in.Taps > 255 || in.Taps%2 == 0 {
		return fmt.Errorf("invalid sample rate, cutoff or odd taps")
	}
	if in.Window != "hann" && in.Window != "blackman" && in.Window != "rectangular" {
		return fmt.Errorf("unknown window")
	}
	if len(in.Samples) < 1 || len(in.Samples) > 65536 {
		return fmt.Errorf("sample count must be 1..65536")
	}
	for _, v := range in.Samples {
		if !finite(v) || v < -1 || v > 1 {
			return fmt.Errorf("sample outside [-1,1]")
		}
	}
	return nil
}
