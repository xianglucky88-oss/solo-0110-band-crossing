package main

import (
	"encoding/base64"
	"fmt"
	"math"
)

func domainChecks() error {
	in := demo()
	s := split(in)
	if s.Residual > 1e-10 || len(s.Low) != len(in.Samples)+in.Taps-1 || math.Abs(s.Responses[0].Low-1) > 1e-9 || s.Responses[64].High < .98 {
		return fmt.Errorf("complement failed")
	}
	for _, r := range s.Responses {
		if math.Abs(r.Combined-1) > 1e-9 {
			return fmt.Errorf("frequency reconstruction failed")
		}
	}
	in.Taps = 32
	if validate(in) == nil {
		return fmt.Errorf("even taps accepted")
	}
	original := []float64{-.5, 0, .5}
	x, r, e := decodeWAV(base64.StdEncoding.EncodeToString(wav(original, 8000)))
	if e != nil || r != 8000 || maxResidual(x, original) > 1e-6 {
		return fmt.Errorf("WAV roundtrip")
	}
	return nil
}
