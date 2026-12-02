package trk

import (
	"g3/internal/config"
	"math"
)

type kode struct {
	dll         *DLL
	nominalRate float64
	codeRate    float64 // 公称コードレート (L1 C/A なら 1.023 MHz)
	ratio       float64 // code/carrier freq
	codeLen     int     // コード長 (1023)
}

func newCode(dll config.DLLConfig, nominalRate float64, freqHz float64, codeLen int) *kode {
	return &kode{
		dll:         newDLL(dll),
		nominalRate: nominalRate,
		ratio:       nominalRate / freqHz,
		codeLen:     codeLen,
	}
}

// 相関結果と現在のキャリアドップラーを受け取り、DLLおよびコードNCOを更新する
func (c *kode) update(ie, qe, il, ql float64, carrDoppler float64) (updated bool) {
	if !c.dll.update(ie, qe, il, ql) {
		return false
	}

	// 1. キャリアドップラーからコードドップラーへの換算 (Carrier Aiding)(freq float64, updated bool)
	codeDoppler := carrDoppler * c.ratio

	// 2. 総コードレート = 公称値 + キャリアエイド分 + DLL残差補正
	c.codeRate = c.nominalRate + codeDoppler + c.dll.err
	return true
}

// --- 相関処理（correlate）のためのアシストメソッド ---

// Early / Late 相関用のチップ間隔 (Early-Late spacing)
func (c *kode) spacing() float64 {
	return c.dll.d
}

// 位相からPRNインデックスを計算
func (c *kode) idx(phase float64) int {
	idx := int(math.Floor(phase)) % c.codeLen
	if idx < 0 {
		idx += c.codeLen
	}
	return idx
}

func (c *kode) dllerr() float64 { return c.dll.err }
