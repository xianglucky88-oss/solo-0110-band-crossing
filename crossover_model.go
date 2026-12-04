package main

const productName = "频带合拢台"
const productDescription = "设计互补 FIR 分频，检查独立低高频成品与延迟后原波的重建一致性。输入浮点单声道样本或 PCM16 WAV 的 Base64。"

var fieldLabels = map[string]string{"sampleRate": "采样率 Hz", "cutoff": "截止频率 Hz", "taps": "抽头数（奇数）", "window": "窗形 hann / blackman / rectangular", "samples": "单声道浮点样本", "wav": "PCM16 WAV Base64（可选）"}

type Input struct {
	SampleRate int       `json:"sampleRate"`
	Cutoff     float64   `json:"cutoff"`
	Taps       int       `json:"taps"`
	Window     string    `json:"window"`
	Samples    []float64 `json:"samples"`
	WAV        string    `json:"wav"`
}
type Response struct{ Frequency, Low, High, Combined float64 }
type Split struct {
	LowKernel, HighKernel                           []float64
	Low, High, Reference, Sum                       []float64
	Responses                                       []Response
	Delay                                           int
	Residual, LowPeak, HighPeak, SumPeak, InputPeak float64
	Rate                                            int
}
