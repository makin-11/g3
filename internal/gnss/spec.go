package gnss

// Spec defines the physical characteristics of a GNSS signal.
type Spec struct {
	FreqHz   float64
	CodeRate float64
	BOC      BOCType
	CodeLen  int
	Tc       float64
}

var specTable = map[ID]Spec{
	GPSL1CA: {
		FreqHz:   1575.42e6,
		CodeRate: 1.023e6,
		BOC:      BOCNone,
		CodeLen:  1023,
	},
	GPSL1C: {
		FreqHz:   1575.42e6,
		CodeRate: 1.023e6,
		BOC:      BOC11,
		CodeLen:  10230,
	},
	QZSL1CA: {
		FreqHz:   1575.42e6,
		CodeRate: 1.023e6,
		BOC:      BOCNone,
		CodeLen:  1023,
	},
	QZSL1CB: {
		FreqHz:   1575.42e6,
		CodeRate: 1.023e6,
		BOC:      BOC11,
		CodeLen:  10230,
	},
	GALE1: {
		FreqHz:   1575.42e6,
		CodeRate: 1.023e6,
		BOC:      BOC11,
		CodeLen:  4092,
	},
	BDSB1: {
		FreqHz:   1561.098e6,
		CodeRate: 2.046e6,
		BOC:      BOC11,
		CodeLen:  2046,
	},
	GLOG1: {
		FreqHz:   1602e6,
		CodeRate: 0.511e6,
		BOC:      BOCNone,
		CodeLen:  511,
	},
}
