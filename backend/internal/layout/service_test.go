package layout_test

import (
	"context"
	"testing"

	"dreamsite/backend/internal/layout"
)

func TestSaveNormalizeAndLoad(t *testing.T) {
	service := layout.NewService(layout.NewMemoryStore())
	ctx := context.Background()

	saved, err := service.Save(ctx, "rabbit-house", layout.Layout{
		Tiles: []layout.Tile{
			{ID: " chat ", Size: "lg", Order: 10, Visible: true},
			{ID: "chat", Size: "md", Order: 20, Visible: true},
			{ID: "calendar", Size: "", Order: 30, Visible: false},
		},
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if len(saved.Tiles) != 2 {
		t.Fatalf("expected duplicate removal, got %+v", saved.Tiles)
	}

	if saved.Tiles[0].ID != "chat" || saved.Tiles[0].Size != "lg" {
		t.Fatalf("unexpected first tile: %+v", saved.Tiles[0])
	}

	if saved.Tiles[1].Size != "md" {
		t.Fatalf("expected default size md, got %q", saved.Tiles[1].Size)
	}

	loaded, found, err := service.Get(ctx, "rabbit-house")

	if err != nil || !found {
		t.Fatalf("get: %v found=%v", err, found)
	}

	if len(loaded.Tiles) != 2 || loaded.Tiles[1].ID != "calendar" {
		t.Fatalf("unexpected loaded layout: %+v", loaded)
	}
}

func TestValidation(t *testing.T) {
	service := layout.NewService(layout.NewMemoryStore())

	if _, err := service.Save(context.Background(), "site", layout.Layout{
		Tiles: []layout.Tile{{ID: "", Size: "md"}},
	}); err == nil {
		t.Fatal("expected empty id error")
	}

	if _, err := service.Save(context.Background(), "site", layout.Layout{
		Tiles: []layout.Tile{{ID: "chat", Size: "huge"}},
	}); err == nil {
		t.Fatal("expected invalid size error")
	}
}
