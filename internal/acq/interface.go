package acq

// Acquisition インターフェース
type Acquirer interface {
	Acquire(iq []complex128) AcqResult
}
