package g3

import (
	"fmt"
	"g3/internal/acq"
	"g3/internal/code"
	"g3/internal/config"
	"g3/internal/gnss"
	"g3/internal/trk"
)

type Receiver struct {
	Channels []*channel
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

	return r
}

func (r *Receiver) OnPrompt(fn func(sk gnss.SigKey, p complex128, fd float64)) {
	for _, ch := range r.Channels {
		ch.onPrompt = fn
	}
}

// aiueo aiueo aiueo
func (r *Receiver) Process(iq []complex128) {

	for _, ch := range r.Channels {
		ch.update(iq)
	}
}

// ProcessDebug receive specific GPS prn number
func (r *Receiver) ProcessDebug(iq []complex128, num uint8) {

	for _, ch := range r.Channels {
		if ch.key.Id == gnss.GPSL1CA && ch.key.Prn == num {
			ch.update(iq)
		}
	}

}

type channel struct {
	key      gnss.SigKey
	stage    Stage
	acq      acq.Acquirer
	trk      *trk.Tracker
	bsy      *trk.BitSync
	onPrompt func(sk gnss.SigKey, p complex128, fd float64) // callback function.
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
			bsy:   trk.NewBitSync(key),
		}
	default:
		panic(fmt.Sprintf("unsupported signal id: %v", key.Id))
	}

}

func (c *channel) emit(p complex128, fd float64) {
	if c.onPrompt != nil {
		c.onPrompt(c.key, p, fd)
	}
}

func (c *channel) update(iq []complex128) {

	switch c.stage {

	case Acq:
		fmt.Printf("Prn:%v\n", c.key.Prn)
		r := c.acq.Acquire(iq)

		if r.Ok {
			c.trk.Init(r)
			c.stage = Track
			println("tracking start")
		}

	case Track:

		r := c.trk.Track(iq)
		c.emit(r.P, r.Fd)

		if r.Ok {
			// c.Bitsync.init()
			c.stage = BitSync
			c.bsy.Init(r.P)

			print("BitSync start:")
		}

	case BitSync:

		r := c.trk.Track(iq)
		c.emit(r.P, r.Fd)
		c.bsy.Push(r.P)

	}
}
