package trk

type loopResult struct {
	freqHz float64

	sumIP, sumQP float64
	sumIE, sumQE float64
	sumIL, sumQL float64
	corrHz       float64

	phaErr  float64
	freqErr float64

	locked bool
}
