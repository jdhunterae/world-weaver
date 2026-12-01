package world

import (
	"fmt"
	"math"
)

type World struct {
	width          int
	height         int
	tiles          []Tile
	tileSizeMeters int
}

func NewWorld(width, height, tileSizeMeters int) (*World, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid world dimensions: %dx%d", width, height)
	}
	if width > math.MaxInt/height {
		return nil, fmt.Errorf("world dimensions too large: %dx%d", width, height)
	}
	if tileSizeMeters <= 0 {
		return nil, fmt.Errorf("invalid tile size: %d", tileSizeMeters)
	}

	tiles := make([]Tile, width*height)
	return &World{
		width:          width,
		height:         height,
		tiles:          tiles,
		tileSizeMeters: tileSizeMeters,
	}, nil
}

func (w *World) InBounds(pos Position) bool {
	return pos.X >= 0 && pos.X < w.width && pos.Y >= 0 && pos.Y < w.height
}

func (w *World) index(pos Position) (int, error) {
	if !w.InBounds(pos) {
		return 0, fmt.Errorf("position out of bounds: %v", pos)
	}
	return pos.Y*w.width + pos.X, nil
}

func (w *World) TileAt(pos Position) (Tile, error) {
	index, err := w.index(pos)
	if err != nil {
		return Tile{}, err
	}
	return w.tiles[index], nil
}

func (w *World) SetTerrain(pos Position, terrain Terrain) error {
	if !terrain.IsValid() {
		return fmt.Errorf("invalid terrain type: %v", terrain)
	}

	index, err := w.index(pos)
	if err != nil {
		return err
	}
	w.tiles[index].terrain = terrain
	return nil
}

func (w *World) Width() int {
	return w.width
}

func (w *World) Height() int {
	return w.height
}

func (w *World) TileSizeMeters() int {
	return w.tileSizeMeters
}
