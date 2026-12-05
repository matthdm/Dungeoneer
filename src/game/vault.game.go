package game

import (
	"dungeoneer/entities"
	"dungeoneer/fov"
	"dungeoneer/levels"
	"dungeoneer/tiles"
	"math/rand/v2"
	"strings"
)

// Vaults: a staircase in one of the floor's rooms leads down to a small level
// of its own, one to three rooms holding a better chest and either guardians
// or a piece of lore.
//
// The vault is a separate levels.Level, not a room on the floor's grid: it
// takes no space on the floor's map and has its own fog of war, monsters,
// loot and lights. Only one of the two levels is live at a time. Everything
// that belongs to the other one waits in Vault.away and is exchanged with the
// game's own fields by swapVaultSide when the player takes the stair. While
// the player is below, the floor above stands still.
//
// The vault's layout and the place of its stair depend only on the floor
// seed, so a resumed run rebuilds them the same. Its contents are rolled when
// the floor is entered, like the floor's other chests. The run is saved only
// on entering a floor, so a save never holds a player inside a vault.

const (
	stairsDownID = "stairs_down_vault" // "stairs" in the ID: drawn with the floor
	stairsUpID   = "stairs_up_vault"

	vaultLoreChance = 0.4 // share of vaults that hold lore, not guardians

	vaultW, vaultH = 30, 16 // size of the vault level, rock included
)

// stairLink joins the stair on the floor to the stair in the vault.
type stairLink struct {
	AX, AY int // on the floor
	BX, BY int // in the vault level
}

// levelSide is everything the game keeps for one level that must not carry
// over to another: the level, what stands on it, and what has been seen of it.
type levelSide struct {
	level       *levels.Level
	monsters    []*entities.Monster
	drops       []*entities.ItemDrop
	chests      []*entities.Chest
	npcs        []*entities.NPC
	projectiles []*entities.MonsterProjectile
	seen        [][]bool
	visibleTick [][]int
	walls       []fov.Line
	exit        *entities.ExitEntity
	boss        *entities.Boss
	bossRoom    *levels.Room
	eventRoom   *levels.Room
	activeEvent *EventDef
}

// Vault is the side level of the current floor.
type Vault struct {
	Level   *levels.Level
	Link    stairLink
	LoreID  string // lore entry found here; "" for a guarded vault
	Entered bool
	Inside  bool // the vault is the live level; the floor is in away

	away levelSide // the level the player is not on
}

// buildVault makes the floor's vault level and places the stair down to it.
// Call it after decorateFloor and before anything is spawned.
func (g *Game) buildVault(ctx FloorContext) {
	g.Vault = nil
	g.stairsArmed = true
	lvl := g.currentLevel
	if lvl == nil || len(lvl.Rooms) == 0 || g.spriteSheet == nil {
		return
	}
	floorRef, wallRef, ok := sampleFloorAndWall(lvl)
	if !ok {
		return
	}
	rng := rand.New(rand.NewPCG(uint64(ctx.GenParams.Seed), 0x7661756c74))

	// The stair down goes in a room other than the spawn room and the arena.
	ax, ay, found := 0, 0, false
	start := rng.IntN(len(lvl.Rooms))
	for n := 0; n < len(lvl.Rooms) && !found; n++ {
		room := &lvl.Rooms[(start+n)%len(lvl.Rooms)]
		if g.isBossRoom(room) {
			continue
		}
		if g.player != nil && room.Contains(g.player.TileX, g.player.TileY) {
			continue
		}
		ax, ay, found = g.nearestStandable(room, room.CenterX, room.CenterY)
	}
	if !found {
		return
	}

	vl := newVaultLevel(rng, lvl.TileSize, floorRef, wallRef)
	bx, by := vl.Rooms[0].X, vl.Rooms[0].Y
	lvl.Tile(ax, ay).AddSpriteByID(stairsDownID, g.spriteSheet.StairsDecending)
	vl.Tile(bx, by).AddSpriteByID(stairsUpID, g.spriteSheet.StairsAscending)

	v := &Vault{Level: vl, Link: stairLink{AX: ax, AY: ay, BX: bx, BY: by}}
	v.away.level = vl
	v.away.seen = make([][]bool, vl.H)
	v.away.visibleTick = make([][]int, vl.H)
	for y := range v.away.seen {
		v.away.seen[y] = make([]bool, vl.W)
		v.away.visibleTick[y] = make([]int, vl.W)
	}
	v.away.walls = fov.LevelToWalls(vl)
	g.Vault = v

	// One light in each room, in the corner away from the way in.
	if set, ok := biomeDecor[ctx.Biome]; ok {
		g.swapVaultSide()
		for i := range vl.Rooms {
			r := &vl.Rooms[i]
			if x, y, ok := g.lightSpot(r, r.X+r.W-1, r.Y+r.H-1, nil); ok {
				g.placeLight(x, y, set.Light)
			}
		}
		g.swapVaultSide()
	}
}

