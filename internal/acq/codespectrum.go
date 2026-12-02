package acq

import (
	"g3/internal/code"
	"g3/internal/gnss"

	"gonum.org/v1/gonum/dsp/fourier"
)

type CodeSpectrum struct {
	m map[gnss.SignalKey][]complex128 // prn -> conj(code FFT)
}

func newCodeSpectrum(n int, fs float64, codes *code.Code) *CodeSpectrum {
	fft := fourier.NewCmplxFFT(n)

	m := make(map[gnss.SignalKey][]complex128, codes.Lengh())

	for _, id := range gnss.AllIDs {
		switch id {

		case gnss.GPSL1CA:
			for _, prn := range id.Prnlist() {
				key := gnss.SignalKey{Id: id, Prn: prn}
				freq := fft.Coefficients(nil, codes.Resample(key, fs))
				for i := range freq {
					freq[i] = complex(real(freq[i]), -imag(freq[i])) // to conj.
				}
				m[key] = freq

			}

			// 将来ここに追加
			// case gnss.GALILEOE1:
			// case gnss.GLONASSL1:

		}
	}

	return &CodeSpectrum{m: m}
}

func (c *CodeSpectrum) Get(key gnss.SignalKey) []complex128 {
	return c.m[key]
}
