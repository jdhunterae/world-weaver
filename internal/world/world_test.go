package world

import (
	"math"
	"testing"
)

func TestWorldDimensions(t *testing.T) {
	tests := []struct {
		name           string
		width          int
		height         int
		tileSizeMeters int
		expected       int
	}{
		{"1x1", 1, 1, 500, 1},
		{"5x5", 5, 5, 500, 25},
		{"10x4", 10, 4, 500, 40},
		{"4x10", 4, 10, 500, 40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world, err := NewWorld(tt.width, tt.height, tt.tileSizeMeters)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if world == nil {
				t.Fatal("unexpected error: world is nil")
			}

			actual := len(world.tiles)

			if actual != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, actual)
			}
			if world.Width() != tt.width {
				t.Errorf("expected width %v, got %v", tt.width, world.Width())
			}
			if world.Height() != tt.height {
				t.Errorf("expected height %v, got %v", tt.height, world.Height())
			}
		})
	}
}

func TestWorldInvalidSizes(t *testing.T) {
	tests := []struct {
		name           string
		width          int
		height         int
		tileSizeMeters int
	}{
		{"0x5", 0, 5, 500},
		{"5x0", 5, 0, 500},
		{"0x0", 0, 0, 500},
		{"-1x5", -1, 5, 500},
		{"5x-1", 5, -1, 500},
		{"-1x-1", -1, -1, 500},
		{"overflow_negative", math.MaxInt, 2, 500},
		{"overflow_positive", math.MaxInt, math.MaxInt, 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world, err := NewWorld(tt.width, tt.height, tt.tileSizeMeters)

			if err == nil {
				t.Fatal("expected an error")
			}
			if world != nil {
				t.Fatalf("expected world to be nil, got %v", world)
			}
		})
	}
}

func TestWorldInitialTerrain(t *testing.T) {
	world, err := NewWorld(5, 5, 500)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if world == nil {
		t.Fatal("unexpected error: world is nil")
	}

	for i, tile := range world.tiles {
		if tile.Terrain() != Unknown {
			t.Errorf("tile %d: expected %v, got %v", i, Unknown, tile.Terrain())
		}
	}
}

func TestWorldInBounds(t *testing.T) {
	world6x4, err1 := NewWorld(6, 4, 500)
	world1x1, err2 := NewWorld(1, 1, 500)

	if err1 != nil {
		t.Fatalf("unexpected error creating 6x4 world: %v", err1)
	}
	if world6x4 == nil {
		t.Fatal("unexpected error: world6x4 is nil")
	}
	if err2 != nil {
		t.Fatalf("unexpected error creating 1x1 world: %v", err2)
	}
	if world1x1 == nil {
		t.Fatal("unexpected error: world1x1 is nil")
	}

	tests := []struct {
		name     string
		world    *World
		position Position
		expected bool
	}{
		{"world6x4_top-left_corner", world6x4, Position{0, 0}, true},
		{"world6x4_top-right_corner", world6x4, Position{5, 0}, true},
		{"world6x4_bottom-left_corner", world6x4, Position{0, 3}, true},
		{"world6x4_bottom-right_corner", world6x4, Position{5, 3}, true},
		{"world6x4_interior", world6x4, Position{2, 1}, true},
		{"world6x4_out_of_bounds_left", world6x4, Position{-1, 0}, false},
		{"world6x4_out_of_bounds_right", world6x4, Position{6, 0}, false},
		{"world6x4_out_of_bounds_top", world6x4, Position{0, -1}, false},
		{"world6x4_out_of_bounds_bottom", world6x4, Position{0, 4}, false},
		{"world6x4_negative_coordinates", world6x4, Position{-1, -1}, false},
		{"world1x1_only_tile", world1x1, Position{0, 0}, true},
		{"world1x1_out_of_bounds_left", world1x1, Position{-1, 0}, false},
		{"world1x1_out_of_bounds_right", world1x1, Position{1, 0}, false},
		{"world1x1_out_of_bounds_top", world1x1, Position{0, -1}, false},
		{"world1x1_out_of_bounds_bottom", world1x1, Position{0, 1}, false},
		{"world1x1_negative_coordinates", world1x1, Position{-1, -1}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := tt.world.InBounds(tt.position)

			if actual != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, actual)
			}
		})
	}
}

func TestWorldIndex(t *testing.T) {
	world, err1 := NewWorld(6, 4, 500)

	if err1 != nil {
		t.Fatalf("unexpected error creating 6x4 world: %v", err1)
	}
	if world == nil {
		t.Fatal("unexpected error: world6x4 is nil")
	}

	tests := []struct {
		name     string
		position Position
		expected int
	}{
		{"top-left_corner", Position{0, 0}, 0},
		{"top-right_corner", Position{5, 0}, 5},
		{"second_row_start", Position{0, 1}, 6},
		{"second_row_interior", Position{2, 1}, 8},
		{"third_row_interior", Position{3, 2}, 15},
		{"bottom-left_corner", Position{0, 3}, 18},
		{"bottom-right_corner", Position{5, 3}, 23},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err2 := world.index(tt.position)

			if err2 != nil {
				t.Fatalf("unexpected error fetching index: %v", err2)
			}

			if actual != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, actual)
			}
		})
	}
}

