package main

import (
	"errors"
	"fmt"

	"github.com/jdhunterae/world-weaver/internal/world"
)

func demoTerrainFromSymbol(symbol rune) world.Terrain {
	switch symbol {
	case '.':
		return world.Grassland
	case 'T':
		return world.Forest
	case '^':
		return world.Mountain
	case '~':
		return world.Water
	case ':':
		return world.Barren
	default:
		return world.Unknown
	}
}

func newDemoWorld() (*world.World, error) {
	layout := []string{
		"~~~~............^^^^",
		"~~~............^^^^^",
		"~~~....TTTT.....^^^^",
		"~~....TTTTTT.....^^^",
		"~.....TTTTTTT.....^^",
		"~~.....TTTTT........",
		"~~~......TT.........",
		"~~~~............::::",
		"~~~~~.........::::::",
		"~~~~~~.......:::::::",
	}

	height := len(layout)
	if height == 0 {
		return nil, errors.New("layout has zero rows")
	}
	width := len(layout[0])
	if width == 0 {
		return nil, errors.New("layout has zero columns")
	}
	tileSize := 500

	w, err := world.NewWorld(width, height, tileSize)
	if err != nil {
		return nil, err
	}

	for y, row := range layout {
		if len(row) != width {
			return nil, fmt.Errorf("layout row %d has width %d, expected %d", y, len(row), width)
		}
		for x, cell := range row {
			err := w.SetTerrain(world.Position{X: x, Y: y}, demoTerrainFromSymbol(cell))
			if err != nil {
				return nil, err
			}
		}
	}

	return w, nil
}
