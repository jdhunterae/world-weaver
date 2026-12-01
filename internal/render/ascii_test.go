package render

import (
	"testing"

	"github.com/jdhunterae/world-weaver/internal/world"
)

func TestASCIINilWorld(t *testing.T) {
	ascii, err := ASCII(nil)
	if err == nil {
		t.Fatal("Expected error for nil world, got nil")
	}

	expected := ""
	if ascii != expected {
		t.Errorf("ASCII output mismatch. Expected: %q, Got: %q", expected, ascii)
	}
}

func TestASCIIUnknownTerrain(t *testing.T) {
	w := newTestWorld(t, 3, 2, 500)

	ascii, err := ASCII(w)
	if err != nil {
		t.Fatalf("unexpected error while generating ASCII: %v", err)
	}

	expected := "???\n???"
	if ascii != expected {
		t.Errorf("ASCII output mismatch. Expected: %q, Got: %q", expected, ascii)
	}
}

func TestASCIISingleTile(t *testing.T) {
	tests := []struct {
		name     string
		terrain  world.Terrain
		expected string
	}{
		{"grassland", world.Grassland, "."},
		{"forest", world.Forest, "T"},
		{"mountain", world.Mountain, "^"},
		{"water", world.Water, "~"},
		{"barren", world.Barren, ":"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newTestWorld(t, 1, 1, 500)

			setTestTerrain(t, w, terrainPlacement{
				pos: world.Position{X: 0, Y: 0}, terrain: tt.terrain})

			ascii, err := ASCII(w)
			if err != nil {
				t.Fatalf("unexpected error while generating ASCII: %v", err)
			}

			if ascii != tt.expected {
				t.Errorf("ASCII output mismatch. Expected: %q, Got: %q", tt.expected, ascii)
			}

		})
	}
}

func TestASCIISingleRow(t *testing.T) {
	w := newTestWorld(t, 5, 1, 500)

	tiles := []terrainPlacement{
		{world.Position{X: 0, Y: 0}, world.Grassland},
		{world.Position{X: 1, Y: 0}, world.Forest},
		{world.Position{X: 2, Y: 0}, world.Mountain},
		{world.Position{X: 3, Y: 0}, world.Water},
		{world.Position{X: 4, Y: 0}, world.Barren},
	}

	setTestTerrain(t, w, tiles...)

	ascii, err := ASCII(w)
	if err != nil {
		t.Fatalf("unexpected error while generating ASCII: %v", err)
	}

	expected := ".T^~:"
	if ascii != expected {
		t.Errorf("ASCII output mismatch. Expected: %q, Got: %q", expected, ascii)
	}
}

func TestASCIISingleColumn(t *testing.T) {
	w := newTestWorld(t, 1, 5, 500)
	tiles := []terrainPlacement{
		{world.Position{X: 0, Y: 0}, world.Grassland},
		{world.Position{X: 0, Y: 1}, world.Forest},
		{world.Position{X: 0, Y: 2}, world.Mountain},
		{world.Position{X: 0, Y: 3}, world.Water},
		{world.Position{X: 0, Y: 4}, world.Barren},
	}

	setTestTerrain(t, w, tiles...)

	ascii, err := ASCII(w)
	if err != nil {
		t.Fatalf("unexpected error while generating ASCII: %v", err)
	}

	expected := ".\nT\n^\n~\n:"
	if ascii != expected {
		t.Errorf("ASCII output mismatch. Expected: %q, Got: %q", expected, ascii)
	}
}

func TestASCIIMixedTerrain(t *testing.T) {
	w := newTestWorld(t, 4, 3, 500)
	tiles := mixedTerrainFixture()

	setTestTerrain(t, w, tiles...)

	ascii, err := ASCII(w)
	if err != nil {
		t.Fatalf("unexpected error while generating ASCII: %v", err)
	}

	expected := ".T^~\n:~T.\n^^.T"
	if ascii != expected {
		t.Errorf("ASCII output mismatch. Expected: %q, Got: %q", expected, ascii)
	}
}

func TestASCIIPreservedWorld(t *testing.T) {
	w := newTestWorld(t, 4, 3, 500)
	tiles := mixedTerrainFixture()

	setTestTerrain(t, w, tiles...)

	_, err := ASCII(w)
	if err != nil {
		t.Fatalf("unexpected error while generating ASCII: %v", err)
	}

	for _, tt := range tiles {
		tile, err := w.TileAt(tt.pos)
		if err != nil {
			t.Fatalf("unexpected error while fetching tile at %v: %v", tt.pos, err)
		}

		if tile.Terrain() != tt.terrain {
			t.Fatalf("something changed after rendering at %v, expected %q, got %q", tt.pos, tt.terrain, tile.Terrain())
		}
	}
}
