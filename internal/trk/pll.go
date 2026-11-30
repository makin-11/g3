package trk

import (
	"g3/internal/config"
	"math"
)

type PLL struct {
	bn     float64
	ti     float64
	kp, ki float64

	sumI, sumQ float64
	cnt, need  int

	freq  float64
	integ float64

	pli             float64
	cntPli          int
	lockrad, varrad float64
	stats           *movingStats
}

func newPLL(cfg config.PLLConfig) *PLL {
	p := &PLL{
		bn:    cfg.Bn,
		ti:    cfg.Ti,
		need:  cfg.SumCnt,
		stats: newMovingStats(cfg.PullIn),
		cnt:   1,
	}
	p.calcCoeff()
	return p
}

// 2. ループフィルタの共通計算処理
func (p *PLL) loopFilter(rawErr float64) {
	prop := p.kp * rawErr
	p.integ += p.ki * rawErr * p.ti
	p.freq = prop + p.integ // [rad/s]
}

func (p *PLL) add(ip, qp float64) {
	p.sumI += ip
	p.sumQ += qp
	p.cnt++
}

func (p *PLL) ready() bool {
	return p.cnt >= p.need // need回以上積算されたらready
}

func (p *PLL) reset() {
	p.cnt = 1
	p.sumI, p.sumQ = 0, 0
}

// Wide PLLの更新
func (p *PLL) update(i, q float64) (bool, loopResult) {
	var res loopResult
	res.freqHz = p.freq // set previous freq when loop is also not ready.
	p.add(i, q)
	if !p.ready() {
		return false, res
	}

	err := atancostas(p.sumI, p.sumQ)
	p.loopFilter(err)

	res.freqHz = p.freq / (2 * math.Pi)
	res.sumIP, res.sumQP = p.sumI, p.sumQ
	res.locked = p.updateLock(err)
	res.phaErr = err
	res.locked = p.checkPli()

	p.reset()

	return true, res
}
func (p *PLL) updateLock(phaseerr float64) bool {
	p.stats.push(phaseerr)
	if !p.stats.ready() {
		return false
	}
	mean := p.stats.meanAbs()
	std := p.stats.stddev()

	return (mean < p.lockrad && std < p.varrad && p.checkPli())
}
func (p *PLL) checkPli() bool {
	i2, q2 := p.sumI*p.sumI, p.sumQ*p.sumQ
	denom := i2 + q2
	if denom == 0 {
		return false
	}

	rawPli := (i2 - q2) / denom

	// 一次元IIRフィルタ（平滑化係数 alpha = 0.1 の場合）
	const alpha = 0.1
	p.pli = alpha*rawPli + (1.0-alpha)*p.pli

	// 閾値判定
	if p.pli <= 0.8 {
		p.cntPli = 0
		return false
	}

	p.cntPli++
	return p.cntPli >= 100
}

func (p *PLL) calcCoeff() {
	const zeta = 0.707106
	const kv = 1.0
	kd := 1.0

	wn := (8.0 * zeta * p.bn) / (4.0*zeta*zeta + 1.0)

	// 3. 弁別器ゲイン(kd)とVCO(NCO)ゲイン(kv)で正規化
	denom := kd * kv
	if denom == 0 {
		println("calcCoeff divided 0!err")
		return
	}

	p.kp = (2.0 * zeta * wn) / denom
	p.ki = (wn * wn) / denom

}

func costas(i, q float64) float64 {
	const epsilon = 1e-10

	err := i * q
	//	denom := (i * i) + (q * q)
	//	if denom < epsilon {
	//		return 0.0
	//	}

	return err // / denom

}

func atancostas(i, q float64) float64 {

	out := math.Atan2(q*sign(i), math.Abs(i))

	return out

}
