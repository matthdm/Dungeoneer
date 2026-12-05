package game

import (
	"dungeoneer/entities"
	"dungeoneer/levels"
	"dungeoneer/movement"
	"dungeoneer/sprites"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// decorTestGame returns a game on a generated floor with a sprite sheet that
// has an image for every prop.
func decorTestGame(seed int64) (*Game, FloorContext) {
	rs := &RunState{TotalFloors: 7, Biomes: []Biome{BiomeCrypt}}
	ctx := rs.BuildFloorContext(1)
	ctx.GenParams.Seed = seed
	lvl := levels.Generate64x64(ctx.GenParams)
	img := ebiten.NewImage(1, 1)
	ss := &sprites.SpriteSheet{
		Campfire: img, Glyph: img, DeathMarker: img, SansStatue: img, GlyphStatue: img,
		Well: img, Statue: img, DragonStatue: img, GoldenStatue: img, HandOfGod: img,
		ChaosStatue: img, DeadPile: img, SkullHex: img, DecapitatedHead: img, Pentagram: img,
	}
	sx, sy, ex, ey := levels.FindSpawnAndExit(lvl)
	g := &Game{currentLevel: lvl, spriteSheet: ss, player: &entities.Player{TileX: sx, TileY: sy, MoveController: movement.NewMovementController(5)}}
	g.player.MoveController.InterpX, g.player.MoveController.InterpY = float64(sx), float64(sy)
	g.ExitEntity = entities.NewExitEntity(ex, ey, img, "Portal")
	return g, ctx
}

// reachable returns the tiles that can be walked to from the player, going
// through doors.
func reachable(g *Game) map[[2]int]bool {
	lvl := g.currentLevel
	seen := map[[2]int]bool{{g.player.TileX, g.player.TileY}: true}
	queue := [][2]int{{g.player.TileX, g.player.TileY}}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if seen[n] || !lvl.IsPassable(n[0], n[1]) {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	return seen
}

func propTiles(g *Game) (lights, statues, decals map[[2]int]string) {
	lights, statues, decals = map[[2]int]string{}, map[[2]int]string{}, map[[2]int]string{}
	lvl := g.currentLevel
	for y := 0; y < lvl.H; y++ {
		for x := 0; x < lvl.W; x++ {
			for _, s := range lvl.Tiles[y][x].Sprites {
				switch {
				case strings.HasPrefix(s.ID, propLightPrefix):
					lights[[2]int{x, y}] = s.ID
				case strings.HasPrefix(s.ID, propStatuePrefix):
					statues[[2]int{x, y}] = s.ID
				case strings.HasPrefix(s.ID, floorDecalPrefix):
					decals[[2]int{x, y}] = s.ID
				}
			}
		}
	}
	return
}

func TestDecorateFloor_KeepsEveryTileReachable(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		g, ctx := decorTestGame(seed)
		before := reachable(g)
		g.decorateFloor(ctx)
		after := reachable(g)
		lights, statues, _ := propTiles(g)
		if len(lights) == 0 {
			t.Errorf("seed %d: no lights for %d rooms", seed, len(g.currentLevel.Rooms))
		}
		for pos := range before {
			_, isLight := lights[pos]
			_, isStatue := statues[pos]
			if !isLight && !isStatue && !after[pos] {
				t.Fatalf("seed %d: tile %v was reachable and is now cut off", seed, pos)
			}
		}
		for pos := range lights {
			if !g.currentLevel.IsWalkable(pos[0], pos[1]) {
				t.Fatalf("seed %d: light at %v blocks movement", seed, pos)
			}
			x, y := pos[0], pos[1]
			if !g.isWall(x+1, y) && !g.isWall(x-1, y) && !g.isWall(x, y+1) && !g.isWall(x, y-1) {
				t.Errorf("seed %d: light at %v is not against a wall", seed, pos)
			}
			for other := range lights {
				if other != pos && absInt(other[0]-x) < lightSpacing && absInt(other[1]-y) < lightSpacing {
					t.Errorf("seed %d: lights at %v and %v are closer than %d tiles", seed, pos, other, lightSpacing)
				}
			}
		}
		if !after[[2]int{g.ExitEntity.TileX, g.ExitEntity.TileY}] {
			t.Fatalf("seed %d: exit is not reachable", seed)
		}
	}
}

func TestDecorateFloor_SameSeedSameDressing(t *testing.T) {
	a, ctx := decorTestGame(5)
	a.decorateFloor(ctx)
	b, _ := decorTestGame(5)
	b.decorateFloor(ctx)
	al, as, ad := propTiles(a)
	bl, bs, bd := propTiles(b)
	for i, pair := range [][2]map[[2]int]string{{al, bl}, {as, bs}, {ad, bd}} {
		if len(pair[0]) != len(pair[1]) {
			t.Fatalf("set %d: %d props then %d", i, len(pair[0]), len(pair[1]))
		}
		for pos, id := range pair[0] {
			if pair[1][pos] != id {
				t.Fatalf("set %d: %s at %v the first time, %q the second", i, id, pos, pair[1][pos])
			}
		}
	}
	if len(al) == 0 || len(as) == 0 || len(ad) == 0 {
		t.Errorf("expected all three kinds of prop, got %d lights, %d statues, %d decals", len(al), len(as), len(ad))
	}
}

// A light reaches open floor around it and is stopped by a wall.
func TestLitTilesFrom_WallsCastShadow(t *testing.T) {
	lvl := levels.NewEmptyLevel(20, 9)
	for y := 0; y < 9; y++ {
		for x := 0; x < 20; x++ {
			lvl.Tiles[y][x].IsWalkable = x != 8 // a wall down column 8
		}
	}
	w := lvl.W
	got := map[int32]float32{}
	for _, lt := range litTilesFrom(lvl, 5, 4, 6) {
		got[lt.idx] = lt.w
	}
	if got[int32(4*w+6)] <= got[int32(4*w+7)] {
		t.Errorf("light does not fall off with distance: %v then %v", got[int32(4*w+6)], got[int32(4*w+7)])
	}
	if _, ok := got[int32(4*w+8)]; !ok {
		t.Error("the wall face itself should be lit")
	}
	if _, ok := got[int32(4*w+9)]; ok {
		t.Error("light passed through the wall")
	}
}

func TestLightAt_OffInHubAndFullBright(t *testing.T) {
	g, ctx := decorTestGame(3)
	g.decorateFloor(ctx)
	g.rebuildLights()
	g.updateLighting()
	if len(g.lights) == 0 {
		t.Fatal("no lights built")
	}
	// Far from the player and from any light: ambient only.
	g.player.MoveController.InterpX, g.player.MoveController.InterpY = -100, -100
	if r, _, _ := g.lightAt(0.5, 0.5); r != ambientLight[0] {
		t.Errorf("unlit corner r = %v, want ambient %v", r, ambientLight[0])
	}
	g.FullBright = true
	if r, gr, b := g.lightAt(0.5, 0.5); r != 1 || gr != 1 || b != 1 {
		t.Errorf("full-bright should be unlit, got %v %v %v", r, gr, b)
	}
	// The hub sets FullBright so all of it is in view, and is lit all the same.
	g.IsInHub = true
	if r, _, _ := g.lightAt(0.5, 0.5); r != hubAmbientLight[0] {
		t.Errorf("hub corner r = %v, want hub ambient %v", r, hubAmbientLight[0])
	}
}

// The vault is a level of its own: building it leaves the floor's walkable
// area untouched, every room in it can be walked to from its stair, and the
// same seed builds the same vault.
func TestBuildVault_SeparateLevel(t *testing.T) {
	layouts := map[int]bool{}
	for seed := int64(1); seed <= 12; seed++ {
		g, ctx := decorTestGame(seed)
		g.decorateFloor(ctx)
		floor := g.currentLevel
		before := reachable(g)
		g.buildVault(ctx)
		v := g.Vault
		if v == nil {
			t.Fatalf("seed %d: no vault", seed)
		}
		if g.currentLevel != floor || v.Inside {
			t.Fatalf("seed %d: building the vault left the game on the wrong level", seed)
		}
		if v.Level == floor {
			t.Fatalf("seed %d: the vault is on the floor's own grid", seed)
		}
		if after := reachable(g); len(after) != len(before) {
			t.Fatalf("seed %d: building the vault changed the floor (%d walkable tiles, was %d)", seed, len(after), len(before))
		}
		if !before[[2]int{v.Link.AX, v.Link.AY}] || !floor.Tile(v.Link.AX, v.Link.AY).HasSpriteID(stairsDownID) {
			t.Fatalf("seed %d: no reachable stair down at (%d,%d)", seed, v.Link.AX, v.Link.AY)
		}
		vl := v.Level
		if !vl.IsWalkable(v.Link.BX, v.Link.BY) || !vl.Tile(v.Link.BX, v.Link.BY).HasSpriteID(stairsUpID) {
			t.Fatalf("seed %d: no stair up in the vault", seed)
		}
		layouts[len(vl.Rooms)] = true

		// Every room is reachable from the stair, and no floor tile is on the edge.
		g.takeStairs()
		in := reachable(g)
		for _, r := range vl.Rooms {
			if !in[[2]int{r.CenterX, r.CenterY}] {
				t.Fatalf("seed %d: vault room at (%d,%d) cannot be reached from the stair", seed, r.X, r.Y)
			}
		}
		lights := 0
		for y := 0; y < vl.H; y++ {
			for x := 0; x < vl.W; x++ {
				tile := vl.Tiles[y][x]
				if tile.IsWalkable && (x == 0 || y == 0 || x == vl.W-1 || y == vl.H-1) {
					t.Fatalf("seed %d: vault floor reaches the edge of its level at (%d,%d)", seed, x, y)
				}
				if !tile.IsWalkable && len(tile.Sprites) == 0 {
					for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						if vl.IsWalkable(x+d[0], y+d[1]) {
							t.Fatalf("seed %d: vault floor at (%d,%d) has no wall beside it", seed, x+d[0], y+d[1])
						}
					}
				}
				for _, s := range tile.Sprites {
					if isLightProp(s.ID) {
						lights++
					}
				}
			}
		}
		if lights == 0 {
			t.Errorf("seed %d: the vault has no light", seed)
		}

		g2, _ := decorTestGame(seed)
		g2.decorateFloor(ctx)
		g2.buildVault(ctx)
		if g2.Vault == nil || g2.Vault.Link != v.Link || len(g2.Vault.Level.Rooms) != len(vl.Rooms) || g2.Vault.Level.Rooms[0].W != vl.Rooms[0].W || g2.Vault.Level.Rooms[0].H != vl.Rooms[0].H {
			t.Fatalf("seed %d: the vault differed between two builds of the same floor", seed)
		}
	}
	if len(layouts) < 2 {
		t.Errorf("12 seeds produced only one vault layout: %v", layouts)
	}
}

