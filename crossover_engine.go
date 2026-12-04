package main

func split(in Input) Split {
	l := lowpass(in)
	h := highpass(l)
	a, b := convolve(in.Samples, l), convolve(in.Samples, h)
	ref := reference(in.Samples, in.Taps)
	sum := merge(a, b)
	return Split{l, h, a, b, ref, sum, response(l, h, in.SampleRate), in.Taps / 2, maxResidual(ref, sum), peak(a), peak(b), peak(sum), peak(in.Samples), in.SampleRate}
}
