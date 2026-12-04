package main

func run(in Input) (Result, error) {
	if in.WAV != "" {
		x, rate, e := decodeWAV(in.WAV)
		if e != nil {
			return Result{}, e
		}
		in.Samples = x
		in.SampleRate = rate
	}
	if e := validate(in); e != nil {
		return Result{}, e
	}
	return report(in, split(in)), nil
}
