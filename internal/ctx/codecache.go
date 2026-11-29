package ctx

import (
	"g2/internal/code"
	"g2/internal/gnss"
)

type Code struct {
	m map[gnss.SignalKey][]int8
}

func newCodeCache() *Code {
	m := make(map[gnss.SignalKey][]int8)

	for _, id := range gnss.AllIDs {
		switch id {

		case gnss.GPSL1CA:
			for _, prn := range id.Prnlist() {
				key := gnss.SignalKey{Id: id, Prn: prn}
				m[key] = code.GenerateL1CA(prn, true)
			}

			// 将来ここに追加
			// case gnss.GALILEOE1:
			// case gnss.GLONASSL1:

		}
	}

	return &Code{m: m}
}
func (c *Code) get(key gnss.SignalKey) []int8 {
	return c.m[key]
}

func (c *Code) Lengh() int {
	return len(c.m)
}

func (c *Code) resample(key gnss.SignalKey, fs float64) []complex128 {
	cach := c.m[key]

	spec := key.Id.Spec()

	nSamples := int(fs * float64(spec.CodeLen) / spec.CodeRate)
	out := make([]complex128, nSamples)

	for i := 0; i < nSamples; i++ {
		t := float64(i) / fs
		idx := int(t*spec.CodeRate) % spec.CodeLen
		out[i] = complex(float64(cach[idx]), 0)
	}

	return out
}
