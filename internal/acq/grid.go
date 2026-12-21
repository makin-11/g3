package acq

import (
	"fmt"
	"g3/internal/config"
	"math"
)

// grid represents FFT correlated power for each freqbins.bins:freqbins,phases:code phases.
type grid struct {
	max, step float64
	vals      [][]float64 // [frequency bin][correlation value]
	need, cnt int
}

func newGrid(cfg *config.Cfg) *grid {
	l, n := cfg.FreqBins(), cfg.Acq.FFTSize
	m := &grid{
		max:  cfg.Acq.FdMax,
		step: cfg.Acq.FdStep,
		vals: make([][]float64, l),
		need: int(cfg.Acq.CohMs),
	}

	for i := range m.vals {
		m.vals[i] = make([]float64, n)
	}
	return m

}

func (g *grid) binLen() int { return len(g.vals) }

func (g *grid) corrLen() int { return len(g.vals[0]) }

func (g *grid) reset() { g.cnt = 0 }

func (g *grid) doppler(n int) float64 { return -g.max + g.step*float64(n) }

func (g *grid) findPeak() (float64, float64, bool) {

	fdIdx, cdIdx, peak := 0, 0, 0.0

	// =========================
	// first peak search
	// =========================

	for i := 0; i < g.binLen(); i++ {
		for j := 0; j < g.corrLen(); j++ {

			v := g.vals[i][j]

			if v > peak {
				peak, fdIdx, cdIdx = v, i, j
			}
		}
	}

	// =========================
	// doppler parabola interpolation
	// =========================

	peakFd := g.doppler(fdIdx)
	interpPeak := peak

	if fdIdx > 0 && fdIdx < g.binLen()-1 {

		e := g.vals[fdIdx-1][cdIdx]
		p := g.vals[fdIdx][cdIdx]
		l := g.vals[fdIdx+1][cdIdx]

		den := e - 2*p + l

		// avoid divide-by-zero
		if den != 0 {

			// sub-bin doppler offset
			sigma := 0.5 * (e - l) / den

			peakFd += g.step * sigma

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
	excludeFdBins := int(math.Ceil(excludeDopplerHz / g.step))

	// コードフェーズの除外サンプル数（固定値またはチップ幅から計算）
	const excludeCodeSamples = 2

	second := 0.0

	for i := 0; i < g.binLen(); i++ {
		for j := 0; j < g.corrLen(); j++ {

			fdDiff := i - fdIdx
			if fdDiff < 0 {
				fdDiff = -fdDiff
			}

			cpDiff := j - cdIdx
			if cpDiff < 0 {
				cpDiff = -cpDiff
			}

			// コードフェーズの周回処理（Circular）
			if cpDiff > g.corrLen()/2 {
				cpDiff = g.corrLen() - cpDiff
			}

			// 【修正ポイント】
			// 計算した excludeFdBins を用いて除外判定を行う
			if fdDiff <= excludeFdBins && cpDiff <= excludeCodeSamples {
				continue
			}

			v := g.vals[i][j]
			if v > second {
				second = v
			}
		}
	}

	// =========================
	// acquisition decision
	// =========================

	ok := second > 0 && interpPeak/second > 1.6

	fmt.Printf("AcqFd:%.3f AcqRatio:%.3f \n", peakFd, interpPeak/second)

	return peakFd, float64(cdIdx), ok
}