// Taking the stair exchanges what belongs to each level, and brings it all
// back on the return trip.
func TestTakeStairs_SwapsLevelState(t *testing.T) {
	g, ctx := decorTestGame(2)
	g.decorateFloor(ctx)
	g.buildVault(ctx)
	v := g.Vault
	floor := g.currentLevel
	g.UpdateSeenTiles(*floor)
	floorMonster := &entities.Monster{Name: "upstairs"}
	g.Monsters = []*entities.Monster{floorMonster}
	g.Chests = []*entities.Chest{{TileX: 1, TileY: 1}}
	g.SeenTiles[3][3] = true
	exit := g.ExitEntity
	g.TargetedMonster = floorMonster

	g.takeStairs()
	if !v.Inside || g.currentLevel != v.Level {
		t.Fatal("not in the vault after taking the stair")
	}
	if len(g.Monsters) != 0 || len(g.Chests) != 0 || g.ExitEntity != nil || g.TargetedMonster != nil {
		t.Errorf("the floor's monsters, chests, exit or target followed the player down")
	}
	if len(g.SeenTiles) != v.Level.H || g.SeenTiles[3][3] {
		t.Errorf("the vault did not start with its own unseen map")
	}
	if g.player.TileX != v.Link.BX || g.player.TileY != v.Link.BY {
		t.Errorf("player at (%d,%d), want the stair up", g.player.TileX, g.player.TileY)
	}
	vaultMonster := &entities.Monster{Name: "downstairs"}
	g.Monsters = append(g.Monsters, vaultMonster)

	g.takeStairs()
	if v.Inside || g.currentLevel != floor {
		t.Fatal("not back on the floor")
	}
	if len(g.Monsters) != 1 || g.Monsters[0] != floorMonster || len(g.Chests) != 1 || g.ExitEntity != exit || !g.SeenTiles[3][3] {
		t.Errorf("the floor did not come back as it was left")
	}
	if g.player.TileX != v.Link.AX || g.player.TileY != v.Link.AY {
		t.Errorf("player at (%d,%d), want the stair down", g.player.TileX, g.player.TileY)
	}
	if len(v.away.monsters) != 1 || v.away.monsters[0] != vaultMonster {
		t.Errorf("the vault's monster was not kept for the next visit")
	}
}

func TestUpdateStairs_RoundTripNeedsSteppingOff(t *testing.T) {
	g, ctx := decorTestGame(1)
	g.decorateFloor(ctx)
	g.buildVault(ctx)
	v, p := g.Vault, g.player
	p.TileX, p.TileY = v.Link.AX, v.Link.AY
	g.updateStairs()
	if !v.Inside || p.TileX != v.Link.BX || p.TileY != v.Link.BY {
		t.Fatalf("stepping on the stair down left the player at (%d,%d), inside=%v", p.TileX, p.TileY, v.Inside)
	}
	if !v.Entered {
		t.Error("vault not marked entered")
	}
	g.updateStairs() // still standing on the stair up
	if !v.Inside {
		t.Fatal("arriving on the stair sent the player straight back")
	}
	p.TileX++ // step off, then back on
	g.updateStairs()
	p.TileX--
	g.updateStairs()
	if v.Inside || p.TileX != v.Link.AX || p.TileY != v.Link.AY {
		t.Fatalf("the stair up did not lead back: player at (%d,%d), inside=%v", p.TileX, p.TileY, v.Inside)
	}
}