// sampleFloorAndWall returns the floor and wall sprites the level is built
// from, taken from its own tiles so a vault matches the biome.
func sampleFloorAndWall(lvl *levels.Level) (floor, wall tiles.SpriteRef, ok bool) {
	haveFloor, haveWall := false, false
	for y := 0; y < lvl.H && !(haveFloor && haveWall); y++ {
		for x := 0; x < lvl.W; x++ {
			t := lvl.Tiles[y][x]
			if t == nil || len(t.Sprites) != 1 || t.HasTag(tiles.TagDoor) {
				continue
			}
			id := strings.ToLower(t.Sprites[0].ID)
			if !haveFloor && t.IsWalkable && strings.HasSuffix(id, "_floor") {
				floor, haveFloor = t.Sprites[0], true
			}
			if !haveWall && !t.IsWalkable && strings.HasSuffix(id, "_wall") {
				wall, haveWall = t.Sprites[0], true
			}
		}
	}
	return floor, wall, haveFloor && haveWall
}

// newVaultLevel builds a vault: one to three rooms in a row joined by short
// passages, walled, in a level of their own. Rooms[0] is where the stair
// arrives; the last room is where the chest goes.
func newVaultLevel(rng *rand.Rand, tileSize int, floor, wall tiles.SpriteRef) *levels.Level {
	lvl := levels.NewEmptyLevel(vaultW, vaultH)
	lvl.TileSize = tileSize

	// Room sizes, first to last. The widths and the two-tile passages between
	// them always fit inside vaultW with a wall to spare.
	var sizes [][2]int
	switch rng.IntN(3) {
	case 0:
		sizes = [][2]int{{8 + rng.IntN(3), 6 + rng.IntN(2)}}
	case 1:
		sizes = [][2]int{{4 + rng.IntN(2), 4 + rng.IntN(2)}, {7 + rng.IntN(3), 6 + rng.IntN(2)}}
	default:
		sizes = [][2]int{{4 + rng.IntN(2), 4 + rng.IntN(2)}, {7 + rng.IntN(2), 6 + rng.IntN(2)}, {4 + rng.IntN(2), 4}}
	}

	open := func(x, y int) {
		t := lvl.Tiles[y][x]
		if !t.IsWalkable {
			t.AddSpriteByID(floor.ID, floor.Image)
			t.IsWalkable = true
		}
	}
	const passage = 3 // tiles between two rooms
	x, midY := 2, vaultH/2
	for i, sz := range sizes {
		w, h := sz[0], sz[1]
		top := midY - h/2
		for yy := top; yy < top+h; yy++ {
			for xx := x; xx < x+w; xx++ {
				open(xx, yy)
			}
		}
		lvl.Rooms = append(lvl.Rooms, levels.Room{
			X: x, Y: top, W: w, H: h, CenterX: x + w/2, CenterY: top + h/2,
			Size: levels.RoomSmall, Index: i,
		})
		x += w
		if i < len(sizes)-1 {
			for xx := x; xx < x+passage; xx++ {
				open(xx, midY-1)
				open(xx, midY)
			}
			x += passage
		}
	}

	// Wall every rock tile that touches open floor.
	for y := 0; y < lvl.H; y++ {
		for xx := 0; xx < lvl.W; xx++ {
			if lvl.Tiles[y][xx].IsWalkable {
				continue
			}
		ring:
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if lvl.IsWalkable(xx+dx, y+dy) {
						lvl.Tiles[y][xx].AddSpriteByID(wall.ID, wall.Image)
						break ring
					}
				}
			}
		}
	}
	return lvl
}

// swapVaultSide makes the other level the live one: the floor if the player
// is in the vault, the vault if they are on the floor. It exchanges every
// per-level field with Vault.away and drops what cannot cross (spells in
// flight, the current target). It does not move the player.
func (g *Game) swapVaultSide() {
	v := g.Vault
	if v == nil {
		return
	}
	// Projectiles in flight land now, on the level they were cast on.
	g.resolvePendingHits(true)
	a := &v.away
	g.currentLevel, a.level = a.level, g.currentLevel
	g.Monsters, a.monsters = a.monsters, g.Monsters
	g.ItemDrops, a.drops = a.drops, g.ItemDrops
	g.Chests, a.chests = a.chests, g.Chests
	g.NPCs, a.npcs = a.npcs, g.NPCs
	g.MonsterProjectiles, a.projectiles = a.projectiles, g.MonsterProjectiles
	g.SeenTiles, a.seen = a.seen, g.SeenTiles
	g.visibleTick, a.visibleTick = a.visibleTick, g.visibleTick
	g.RaycastWalls, a.walls = a.walls, g.RaycastWalls
	g.ExitEntity, a.exit = a.exit, g.ExitEntity
	g.CurrentBoss, a.boss = a.boss, g.CurrentBoss
	g.BossRoom, a.bossRoom = a.bossRoom, g.BossRoom
	g.EventRoom, a.eventRoom = a.eventRoom, g.EventRoom
	g.ActiveEvent, a.activeEvent = a.activeEvent, g.ActiveEvent
	v.Inside = !v.Inside

	g.ActiveSpells = nil
	g.groundMarks = nil
	g.synergyPopups = nil
	g.ActiveSpray = nil
	g.HitMarkers, g.DamageNumbers, g.HealNumbers = nil, nil, nil
	g.TargetedMonster = nil
	g.IsAutoAttacking = false
	g.cachedRays = nil
	fov.InvalidateCache()
}

