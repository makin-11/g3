package acq

import (
	"g3/internal/code"
	"g3/internal/gnss"

	"gonum.org/v1/gonum/dsp/fourier"
)

type replica struct {
	m map[gnss.SigKey][]complex128 // prn -> conj(code FFT)
}

func newReplica(n int, fs float64, codes *code.Codes) *replica {
	fft := fourier.NewCmplxFFT(n)

	m := make(map[gnss.SigKey][]complex128, codes.Lengh())

	for _, id := range gnss.AllIDs {
		switch id {

		case gnss.GPSL1CA:
			for _, prn := range id.Prnlist() {
				key := gnss.SigKey{Id: id, Prn: prn}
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

	return &replica{m: m}
}

func (c *replica) Get(key gnss.SigKey) []complex128 {
	return c.m[key]
}
