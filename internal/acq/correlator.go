package acq

import (
	"g3/internal/config"
	"g3/internal/gnss"

	"gonum.org/v1/gonum/dsp/fourier"
)

//=========== L1CA correlator logic===================

type correlator struct {
	sigkey gnss.SigKey
	rpl    *replica
	fft    *fourier.CmplxFFT
	shift  []complex128 // buffer for doppler shifted IQ
	mix    []complex128 // buffer for mixed IQ
}

func newCorrelator(key gnss.SigKey, cfg *config.Cfg, rpl *replica) *correlator {
	return &correlator{
		sigkey: key,
		rpl:    rpl,
		fft:    fourier.NewCmplxFFT(cfg.FFTSize()),
		shift:  make([]complex128, cfg.FFTSize()),
		mix:    make([]complex128, cfg.FFTSize()),
	}
}

func (c *correlator) fftCorr(iq []complex128, fds []complex128) []float64 {
	// doppler wipeoff and FFT.
	for i := range fds {
		c.shift[i] = iq[i] * (fds)[i]
	}
	ffted := c.fft.Coefficients(nil, c.shift)

	// multiply with replica(code freq-domain conj.)
	rpl := c.rpl.Get(c.sigkey)
	for i := range ffted {
		c.mix[i] = ffted[i] * rpl[i]
	}

	// IFFT and get Abs.
	corr := c.fft.Sequence(nil, c.mix)
	abs := make([]float64, len(iq))
	for i, v := range corr {
		abs[i] = real(v)*real(v) + imag(v)*imag(v)
	}
	return abs

}