// populateVault fills the vault: a gold chest in its last room, and guardians
// in its largest room or a lore find. Call it after the floor's own chests
// and monsters are placed.
func (g *Game) populateVault(ctx FloorContext) {
	v := g.Vault
	if v == nil {
		return
	}
	g.swapVaultSide()
	defer g.swapVaultSide()

	rooms := v.Level.Rooms
	last := &rooms[len(rooms)-1]
	hall := &rooms[0]
	for i := range rooms {
		if rooms[i].W*rooms[i].H > hall.W*hall.H {
			hall = &rooms[i]
		}
	}
	occupied := map[[2]int]bool{{v.Link.BX, v.Link.BY}: true}
	if cx, cy := findWalkableInRoom(v.Level, last, occupied); cx >= 0 {
		occupied[[2]int{cx, cy}] = true
		g.Chests = append(g.Chests, &entities.Chest{
			TileX: cx, TileY: cy, Variant: entities.ChestGold, Sprite: g.spriteSheet.GrandChest,
		})
	}

	if id := g.pickLockedLore(); id != "" && rand.Float64() < vaultLoreChance {
		v.LoreID = id
		return
	}
	if ctx.BiomeConfig == nil {
		return
	}
	// Keep the tiles beside the stair clear so the player is not struck on arrival.
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			occupied[[2]int{v.Link.BX + dx, v.Link.BY + dy}] = true
		}
	}
	guard := EncounterTemplate{ID: "vault_guard", Enemies: []EnemySlot{
		{Role: "melee", Position: "room_scattered", Behavior: "ambush", Count: 2},
	}}
	if ctx.FloorNumber >= 3 {
		guard.Enemies = []EnemySlot{
			{Role: "elite", Position: "room_scattered", Behavior: "ambush", Count: 1},
			{Role: "ranged", Position: "room_scattered", Count: 1},
		}
	}
	g.Monsters = append(g.Monsters, g.spawnTemplateInRoom(&guard, hall, ctx, occupied)...)
}

// pickLockedLore returns a random lore entry the player has not found yet.
func (g *Game) pickLockedLore() string {
	if g.Meta == nil || len(LoreRegistry) == 0 {
		return ""
	}
	start := rand.IntN(len(LoreRegistry))
	for n := range LoreRegistry {
		def := LoreRegistry[(start+n)%len(LoreRegistry)]
		if !IsLoreUnlocked(g.Meta, def.ID) {
			return def.ID
		}
	}
	return ""
}

// updateStairs moves the player between the floor and its vault when they
// step on a stair. After a trip the stairs stay inert until the player has
// stepped off, so arriving on the far stair does not send them straight back.
func (g *Game) updateStairs() {
	v := g.Vault
	if v == nil || g.player == nil || g.player.IsDead {
		return
	}
	sx, sy := v.Link.AX, v.Link.AY
	if v.Inside {
		sx, sy = v.Link.BX, v.Link.BY
	}
	if g.player.TileX != sx || g.player.TileY != sy {
		g.stairsArmed = true
		return
	}
	if !g.stairsArmed || (g.Transition != nil && g.Transition.Active()) {
		return
	}
	g.stairsArmed = false
	if g.Transition != nil {
		g.Transition.Start(g.takeStairs)
	} else {
		g.takeStairs()
	}
}

// takeStairs carries the player to the other level and puts them on its stair.
func (g *Game) takeStairs() {
	v := g.Vault
	if v == nil {
		return
	}
	g.swapVaultSide()
	tx, ty := v.Link.AX, v.Link.AY
	if v.Inside {
		tx, ty = v.Link.BX, v.Link.BY
	}
	p := g.player
	p.TileX, p.TileY = tx, ty
	p.MoveController.InterpX, p.MoveController.InterpY = float64(tx), float64(ty)
	p.MoveController.Path = nil
	p.MoveController.Stop()
	p.CollisionBox.X, p.CollisionBox.Y = float64(tx), float64(ty)
	isoX, isoY := g.cartesianToIso(float64(tx), float64(ty))
	g.camX, g.camY = isoX, -isoY
	g.stairsArmed = false

	if !v.Inside {
		g.ShowHint("You climb back to the floor above")
		return
	}
	if v.Entered {
		g.ShowHint("The vault")
		return
	}
	v.Entered = true
	if v.LoreID == "" {
		g.ShowHint("A hidden vault. Something guards it.")
		return
	}
	g.ShowHint("A hidden vault. Old words are cut into the wall.")
	if g.Meta != nil && UnlockLore(g.Meta, v.LoreID) {
		title := v.LoreID
		for _, def := range LoreRegistry {
			if def.ID == v.LoreID {
				title = def.Title
				break
			}
		}
		g.pendingToasts = append(g.pendingToasts, "Lore found: "+title)
		g.offerLore(v.LoreID)
		SaveMeta(g.Meta)
	}
}
