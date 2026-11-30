package trk

import (
	"g3/internal/config"
	"math"
)

type carr struct {
	state State
	out   float64
	fll   *FLL
	pll   *PLL
}

func newCarr(fllCfg config.FLLConfig, pllCfg config.PLLConfig) *carr {
	return &carr{
		state: fll,
		fll:   newFLL(fllCfg),
		pll:   newPLL(pllCfg),
	}
}

// 1msごとの I/P, Q/P を受けて、NCOの周波数を更新すべきタイミングと周波数を返す
func (c *carr) update(ip, qp float64) (bool, loopResult) {
	var res loopResult
	switch c.state {
	case fll:
		ok, res := c.fll.update(ip, qp)
		if !ok {
			return false, res
		}
		if res.locked {
			println("fll locked")
			c.state = fllpll
			c.pll.integ = res.freqHz * 2 * math.Pi // [rad/s]
			c.fll.setBn(5.0)
		}
		return true, res

	case fllpll:
		fllok, _ := c.fll.update(ip, qp)
		pllok, resPLL := c.pll.update(ip, qp)

		if !fllok && !pllok {
			return false, res
		}

		res.freqHz = resPLL.freqHz //FLLの周波数「補正値」を使用する。

		res.sumIP, res.sumQP, res.phaErr = resPLL.sumIP, resPLL.sumQP, resPLL.phaErr

		if resPLL.locked {
			c.state = pll
		}
		return true, res

	case pll:
		ok, res := c.pll.update(ip, qp)
		if !ok {
			return false, res
		}

		return true, res
	}
	return false, res
}

func (c *carr) fli() float64 {
	return c.fll.fli
}

func (c *carr) pli() float64 {
	return c.pll.pli
}
