package trk

import (
	"g3/internal/config"
	"math"
)

type FLL struct {
	kp float64

	freq         float64
	sumI, sumQ   float64
	prevI, prevQ float64
	hasPrev      bool

	cnt, need int
	ti        float64

	fli           float64
	cntFli        int
	lockHz, varHz float64
	stats         *movingStats
}

func newFLL(cfg config.FLLConfig) *FLL {
	return &FLL{
		kp:     calcCoef(cfg.Bn, cfg.Ti),
		need:   cfg.SumCnt,
		cnt:    1,
		ti:     cfg.Ti,
		lockHz: cfg.LockHz,
		varHz:  cfg.VarHz,
		stats:  newMovingStats(cfg.PullIn),
	}
}

func (f *FLL) update(i, q float64) (bool, loopResult) {
	var res loopResult
	res.freqHz = f.freq
	f.add(i, q)
	if !f.ready() {
		return false, res
	}

	// 初回判定
	if !f.hasPrev {
		f.prevI, f.prevQ = f.sumI, f.sumQ
		f.hasPrev = true
		f.reset()
		return false, res
	}

	dot := f.prevI*f.sumI + f.prevQ*f.sumQ
	cross := f.prevI*f.sumQ - f.sumI*f.prevQ

	f.prevI, f.prevQ = f.sumI, f.sumQ
	f.reset()

	if dot == 0 && cross == 0 {
		return false, res
	}

	deltaHz := f.discriminate(dot, cross)
	corHz := f.kp * deltaHz
	f.freq += corHz

	isFliLocked := f.checkFli(dot, cross)

	res.freqHz = f.freq
	res.corrHz = corHz
	res.locked = f.updateLock(corHz, isFliLocked)

	return true, res
}

func (f *FLL) discriminate(dot, cross float64) float64 {
	// ★ 修正: math.Atan -> math.Atan2 で 4象限安全化 & 引込み範囲拡大
	errRad := math.Atan2(cross*sign(dot), math.Abs(dot))
	return errRad / (2 * math.Pi * f.ti)
}

func (f *FLL) updateLock(corHz float64, fliLocked bool) bool {
	f.stats.push(corHz)
	if !f.stats.ready() {
		return false
	}
	mean := f.stats.meanAbs()
	std := f.stats.stddev()

	// 統計判定と FLI ロック状態を組み合わせて判定
	return (mean < f.lockHz && std < f.varHz && fliLocked)
}

func (f *FLL) checkFli(dot, cross float64) bool {
	dp2, cp2 := dot*dot, cross*cross
	denom := dp2 + cp2
	if denom < 1e-10 {
		return false
	}

	rawFli := (dp2 - cp2) / denom

	const alpha = 0.1
	f.fli = (1.0-alpha)*f.fli + alpha*rawFli

	if f.fli <= 0.7 {
		f.cntFli = 0
		return false
	}

	f.cntFli++
	return f.cntFli >= 100
}

func (f *FLL) pass(thre float64) bool {
	return f.fli > thre
}

func (f *FLL) setBn(bn float64) {
	f.kp = calcCoef(bn, f.ti)
}

func (f *FLL) add(ip, qp float64) {
	f.sumI += ip
	f.sumQ += qp
	f.cnt++
}

func (f *FLL) ready() bool {
	return f.cnt >= f.need
}

func (f *FLL) reset() {
	f.cnt = 1
	f.sumI, f.sumQ = 0, 0
}

func calcCoef(Bn, Tl float64) float64 {
	return 4.0 * Bn * Tl
}

func sign(v float64) float64 {
	if v < 0 {
		return -1.0
	}
	return 1.0
}
