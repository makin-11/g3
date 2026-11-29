package ctx

import (
	"g2/internal/config"
	"g2/internal/export/csv"
	"g2/internal/gnss"
)

type Context struct {
	lut          *LUT
	code         *Code
	codeSpectrum *CodeSpectrum
	Csv          *csv.Writer
	LogIdx       uint32
}

// コンストラクタ

func New(cfg *config.Config, csv *csv.Writer) *Context {
	c := newCodeCache()
	return &Context{
		code:         c,
		codeSpectrum: newCodeSpectrum(cfg.Acq.FFTSize, cfg.Fs, c),
		lut:          newLUT(cfg),
		Csv:          csv,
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

func (c *Context) Code(key gnss.SignalKey) []int8 {
	return c.code.get(key)
}

func (c *Context) Replica(key gnss.SignalKey) []complex128 {
	return c.codeSpectrum.Get(key)
}
