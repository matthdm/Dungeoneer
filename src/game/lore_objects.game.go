package game

import (
	"dungeoneer/entities"
	"math/rand/v2"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Lore objects: things on a floor the player can walk up to and read, an
// inscribed stone or the remains of someone who wrote something down. Reading
// one opens its lore entry in the reader on the spot and unlocks it.
//
// A lore object is an entities.NPC with an OnInteract hook, like the hub's lore
// pedestal, and not a tile prop. That gives it the "[E] Read" hint, a shadow, a
// place in the draw order and a place in levelSide (the NPC list) with no new
// per-level state, and it leaves the tiles alone: whether an object stands on a
// spot depends on what the player has already found, so it must not change
// where anything can walk or what a resumed run rebuilds from the seed.
//
// Where the objects go depends only on the floor seed. Which entry each one
// holds is rolled on entering the floor.
const (
	loreObjectPrefix    = "lore:" // NPC.ID of a lore object is this plus the entry ID
	loreObjectsPerFloor = 2
)

// loreObjectLight is the pale light an unread lore object gives off, so a room
// shows from its doorway that there is something to read in it.
var loreObjectLight = [3]float32{0.72, 0.74, 0.70}

// loreObjectEntry returns the lore entry an NPC holds, or "" if the NPC is not
// a lore object.
func loreObjectEntry(n *entities.NPC) string {
	if n == nil || !strings.HasPrefix(n.ID, loreObjectPrefix) {
		return ""
	}
	return n.ID[len(loreObjectPrefix):]
}

// loreObjectSpots returns the tiles lore objects may stand on, at most
// loreObjectsPerFloor, each in a different room and never in the spawn room or
// the boss arena. A spot is bare floor against a wall, clear of doorways, the
// spawn, the exit and the vault stair (canHoldLight). The result depends only
// on the level and the seed.
func (g *Game) loreObjectSpots(seed int64) [][2]int {
	lvl := g.currentLevel
	if lvl == nil || len(lvl.Rooms) == 0 {
		return nil
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0x6c6f7265))
	var spots [][2]int
	var cand [][2]int
	for _, i := range rng.Perm(len(lvl.Rooms)) {
		if len(spots) >= loreObjectsPerFloor {
			break
		}
		room := &lvl.Rooms[i]
		if g.isBossRoom(room) || (g.player != nil && room.Contains(g.player.TileX, g.player.TileY)) {
			continue
		}
		cand = cand[:0]
		for y := room.Y; y < room.Y+room.H; y++ {
			for x := room.X; x < room.X+room.W; x++ {
				if g.canHoldLight(x, y) {
					cand = append(cand, [2]int{x, y})
				}
			}
		}
		if len(cand) > 0 {
			spots = append(spots, cand[rng.IntN(len(cand))])
		}
	}
	return spots
}

// spawnLoreObjects places the floor's lore objects. Call it last in floor
// setup, after chests and NPCs, so an object never shares a tile with one. It
// places nothing once every entry has been found.
func (g *Game) spawnLoreObjects(ctx FloorContext) {
	if g.Meta == nil || g.spriteSheet == nil {
		return
	}
	taken := map[string]bool{}
	if g.Vault != nil && g.Vault.LoreID != "" {
		taken[g.Vault.LoreID] = true
	}
	placed := false
	for n, s := range g.loreObjectSpots(ctx.GenParams.Seed) {
		if g.tileHoldsEntity(s[0], s[1]) {
			continue
		}
		id := pickLoreEntry(g.Meta, string(ctx.Biome), taken, rand.IntN)
		if id == "" {
			break
		}
		taken[id] = true
		g.NPCs = append(g.NPCs, g.newLoreObject(id, s[0], s[1], n))
		placed = true
	}
	if placed {
		g.rebuildLights() // unread objects glow
	}
}

// tileHoldsEntity reports whether a chest or an NPC stands on the tile.
func (g *Game) tileHoldsEntity(x, y int) bool {
	for _, c := range g.Chests {
		if c.TileX == x && c.TileY == y {
			return true
		}
	}
	for _, n := range g.NPCs {
		if n.TileX == x && n.TileY == y {
			return true
		}
	}
	return false
}

// newLoreObject builds the lore object holding the given entry. kind picks
// its look: an inscribed stone or hanging remains.
func (g *Game) newLoreObject(id string, x, y, kind int) *entities.NPC {
	name, sprite := "Inscribed stone", (*ebiten.Image)(nil)
	if g.spriteSheet != nil {
		sprite = g.spriteSheet.GlyphStatue
		if kind%2 == 1 && g.spriteSheet.DeadHanging != nil {
			name, sprite = "Remains", g.spriteSheet.DeadHanging
		}
	}
	return &entities.NPC{
		ID:            loreObjectPrefix + id,
		Name:          name,
		TileX:         x,
		TileY:         y,
		InterpX:       float64(x),
		InterpY:       float64(y),
		LeftFacing:    true,
		Sprite:        sprite,
		Interactable:  true,
		InteractRange: 1.6,
		HintText:      "[E] Read",
		OnInteract:    func() { g.readLore(id) },
	}
}

// readLore opens a lore entry in the reader where the player stands. The
// first reading unlocks the entry and saves the meta file; later readings only
// open the text.
func (g *Game) readLore(id string) {
	def := loreByID(id)
	if def == nil {
		return
	}
	isNew := g.Meta != nil && UnlockLore(g.Meta, id)
	if isNew {
		SaveMeta(g.Meta)
		g.rebuildLights() // the object's glow goes out once it is read
	}
	g.showLore(def, isNew)
}

// showLore opens the reader on an entry.
func (g *Game) showLore(def *LoreDef, isNew bool) {
	if g.LoreReader == nil {
		return
	}
	header := strings.ToUpper(string(def.Category))
	if isNew {
		header = "NEW ENTRY - " + header
	}
	g.LoreReader.Open(header, def.Title, def.Body)
}

// offerLore queues an entry that was just unlocked somewhere the reader cannot
// open at once (mid-dialogue, on a stair). It opens when the game is next free.
func (g *Game) offerLore(id string) {
	g.loreQueue = append(g.loreQueue, id)
}

// updateLoreQueue opens the next queued entry once no dialogue, event panel or
// floor change has the screen.
func (g *Game) updateLoreQueue() {
	if len(g.loreQueue) == 0 || g.LoreReader == nil || g.LoreReader.Active || g.worldPaused() {
		return
	}
	id := g.loreQueue[0]
	g.loreQueue = g.loreQueue[1:]
	if def := loreByID(id); def != nil {
		g.showLore(def, true)
	}
}
