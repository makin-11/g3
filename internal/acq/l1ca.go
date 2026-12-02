package acq

import (
	"g3/internal/code"
	"g3/internal/config"
	"g3/internal/gnss"
)

//=========== L1CAAcquirer aquisition instance ===================

type L1CAAcquirer struct {
	key  gnss.SigKey
	lut  *LUT        // doppler table with complex format.
	corr *correlator // FFT once
	grid *grid
}

// Result represents the result of satellite acquisition
type AcqResult struct {
	Key          gnss.SigKey
	Fd, Pha, Cn0 float64
	Ok           bool
}

func (a *AcqResult) init(fd float64, pha float64, cn0 float64) {
	a.Fd, a.Pha, a.Cn0 = fd, pha, cn0

}

func NewL1CA(key gnss.SigKey, cfg *config.Config, code *code.Code) *L1CAAcquirer {
	return &L1CAAcquirer{
		key:  key,
		lut:  newLUT(cfg),
		corr: newCorrelator(key, cfg, newreplica(cfg.Acq.FFTSize, cfg.Fs, code)),
		grid: newGrid(cfg),
	}
}

func (ca *L1CAAcquirer) step(iq []complex128) bool {
	bins := ca.lut.freqBins()

	for i := 0; i < bins; i++ {
		dopp := ca.lut.row(i)            // []complex128
		pwr := ca.corr.fftCorr(iq, dopp) // []float64

		for j := 0; j < len(pwr); j++ {
			ca.grid.vals[i][j] += pwr[j]
		}
	}
	ca.grid.ctr++
	if ca.grid.ctr >= ca.grid.need {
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

	res.Fd, res.Pha, res.Ok = ca.grid.findPeak()

	ca.grid.reset()

	return res
}
