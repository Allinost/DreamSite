package layout

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	errTileIDRequired = errors.New("layout tile id is required")
	errInvalidSize    = errors.New("layout tile size must be sm, md, lg, or full")
	errTooManyTiles   = errors.New("layout has too many tiles")
)

type Tile struct {
	ID      string `json:"id"`
	Size    string `json:"size"`
	Order   int    `json:"order"`
	Visible bool   `json:"visible"`
}

type Layout struct {
	Tiles []Tile `json:"tiles"`
}

type Store interface {
	Load(ctx context.Context, siteSlug string) (Layout, bool, error)
	Save(ctx context.Context, siteSlug string, value Layout) error
}

func normalize(value Layout) (Layout, error) {
	if len(value.Tiles) > 100 {
		return Layout{}, errTooManyTiles
	}

	seen := make(map[string]struct{}, len(value.Tiles))
	tiles := make([]Tile, 0, len(value.Tiles))

	for _, tile := range value.Tiles {
		id := strings.TrimSpace(tile.ID)

		if id == "" {
			return Layout{}, errTileIDRequired
		}

		if tile.Size == "" {
			tile.Size = "md"
		}

		switch tile.Size {
		case "sm", "md", "lg", "full":
		default:
			return Layout{}, errInvalidSize
		}

		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		tiles = append(tiles, Tile{
			ID:      id,
			Size:    tile.Size,
			Order:   tile.Order,
			Visible: tile.Visible,
		})
	}

	return Layout{Tiles: tiles}, nil
}

func validate(value Layout) error {
	if len(value.Tiles) > 100 {
		return errTooManyTiles
	}

	for _, tile := range value.Tiles {
		if strings.TrimSpace(tile.ID) == "" {
			return errTileIDRequired
		}

		switch tile.Size {
		case "", "sm", "md", "lg", "full":
		default:
			return fmt.Errorf("%w: %q", errInvalidSize, tile.Size)
		}
	}

	return nil
}
