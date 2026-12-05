package game

import (
	"dungeoneer/levels"
	"math"
	"testing"
)

// A wall cell is faded when it stands between the camera and the player, and
// only then.
func TestWallHidesBody(t *testing.T) {
	bx, by := 10.5, 10.5 // body centre of a player on tile (10, 10)
	// The cells drawn over a body on (10, 10): one and two steps toward the
	// camera, and the ones beside those.
	for _, w := range [][2]int{{11, 11}, {11, 10}, {10, 11}, {12, 11}, {11, 12}} {
		if !wallHidesBody(w[0], w[1], bx, by) {
			t.Errorf("wall at %v is drawn over the player and is not faded", w)
		}
	}
	for _, w := range [][2]int{{9, 9}, {10, 9}, {9, 10}, {8, 8}, {14, 14}, {13, 9}, {9, 13}, {16, 10}} {
		if wallHidesBody(w[0], w[1], bx, by) {
			t.Errorf("wall at %v does not cover the player and is faded", w)
		}
	}
}

// On generated floors, a player standing on any open tile is never behind an
// unfaded wall, and no tall wall is drawn over a tile that can be walked on.
func TestDepthMask_GeneratedFloors(t *testing.T) {
	for seed := int64(1); seed <= 10; seed++ {
		g, ctx := decorTestGame(seed)
		g.decorateFloor(ctx)
		g.rebuildDepthMask()
		lvl := g.currentLevel
		tall, edges, props := 0, 0, 0
		for y := 0; y < lvl.H; y++ {
			for x := 0; x < lvl.W; x++ {
				m := g.depthMask[y*lvl.W+x]
				if m&maskTall != 0 {
					tall++
					if m&maskWall == 0 {
						t.Fatalf("seed %d: (%d,%d) is tall and not a wall", seed, x, y)
					}
					for _, d := range [][2]int{{-1, 0}, {0, -1}, {-1, -1}, {-2, -1}, {-1, -2}, {-2, -2}} {
						if lvl.IsPassable(x+d[0], y+d[1]) {
							t.Fatalf("seed %d: tall wall at (%d,%d) is drawn over open tile (%d,%d)", seed, x, y, x+d[0], y+d[1])
						}
					}
				}
				if m&(maskWallNE|maskWallNW|maskWallSE|maskWallSW) != 0 {
					edges++
					if m&maskWall != 0 {
						t.Fatalf("seed %d: wall tile (%d,%d) has a contact shadow of its own", seed, x, y)
					}
				}
				if m&maskProp != 0 {
					props++
				}
				if !lvl.IsWalkable(x, y) {
					continue
				}
				bx, by := float64(x)+0.5, float64(y)+0.5
				for _, d := range [][2]int{{1, 1}, {1, 0}, {0, 1}, {2, 1}, {1, 2}} {
					wx, wy := x+d[0], y+d[1]
					if isWallTile(lvl, wx, wy) && !wallHidesBody(wx, wy, bx, by) {
						t.Fatalf("seed %d: wall (%d,%d) hides a player on (%d,%d) and is not faded", seed, wx, wy, x, y)
					}
				}
			}
		}
		_, statues, _ := propTiles(g)
		if props != len(statues) {
			t.Errorf("seed %d: %d prop shadows for %d statues", seed, props, len(statues))
		}
		if tall == 0 || edges == 0 {
			t.Errorf("seed %d: %d tall walls, %d floor tiles with a contact shadow", seed, tall, edges)
		}
	}
}

