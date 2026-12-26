package acq

import (
	"fmt"
	"g3/internal/config"
	"g3/internal/gnss"
	"math"
)

// grid represents FFT correlated power for each freqbins.bins:freqbins,phases:code phases.
type grid struct {
	max, step float64
	vals      [][]float64 // [frequency bin][correlation value]
	need, cnt int
	spc       float64
}

func newGrid(cfg *config.Cfg, sk gnss.SigKey) *grid {
	l, n := cfg.FreqBins(), cfg.Acq.FFTSize
	m := &grid{
		max:  cfg.Acq.FdMax,
		step: cfg.Acq.FdStep,
		vals: make([][]float64, l),
		need: int(cfg.Acq.CohMs),
		spc:  cfg.Fs / sk.Id.CodeRate(),
	}

	for i := range m.vals {
		m.vals[i] = make([]float64, n)
	}
	return m

}

func (g *grid) binLen() int { return len(g.vals) }

func (g *grid) corrLen() int { return len(g.vals[0]) }

func (g *grid) reset() { g.cnt = 0 }

func (g *grid) doppler(n int) float64 { return -g.max + g.step*float64(n) }

// todo: return codephase as chip unit. not sample unit. ex) ok: 0.0 =1023.0 /Now:0.0~4092.0
func (g *grid) findPeak() (float64, float64, bool) {

	fbin, pos, p1, p2 := 0, 0, 0.0, 0.0

	// first peak search
	for i := 0; i < g.binLen(); i++ {
		for j := 0; j < g.corrLen(); j++ {
			v := g.vals[i][j]
			if v > p1 {
				p1 = v
				fbin, pos = i, j

			}
		}
	}

	// second peak search
	for i, p := range g.vals[fbin] {
		d := math.Abs(float64(i - pos))
		if math.Min(d, float64(g.corrLen())-d) > g.spc && p > p2 {
			p2 = p
		}
	}

	peakFd := g.doppler(fbin)

	// acquisition decision

	ok := p1/p2 > 2.5

	fmt.Printf("AcqFd:%.3f codeStart:%v AcqRatio:%.1f \n", peakFd, pos, p1/p2)

	return peakFd, float64(pos), ok // todo
}
