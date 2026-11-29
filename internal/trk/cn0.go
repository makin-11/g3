package trk

import (
	"math"
)

const (
	snvWindowSize = 10    // 統計を取るサンプル数（20ms分）
	snvTi         = 0.001 // 積分時間 [s] (1ms = 0.001秒)
)

type CN0 struct {
	sumP  float64 // P = I^2 + Q^2 の和
	sumP2 float64 // P^2 の和
	count int

	value float64 // 現在の C/N0 [dB-Hz]

	// IIR smoothing パラメータ
	alpha float64
	init  bool
}

func newCN0() *CN0 {
	return &CN0{
		alpha: 0.1, // IIR smoothing 係数
	}
}

// Update は 1ms ごとに呼び出し、Prompt Correlator の IP, QP を渡す。
// 20ms 分データが溜まると true を返し、c.value に最新の C/N0 [dB-Hz] を更新する。
func (c *CN0) update(ip, qp float64) bool {

	// 1msごとの電力 Pk = I^2 + Q^2
	p := (ip * ip) + (qp * qp)

	c.sumP += p
	c.sumP2 += p * p
	c.count++

	// 指定サンプル数（20ms）溜まるまで待つ
	if c.count < snvWindowSize {
		return false
	}

	N := float64(c.count)

	// P の平均（E[P]）および P^2 の平均（E[P^2]）
	meanP := c.sumP / N
	meanP2 := c.sumP2 / N

	var newCN0 float64

	// 分散の計算および平方根項（2*E[P]^2 - E[P^2]）のチェック
	// 理論上: 2*(E[P])^2 - E[P^2] >= 0 となる
	term := (2.0 * meanP * meanP) - meanP2

	if term <= 0 || meanP <= 0 {
		// 信号が極めて弱い（ほぼ純粋なレイリー分布のノイズ）、または計算不可の場合
		newCN0 = 10.0
	} else {
		sqrtTerm := math.Sqrt(term)
		denom := meanP - sqrtTerm

		if denom <= 0 {
			// 分母保護
			newCN0 = 55.0
		} else {
			// SNV法による線形SNRの算出
			snrLinear := sqrtTerm / denom

			// C/N0 [dB-Hz] への換算 (1/Ti = 1000)
			// C/N0 = 10 * log10(snrLinear / Ti)
			cn0Val := 10.0 * math.Log10(snrLinear/snvTi)

			// ガード処理
			if cn0Val < 10.0 {
				newCN0 = 10.0
			} else if cn0Val > 55.0 {
				newCN0 = 55.0
			} else {
				newCN0 = cn0Val
			}
		}
	}

	// IIR フィルタ（平滑化）
	if !c.init {
		c.value = newCN0
		c.init = true
	} else {
		c.value = (1.0-c.alpha)*c.value + c.alpha*newCN0
	}

	// 蓄積変数のリセット
	c.Reset()

	return true
}

func (c *CN0) Value() float64 {
	return c.value
}

func (c *CN0) Reset() {
	c.sumP = 0
	c.sumP2 = 0
	c.count = 0
}
