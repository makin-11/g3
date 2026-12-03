package acq

import (
	"math"

	"g3/internal/config"
)

type lut struct {
	data [][]complex128 // [freqBin][lo]
}

func newLut(cfg *config.Cfg) *lut {
	freqBins := cfg.FreqBins()
	n := cfg.Acq.FFTSize
	ts := cfg.Ts()

	data := make([][]complex128, freqBins)

	for i := 0; i < freqBins; i++ {
		fd := -cfg.Acq.FdMax + float64(i)*cfg.Acq.FdStep

		row := make([]complex128, n)

		for j := 0; j < n; j++ {
			t := float64(j) * ts

			row[j] = complex128(complex(
				math.Cos(2*math.Pi*fd*t), //  反対回転させてる。！
				math.Sin(2*math.Pi*fd*t),
			))
		}

		data[i] = row
	}

	return &lut{data: data}
}

func (l *lut) getlo(i int) []complex128 { return l.data[i] }

func (l *lut) bins() int { return len(l.data) }

func (l *lut) loLen() int { return len(l.data[0]) }
