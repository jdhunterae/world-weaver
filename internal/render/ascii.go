package render

import (
	"fmt"
	"strings"

	"github.com/jdhunterae/world-weaver/internal/world"
)

func ASCII(w *world.World) (string, error) {
	if w == nil {
		return "", fmt.Errorf("world is nil")
	}

	width := w.Width()
	height := w.Height()

	var sb strings.Builder

	if width > 0 && height > 0 {
		sb.Grow(width * height)
	}

	for y := range height {
		if y > 0 {
			sb.WriteByte('\n')
		}

		for x := range width {
			tile, err := w.TileAt(world.Position{X: x, Y: y})

			if err != nil {
				return "", fmt.Errorf("error occurred while fetching tile at position (%d, %d): %w", x, y, err)
			}

			sb.WriteRune(tile.Terrain().Symbol())
		}
	}

	return sb.String(), nil
}
