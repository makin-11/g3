package acq

import (
	"g3/internal/config"
	"g3/internal/ctx"
	"g3/internal/gnss"

	"gonum.org/v1/gonum/dsp/fourier"
)

//=========== L1CA correlator logic===================

type correlator struct {
	signalkey gnss.SignalKey
	code      *CodeSpectrum
	ctx       *ctx.Context
	fft       *fourier.CmplxFFT
	shifted   []complex128 // buffer for doppler shifted IQ
	mixed     []complex128 // buffer for mixed IQ
}

func newcorrelator(key gnss.SignalKey, cfg *config.Config, ctx *ctx.Context, code *CodeSpectrum) *correlator {
	n := cfg.Acq.FFTSize
	return &correlator{
		signalkey: key,
		code:      code,
		ctx:       ctx,
		fft:       fourier.NewCmplxFFT(n),
		shifted:   make([]complex128, n),
		mixed:     make([]complex128, n),
	}
}

func (c *correlator) fftCorr(iq []complex128, localLUT []complex128) []float64 {

	n := len(iq)
	pwr := make([]float64, n)

	// doppler wipeoff
	for i := range localLUT {
		c.shifted[i] = iq[i] * (localLUT)[i]
	}

	iqFreq := c.fft.Coefficients(nil, c.shifted)

	// multiply with conj(code freq-domain.)
	codeFreq := c.code.Get(c.signalkey)

	for i := range iqFreq {
		c.mixed[i] = iqFreq[i] * codeFreq[i]
	}

	// IFFT
	corr := c.fft.Sequence(nil, c.mixed)

	// pwr
	for i, v := range corr {
		pwr[i] = real(v)*real(v) + imag(v)*imag(v)
	}
	return pwr

}
