package trk

import (
	"g3/internal/acq"
	"g3/internal/code"
	"g3/internal/config"
	"g3/internal/gnss"
	"math"
	"math/cmplx"
)

const (
	fL1      = 1575.42e6
	chipRate = 1.023e6
)

type Corr struct{ E, P, L complex128 }

type Tracker struct {
	sigkey gnss.SigKey
	fs     float64
	code   []int8

	codePhase float64
	codeFreq  float64
	carrFreq  float64

	acc Corr
	ns  int
	cs  float64
	lo  complex128
	rot complex128

	pllInt float64
	prevP  complex128
	n      int

	BnFLL, BnPLL, BnDLL float64
	PullIn              int

	p []complex128
}

type Result struct {
	Key gnss.SigKey
	P   []complex128
	Ok  bool
}

func NewTracker(key gnss.SigKey, codes *code.Codes, cfg *config.Cfg) *Tracker {
	t := &Tracker{
		sigkey: key, fs: cfg.Fs, code: codes.Get(key),
		lo:    1,
		BnFLL: 10, BnPLL: 15, BnDLL: 1, PullIn: 500,
		p: make([]complex128, 0),
	}
	return t
}

func (t *Tracker) Init(a acq.Result) {
	t.codeFreq = chipRate * (1 + a.Fd/fL1)
	t.carrFreq = a.Fd
	t.retune()
	t.codePhase = math.Mod(1023-float64(a.Pha)*t.cs, 1023)

}

func (t *Tracker) retune() {
	t.cs = t.codeFreq / t.fs
	t.rot = cmplx.Rect(1, -2*math.Pi*t.carrFreq/t.fs)
	t.lo /= complex(cmplx.Abs(t.lo), 0)
}

func (t *Tracker) step(x []complex128) bool {
	const d = 0.5 // Early/Late のずらし量 [chip]
	for _, s := range x {
		v := (s) * t.lo
		t.lo *= t.rot
		p := t.codePhase
		t.acc.E += v * complex(float64(t.chip(p+d)), 0)
		t.acc.P += v * complex(float64(t.chip(p)), 0)
		t.acc.L += v * complex(float64(t.chip(p-d)), 0)
		t.ns++

		t.codePhase += t.cs
		if t.codePhase >= 1023 { // エポック：1周期分そろった
			t.codePhase -= 1023
			t.update(t.acc, float64(t.ns)/t.fs)
			t.p = append(t.p, t.acc.P)
			t.acc, t.ns = Corr{}, 0
			t.retune()

		}
	}

	return false
}

func (t *Tracker) chip(c float64) int8 {
	return t.code[int(c+1023)%1023] // t >= -1 なので +1023 で正にしてから切り捨て
}

func (t *Tracker) update(r Corr, T float64) {
	t.n++

	// 搬送波：最初は FLL(1次) で周波数を寄せ、その後 PLL(2次) に切り替える
	if t.n <= t.PullIn {
		dot := real(t.prevP)*real(r.P) + imag(t.prevP)*imag(r.P)
		cross := real(t.prevP)*imag(r.P) - imag(t.prevP)*real(r.P)
		if t.n > 1 && dot != 0 {
			errF := math.Atan(cross/dot) / (2 * math.Pi * T) // [Hz] ビット反転に強い atan
			t.carrFreq += 4 * t.BnFLL * T * errF
		}
		t.pllInt = t.carrFreq
	} else {
		var errP float64 // Costas 弁別器 [cycle]
		if real(r.P) != 0 {
			errP = math.Atan(imag(r.P)/real(r.P)) / (2 * math.Pi)
		}
		wn := t.BnPLL / 0.53 // ζ=0.707
		t.pllInt += wn * wn * T * errP
		t.carrFreq = t.pllInt + 2*0.707*wn*errP
	}
	t.prevP = r.P

	// コード：搬送波ドップラーで補助した 1次 DLL
	var errCode float64 // [chip]
	if e, l := cmplx.Abs(r.E), cmplx.Abs(r.L); e+l > 0 {
		errCode = (1 - 0.5) * (e - l) / (e + l)
	}
	t.codeFreq = chipRate*(1+(t.carrFreq)/fL1) + 4*t.BnDLL*errCode
}

func (t *Tracker) Track(iq []complex128) Result {
	r := Result{Key: t.sigkey}

	if !t.step(iq) {
		return r
	}
	r.Ok = true
	r.P = t.p

	return r
}
