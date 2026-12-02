package acq

import (
	"math"

	"g3/internal/config"
)

type LUT struct {
	data [][]complex128 // [freqBin][codephase]
}

func newLUT(cfg *config.Config) *LUT {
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

	return &LUT{data: data}
}

func (l *LUT) row(i int) []complex128 {
	return l.data[i]
}
func (l *LUT) freqBins() int {
	return len(l.data)
}

func (l *LUT) codePhases() int {
	if len(l.data) == 0 {
		return 0
	}
	return len(l.data[0])
}
