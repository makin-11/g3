package acq

import (
	"g3/internal/code"
	"g3/internal/config"
	"g3/internal/ctx"
	"g3/internal/gnss"
)

//=========== L1CAAcquirer aquisition instance ===================

type L1CAAcquirer struct {
	key   gnss.SignalKey
	rpl   *CodeSpectrum
	ctx   *ctx.Context
	corr  *correlator // do FFT once
	corrM *corrMap
}

// Result represents the result of satellite acquisition
type AcqResult struct {
	Key     gnss.SignalKey
	Fd      float64 // +/-Doppler frequency [Hz] from center freq.
	CodePha float64 // Code phase
	Cn0     float64 // AcqCn0 based on Peakpwr/NoisePwr.
	Ok      bool    // Acquisition success flag
}

func (a *AcqResult) init(fd float64, pha float64, cn0 float64) {
	a.Fd = fd
	a.CodePha = pha
	a.Cn0 = cn0
	// a.ok = a.check()  return judgment.

}

func NewL1CA(key gnss.SignalKey, cfg *config.Config, ctx *ctx.Context, code *code.Code) *L1CAAcquirer {

	return &L1CAAcquirer{
		key:   key,
		ctx:   ctx,
		corr:  newcorrelator(key, cfg, ctx, newCodeSpectrum(cfg.Acq.FFTSize, cfg.Fs, code)),
		corrM: newcorrMap(cfg),
	}
}

//=========== L1CAAcquirer pushes result===================

func (ca *L1CAAcquirer) step(iq []complex128) bool {
	bins := ca.ctx.LUTfreqBins()

	for i := 0; i < bins; i++ {
		dopp := ca.ctx.LUTRow(i)         // []complex128
		pwr := ca.corr.fftCorr(iq, dopp) // []float64

		for j := 0; j < len(pwr); j++ {
			ca.corrM.vals[i][j] += pwr[j]
		}
	}
	ca.corrM.collected++
	if ca.corrM.collected >= ca.corrM.need {
		return true

	}
	return false
}

func (ca *L1CAAcquirer) Acquire(iq []complex128) AcqResult {
	res := AcqResult{Key: ca.key}

	done := ca.step(iq)
	if !done {
		return res
	}

	res.Fd, res.CodePha, res.Ok = ca.corrM.findPeak()

	ca.corrM.reset()

	return res
}
