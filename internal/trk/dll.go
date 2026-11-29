package trk

import (
	"g2/internal/config"
	"math"
)

type DLL struct {
	bn float64 // ノイズ等価帯域幅 [Hz] (e.g., 2.0)
	ti float64 // 積分・コヒーレント時間 [sec] (e.g., 0.010 = 10ms)
	d  float64 // アーリー・レイト間隔（チップ）
	kp float64 // ループゲイン（計算によって決定

	sumEI, sumEQ float64
	sumLI, sumLQ float64
	cnt, need    int
	err          float64 // 識別器の出力エラー
}

// NewDLL は帯域幅(bn)と積分時間(t)、チップ間隔(distance)を指定して初期化します
func newDLL(cfg config.DLLConfig) *DLL {
	d := &DLL{
		bn: cfg.Bn,
		ti: cfg.Ti,
		d:  cfg.Distance,
	}
	d.calcCoef()
	return d
}

func (d *DLL) calcCoef() {
	d.kp = 4.0 * d.bn * d.ti

}

func (d *DLL) update(ie, qe, il, ql float64) bool {
	// 識別器エラーの計算

	// 修正後
	d.add(ie, qe, il, ql)
	if !d.ready() {
		return false
	}

	// 積算値を使って弁別器を実行
	d.err = d.discriminate(d.sumEI, d.sumEQ, d.sumLI, d.sumLQ) * d.d
	d.reset() // 次回のためにリセット
	return true

	// 計算されたゲイン kp を適用してコード疑似距離（または周波数）の補正量を返す
	// distance（チップ間隔）を考慮してスケールを合わせるのが一般的です
	return false
}

func (d *DLL) discriminate(ie, qe, il, ql float64) float64 {
	e := math.Hypot(ie, qe)
	l := math.Hypot(il, ql)

	// 分母がゼロになるのを防ぐ安全弁
	if (e + l) == 0 {
		return 0.0
	}

	// 正規化された アーリー・マイナス・レイト振幅識別器 (Normalized Early-Minus-Late Amplitude)
	err := (e - l) / (e + l)
	return err
}

func (d *DLL) add(ei, eq, li, lq float64) {
	d.sumEI += ei
	d.sumEQ += eq
	d.sumLI += li
	d.sumLQ += lq
	d.cnt++

}

func (d *DLL) ready() bool {
	return d.cnt >= d.need // need回以上積算されたらready
}

func (d *DLL) reset() {
	d.cnt = 0
	d.sumEI, d.sumEQ, d.sumLI, d.sumLQ = 0.0, 0.0, 0.0, 0.0
}
