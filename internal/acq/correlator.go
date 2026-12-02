package acq

import (
	"g3/internal/config"
	"g3/internal/gnss"

	"gonum.org/v1/gonum/dsp/fourier"
)

//=========== L1CA correlator logic===================

type correlator struct {
	signalkey gnss.SigKey
	rpl       *replica
	fft       *fourier.CmplxFFT
	shifted   []complex128 // buffer for doppler shifted IQ
	mixed     []complex128 // buffer for mixed IQ
}

func newCorrelator(key gnss.SigKey, cfg *config.Cfg, rpl *replica) *correlator {
	return &correlator{
		signalkey: key,
		rpl:       rpl,
		fft:       fourier.NewCmplxFFT(cfg.FFTSize()),
		shifted:   make([]complex128, cfg.FFTSize()),
		mixed:     make([]complex128, cfg.FFTSize()),
	}
}

func (c *correlator) fftCorr(iq []complex128, localLUT []complex128) []float64 {
	// doppler wipeoff and FFT.
	for i := range localLUT {
		c.shifted[i] = iq[i] * (localLUT)[i]
	}
	ffted := c.fft.Coefficients(nil, c.shifted)

	// multiply with replica(code freq-domain conj.)
	rpl := c.rpl.Get(c.signalkey)
	for i := range ffted {
		c.mixed[i] = ffted[i] * rpl[i]
	}

	// IFFT and get Abs.
	corr := c.fft.Sequence(nil, c.mixed)
	pwr := make([]float64, len(iq))
	for i, v := range corr {
		pwr[i] = real(v)*real(v) + imag(v)*imag(v)
	}
	return pwr

}
