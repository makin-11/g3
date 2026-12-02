package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

type AcqCfg struct {
	FFTSize int     `yaml:"fftSize"` // FFTSizeは信号ごとに決まるので、Configに書くべきじゃないかも。信号仕様から導くべき。
	FdMax   float64 `yaml:"fdMax"`
	FdStep  float64 `yaml:"fdStep"`
	CohMs   float64 `yaml:"cohMs"`
}

type FLLCfg struct {
	Bn     float64 `yaml:"bn"`
	Ti     float64 `yaml:"ti"`
	SumCnt int     `yaml:"sumCnt"`
	PullIn int     `yaml:"pullIn"`
	LockHz float64 `yaml:"lockHz"`
	VarHz  float64 `yaml:"varHz"`
}

type PLLCfg struct {
	Bn     float64 `yaml:"bn"`
	Ti     float64 `yaml:"ti"`
	SumCnt int     `yaml:"sumCnt"`
	PullIn int     `yaml:"pullIn"`
}

type DLLCfg struct {
	Bn       float64 `yaml:"bn"`
	Ti       float64 `yaml:"ti"`
	Distance float64 `yaml:"distance"`
}

type Cfg struct {
	Fs  float64 `yaml:"fs"`
	Acq AcqCfg  `yaml:"acq"`
	FLL FLLCfg  `yaml:"fll"`
	PLL PLLCfg  `yaml:"pll"`
	DLL DLLCfg  `yaml:"dll"`
}

func (c *Cfg) Ts() float64 {
	return 1.0 / c.Fs
}

func (c *Cfg) FreqBins() int {
	return int(2*c.Acq.FdMax/c.Acq.FdStep) + 1
}
func (c *Cfg) FFTSize() int {
	return c.Acq.FFTSize
}

func Load(path string) (*Cfg, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Cfg
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}
