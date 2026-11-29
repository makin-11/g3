package trk

import "math"

type movingStats struct {
	buf                []float64
	idx                int
	full               bool
	sum, sumAbs, sumSq float64
}

func newMovingStats(n int) *movingStats {
	return &movingStats{
		buf: make([]float64, n),
	}
}

func (m *movingStats) push(x float64) {

	old := m.buf[m.idx]

	m.sumAbs -= math.Abs(old)
	m.sum -= old
	m.sumSq -= old * old

	m.buf[m.idx] = x

	m.sumAbs += math.Abs(x)
	m.sum += x
	m.sumSq += x * x

	m.idx++
	if m.idx >= len(m.buf) {
		m.idx = 0
		m.full = true
	}
}

func (m *movingStats) ready() bool {
	return m.full
}

func (m *movingStats) meanAbs() float64 {
	return m.sumAbs / float64(len(m.buf))
}

func (m *movingStats) stddev() float64 {

	n := float64(len(m.buf))

	mean := m.sum / n
	variance := m.sumSq/n - mean*mean

	if variance < 0 {
		variance = 0
	}

	return math.Sqrt(variance)
}
