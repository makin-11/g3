package code

import (
	"g3/internal/gnss"
)

type Codes struct {
	m map[gnss.SigKey][]int8
}

func NewCodeCache() *Codes {
	m := make(map[gnss.SigKey][]int8)

	for _, id := range gnss.AllIDs {
		switch id {

		case gnss.GPSL1CA:
			for _, prn := range id.Prnlist() {
				key := gnss.SigKey{Id: id, Prn: prn}
				m[key] = GenerateL1CA(prn, true)
			}

			// 将来ここに追加
			// case gnss.GALILEOE1:
			// case gnss.GLONASSL1:

		}
	}

	return &Codes{m: m}
}
func (c *Codes) Get(key gnss.SigKey) []int8 {
	return c.m[key]
}

func (c *Codes) Lengh() int {
	return len(c.m)
}

func (c *Codes) Resample(key gnss.SigKey, fs float64) []complex128 {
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
