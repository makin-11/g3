package trk

import (
	"g3/internal/gnss"
)

const l1casize = 20

type BitSync struct {
	sk    gnss.SigKey
	hist  []int
	old   complex128
	cnt   int
	start int
}

func NewBitSync(key gnss.SigKey) *BitSync {
	return &BitSync{sk: key, hist: make([]int, l1casize)}
}

func (b *BitSync) Init(p complex128) {
	b.hist, b.cnt = make([]int, 20), 0
	b.old = p

}
func (b *BitSync) Push(p complex128) {
	idx := b.cnt % l1casize

	if (real(p) > 0) != (real(b.old) > 0) {
		b.hist[idx]++
	}

	b.cnt++
	b.old = p

	if b.cnt < 100 {
		b.check()
	}
}

func (b *BitSync) check() {

	for x := range b.hist {

		_ = x
		//fmt.Printf("%v,", b.hist[x])

	}
	//println()

}
