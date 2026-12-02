package ctx

import (
	"g3/internal/config"
	"g3/internal/csv"
)

type Context struct {
	lut    *LUT
	Csv    *csv.Writer
	LogIdx uint32
}

// コンストラクタ

func New(cfg *config.Config, csv *csv.Writer) *Context {
	return &Context{
		lut: newLUT(cfg),
		Csv: csv,
	}
}

// accsessor for each table and value.
func (c *Context) LUTfreqBins() int {
	return c.lut.freqBins()
}

func (c *Context) LUTcodePhases() int {
	return c.lut.codePhases()
}

func (c *Context) LUTRow(bin int) []complex128 {
	return c.lut.row(bin)
}
