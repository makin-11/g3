package gnss

// Package gnss provides definitions and physical specifications for various

type BOCType int

const (
	BOCNone BOCType = iota
	BOC11
	BOC61
	AltBOC
)
