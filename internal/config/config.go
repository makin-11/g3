package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

type AcqConfig struct {
	FFTSize int     `yaml:"fftSize"`
	FdMax   float64 `yaml:"fdMax"`
	FdStep  float64 `yaml:"fdStep"`
	CohMs   float64 `yaml:"cohMs"`
}

type FLLConfig struct {
	Bn     float64 `yaml:"bn"`
	Ti     float64 `yaml:"ti"`
	SumCnt int     `yaml:"sumCnt"`
	PullIn int     `yaml:"pullIn"`
	LockHz float64 `yaml:"lockHz"`
	VarHz  float64 `yaml:"varHz"`
}

type PLLConfig struct {
	Bn     float64 `yaml:"bn"`
	Ti     float64 `yaml:"ti"`
	SumCnt int     `yaml:"sumCnt"`
	PullIn int     `yaml:"pullIn"`
}

type DLLConfig struct {
	Bn       float64 `yaml:"bn"`
	Ti       float64 `yaml:"ti"`
	Distance float64 `yaml:"distance"`
}

type Config struct {
	Fs  float64   `yaml:"fs"`
	Acq AcqConfig `yaml:"acq"`
	FLL FLLConfig `yaml:"fll"`
	PLL PLLConfig `yaml:"pll"`
	DLL DLLConfig `yaml:"dll"`
}

func (c *Config) Ts() float64 {
	return 1.0 / c.Fs
}

func (c *Config) FreqBins() int {
	return int(2*c.Acq.FdMax/c.Acq.FdStep) + 1
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}