func TestWorldIndexOutOfBounds(t *testing.T) {
	world, err1 := NewWorld(6, 4, 500)

	if err1 != nil {
		t.Fatalf("unexpected error creating 6x4 world: %v", err1)
	}
	if world == nil {
		t.Fatal("unexpected error: world6x4 is nil")
	}

	tests := []struct {
		name     string
		position Position
	}{
		{"out_of_bounds_left", Position{-1, 0}},
		{"out_of_bounds_top", Position{0, -1}},
		{"out_of_bounds_right", Position{6, 0}},
		{"out_of_bounds_bottom", Position{0, 4}},
		{"out_of_bounds_positive", Position{6, 4}},
		{"out_of_bounds_negative", Position{-1, -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err2 := world.index(tt.position)

			if err2 == nil {
				t.Fatal("The index should have raised an error.")
			}
		})
	}
}

func TestWorldTileAt(t *testing.T) {
	world, err := NewWorld(3, 2, 500)

	if err != nil {
		t.Fatalf("unexpected error creating 3x2 world: %v", err)
	}
	if world == nil {
		t.Fatal("unexpected error: world is nil")
	}

	tests := []struct {
		name     string
		position Position
		expected Terrain
	}{
		{"top-left", Position{0, 0}, Grassland},
		{"top-center", Position{1, 0}, Forest},
		{"top-right", Position{2, 0}, Mountain},
		{"bottom-left", Position{0, 1}, Water},
		{"bottom-center", Position{1, 1}, Barren},
		{"bottom-right", Position{2, 1}, Unknown},
	}
	for i, tt := range tests {
		world.tiles[i].terrain = tt.expected
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tile, err := world.TileAt(tt.position)

			if err != nil {
				t.Fatalf("unexpected error retrieving tile: %v", err)
			}

			if tile.Terrain() != tt.expected {
				t.Fatalf("expected %q, got %q", tt.expected, tile.Terrain())
			}
		})
	}
}

func TestWorldTileAtOutOfBounds(t *testing.T) {
	world, err := NewWorld(6, 4, 500)

	if err != nil {
		t.Fatalf("unexpected error creating 6x4 world: %v", err)
	}
	if world == nil {
		t.Fatal("unexpected error: world is nil")
	}

	tests := []struct {
		name     string
		position Position
	}{
		{"out_of_bounds_left", Position{-1, 0}},
		{"out_of_bounds_top", Position{0, -1}},
		{"out_of_bounds_right", Position{6, 0}},
		{"out_of_bounds_bottom", Position{0, 4}},
		{"out_of_bounds_positive", Position{6, 4}},
		{"out_of_bounds_negative", Position{-1, -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := world.TileAt(tt.position)

			if err == nil {
				t.Fatal("The tile request should have raised an error.")
			}
		})
	}
}

func TestWorldTileAtCopy(t *testing.T) {
	world, err1 := NewWorld(1, 1, 500)

	if err1 != nil {
		t.Fatalf("unexpected error creating 1x1 world: %v", err1)
	}
	if world == nil {
		t.Fatal("unexpected error: world is nil")
	}

	world.tiles[0].terrain = Forest

	tile1, err2 := world.TileAt(Position{0, 0})
	if err2 != nil {
		t.Fatalf("unexpected error fetching tile at (0,0): %v", err2)
	}
	if tile1.Terrain() != Forest {
		t.Fatalf("expected %q, got %q", Forest, tile1.Terrain())
	}

	tile1.terrain = Water
	if tile1.Terrain() != Water {
		t.Fatalf("expected %q, got %q", Water, tile1.Terrain())
	}

	tile2, err3 := world.TileAt(Position{0, 0})
	if err3 != nil {
		t.Fatalf("unexpected error fetching tile at (0,0): %v", err3)
	}
	if tile2.Terrain() != Forest {
		t.Fatalf("expected %q, got %q", Forest, tile2.Terrain())
	}
}

func TestWorldSetTerrain(t *testing.T) {
	tests := []struct {
		name    string
		terrain Terrain
	}{
		{"set_grassland", Grassland},
		{"set_forest", Forest},
		{"set_mountain", Mountain},
		{"set_water", Water},
		{"set_barren", Barren},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world, err := NewWorld(3, 2, 500)

			if err != nil {
				t.Fatalf("unexpected error creating 3x2 world: %v", err)
			}
			if world == nil {
				t.Fatal("unexpected error: world is nil")
			}

			err2 := world.SetTerrain(Position{1, 1}, tt.terrain)
			if err2 != nil {
				t.Fatalf("unexpected error setting terrain %q: %v", tt.terrain, err2)
			}

			if world.tiles[4].Terrain() != tt.terrain {
				t.Fatalf("expected %q, got %q", tt.terrain, world.tiles[4].Terrain())
			}
		})
	}
}

