package randomness

import (
	"math"
	"testing"
)

func TestNewStreamReturnsGenerator(t *testing.T) {
	stream := NewStream(42, "elevation")

	if stream == nil {
		t.Fatal("NewStream returned nil, expected a *rand.Rand instance")
	}

	stream.Uint64()
}

func TestNewStreamReproducibility(t *testing.T) {
	stream1 := NewStream(42, "elevation")
	stream2 := NewStream(42, "elevation")

	assertStreamsMatch(t, stream1, stream2, 100)
}

func TestNewStreamMasterSeedChangesStream(t *testing.T) {
	stream1 := NewStream(42, "elevation")
	stream2 := NewStream(43, "elevation")

	assertStreamsDiffer(t, stream1, stream2, 100)
}

func TestNewStreamIdentifierChangesStream(t *testing.T) {
	stream1 := NewStream(42, "elevation")
	stream2 := NewStream(42, "vegetation")

	assertStreamsDiffer(t, stream1, stream2, 100)
}

func TestDeriveSeedsKnownValues(t *testing.T) {
	tests := []struct {
		name       string
		masterSeed uint64
		identifier string
		wantSeed1  uint64
		wantSeed2  uint64
	}{{
		name:       "standard elevation",
		masterSeed: 42,
		identifier: "elevation",
		wantSeed1:  8160565063210982441,
		wantSeed2:  10461580152190622838,
	},
		{
			name:       "different identifier",
			masterSeed: 42,
			identifier: "vegetation",
			wantSeed1:  10852326262721371803,
			wantSeed2:  5844462696813995352,
		},
		{
			name:       "different master seed",
			masterSeed: 43,
			identifier: "elevation",
			wantSeed1:  12767561526541105730,
			wantSeed2:  2668365684359489429,
		},
		{
			name:       "zero seed and empty identifier",
			masterSeed: 0,
			identifier: "",
			wantSeed1:  12634128529936681850,
			wantSeed2:  17837824964104447503,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSeed1, gotSeed2 := deriveSeeds(tt.masterSeed, tt.identifier)
			if gotSeed1 != tt.wantSeed1 {
				t.Errorf("deriveSeeds() gotSeed1 = %v, want %v", gotSeed1, tt.wantSeed1)
			}
			if gotSeed2 != tt.wantSeed2 {
				t.Errorf("deriveSeeds() gotSeed2 = %v, want %v", gotSeed2, tt.wantSeed2)
			}
		})
	}
}

func TestNewStreamIndependence(t *testing.T) {
	reference := NewStream(42, "vegetation")
	vegetation := NewStream(42, "vegetation")
	elevation := NewStream(42, "elevation")

	advanceStream(elevation, 1000)

	assertStreamsMatch(t, reference, vegetation, 100)
}

func TestNewStreamSameIdentifierIndependence(t *testing.T) {
	reference := NewStream(42, "elevation")
	stream1 := NewStream(42, "elevation")
	stream2 := NewStream(42, "elevation")

	advanceStream(stream1, 1000)

	assertStreamsMatch(t, reference, stream2, 100)
}

func TestNewStreamCreationOrder(t *testing.T) {
	elevationA := NewStream(42, "elevation")
	vegetationA := NewStream(42, "vegetation")
	vegetationB := NewStream(42, "vegetation")
	elevationB := NewStream(42, "elevation")

	assertStreamsMatch(t, elevationA, elevationB, 100)
	assertStreamsMatch(t, vegetationA, vegetationB, 100)
}

func TestNewStreamSeedBoundaries(t *testing.T) {
	tests := []struct {
		name       string
		masterSeed uint64
	}{
		{"minimum", 0},
		{"smallest_positive", 1},
		{"maximum_signed64", math.MaxInt64},
		{"maximum_signed64_plus_one", math.MaxInt64 + 1},
		{"maximum_unsigned64", math.MaxUint64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream1 := NewStream(tt.masterSeed, "elevation")
			stream2 := NewStream(tt.masterSeed, "elevation")

			if stream1 == nil || stream2 == nil {
				t.Fatalf("NewStream returned nil for masterSeed %d", tt.masterSeed)
			}

			assertStreamsMatch(t, stream1, stream2, 100)
		})
	}
}

func TestNewStreamIdentifierReproducibility(t *testing.T) {
	tests := []struct {
		name       string
		identifier string
	}{
		{"standard", "elevation"},
		{"empty", ""},
		{"uppercase", "ELEVATION"},
		{"whitespace", " "},
		{"surrounding_whitespace", "  elevation  "},
		{"unicode", "élévation"},
		{"non-latin_characters", "地形"},
		{"embedded_null_byte", "elevation\x00"},
		{"invalid_utf8", "\xff"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream1 := NewStream(42, tt.identifier)
			stream2 := NewStream(42, tt.identifier)

			if stream1 == nil || stream2 == nil {
				t.Fatalf("NewStream returned nil for identifier %q", tt.identifier)
			}

			assertStreamsMatch(t, stream1, stream2, 100)
		})
	}
}

func TestNewStreamIdentifierDistinction(t *testing.T) {
	tests := []struct {
		name        string
		identifierA string
		identifierB string
	}{
		{"case_conversion", "elevation", "Elevation"},
		{"leading_whitespace_trimming", "elevation", " elevation"},
		{"trailing_whitespace_trimming", "elevation", "elevation "},
		{"empty_string_substitution_or_trimming", "", " "},
		{"unicode_normalization", "é", "e\u0301"},
		{"null-byte-truncation", "elevation", "elevation\x00"},
		{"invalid_utf8_replacement", "\xff", "\uFFFD"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream1 := NewStream(42, tt.identifierA)
			stream2 := NewStream(42, tt.identifierB)

			if stream1 == nil || stream2 == nil {
				t.Fatalf("NewStream returned nil for identifiers %q and %q", tt.identifierA, tt.identifierB)
			}

			assertStreamsDiffer(t, stream1, stream2, 100)
		})
	}
}

func TestNewStreamKnownSequence(t *testing.T) {
	// Reference PCG sequence for master seed 42 and identifier "elevation",
	// using independently verified derived seeds.
	want := []uint64{
		5649578238088957725,
		9618541142535843884,
		8531925997636378971,
		2085675655049393312,
		13993344774082474415,
		17048654485245609186,
		11911835283896806242,
		866194479954820987,
		18439709443594483906,
		11278464977805092030,
	}

	stream := NewStream(42, "elevation")

	for i, wantValue := range want {
		gotValue := stream.Uint64()
		if gotValue != wantValue {
			t.Fatalf("NewStream produced unexpected value at index %d: got %d, want %d", i, gotValue, wantValue)
		}
	}
}