// One open tile walled on two sides: the mask names exactly those sides.
func TestDepthMask_EdgeBits(t *testing.T) {
	g, _ := decorTestGame(1)
	lvl := levels.NewEmptyLevel(8, 8)
	img := g.spriteSheet.Campfire
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			tile := lvl.Tiles[y][x]
			if x >= 3 && x <= 5 && y >= 3 && y <= 5 {
				tile.IsWalkable = true
				tile.AddSpriteByID("crypt_floor", img)
			} else {
				tile.AddSpriteByID("crypt_wall", img)
			}
		}
	}
	g.currentLevel = lvl
	g.rebuildDepthMask()
	at := func(x, y int) uint8 { return g.depthMask[y*lvl.W+x] }
	if got, want := at(3, 3), maskWallNE|maskWallNW; got != want {
		t.Errorf("far corner: mask %08b, want %08b", got, want)
	}
	if got, want := at(5, 5), maskWallSE|maskWallSW; got != want {
		t.Errorf("near corner: mask %08b, want %08b", got, want)
	}
	if got := at(4, 4); got != 0 {
		t.Errorf("middle of the room: mask %08b, want none", got)
	}
	if at(2, 2)&maskTall == 0 {
		t.Error("the wall behind the room has only rock behind it and is not tall")
	}
	if at(6, 6)&maskTall != 0 {
		t.Error("the wall in front of the room is tall: it would cover the floor")
	}
}

// A shadow sits under its body with no light near, and is pushed directly
// away from a light, never farther than shadowPushTiles.
func TestShadowPush(t *testing.T) {
	g := &Game{}
	if dx, dy, s := g.shadowPush(5, 5); dx != 0 || dy != 0 || s != 0 {
		t.Errorf("no lights: push (%v,%v) strength %v", dx, dy, s)
	}
	g.lights = []floorLight{{x: 2, y: 5}} // centre (2.5, 5.5)
	dx, dy, s := g.shadowPush(4.5, 5.5)
	if dx <= 0 || math.Abs(dy) > 1e-9 || s <= 0 || s > 1 {
		t.Errorf("light to the left: push (%v,%v) strength %v, want straight right", dx, dy, s)
	}
	if math.Hypot(dx, dy) > shadowPushTiles {
		t.Errorf("push %v is longer than %v", math.Hypot(dx, dy), shadowPushTiles)
	}
	if dx2, _, s2 := g.shadowPush(2.5+torchRadius+1, 5.5); dx2 != 0 || s2 != 0 {
		t.Errorf("out of the light's reach: push %v strength %v", dx2, s2)
	}
}

// Hops start and end on the floor.
func TestLiftCurves(t *testing.T) {
	if monsterLiftPx(false, 0, 0) != 0 {
		t.Error("a monster at rest is off the floor")
	}
	if l := monsterLiftPx(false, 0, 8); l <= 0 || l > hitHopPx {
		t.Errorf("struck monster lift %v, want 0..%v", l, hitHopPx)
	}
	if monsterLiftPx(false, 0, 90) != 0 {
		t.Error("a long boss flash should start its hop from the floor")
	}
	if l := monsterLiftPx(true, 15, 0); l <= hitHopPx || l > deathHopPx {
		t.Errorf("dying monster lift %v, want above a hit hop and at most %v", l, deathHopPx)
	}
	if monsterLiftPx(true, 0, 0) != 0 || monsterLiftPx(true, 30, 0) != 0 {
		t.Error("a death toss should start and end on the floor")
	}
	if lootLiftPx(0) != 0 || lootLiftPx(lootPopLen) != 0 || lootLiftPx(10000) != 0 || lootLiftPx(-5) != 0 {
		t.Error("loot should rest on the floor before and after its pop")
	}
	if l := lootLiftPx(lootPopLen / 2); l <= 0 || l > lootPopPx {
		t.Errorf("loot lift mid-pop %v, want 0..%v", l, lootPopPx)
	}
}

// The void textures tile: the noise wraps at its edges.
func TestTileableNoise_Wraps(t *testing.T) {
	const n = 64
	v := tileableNoise(n, 3, 7)
	for i := 0; i < n; i++ {
		if d := math.Abs(v[i*n] - v[i*n+n-1]); d > 0.2 {
			t.Fatalf("row %d: left and right edges differ by %v", i, d)
		}
		if d := math.Abs(v[i] - v[(n-1)*n+i]); d > 0.2 {
			t.Fatalf("column %d: top and bottom edges differ by %v", i, d)
		}
		if v[i] < 0 || v[i] > 1 {
			t.Fatalf("value %v out of range", v[i])
		}
	}
}
