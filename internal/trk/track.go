package trk

import (
	"g2/internal/acq"
	"g2/internal/config"
	"g2/internal/ctx"
	"g2/internal/gnss"
	"math"
)

type State int

const (
	fll State = iota
	fllpll
	pll
	bitsync
)

type Result struct {
	Key  gnss.SignalKey
	Bits []int8
}

type L1CA struct {
	key gnss.SignalKey
	fs  float64
	ctx *ctx.Context

	carr    *carr
	code    *code
	carrNCO *carrNCO
	codeNCO *codeNCO

	agc *agc
	cn0 *CN0
}

func NewL1CA(key gnss.SignalKey, cfg *config.Config, ctx *ctx.Context) *L1CA {

	l := &L1CA{
		key:     key,
		fs:      cfg.Fs,
		ctx:     ctx,
		carr:    newCarr(cfg.FLL, cfg.PLL),
		code:    newCode(cfg.DLL, key.Id.CodeRate(), key.Id.FreqHz(), (key.Id.CodeLen())),
		carrNCO: newCarrNCO(cfg.Fs),
		codeNCO: newCodeNCO(cfg.Fs, float64(key.Id.CodeLen())),
		agc:     newAgc(),
		cn0:     newCN0(),
	}

	return l
}
func (l *L1CA) codeRate() float64 {
	return l.key.Id.CodeRate()
}
func (l *L1CA) freqHz() float64 {
	return l.key.Id.FreqHz()
}
func (l *L1CA) codeLen() int {
	return l.key.Id.CodeLen()
}

func (l *L1CA) Init(acq acq.AcqResult) {
	// code nco :0.0 ~1023.0
	l.codeNCO.phase = float64(acq.CodePha) * (l.codeRate() / l.fs)
	codeDoppler := (acq.Fd) * (l.codeRate() / l.freqHz())
	l.codeNCO.setRate(l.codeRate() + codeDoppler)

	// carr nco
	l.carr.fll.freq = acq.Fd
	l.carrNCO.setLO(acq.Fd)
}

func (l *L1CA) correlate(iqs []complex128) (float64, float64, float64, float64, float64, float64) {
	rep := l.ctx.Code(l.key)
	d := l.code.spacing() / 2.0
	IE, QE, IP, QP, IL, QL := 0.0, 0.0, 0.0, 0.0, 0.0, 0.0

	for i := range iqs {
		// --- キャリア除去 ---
		lo := l.carrNCO.next()
		baseband := iqs[i] * lo

		// --- コード位相・インデックス計算 ---
		pha := l.codeNCO.next()
		early := l.code.idx(pha + d)
		prompt := l.code.idx(pha)
		late := l.code.idx(pha - d)

		// --- 相関積算 ---
		eCorr := baseband * complex(float64(rep[early]), 0)
		pCorr := baseband * complex(float64(rep[prompt]), 0)
		lCorr := baseband * complex(float64(rep[late]), 0)

		IE += real(eCorr)
		QE += imag(eCorr)
		IP += real(pCorr)
		QP += imag(pCorr)
		IL += real(lCorr)
		QL += imag(lCorr)
	}

	return IE, QE, IP, QP, IL, QL
}

func (l *L1CA) Track(iqs []complex128) (*Result, error) {
	// 1)
	ie, qe, ip, qp, il, ql := l.correlate(iqs)
	l.agc.filter(ie, qe, ip, qp, il, ql)
	l.cn0.update(ip, qp)

	// 2) update each loop
	ok, res := l.carr.update(l.agc.outIP, l.agc.outQP)
	if ok {
		l.carrNCO.setLO(res.freqHz)
	}
	if l.code.update(l.agc.outIE, l.agc.outQE, l.agc.outIL, l.agc.outQL, res.freqHz) {
		l.codeNCO.setRate(l.code.codeRate)
	}

	//if l.carr.state == 2 {
	l.log(l.agc.outIP, l.agc.outQP, res.phaErr)
	//}
	return &Result{}, nil
}

func (l *L1CA) codeIdx(phase float64) int {
	idx := int(math.Floor(phase)) % l.codeLen()
	if idx < 0 {
		idx += l.codeLen()
	}
	return idx
}

func (l *L1CA) log(i, q, phaErr float64) {

	l.ctx.Csv.WriteFloat(
		"log",
		[]string{
			"index",
			"state",
			"ncofreq(Hz)",
			"Cn0",
			"code rate",
			"fli",
			"pli",
			"sumI",
			"sumQ",
			"phaseErr",
		},
		float64(l.ctx.LogIdx),
		float64(l.carr.state),
		l.carrNCO.freq,
		l.cn0.Value(),
		l.codeNCO.rate,
		l.carr.fli(),
		l.carr.pli(),
		i,
		q,
		phaErr,
	)
	l.ctx.LogIdx++
}

type agc struct {
	outIE, outQE float64
	outIP, outQP float64
	outIL, outQL float64

	pfilteredPower float64
	alpha          float64
}

func newAgc() *agc {
	return &agc{
		alpha:          0.01, // 平滑化を機能させるため小さい値（例: 0.01）に設定
		pfilteredPower: 1.0,  // 0除算を防ぐための初期値
	}
}

func power(i, q float64) float64 {
	return i*i + q*q
}

func (a *agc) filter(ie, qe, ip, qp, il, ql float64) {
	// 1) Prompt (IP, QP) のパワーを計測し、指数移動平均で平滑化
	pPower := power(ip, qp)
	a.pfilteredPower = (1-a.alpha)*a.pfilteredPower + a.alpha*pPower

	// 0除算防止
	if a.pfilteredPower < 1e-12 {
		a.pfilteredPower = 1e-12
	}

	// 2) 共通のスケール係数（振幅の正規化倍率）を算出
	scale := 1.0 / math.Sqrt(a.pfilteredPower)

	// 3) E/P/L の振幅比率を維持したまま正規化してフィールドへ代入
	a.outIE, a.outQE = ie*scale, qe*scale
	a.outIP, a.outQP = ip*scale, qp*scale
	a.outIL, a.outQL = il*scale, ql*scale
}
