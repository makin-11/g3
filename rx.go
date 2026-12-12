package g3

import (
	"fmt"
	"g3/internal/acq"
	"g3/internal/code"
	"g3/internal/config"
	"g3/internal/gnss"
	"g3/internal/trk"

	"math"
)

type Receiver struct {
	Channels []*channel
	agc      *agc
}

func NewReceiver(cfg *config.Cfg) *Receiver {

	r := &Receiver{}

	allkey := gnss.GenerateSigKeys()
	codes := code.NewCodeCache()
	lut := acq.NewLut(cfg)

	for _, key := range allkey {

		ch := newChannel(key, codes, lut, cfg)

		r.Channels = append(r.Channels, ch)
	}
	r.agc = newAgc(4092)

	return r
}

// aiueo aiueo aiueo
func (r *Receiver) Process(iq []complex128) {

	r.agc.filter(iq)

	for _, ch := range r.Channels {
		ch.update(r.agc.iqFiltered)
		r.agc.reset()
	}
}

func (r *Receiver) ProcessPrn2(iq []complex128) {

	r.agc.filter(iq)
	//fmt.Printf("before:%v,after:%f\n ", iq[0], r.agc.iqFiltered[0])

	for _, ch := range r.Channels {
		if ch.key.Id == 0 && ch.key.Prn == 17 { // output_45s.bin= prn6, 9, 17 or 19
			ch.update(r.agc.iqFiltered)
			r.agc.reset()
		}
	}

}

type channel struct {
	key   gnss.SigKey
	stage Stage
	acq   acq.Acquirer
	trk   *trk.Tracker
}

type Stage int

const (
	Acq Stage = iota
	Track
	BitSync
)

func newChannel(key gnss.SigKey, codes *code.Codes, lut *acq.Lut, cfg *config.Cfg) *channel {

	// Todo: change factory pattern to avoid switch.
	switch key.Id {
	case gnss.GPSL1CA:

		return &channel{
			key:   key,
			stage: Acq,
			acq:   acq.NewL1CA(key, lut, codes, cfg),
			trk:   trk.NewTracker(key, codes, cfg),
		}
	default:
		panic(fmt.Sprintf("unsupported signal id: %v", key.Id))
	}

}

func (c *channel) update(iq []complex128) {

	switch c.stage {

	case Acq:
		println("acquisition...")
		res := c.acq.Acquire(iq)

		if res.Ok {
			c.trk.Init(res)
			c.stage = Track
			println("tracking start")
		}

	case Track:

		res := c.trk.Track(iq)
		fmt.Printf("%v\n", res)

		if res.Ok {
			// c.Bitsync.init()
			// c.stage = Bitsync
			println("bitsync start")

		}
	case BitSync:

		res := c.trk.Track(iq)
		if !res.Ok {
			// c.stage =

		}
		// bitsync := findbitstart(res)
		// navsync := findpreamble(bissync)

	}
}

type agc struct {
	iirOut     float64
	alpha      float64
	iqFiltered []complex128
}

func newAgc(l int) *agc {
	return &agc{
		alpha:      0.999,
		iqFiltered: make([]complex128, l),
	}
}

func (a *agc) filter(iq []complex128) []complex128 {
	// 長さが異なる場合は明示的にパニックさせる
	if len(iq) != len(a.iqFiltered) {
		panic("agc: input slice length mismatch")
	}

	ampSum := 0.0
	for _, v := range iq {
		ampSum += real(v)*real(v) + imag(v)*imag(v)
	}

	avg := math.Sqrt(ampSum / float64(len(iq)))
	a.iirOut = (1-a.alpha)*a.iirOut + a.alpha*avg

	if a.iirOut == 0 {
		copy(a.iqFiltered, iq)
		return a.iqFiltered
	}

	gain := 1.0 / math.Sqrt(a.iirOut)
	for i, v := range iq {
		a.iqFiltered[i] = v * complex(gain, 0)
	}

	return a.iqFiltered
}
func (a *agc) reset() {
	a.iirOut = 0.0
	// バッファを破棄せず、要素のゼロクリア（初期化）を行う
	for i := range a.iqFiltered {
		a.iqFiltered[i] = 0
	}
}
