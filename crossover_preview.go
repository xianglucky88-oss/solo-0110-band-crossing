package main

func visualize(in Input, s Split) string {
	d := picture(720, 320)
	d.rect(0, 0, 720, 320, "#eff5f3")
	d.text(20, 28, "低通 / 高通 / 合成幅频响应", "#193b3e")
	for i := 0; i < 5; i++ {
		y := 254 - float64(i)*50
		d.line(40, y, 690, y, "#c4d5d2", 1)
		d.text(6, y+4, num(float64(i) * .25)[:4], "#193b3e")
	}
	for i := 1; i < len(s.Responses); i++ {
		a, b := s.Responses[i-1], s.Responses[i]
		x1 := 40 + 650*a.Frequency/(float64(s.Rate)/2)
		x2 := 40 + 650*b.Frequency/(float64(s.Rate)/2)
		d.line(x1, 254-a.Low*200, x2, 254-b.Low*200, "#007a8a", 2)
		d.line(x1, 254-a.High*200, x2, 254-b.High*200, "#d67831", 2)
		d.line(x1, 254-a.Combined*200, x2, 254-b.Combined*200, "#193b3e", 1)
	}
	x := 40 + 650*in.Cutoff/(float64(s.Rate)/2)
	d.line(x, 35, x, 260, "#ae3355", 1)
	d.text(x+5, 45, "截止", "#ae3355")
	d.text(40, 287, "0 Hz · 蓝：低通  橙：高通  深绿：合成", "#193b3e")
	d.text(645, 287, num(float64(s.Rate) / 2)[:5]+" Hz", "#193b3e")
	return d.done()
}
