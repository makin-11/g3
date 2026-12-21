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

// aiueo aiueo aiueo
func (r *Receiver) Process(iq []complex128) {

	for _, ch := range r.Channels {
		ch.update(iq)
	}
}

// ProcessDebug receive specific GPS prn number
func (r *Receiver) ProcessDebug(iq []complex128, num uint8) {

	for _, ch := range r.Channels {
		if ch.key.Id == 0 && ch.key.Prn == num {
			ch.update(iq)
		}
	}

}

type channel struct {
	key   gnss.SigKey
	stage Stage
	acq   acq.Acquirer
	trk   *trk.Tracker
	bsy   *trk.BitSync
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

func (c *channel) update(iq []complex128) {

	switch c.stage {

	case Acq:
		fmt.Printf("Prn:%v\n", c.key.Prn)
		res := c.acq.Acquire(iq)

		if res.Ok {
			c.trk.Init(res)
			c.stage = Track
			println("tracking start")
		}

	case Track:

		res := c.trk.Track(iq)

		if res.Ok {
			// c.Bitsync.init()
			c.stage = BitSync
			c.bsy.Init(res.P)

			print("BitSync start:")
		}

	case BitSync:

		res := c.trk.Track(iq)
		c.bsy.Push(res.P)

	}
}