func TestWorldSetTerrainOutOfBounds(t *testing.T) {
	tests := []struct {
		name     string
		position Position
	}{
		{"out_of_bounds_left", Position{-1, 0}},
		{"out_of_bounds_top", Position{0, -1}},
		{"out_of_bounds_right", Position{6, 0}},
		{"out_of_bounds_bottom", Position{0, 4}},
		{"out_of_bounds_positive", Position{6, 4}},
		{"out_of_bounds_negative", Position{-1, -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world, err1 := NewWorld(6, 4, 500)

			if err1 != nil {
				t.Fatalf("unexpected error creating 6x4 world: %v", err1)
			}
			if world == nil {
				t.Fatal("unexpected error: world is nil")
			}

			err2 := world.SetTerrain(tt.position, Forest)
			if err2 == nil {
				t.Fatalf("the out of bounds position %v should have errored: %v", tt.position, err2)
			}

			for i, tile := range world.tiles {
				if tile.Terrain() != Unknown {
					t.Errorf("tile %d: expected %v, got %v", i, Unknown, tile.Terrain())
				}
			}
		})
	}
}

func TestWorldSetTerrainIsolation(t *testing.T) {
	world, err := NewWorld(3, 3, 500)

	if err != nil {
		t.Fatalf("unexpected error while creating 3x3 world: %v", err)
	}
	if world == nil {
		t.Fatal("unexpected error: world is nil")
	}

	tests := []struct {
		name     string
		position Position
		expected Terrain
	}{
		{"top_left_corner", Position{0, 0}, Grassland},
		{"top_middle_edge", Position{1, 0}, Grassland},
		{"top_right_corner", Position{2, 0}, Grassland},
		{"left_edge", Position{0, 1}, Grassland},
		{"center", Position{1, 1}, Forest},
		{"right_edge", Position{2, 1}, Grassland},
		{"bottom_left_corner", Position{0, 2}, Grassland},
		{"bottom_center_edge", Position{1, 2}, Grassland},
		{"bottom_right_corner", Position{2, 2}, Grassland},
	}

	for i := range tests {
		world.tiles[i].terrain = Grassland
	}

	err2 := world.SetTerrain(Position{1, 1}, Forest)
	if err2 != nil {
		t.Fatalf("unexpected error while setting terrain: %v", err2)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tile, err := world.TileAt(tt.position)
			if err != nil {
				t.Fatalf("unexpected error while fetching tile: %v", err)
			}
			if tile.Terrain() != tt.expected {
				t.Fatalf("expected %v, got %v", tt.expected, tile.Terrain())
			}
		})
	}
}

func TestWorldSetTerrainInvalid(t *testing.T) {
	tests := []struct {
		name    string
		terrain Terrain
	}{
		{"invalid_unknown", Unknown},
		{"invalid_first_unsupported", Terrain(6)},
		{"invalid_arbitrary", Terrain(99)},
		{"invalid_max_uint8", Terrain(255)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world, err := NewWorld(1, 1, 500)
			if err != nil {
				t.Fatalf("Unexpected error generating 1x1 world: %v", err)
			}

			world.tiles[0].terrain = Forest

			err1 := world.SetTerrain(Position{0, 0}, tt.terrain)
			if err1 == nil {
				t.Fatalf("expected invalid terrain error for %q", tt.terrain)
			}

			if world.tiles[0].terrain != Forest {
				t.Fatalf("expected %q, got %q", Forest, world.tiles[0].terrain)
			}
		})
	}
}

func TestWorldTileSizeMetersValid(t *testing.T) {
	tests := []struct {
		name           string
		tileSizeMeters int
	}{
		{"tileSize_500m", 500},
		{"tileSize_1m", 1},
		{"tileSize_1000m", 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world, err := NewWorld(1, 1, tt.tileSizeMeters)
			if err != nil {
				t.Fatalf("Unexpected error generating 1x1 world: %v", err)
			}
			if world == nil {
				t.Fatal("unexpected error: world is nil")
			}

			if world.TileSizeMeters() != tt.tileSizeMeters {
				t.Fatalf("expected tile size %d, got %d meters", tt.tileSizeMeters, world.TileSizeMeters())
			}
		})
	}
}

func TestWorldTileSizeMetersInvalid(t *testing.T) {
	tests := []struct {
		name           string
		tileSizeMeters int
	}{
		{"tileSize_zero", 0},
		{"tileSize_negative", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world, err := NewWorld(1, 1, tt.tileSizeMeters)
			if err == nil {
				t.Fatalf("Expected error for invalid tile size %d meters", tt.tileSizeMeters)
			}
			if world != nil {
				t.Fatalf("expected world to be nil, got %v", world)
			}
		})
	}
}
