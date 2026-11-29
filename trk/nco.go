package trk

import (
	"math"
)

// CarrierNCO: キャリア数値制御発振器
type carrNCO struct {
	phase float64
	step  float64
	freq  float64
	fs    float64
}

func newCarrNCO(fs float64) *carrNCO {
	return &carrNCO{fs: fs}
}

func (c *carrNCO) next() complex128 {
	// 現在の位相で LO 信号を生成
	// 受信信号のダウンコンバート用として exp(-j * phase) を生成 (Cos - j*Sin)
	lo := complex(math.Cos(c.phase), -math.Sin(c.phase))

	// 次のサンプルに向けて位相を更新
	c.phase += c.step
	if c.phase >= 2*math.Pi {
		c.phase -= 2 * math.Pi
	} else if c.phase < 0 {
		c.phase += 2 * math.Pi
	}

	return lo
}

func (c *carrNCO) setLO(freq float64) {
	c.freq = freq
	c.step = 2 * math.Pi * c.freq / c.fs
}

// codeNCO: コード数値制御発振器
type codeNCO struct {
	phase    float64
	step     float64
	rate     float64
	fs       float64
	maxChips float64 // 1023 など
}

func newCodeNCO(fs float64, maxChips float64) *codeNCO {
	return &codeNCO{fs: fs, maxChips: maxChips}
}

func (c *codeNCO) next() float64 {
	out := c.phase
	c.phase += c.step

	// ロールオーバー処理（math.Mod を使うとより安全）
	for c.phase >= c.maxChips {
		c.phase -= c.maxChips
	}
	for c.phase < 0 {
		c.phase += c.maxChips
	}

	return out
}

func (c *codeNCO) setRate(rate float64) {
	c.rate = rate
	c.step = rate / c.fs
}
