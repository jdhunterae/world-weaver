package render

import (
	"testing"

	"github.com/jdhunterae/world-weaver/internal/world"
)

type terrainPlacement struct {
	pos     world.Position
	terrain world.Terrain
}

func mixedTerrainFixture() []terrainPlacement {
	return []terrainPlacement{
		{world.Position{X: 0, Y: 0}, world.Grassland},
		{world.Position{X: 1, Y: 0}, world.Forest},
		{world.Position{X: 2, Y: 0}, world.Mountain},
		{world.Position{X: 3, Y: 0}, world.Water},

		{world.Position{X: 0, Y: 1}, world.Barren},
		{world.Position{X: 1, Y: 1}, world.Water},
		{world.Position{X: 2, Y: 1}, world.Forest},
		{world.Position{X: 3, Y: 1}, world.Grassland},

		{world.Position{X: 0, Y: 2}, world.Mountain},
		{world.Position{X: 1, Y: 2}, world.Mountain},
		{world.Position{X: 2, Y: 2}, world.Grassland},
		{world.Position{X: 3, Y: 2}, world.Forest},
	}
}

func newTestWorld(t *testing.T, width, height, tileSize int) *world.World {
	t.Helper()

	w, err := world.NewWorld(width, height, tileSize)
	if err != nil {
		t.Fatalf("unexpected error creating %dx%d world: %v", width, height, err)
	}

	return w
}

func setTestTerrain(t *testing.T, w *world.World, tiles ...terrainPlacement) {
	t.Helper()

	for _, tile := range tiles {
		err := w.SetTerrain(tile.pos, tile.terrain)
		if err != nil {
			t.Fatalf("unexpected error while setting tile %q at %v: %v", tile.terrain, tile.pos, err)
		}
	}
}
