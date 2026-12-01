package generation

import (
	"fmt"
	"math"
)

type Config struct {
	Width          int
	Height         int
	TileSizeMeters int
	Seed           uint64
}

func (c Config) Validate() error {
	if c.Width <= 0 || c.Height <= 0 {
		return fmt.Errorf("config dimensions must be greater than 0: %dx%d", c.Width, c.Height)
	}
	if c.Width > math.MaxInt/c.Height {
		return fmt.Errorf("config dimensions too large: %dx%d", c.Width, c.Height)
	}
	if c.TileSizeMeters <= 0 {
		return fmt.Errorf("config tile size must be greater than 0 meters: %d", c.TileSizeMeters)
	}

	return nil
}

func DefaultConfig() Config {
	return Config{
		Width:          200,
		Height:         200,
		TileSizeMeters: 500,
		Seed:           0,
	}
}
