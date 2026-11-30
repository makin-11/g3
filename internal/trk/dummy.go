package trk

import "g3/internal/acq"

type DummyTracking struct{}

func NewDummy() *DummyTracking { return &DummyTracking{} }

func (d *DummyTracking) Run(input []complex128, acq acq.AcqResult) (*Result, error) {
	return nil, nil
}
