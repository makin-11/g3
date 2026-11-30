package config

import "fmt"

func (c *Config) Validate() error {
	if c.Fs <= 0 {
		return fmt.Errorf("sample_rate must be > 0")
	}
	if c.Acq.FFTSize <= 0 {
		return fmt.Errorf("fft_size must be > 0")
	}
	if c.Acq.FdStep <= 0 {
		return fmt.Errorf("doppler_step must be > 0")
	}
	if c.Acq.FdMax < 0 {
		return fmt.Errorf("fdMax < 0Hz")
	}
	if c.DLL.Bn <= 0 {
		return fmt.Errorf("dll_bandwidth must be > 0")
	}
	if c.PLL.Bn <= 0 {
		return fmt.Errorf("pll_bandwidth must be > 0")
	}
	return nil
}
