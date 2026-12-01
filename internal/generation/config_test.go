package generation

import (
	"math"
	"testing"
)

func TestConfigInvalidDimensions(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
	}{
		{"0x5", 0, 5},
		{"5x0", 5, 0},
		{"0x0", 0, 0},
		{"-1x5", -1, 5},
		{"5x-1", 5, -1},
		{"-1x-1", -1, -1},
		{"overflow_negative", math.MaxInt, 2},
		{"overflow_positive", math.MaxInt, math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{
				Width:          tt.width,
				Height:         tt.height,
				TileSizeMeters: 500,
			}

			err := config.Validate()
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestConfigInvalidTileSizeMeters(t *testing.T) {
	tests := []struct {
		name           string
		tileSizeMeters int
	}{
		{"tileSize_zero", 0},
		{"tileSize_negative", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{
				Width:          1,
				Height:         1,
				TileSizeMeters: tt.tileSizeMeters,
			}

			err := config.Validate()
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestConfigValid(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{"standard", Config{Width: 200, Height: 200, TileSizeMeters: 500, Seed: 42}},
		{"rectangular", Config{Width: 100, Height: 250, TileSizeMeters: 250, Seed: 12345}},
		{"minimum_dimensions", Config{Width: 1, Height: 1, TileSizeMeters: 1, Seed: 42}},
		{"zero_seed", Config{Width: 200, Height: 200, TileSizeMeters: 500, Seed: 0}},
		{"maximum_seed", Config{Width: 200, Height: 200, TileSizeMeters: 500, Seed: math.MaxUint64}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestConfigZeroValue(t *testing.T) {
	var config Config

	err := config.Validate()
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestDefaultConfig(t *testing.T) {
	expected := Config{
		Width:          200,
		Height:         200,
		TileSizeMeters: 500,
		Seed:           0,
	}

	actual := DefaultConfig()

	err := actual.Validate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if actual != expected {
		t.Errorf("DefaultConfig() = %v, want %v", actual, expected)
	}
}

func TestDefaultConfigIsolation(t *testing.T) {
	config1 := DefaultConfig()
	config2 := DefaultConfig()

	if config1 != config2 {
		t.Errorf("DefaultConfig() returned different instances; config1 = %v, config2 = %v", config1, config2)
	}

	originalConfig1 := config1
	expectedModified := config1

	config1.Width = 400
	config1.Seed = 42

	expectedModified.Width = 400
	expectedModified.Seed = 42

	if expectedModified != config1 {
		t.Errorf("modified config1 = %v, want %v", config1, expectedModified)
	}
	if config2 != originalConfig1 {
		t.Errorf("modifying config1 should not affect config2; got %v, want %v", config2, originalConfig1)
	}

	config3 := DefaultConfig()
	if config3 != originalConfig1 {
		t.Errorf("DefaultConfig() should return a new instance; got %v, want %v", config3, originalConfig1)
	}
}

func TestConfigValidatePreservesConfig(t *testing.T) {
	tests := []struct {
		name      string
		config    Config
		wantError bool
	}{
		{"valid", Config{Width: 200, Height: 200, TileSizeMeters: 500}, false},
		{"invalid_dimensions", Config{Width: 0, Height: 200, TileSizeMeters: 500}, true},
		{"invalid_tile_size", Config{Width: 200, Height: 200, TileSizeMeters: 0}, true},
		{"invalid_overflowing_dimensions", Config{Width: math.MaxInt, Height: 2, TileSizeMeters: 500}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := tt.config
			err := tt.config.Validate()

			if (err != nil) != tt.wantError {
				t.Fatalf("Validate() error = %v, wantError %v", err, tt.wantError)
			}
			if tt.config != original {
				t.Errorf("Validate() modified the config; got %v, want %v", tt.config, original)
			}
		})
	}
}
