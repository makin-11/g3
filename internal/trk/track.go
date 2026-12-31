package trk

import (
	"g3/internal/acq"
	"g3/internal/code"
	"g3/internal/config"
	"g3/internal/gnss"
	"math"
	"math/cmplx"
)

type Corr struct{ E, P, L complex128 }

type Tracker struct {
	key  gnss.SigKey
	fs   float64
	code []int8

	codePhase float64
	fc        float64
	fd        float64

	acc Corr
	ns  int     // number of sample.
	cs  float64 // chip per sample
	lo  complex128
	rot complex128

	pllInt float64
	prevP  complex128
	n      int // number of 1ms.? kakunin.

	BnFLL, BnPLL, BnDLL float64
	PullIn              int
}

type Result struct {
	Key gnss.SigKey
	P   complex128
	Fd  float64
	Ok  bool // reach chip cycle
}

func NewTracker(key gnss.SigKey, codes *code.Codes, cfg *config.Cfg) *Tracker {
	t := &Tracker{
		key: key, fs: cfg.Fs, code: codes.Get(key),
		fc:    key.Id.CodeRate(),
		lo:    1,
		BnFLL: 10, BnPLL: 15, BnDLL: 1, PullIn: 500,
	}
	return t
}

func (t *Tracker) Init(a acq.Result) {
	codelen := float64(len(t.code))
	t.fc = t.fc * (1 + a.Fd/t.key.Id.FreqHz())
	t.fd = a.Fd
	t.retune()
	t.codePhase = math.Mod(codelen-float64(a.CodeStart)*t.cs, codelen)

}

func (t *Tracker) retune() {
	t.cs = t.fc / t.fs
	t.rot = cmplx.Rect(1, -2*math.Pi*t.fd/t.fs)
	t.lo /= complex(cmplx.Abs(t.lo), 0)
}

func (t *Tracker) chip(c float64) int8 { return t.code[(int(c)+len(t.code))%len(t.code)] }

func (t *Tracker) update(r Corr, T float64) {
	fc0, fd0 := t.key.Id.CodeRate(), t.key.Id.FreqHz()
	t.n++

	// 搬送波：最初は FLL(1次) で周波数を寄せ、その後 PLL(2次) に切り替える
	if t.n <= t.PullIn {
		dot := real(t.prevP)*real(r.P) + imag(t.prevP)*imag(r.P)
		cross := real(t.prevP)*imag(r.P) - imag(t.prevP)*real(r.P)
		if t.n > 1 && dot != 0 {
			errF := math.Atan(cross/dot) / (2 * math.Pi * T) // [Hz] ビット反転に強い atan
			t.fd += 4 * t.BnFLL * T * errF
		}
		t.pllInt = t.fd
	} else {
		var errP float64 // Costas 弁別器 [cycle]
		if real(r.P) != 0 {
			errP = math.Atan(imag(r.P)/real(r.P)) / (2 * math.Pi)
		}
		wn := t.BnPLL / 0.53 // ζ=0.707
		t.pllInt += wn * wn * T * errP
		t.fd = t.pllInt + 2*0.707*wn*errP

	}
	t.prevP = r.P

	// コード：搬送波ドップラーで補助した 1次 DLL
	var errCode float64 // [chip]
	if e, l := cmplx.Abs(r.E), cmplx.Abs(r.L); e+l > 0 {
		errCode = (1 - 0.5) * (e - l) / (e + l)
	}
	t.fc = fc0*(1+(t.fd)/fd0) + 4*t.BnDLL*errCode
}

func (t *Tracker) Track(iq []complex128) Result {
	codelen := float64(len(t.code))
	out := Result{Key: t.key}
	const d = 0.5 // Early/Late のずらし量 [chip]a
	for _, s := range iq {
		v := s * t.lo
		t.lo *= t.rot
		p := t.codePhase
		t.acc.E += v * complex(float64(t.chip(p+d)), 0)
		t.acc.P += v * complex(float64(t.chip(p)), 0)
		t.acc.L += v * complex(float64(t.chip(p-d)), 0)
		t.ns++

		t.codePhase += t.cs
		if t.codePhase >= codelen { // エポック：1周期分そろった
			t.codePhase -= codelen
			t.update(t.acc, float64(t.ns)/t.fs)
			out.Ok, out.P, out.Fd = true, t.acc.P, t.pllInt
			t.acc, t.ns = Corr{}, 0
			t.retune()
		}

	}
	return out
}
