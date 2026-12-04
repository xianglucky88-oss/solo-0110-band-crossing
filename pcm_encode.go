package main

import (
	"bytes"
	"encoding/binary"
	"math"
)

func wav(samples []float64, rate int) []byte {
	b := new(bytes.Buffer)
	put := func(v any) { _ = binary.Write(b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	put(uint32(36 + 2*len(samples)))
	b.WriteString("WAVEfmt ")
	put(uint32(16))
	put(uint16(1))
	put(uint16(1))
	put(uint32(rate))
	put(uint32(rate * 2))
	put(uint16(2))
	put(uint16(16))
	b.WriteString("data")
	put(uint32(2 * len(samples)))
	for _, x := range samples {
		put(int16(math.Round(clamp(x*32768, -32768, 32767))))
	}
	return b.Bytes()
}
