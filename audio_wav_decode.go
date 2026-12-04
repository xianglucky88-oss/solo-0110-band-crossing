package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
)

func decodeWAV(s string) ([]float64, int, error) {
	bad := func() ([]float64, int, error) { return nil, 0, fmt.Errorf("expected mono PCM16 RIFF/WAVE") }
	b, e := base64.StdEncoding.DecodeString(s)
	if e != nil || len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return bad()
	}
	rate := 0
	var pcm []byte
	end := int(binary.LittleEndian.Uint32(b[4:])) + 8
	if end < 12 || end > len(b) {
		return bad()
	}
	for i := 12; i+8 <= end; {
		n := int(binary.LittleEndian.Uint32(b[i+4:]))
		if n > end-i-8 {
			return bad()
		}
		data := b[i+8 : i+8+n]
		switch string(b[i : i+4]) {
		case "fmt ":
			if n < 16 || binary.LittleEndian.Uint16(data) != 1 || binary.LittleEndian.Uint16(data[2:]) != 1 || binary.LittleEndian.Uint16(data[14:]) != 16 {
				return bad()
			}
			rate = int(binary.LittleEndian.Uint32(data[4:]))
		case "data":
			pcm = data
		}
		i += 8 + n + n%2
	}
	if rate == 0 || len(pcm) == 0 || len(pcm)%2 != 0 || len(pcm) > 131072 {
		return bad()
	}
	samples := make([]float64, len(pcm)/2)
	for i := range samples {
		samples[i] = float64(int16(binary.LittleEndian.Uint16(pcm[2*i:]))) / 32768
	}
	return samples, rate, nil
}
