package game

import (
	"math"

	"dungeoneer/constants"
	"dungeoneer/levels"
)

// The Threshold: the hub as a camp on a ledge over the void, built in code.
//
// A central fire with four places at the edge of its light, each joined to it
// by a short causeway:
//
//	the Descent        the way down (the portal), at the lowest edge
//	the Empty Thrones  one plinth per major NPC; those met stand before theirs
//	the Still Pool     the echo shrine
//	the Library        the Oracle, who keeps the lore
//
// What stands in the camp is read from the meta save, so the place shows the
// player's history: a grave marker per death, a ring of small fires that
// fills in with completed runs, and a light at each place once it means
// something (an NPC met, a milestone earned). Tiles off the ledge are closed
// and carry no sprite, so the void backdrop of the depth pass shows through.
//
// useCampHub switches between this and the hand-built levels/hub.json.
var useCampHub = true

const (
	campSize      = 28
	campGraveMax  = 16
	campCauseway  = 1.0 // half-width of a causeway, tiles
	campEdgeNoise = 0.45
	campGraveRing = 5.7 // tiles from the fire to the ring of graves
)

// A campLobe is one round patch of the ledge.
type campLobe struct {
	x, y int
	r    float64
}

var (
	campFire    = campLobe{13, 13, 6.7}
	campThrones = campLobe{5, 5, 3.2}
	campDescent = campLobe{22, 22, 2.8}
	campPool    = campLobe{22, 5, 3.2}
	campLibrary = campLobe{5, 22, 3.2}
	campLobes   = [...]campLobe{campFire, campThrones, campDescent, campPool, campLibrary}

	campSpawn = [2]int{15, 15}

	// campSpots are where the hub's people and stations stand. The keys are
	// the names loadHub and spawnHubNPCs ask for (hubSpot).
	campSpots = map[string][2]int{
		"varn":        {5, 6},
		"seris":       {6, 5},
		"mira":        {4, 7},
		"kael":        {7, 4},
		"shop":        {10, 16},
		"upgrade":     {16, 10},
		"echo_shrine": {21, 5},
		"librarian":   {4, 22},
		"minor_0":     {11, 11},
		"minor_1":     {16, 14},
		"minor_2":     {11, 14},
		"minor_3":     {14, 11},
	}

	// The spots for the minor NPCs the player has met, around the fire.
	campMinorSpots = [...]string{"minor_0", "minor_1", "minor_2", "minor_3"}

	// One plinth behind each major NPC's spot.
	campPlinths = [...][2]int{{3, 6}, {4, 5}, {5, 4}, {6, 3}}

	// Small fires around the main one, lit as runs are completed.
	campRunFires = [...]struct {
		x, y, runs int
	}{{10, 13, 1}, {16, 13, 3}, {13, 10, 6}, {13, 16, 10}}
)

// campNoise is a fixed pseudo-random value in [-1, 1] for a tile, so the
// ledge has a ragged edge that is the same every time.
func campNoise(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return float64((h^(h>>16))&0xffff)/32767.5 - 1
}

// onCampLedge reports whether tile (x, y) is part of the ledge: inside a lobe
// or on a causeway from the fire to one.
func onCampLedge(x, y int) bool {
	px, py := float64(x)+0.5, float64(y)+0.5
	fx, fy := float64(campFire.x)+0.5, float64(campFire.y)+0.5
	for _, l := range campLobes {
		lx, ly := float64(l.x)+0.5, float64(l.y)+0.5
		if math.Hypot(px-lx, py-ly) <= l.r+campEdgeNoise*campNoise(x, y) {
			return true
		}
		// Distance from the tile to the segment fire → lobe.
		dx, dy := lx-fx, ly-fy
		if d2 := dx*dx + dy*dy; d2 > 0 {
			t := math.Max(0, math.Min(1, ((px-fx)*dx+(py-fy)*dy)/d2))
			if math.Hypot(px-(fx+t*dx), py-(fy+t*dy)) <= campCauseway {
				return true
			}
		}
	}
	return false
}

