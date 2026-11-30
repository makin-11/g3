package acq

import (
	"fmt"
	"g3/internal/config"
	"math"
)

//=========== L1CA aqc judgement logic ===================

type corrMap struct {
	max        float64
	step       float64
	freqBins   int
	codePhases int
	vals       [][]float64

	need      int
	collected int
}

func newcorrMap(cfg *config.Config) *corrMap {
	fb := cfg.FreqBins()
	n := cfg.Acq.FFTSize
	m := &corrMap{
		max:        cfg.Acq.FdMax,
		step:       cfg.Acq.FdStep,
		freqBins:   fb,
		codePhases: n,
		vals:       make([][]float64, fb),

		need: int(cfg.Acq.CohMs),
	}

	for i := range m.vals {
		m.vals[i] = make([]float64, n)
	}
	return m

}

func (crm *corrMap) reset() {
	crm.collected = 0
}

func (crm *corrMap) doppler(n int) float64 {
	return -crm.max + crm.step*float64(n)
}

func (cM *corrMap) findPeak() (float64, float64, bool) {

	fdIdx, cdIdx := 0, 0
	peak := 0.0

	// =========================
	// first peak search
	// =========================

	for i := 0; i < cM.freqBins; i++ {
		for j := 0; j < cM.codePhases; j++ {

			v := cM.vals[i][j]

			if v > peak {
				peak = v
				fdIdx = i
				cdIdx = j
			}
		}
	}

	// =========================
	// doppler parabola interpolation
	// =========================

	peakFd := cM.doppler(fdIdx)
	interpPeak := peak

	if fdIdx > 0 && fdIdx < cM.freqBins-1 {

		e := cM.vals[fdIdx-1][cdIdx]
		p := cM.vals[fdIdx][cdIdx]
		l := cM.vals[fdIdx+1][cdIdx]

		den := e - 2*p + l

		// avoid divide-by-zero
		if den != 0 {

			// sub-bin doppler offset
			sigma := 0.5 * (e - l) / den

			peakFd += cM.step * sigma

			// interpolated peak value
			interpPeak = p - ((e-l)*(e-l))/(8*den)
		}
	}

	// =========================
	// second peak search
	// =========================
	// =========================
	// セカンドピーク探索の修正
	// =========================

	// 例: ドップラー方向の除外幅を ±500 Hz に固定設定する場合
	const excludeDopplerHz = 500.0
	// cM.step (Hz/bin) に基づいて除外する Bin 数を計算（切り上げ）
	excludeFdBins := int(math.Ceil(excludeDopplerHz / cM.step))

	// コードフェーズの除外サンプル数（固定値またはチップ幅から計算）
	const excludeCodeSamples = 2

	second := 0.0

	for i := 0; i < cM.freqBins; i++ {
		for j := 0; j < cM.codePhases; j++ {

			fdDiff := i - fdIdx
			if fdDiff < 0 {
				fdDiff = -fdDiff
			}

			cpDiff := j - cdIdx
			if cpDiff < 0 {
				cpDiff = -cpDiff
			}

			// コードフェーズの周回処理（Circular）
			if cpDiff > cM.codePhases/2 {
				cpDiff = cM.codePhases - cpDiff
			}

			// 【修正ポイント】
			// 計算した excludeFdBins を用いて除外判定を行う
			if fdDiff <= excludeFdBins && cpDiff <= excludeCodeSamples {
				continue
			}

			v := cM.vals[i][j]
			if v > second {
				second = v
			}
		}
	}

	// =========================
	// acquisition decision
	// =========================

	ok := second > 0 && interpPeak/second > 1.6

	fmt.Printf("%.3f\n", peakFd)

	return peakFd, float64(cdIdx), ok
}
