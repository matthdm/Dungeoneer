package levels

import (
	"dungeoneer/sprites"
	"testing"
)

func TestGenerateForgottenSanctuary(t *testing.T) {
	// Create an empty SpriteSheet with dummy values to prevent nil pointer crashes during testing
	ss := &sprites.SpriteSheet{}
	
	w, h := 32, 32
	level := GenerateForgottenSanctuary(w, h, ss, 42)

	if level == nil {
		t.Fatal("GenerateForgottenSanctuary returned nil")
	}

	if level.W != w || level.H != h {
		t.Errorf("Expected dimensions %dx%d, got %dx%d", w, h, level.W, level.H)
	}

	// Verify perimeter walls
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			tile := level.Tiles[y][x]
			isPerimeter := x == 0 || x == w-1 || y == 0 || y == h-1
			if isPerimeter && tile.IsWalkable {
				t.Errorf("Tile at (%d, %d) is on perimeter but is walkable", x, y)
			}
		}
	}

	// Verify the holy water pools block walkability
	waterTiles := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			tile := level.Tiles[y][x]
			if !tile.HasSpriteID("EnchantedWater") {
				continue
			}
			waterTiles++
			if tile.IsWalkable {
				t.Errorf("Water tile at (%d, %d) should not be walkable", x, y)
			}
		}
	}
	if waterTiles == 0 {
		t.Error("Expected holy water pools at the ends of the East/West arms, found none")
	}

	// One pool at each end of the East/West arm
	for _, p := range [][2]int{{21, 10}, {10, 21}} {
		if !level.Tiles[p[1]][p[0]].HasSpriteID("EnchantedWater") {
			t.Errorf("Expected water at (%d, %d)", p[0], p[1])
		}
	}

	// Open floor of the central altar room stays walkable
	if !level.Tiles[13][16].IsWalkable {
		t.Error("Floor tile at (16, 13) should be walkable")
	}
}