// buildCamp returns the bare ledge with the portal on it. dressCamp adds the
// rest once the level is current.
func (g *Game) buildCamp() *levels.Level {
	ss := g.spriteSheet
	l := levels.CreateNewBlankLevel(campSize, campSize, constants.DefaultTileSize, ss)
	for y := 0; y < campSize; y++ {
		for x := 0; x < campSize; x++ {
			t := l.Tile(x, y)
			t.ClearSprites()
			if t.IsWalkable = onCampLedge(x, y); t.IsWalkable {
				t.AddSpriteByID("Floor", ss.Floor)
			}
		}
	}
	l.Tile(campDescent.x, campDescent.y).AddSpriteByID("Portal", ss.Portal)
	return l
}

// campGraveSlots returns where grave markers go, in the order they fill: on
// the rim of the fire's lobe, between the causeways, spread around it.
func campGraveSlots() [][2]int {
	var out [][2]int
	seen := map[[2]int]bool{}
	for _, off := range [...]float64{-8, 8, -24, 24} {
		for arc := 0; arc < 4; arc++ {
			a := (float64(arc)*90 + off) * math.Pi / 180
			p := [2]int{
				int(math.Floor(float64(campFire.x) + 0.5 + campGraveRing*math.Cos(a))),
				int(math.Floor(float64(campFire.y) + 0.5 + campGraveRing*math.Sin(a))),
			}
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// dressCamp puts the camp's props on the current level from the meta save.
func (g *Game) dressCamp() {
	lvl, ss := g.currentLevel, g.spriteSheet
	open := func(x, y int) bool { t := lvl.Tile(x, y); return t != nil && t.IsWalkable }
	block := func(x, y int, id string) {
		if open(x, y) {
			g.placeBlockingProp(x, y, id)
		}
	}
	light := func(x, y int, kind string) {
		if open(x, y) {
			g.placeLight(x, y, kind)
		}
	}

	// The fire.
	g.placeLight(campFire.x, campFire.y, "campfire")
	lvl.Tile(campFire.x, campFire.y).IsWalkable = false

	// The Descent: two guardians flank the way down.
	block(campDescent.x+1, campDescent.y-1, propStatuePrefix+"dragon")
	block(campDescent.x-1, campDescent.y+1, propStatuePrefix+"dragon")

	// The Empty Thrones.
	for _, p := range campPlinths {
		block(p[0], p[1], propStatuePrefix+"glyph")
	}

	// The Still Pool.
	for _, d := range [4][2]int{{0, -1}, {1, -1}, {0, 0}, {1, 0}} {
		if t := lvl.Tile(campPool.x+d[0], campPool.y+d[1]); t != nil && ss.EnchantedWater != nil {
			t.ClearSprites()
			t.AddSpriteByID("EnchantedWater", ss.EnchantedWater)
			t.IsWalkable = false
		}
	}

	// The Library: two stone heads stand behind the Oracle's place.
	block(campLibrary.x-2, campLibrary.y-1, propStatuePrefix+"head")
	block(campLibrary.x-2, campLibrary.y+1, propStatuePrefix+"head")

	m := g.Meta
	if m == nil {
		return
	}
	// A place is lit once it means something to this player.
	for _, n := range m.NPCMeta {
		if n != nil && n.Met {
			light(campThrones.x-1, campThrones.y-1, "campfire")
			break
		}
	}
	if m.HubState[MilestoneEchoShrine] {
		light(campPool.x+2, campPool.y+1, "glyph")
	}
	if m.HubState[MilestoneLoreLibrary] {
		light(campLibrary.x, campLibrary.y+2, "campfire")
	}
	for _, f := range campRunFires {
		if m.CompletedRuns >= f.runs {
			light(f.x, f.y, "campfire")
		}
	}
	// One marker per death.
	slots := campGraveSlots()
	for i := 0; i < m.TotalDeaths && i < len(slots) && i < campGraveMax; i++ {
		block(slots[i][0], slots[i][1], propStatuePrefix+"gravemarker")
	}
}

// hubSpot returns where the named person or station stands in the hub: the
// camp's spot for it, or (x, y), its place on the hand-built map.
func (g *Game) hubSpot(name string, x, y int) (int, int) {
	if p, ok := g.hubSpots[name]; ok {
		return p[0], p[1]
	}
	return x, y
}
