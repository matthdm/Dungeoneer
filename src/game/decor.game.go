package game

import (
	"dungeoneer/levels"
	"dungeoneer/tiles"
	"math/rand/v2"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Floor decoration. Props are ordinary tile sprites, so the renderer, the fog
// of war and the wall raycaster handle them with no special cases:
//
//   - "prop_light_*"  a light source (see lighting.game.go). Set against a
//     wall; blocks nothing.
//   - "prop_statue_*" a statue or other standing object. Blocks movement and
//     sight, so it is cover for the player and for monsters.
//   - "floor_decal_*" a mark on the floor. Drawn with the floor, blocks nothing.
//
// Placement is derived from the floor seed alone, so a resumed run rebuilds the
// same room dressing (resumeFromSave regenerates the floor from its seed).
const (
	propLightPrefix  = "prop_light_"
	propStatuePrefix = "prop_statue_"
	floorDecalPrefix = "floor_decal_"
)

// decorSet is the dressing one biome uses.
type decorSet struct {
	Light   string   // light prop, without prefix
	Statues []string // blocking props, without prefix
	Decals  []string // floor marks, without prefix
}

var biomeDecor = map[Biome]decorSet{
	BiomeCrypt:   {Light: "campfire", Statues: []string{"gravemarker", "sans", "glyph"}, Decals: []string{"deadpile", "skullhex", "head"}},
	BiomeMoss:    {Light: "glyph", Statues: []string{"well", "head", "dragon"}, Decals: []string{"deadpile", "skullhex"}},
	BiomeGallery: {Light: "campfire", Statues: []string{"golden", "dragon", "hand", "chaos"}, Decals: []string{"pentagram"}},
	BiomeBrick:   {Light: "campfire", Statues: []string{"chaos", "hand", "gravemarker"}, Decals: []string{"pentagram", "deadpile", "head"}},
}

// propSprite returns the image for a prop sprite ID, or nil.
func (g *Game) propSprite(id string) *ebiten.Image {
	ss := g.spriteSheet
	if ss == nil {
		return nil
	}
	switch id {
	case propLightPrefix + "campfire":
		return ss.Campfire
	case propLightPrefix + "glyph":
		return ss.Glyph
	case propStatuePrefix + "gravemarker":
		return ss.DeathMarker
	case propStatuePrefix + "sans":
		return ss.SansStatue
	case propStatuePrefix + "glyph":
		return ss.GlyphStatue
	case propStatuePrefix + "well":
		return ss.Well
	case propStatuePrefix + "head":
		return ss.Statue
	case propStatuePrefix + "dragon":
		return ss.DragonStatue
	case propStatuePrefix + "golden":
		return ss.GoldenStatue
	case propStatuePrefix + "hand":
		return ss.HandOfGod
	case propStatuePrefix + "chaos":
		return ss.ChaosStatue
	case floorDecalPrefix + "deadpile":
		return ss.DeadPile
	case floorDecalPrefix + "skullhex":
		return ss.SkullHex
	case floorDecalPrefix + "head":
		return ss.DecapitatedHead
	case floorDecalPrefix + "pentagram":
		return ss.Pentagram
	}
	return nil
}

// lightSpacing is the least distance, in tiles on either axis, between two
// lights on a floor. It is wider than a light's reach, so their pools of light
// stay separate and the dark between them is kept.
const lightSpacing = 10

// decorateFloor dresses every room of the current level: a light or two set
// against the walls, an occasional standing prop, a few floor marks. Call it
// after the spawn, the exit and the boss room are known and before anything is
// spawned, so monsters, chests and NPCs are placed around the props.
func (g *Game) decorateFloor(ctx FloorContext) {
	lvl := g.currentLevel
	if lvl == nil || len(lvl.Rooms) == 0 || g.spriteSheet == nil {
		return
	}
	set, ok := biomeDecor[ctx.Biome]
	if !ok {
		set = biomeDecor[BiomeCrypt]
	}
	rng := rand.New(rand.NewPCG(uint64(ctx.GenParams.Seed), 0x6465636f72))

	// Lights first, over the whole floor, so "against a wall" is judged before
	// any standing prop exists. One in a corner of most rooms, a second in the
	// opposite corner of a large room, all four corners of the boss arena.
	// lightSpacing then drops any that would crowd one already placed, which is
	// what keeps small rooms and runs of adjoining rooms from filling up.
	var placed [][2]int
	for i := range lvl.Rooms {
		room := &lvl.Rooms[i]
		lights := 1
		if room.W*room.H >= 140 {
			lights = 2
		} else if rng.IntN(3) == 0 {
			lights = 0 // some rooms are left dark
		}
		if g.isBossRoom(room) {
			lights = 4
		}
		// Opposite corners are neighbours in this list.
		corners := [4][2]int{
			{room.X, room.Y}, {room.X + room.W - 1, room.Y + room.H - 1},
			{room.X + room.W - 1, room.Y}, {room.X, room.Y + room.H - 1},
		}
		first := rng.IntN(2) * 2
		for n := 0; n < lights; n++ {
			c := corners[(first+n)%4]
			if x, y, ok := g.lightSpot(room, c[0], c[1], placed); ok {
				g.placeLight(x, y, set.Light)
				placed = append(placed, [2]int{x, y})
			}
		}
	}

	for i := range lvl.Rooms {
		room := &lvl.Rooms[i]
		area := room.W * room.H

		// A standing prop: at most one, in half of the larger rooms. None in
		// the boss arena: the fight needs the floor.
		if !g.isBossRoom(room) && len(set.Statues) > 0 && area >= 60 && rng.IntN(2) == 0 {
			x := room.X + rng.IntN(room.W)
			y := room.Y + rng.IntN(room.H)
			if g.canStandProp(x, y) {
				g.placeBlockingProp(x, y, propStatuePrefix+set.Statues[rng.IntN(len(set.Statues))])
			}
		}

		// Floor marks.
		if len(set.Decals) > 0 {
			decals := rng.IntN(3)
			for n := 0; n < decals; n++ {
				x := room.X + rng.IntN(room.W)
				y := room.Y + rng.IntN(room.H)
				t := lvl.Tile(x, y)
				if t == nil || !t.IsWalkable || t.HasTag(tiles.TagDoor) || len(t.Sprites) != 1 {
					continue // only on a bare floor tile
				}
				id := floorDecalPrefix + set.Decals[rng.IntN(len(set.Decals))]
				if img := g.propSprite(id); img != nil {
					t.AddSpriteByID(id, img)
				}
			}
		}
	}
}

func (g *Game) isBossRoom(room *levels.Room) bool {
	return g.BossRoom != nil && room.X == g.BossRoom.X && room.Y == g.BossRoom.Y
}

// isWall reports whether (x, y) is solid: off the map or a tile that is closed
// and is not a door.
func (g *Game) isWall(x, y int) bool {
	t := g.currentLevel.Tile(x, y)
	return t == nil || (!t.IsWalkable && !t.HasTag(tiles.TagDoor))
}

// canHoldLight reports whether a light may go on (x, y): bare open floor with
// a wall directly beside it, not in or next to a doorway, and not under the
// player's spawn or the exit. A light does not block, so there is no need to
// keep the tiles around it clear.
func (g *Game) canHoldLight(x, y int) bool {
	lvl := g.currentLevel
	t := lvl.Tile(x, y)
	if t == nil || !t.IsWalkable || t.HasTag(tiles.TagDoor) || len(t.Sprites) != 1 {
		return false
	}
	wall := false
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if n := lvl.Tile(x+d[0], y+d[1]); n != nil && n.HasTag(tiles.TagDoor) {
			return false
		}
		wall = wall || g.isWall(x+d[0], y+d[1])
	}
	if !wall {
		return false
	}
	if g.player != nil && x == g.player.TileX && y == g.player.TileY {
		return false
	}
	if g.ExitEntity != nil && x == g.ExitEntity.TileX && y == g.ExitEntity.TileY {
		return false
	}
	return true
}

