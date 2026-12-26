package acq

import (
	"g3/internal/code"
	"g3/internal/config"
	"g3/internal/gnss"
)

//=========== L1CAAcquirer aquisition instance ===================

type L1CA struct {
	key  gnss.SigKey
	lut  *Lut        // doppler table with complex format.
	corr *correlator // FFT once
	grid *grid
}

// Result represents the result of satellite acquisition
type Result struct {
	Key          gnss.SigKey
	Fd, Pha, Cn0 float64 // freq, codephase, Cn0
	Ok           bool
}

func (a *Result) init(fd float64, pha float64, cn0 float64) {
	a.Fd, a.Pha, a.Cn0 = fd, pha, cn0

}

func NewL1CA(key gnss.SigKey, lut *Lut, code *code.Codes, cfg *config.Cfg) *L1CA {
	return &L1CA{
		key:  key,
		lut:  lut,
		corr: newCorrelator(key, cfg, newReplica(cfg.Acq.FFTSize, cfg.Fs, code)),
		grid: newGrid(cfg, key),
	}
}

func (ca *L1CA) step(iq []complex128) bool {
	n := ca.lut.bins()
	for i := 0; i < n; i++ {
		dopp := ca.lut.getlo(i)          // []complex128
		pwr := ca.corr.fftCorr(iq, dopp) // []float64

		for j := 0; j < len(pwr); j++ {
			ca.grid.vals[i][j] += pwr[j]
		}
	}
	ca.grid.cnt++
	if ca.grid.cnt >= ca.grid.need {
		return true

	}
	return false
}

func (ca *L1CA) Acquire(iq []complex128) Result {
	r := Result{Key: ca.key}

	if !ca.step(iq) {
		return r
	}

	r.Fd, r.Pha, r.Ok = ca.grid.findPeak()

	ca.grid.reset()

	return r
}
