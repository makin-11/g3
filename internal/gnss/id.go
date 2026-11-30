package gnss

// Global Navigation Satellite System (GNSS) signals.
type ID int

const (
	GPSL1CA ID = iota
	GPSL1C
	QZSL1CA
	QZSL1CB
	GALE1
	BDSB1
	GLOG1
)

// AllIDs returns a slice of all defined signal IDs.
var AllIDs = []ID{
	GPSL1CA,
	GPSL1C,
	QZSL1CA,
	QZSL1CB,
	GALE1,
	BDSB1,
	GLOG1,
}

// --- Convenience Accessors ---

func (id ID) Prnlist() []uint8  { return prnTable[id] }
func (id ID) FreqHz() float64   { return id.Spec().FreqHz }
func (id ID) CodeRate() float64 { return id.Spec().CodeRate }
func (id ID) CodeLen() int      { return id.Spec().CodeLen }
func (id ID) BOCType() BOCType  { return id.Spec().BOC }
func (id ID) IsBOC() bool       { return id.Spec().BOC != BOCNone }
func (id ID) IsBOC11() bool     { return id.Spec().BOC == BOC11 }

// Spec returns the specification for the given signal ID.
// Tc (Code Period) is automatically calculated if not explicitly set.
func (id ID) Spec() Spec {
	spec, ok := specTable[id]
	if !ok {
		panic("gnss: unknown signal ID")
	}

	if spec.Tc == 0 && spec.CodeRate > 0 {
		spec.Tc = float64(spec.CodeLen) / spec.CodeRate
	}

	return spec
}