// lightSpot returns the tile in the room closest to (cx, cy) that can hold a
// light and is at least lightSpacing from every light in placed.
func (g *Game) lightSpot(room *levels.Room, cx, cy int, placed [][2]int) (int, int, bool) {
	bx, by, best := 0, 0, -1
	for y := room.Y; y < room.Y+room.H; y++ {
	next:
		for x := room.X; x < room.X+room.W; x++ {
			d := absInt(x-cx) + absInt(y-cy)
			if (best >= 0 && d >= best) || !g.canHoldLight(x, y) {
				continue
			}
			for _, p := range placed {
				if absInt(x-p[0]) < lightSpacing && absInt(y-p[1]) < lightSpacing {
					continue next
				}
			}
			bx, by, best = x, y, d
		}
	}
	return bx, by, best >= 0
}

// placeLight puts a light prop on the tile. The tile stays open: a light is
// scenery to walk past or over, not an obstacle.
func (g *Game) placeLight(x, y int, kind string) {
	id := propLightPrefix + kind
	if img, t := g.propSprite(id), g.currentLevel.Tile(x, y); img != nil && t != nil {
		t.AddSpriteByID(id, img)
	}
}

// canStandProp reports whether a blocking prop may go on (x, y): the tile and
// all eight around it are open floor with no door, and it is clear of the
// player's spawn and of the exit. Because the whole ring stays walkable, and a
// later prop can never sit in an earlier prop's ring, blocking the tile cannot
// cut one part of the floor off from another.
func (g *Game) canStandProp(x, y int) bool {
	lvl := g.currentLevel
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			t := lvl.Tile(x+dx, y+dy)
			if t == nil || !t.IsWalkable || t.HasTag(tiles.TagDoor) {
				return false
			}
		}
	}
	if t := lvl.Tile(x, y); len(t.Sprites) != 1 {
		return false // stairs, a trap, a decal: leave it alone
	}
	if g.player != nil && absInt(x-g.player.TileX) <= 2 && absInt(y-g.player.TileY) <= 2 {
		return false
	}
	if g.ExitEntity != nil && absInt(x-g.ExitEntity.TileX) <= 1 && absInt(y-g.ExitEntity.TileY) <= 1 {
		return false
	}
	return true
}

// nearestStandable returns the tile in the room closest to (cx, cy) that can
// take a blocking prop.
func (g *Game) nearestStandable(room *levels.Room, cx, cy int) (int, int, bool) {
	bx, by, best := 0, 0, -1
	for y := room.Y; y < room.Y+room.H; y++ {
		for x := room.X; x < room.X+room.W; x++ {
			d := absInt(x-cx) + absInt(y-cy)
			if (best >= 0 && d >= best) || !g.canStandProp(x, y) {
				continue
			}
			bx, by, best = x, y, d
		}
	}
	return bx, by, best >= 0
}

// placeBlockingProp puts a prop sprite on the tile and closes it to movement.
func (g *Game) placeBlockingProp(x, y int, id string) {
	img := g.propSprite(id)
	t := g.currentLevel.Tile(x, y)
	if img == nil || t == nil {
		return
	}
	t.AddSpriteByID(id, img)
	t.IsWalkable = false
}

// isLightProp reports whether the sprite ID is a light source: a light prop
// placed by decoration, or a campfire or portal painted into a hand-built
// level such as the hub.
func isLightProp(id string) bool {
	return strings.HasPrefix(id, propLightPrefix) || strings.EqualFold(id, "campfire") || strings.EqualFold(id, "portal")
}
