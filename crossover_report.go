package main

import "fmt"

func report(in Input, s Split) Result {
	g := sharedExportGain(s)
	o := Result{Metrics: []Metric{{"群延迟（样本）", fmt.Sprint(s.Delay)}, {"重建残差", fmt.Sprintf("%.3g", s.Residual)}, {"低通峰值", num(s.LowPeak)}, {"高通峰值", num(s.HighPeak)}, {"导出共享增益", num(g)}}, Columns: []string{"频率 Hz", "低通", "高通", "相干合成"}, Preview: visualize(in, s)}
	for _, r := range s.Responses {
		o.Rows = append(o.Rows, []string{num(r.Frequency), num(r.Low), num(r.High), num(r.Combined)})
	}
	o.Artifacts = []Artifact{artifact("low.wav", "audio/wav", wav(gainSamples(s.Low, g), s.Rate)), artifact("high.wav", "audio/wav", wav(gainSamples(s.High, g), s.Rate)), artifact("sum.wav", "audio/wav", wav(gainSamples(s.Sum, g), s.Rate)), jsonArtifact("filter.json", map[string]any{"low": s.LowKernel, "high": s.HighKernel, "delay": s.Delay, "gain": g, "rate": s.Rate})}
	return o
}
