package game

import (
	"time"
	"dungeoneer/coords"
	gaudio "dungeoneer/audio"
	"dungeoneer/constants"
	"dungeoneer/controls"
	"dungeoneer/dialogue"
	"dungeoneer/entities"
	"dungeoneer/fov"
	"dungeoneer/hud"
	"dungeoneer/inventory"
	"dungeoneer/items"
	"dungeoneer/leveleditor"
	"dungeoneer/levels"
	"dungeoneer/menumanager"
	"dungeoneer/progression"
	"dungeoneer/spells"
	"dungeoneer/sprites"
	"dungeoneer/tiles"
	"dungeoneer/ui"
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	w, h           int
	currentWorld   *levels.LayeredLevel
	currentLevel   *levels.Level
	State          GameState
	Menu           *ui.MainMenu
	PauseMenu      *ui.PauseMenu
	LoadLevelMenu  *ui.LoadLevelMenu
	LoadPlayerMenu *ui.LoadPlayerMenu
	SaveLevelMenu  *ui.SaveLevelMenu
	SavePrompt     *ui.TextInputMenu
	GenerateMenu   *ui.GenerateLevelMenu
	ProcGenMenu    *ui.ProcGenMenu
	LinkPrompt     *ui.LayerPrompt
	isPaused       bool

	camX, camY           float64
	minCamScale          float64
	camScale, camScaleTo float64
	mousePanX, mousePanY int
	DeltaTime            float64

	offscreen              *ebiten.Image
	hoverTileX, hoverTileY int
	hoverPathKey           [4]int // player tile + hover tile the path preview was built for
	hoverPathAge           int    // ticks since the path preview was last rebuilt
	spriteSheet            *sprites.SpriteSheet
	highlightImage         *ebiten.Image
	editor                 *leveleditor.Editor
	player                 *entities.Player
	Monsters               []*entities.Monster
	ItemDrops              []*entities.ItemDrop
	HitMarkers             []entities.HitMarker
	DamageNumbers          []entities.DamageNumber
	HealNumbers            []entities.DamageNumber
	ExitEntity             *entities.ExitEntity

	// Run loop
	RunState   *RunState
	Meta       *MetaSave
	IsInHub    bool
	hubPortalX int
	hubPortalY int

	DevMenu         *ui.DevMenu
	DevTools        *ui.DevOverlay
	HUD             *hud.HUD
	ShowHUD         bool
	HeroPanel       *ui.HeroPanel
	InventoryScreen *ui.InventoryScreen
	ControlsMenu    *ui.ControlsMenu

	Controls *controls.Controls

	ActiveSpells      []spells.Spell
	hubSpots          map[string][2]int // where hub people stand; nil on the hand-built hub (camp.game.go)
	pendingHits       []pendingHit // projectile damage in flight (pending_hits.go)
	synergyPopups     []synergyPopup // detonation names floating over enemies (synergy.game.go)
	VoidboundAura     *spells.VoidboundAura // lazily created in drawVoidboundAura; nil until first drawn
	ActiveSpray       *spells.ArcaneSpray // currently channeled spray (nil if none)
	sprayManaDrainAcc float64
	fireballSprites   [][]*ebiten.Image

	SpellDebug      bool
	GodMode         bool // infinite HP
	InfMana         bool // infinite mana
	ShowCombatDebug bool // combat state overlay (dev menu)
	ShowDebugText   bool // FPS / camera readout in the top-left corner (dev menu)

	RaycastWalls             []fov.Line
	ShowRays                 bool
	ShowWalls                bool
	lastPlayerX, lastPlayerY float64
	cachedRays               []fov.Line
	FullBright               bool
	ShowThroatValid          bool
	ShowThroatInvalid        bool
	ShowRegionDebug          bool
	ShowDoorDebug            bool
	ShowHitboxes             bool
	ShowInteractionRadii     bool

	// Visibility tracking
	// visibleTick[y][x] stores the gameTick when a tile was last hit by a ray.
	// isTileVisible compares against (gameTick - fovDecayFrames) so edge tiles
	// stay lit for a few frames after the ray set shifts, eliminating the
	// clear-then-rebuild flicker from sub-tile origin movement.
	visibleTick [][]int
	gameTick    int
	SeenTiles   [][]bool // true if ever seen
	camSmooth   float64

	// cooldown timer to prevent immediate re-triggering of stair links
	layerSwitchCooldown float64

	hintTimer int
	hint      string
	hintX     int
	hintY     int

	lastPlayerTileX int
	lastPlayerTileY int

	// Phase 2
	MonsterProjectiles []*entities.MonsterProjectile
	SpriteMap          map[string]*ebiten.Image
	FloorCtx           *FloorContext // current floor context for loot/biome access
	CurrentBoss        *entities.Boss
	BossBar            *hud.BossHealthBar
	BossRoom           *levels.Room // arena room on boss floor

	// Vault is the current floor's stair-linked side room (vault.game.go); nil
	// when the floor has none.
	Vault       *Vault
	stairsArmed bool

	// Dynamic lighting (lighting.game.go).
	lights     []floorLight
	lightBuf   []float32     // light props' colour per tile this frame, 3 per tile
	glowBuf     []spells.Glow // this frame's spell lights (reused)
	groundMarks []groundMark  // fading scorches left by spells on the live level
	hitStop        int     // updates the world still has to hold (melee.game.go)
	dashStrikeT    float64 // seconds a swing is still a dash strike
	dashStrikeUsed bool    // this dash's strike has been thrown
	autoSwingHit   int     // which sweep the engine's next automatic swing is drawn as
	ghosts        []ghost // the player's afterimages (dash, blink)
	dashGhostTick int
	lightLevel *levels.Level // level the lights were built for

	// Depth pass (depth.game.go).
	depthLevel  *levels.Level // level depthMask was built for
	depthMask   []uint8       // per tile: where walls meet floor, props, tall walls
	shadowVerts []ebiten.Vertex
	shadowIdx   []uint16

	// Event system (event_room.go)
	ActiveEvent *EventDef    // set when player enters an event room; nil = no active event
	EventRoom   *levels.Room // the event-tagged room for this floor; nil = none

	// Phase 3
	NPCs          []*entities.NPC
	DialoguePanel *ui.DialoguePanel

	// Phase 4G+ UI
	LoreLibrary     *ui.LoreLibrary
	LoreReader      *ui.LoreReader
	loreQueue       []string // entries unlocked while the reader could not open
	ArtifactLibrary *ui.ArtifactLibrary
	ArtifactLoadout *ui.ArtifactLoadout
	ActiveToast     *ui.Toast
	pendingToasts   []string

	// Phase 8B: hub shop and upgrade station
	Shop           *ui.Shop
	UpgradeStation *ui.UpgradeStation

	// Phase 7A: echo system
	EchoRecorder *EchoRecorder
	EchoShrine   *ui.EchoShrine

	// Phase 7B: living dungeon AI
	BehaviorTracker  *BehaviorTracker
	CurrentMoodDelta GenParamsDelta

	// Phase 9C: audio engine
	Audio *gaudio.Engine

	// Phase 4F
	Chests []*entities.Chest

	// Phase 9A: transitions & screen shake
	Transition   *Transition
	ScreenShake  *ScreenShake

	// Phase 9B: particle system
	Particles *ParticlePool
	shakeOffsetX float64
	shakeOffsetY float64
	// Camera pan (boss intro)
	camPanActive  bool
	camPanTargetX float64
	camPanTargetY float64
	camPanTimer   float64
	camPanHold    float64 // countdown after pan completes before combat starts
	camRecenter   bool    // glide the camera back to the player (set when the boss intro ends)

	// Boss floor announcement overlay: counts down from 240 when a boss floor is entered.
	bossFloorAnnouncement int

	// noSaveTimer counts down while displaying the "No saved game found" message.
	noSaveTimer int

	// Options menu
	Options       *OptionsData
	previousState GameState

	TestLevel      string
	ScreenshotFile string

	// New combat engine fields (Phase combat redesign)
	CombatAdapt     CombatAdapter    // active adapter (legacy or new); never nil after NewGame
	TargetedMonster *entities.Monster // nil = no target
	KillStreak      int
	AutoAttackTimer float64
	IsAutoAttacking bool

	// Auto is the developer playtest bot (autoplay.go); nil in normal play.
	Auto *AutoPlay
}

const (
	interactionAnchorOffset = 0.65
	hubPortalInteractRadius = 1.75
)

// editorLayerChanged updates the game when the level editor switches layers.
func (g *Game) editorLayerChanged(l *levels.Level) {
	if l == nil || g.currentWorld == nil {
		return
	}

	idx := g.currentWorld.ActiveIndex
	entry := levels.Point{}
	if g.player != nil {
		entry = levels.Point{X: g.player.TileX, Y: g.player.TileY}
	}
	g.switchLayer(idx, entry)
}

type GameState int

const (
	StateMainMenu GameState = iota
	StatePlaying
	StateGameOver
	StateDeathScreen
	StateVictoryScreen
	StateLoadGame
	StateOptions
)

func NewGame(testLevel, screenshotFile string) (*Game, error) {
	ss, err := sprites.LoadSpriteSheet(constants.DefaultTileSize)
	if err != nil {
		return nil, fmt.Errorf("failed to load sprite sheet: %s", err)
	}



	fbSprites, err := spells.LoadFireballSprites()
	if err != nil {
		return nil, err
	}
	l := levels.CreateNewBlankLevel(64, 64, 64, ss)
	world := levels.NewLayeredLevel(l)

	//This is needed for save/loading levels
	leveleditor.RegisterSprites(ss)
	// Load wall sprite sheets for all available flavors
	for _, fl := range sprites.WallFlavors {
		if wss, err := sprites.LoadWallSpriteSheet(fl); err == nil {
			leveleditor.RegisterWallSprites(wss)
		}
	}

	if err := items.LoadDefaultItems(); err != nil {
		return nil, err
	}

	// Load dialogue trees from JSON files (non-fatal if directory missing).
	_ = dialogue.LoadAll("dialogues")

	// Load lore registry (non-fatal if file missing).
	if _, err := LoadLoreRegistry("data/lore.json"); err != nil {
		fmt.Printf("lore: could not load data/lore.json: %v\n", err)
	}
	if err := LoadBiomeFlavor("data/biome_flavor.json"); err != nil {
		fmt.Printf("biome_flavor: could not load: %v\n", err)
	}
	if err := LoadEnemyFlavor("data/enemy_flavor.json"); err != nil {
		fmt.Printf("enemy_flavor: could not load: %v\n", err)
	}
	if err := items.LoadItemFlavor("data/items_flavor.json"); err != nil {
		fmt.Printf("items_flavor: could not load: %v\n", err)
	}
	if err := LoadEventDefs("data/events.json"); err != nil {
		fmt.Printf("events: could not load: %v\n", err)
	}

	g := &Game{
		TestLevel:       testLevel,
		ScreenshotFile:  screenshotFile,
		currentWorld:    world,
		currentLevel:    l,
		isPaused:        false,
		camScale:        1.5,
		camScaleTo:      1.5,
		minCamScale:     0.12,
		mousePanX:       math.MinInt32,
		mousePanY:       math.MinInt32,
		spriteSheet:     ss,
		highlightImage:  ss.Cursor,
		editor:          leveleditor.NewLayeredEditor(world, 640, 480),
		FullBright:      true,
		player:          entities.NewPlayer(ss),
		Monsters:        []*entities.Monster{},
		NPCs:            []*entities.NPC{},
		Chests:          []*entities.Chest{},
		fireballSprites: fbSprites,
		ActiveSpells:    []spells.Spell{},
		RaycastWalls:    fov.LevelToWalls(l),
		State:           StateMainMenu,
		DeltaTime:       1.0 / 60.0,
		camSmooth:       0.1,
		Controls:        controls.New(),
	}
	g.Options = LoadOptions()
	g.Options.Apply()
	// Load saved control bindings if they exist
	if err := g.Controls.LoadBindings(); err == nil {
		fmt.Println("Loaded saved control bindings")
	}
	g.DevMenu = ui.NewDevMenu(640, 480, g.player, g.ShowHint)
	g.DevTools = ui.NewDevOverlay(640, 480, g.buildDevEntries())
	g.ControlsMenu = ui.NewControlsMenu(640, 480, g.Controls, func() {})
	g.editor.OnLayerChange = g.editorLayerChanged
	g.editor.OnStairPlaced = g.stairPlaced
	g.SpriteMap = BuildSpriteMap(ss)
	g.spawnEntitiesFromLevel()
	g.lastPlayerTileX, g.lastPlayerTileY = g.player.TileX, g.player.TileY
	mm, err := ui.NewMainMenu()
	if err != nil {
		return nil, fmt.Errorf("failed create new main menu: %s", err)
	}
	// Main Menu
	g.Menu = mm
	// Load Level Menu
	customLevels := map[string]func() *levels.Level{
		"[Designer] The Forgotten Sanctuary": func() *levels.Level {
			return levels.GenerateForgottenSanctuary(32, 32, g.spriteSheet, 42)
		},
	}
	g.LoadLevelMenu = ui.NewLoadLevelMenu(g.w, g.h, customLevels,
		func(loaded *levels.Level) {
			newWorld := levels.NewLayeredLevel(loaded)
			g.currentWorld = newWorld
			g.currentLevel = loaded
			g.editor = leveleditor.NewLayeredEditor(newWorld, g.w, g.h)
			g.editor.OnLayerChange = g.editorLayerChanged
			g.editor.OnStairPlaced = g.stairPlaced
			g.UpdateSeenTiles(*loaded)
			g.spawnEntitiesFromLevel()
		},
		func() {
			menumanager.Manager().CloseActiveMenu()
		},
	)
	g.LoadPlayerMenu = ui.NewLoadPlayerMenu(g.w, g.h,
		func(ply *entities.Player) {
			g.setPlayer(ply)
		},
		func() {
			menumanager.Manager().CloseActiveMenu()
		},
	)
	defaultParams := levels.GenParams{
		Seed:           1,
		Width:          64,
		Height:         64,
		RoomCountMin:   9,
		RoomCountMax:   14,
		RoomWMin:       8,
		RoomWMax:       14,
		RoomHMin:       8,
		RoomHMax:       14,
		CorridorWidth:  1,
		DashLaneMinLen: 7,
		GrappleRange:   10,
		Extras:         2,
		CoverageTarget: 0.42,
		FillerRoomsMax: 5,
		DoorLockChance: 0.35,
	}
	g.ProcGenMenu = ui.NewProcGenMenu(g.w, g.h, defaultParams, func(p levels.GenParams) {
		lvl := levels.Generate64x64(p)
		newWorld := levels.NewLayeredLevel(lvl)
		g.currentWorld = newWorld
		g.currentLevel = lvl
		g.editor = leveleditor.NewLayeredEditor(newWorld, g.w, g.h)
		g.editor.OnLayerChange = g.editorLayerChanged
		g.editor.OnStairPlaced = g.stairPlaced
		g.UpdateSeenTiles(*lvl)
		menumanager.Manager().CloseActiveMenu()
	}, func() {
		menumanager.Manager().Open(g.GenerateMenu)
	})
	g.GenerateMenu = ui.NewGenerateLevelMenu(g.w, g.h,
		func() {
			newLevel := levels.CreateNewBlankLevel(64, 64, g.currentLevel.TileSize, ss)
			newWorld := levels.NewLayeredLevel(newLevel)
			g.currentWorld = newWorld
			g.currentLevel = newLevel
			g.editor = leveleditor.NewLayeredEditor(newWorld, g.w, g.h)
			g.editor.OnLayerChange = g.editorLayerChanged
			g.editor.OnStairPlaced = g.stairPlaced
			g.UpdateSeenTiles(*newLevel)
			menumanager.Manager().CloseActiveMenu()
		},
		func() { menumanager.Manager().Open(g.ProcGenMenu) },
		func() { menumanager.Manager().CloseActiveMenu() },
	)
	// Pause Menu — use 640x480 as the initial size; Layout() will resize correctly
	// on the first tick. We must not use l.W/l.H here (those are tile counts, not pixels).
	pm := ui.NewPauseMenu(640, 480, g.Controls, ui.PauseMenuCallbacks{
		OnResume:     func() { g.resumeGame() },
		OnExit:       func() { quitGame(0) },
		OnOptions:    func() { g.openOptions() },
		OnLoadLevel:  func() { menumanager.Manager().Open(g.LoadLevelMenu) },
		OnLoadPlayer: func() { menumanager.Manager().Open(g.LoadPlayerMenu) },
		OnGenerate:   func() { menumanager.Manager().Open(g.GenerateMenu) },
		OnSavePlayer: func() {
			menuRect := image.Rect(g.w/2-200, g.h/2-100, g.w/2+200, g.h/2+100)
			g.SavePrompt = ui.NewTextInputMenu(
				menuRect,
				"Save Player",
				"Enter filename (with .json):",
				func(filename string) {
					path := "players/" + filename
					err := entities.SavePlayerToFile(g.player, path)
					if err != nil {
						fmt.Println("Error saving player:", err)
					} else {
						fmt.Println("Saved player to:", path)
						menumanager.Manager().CloseActiveMenu()
					}
				},
				func() {
					fmt.Println("Canceled saving player.")
					menumanager.Manager().CloseActiveMenu()
				},
			)
			menumanager.Manager().Open(g.SavePrompt)
		},
		OnSaveLevel: func() {
			menuRect := image.Rect(g.w/2-200, g.h/2-100, g.w/2+200, g.h/2+100)
			g.SavePrompt = ui.NewTextInputMenu(
				menuRect,
				"Save Level",
				"Enter filename (with .json):",
				func(filename string) {
					path := "levels/" + filename
					err := leveleditor.SaveLevelToFile(g.currentLevel, path)
					if err != nil {
						fmt.Println("Error saving level:", err)
					} else {
						fmt.Println("Saved to:", path)
						menumanager.Manager().CloseActiveMenu()
					}
				},
				func() {
					fmt.Println("Canceled saving.")
					menumanager.Manager().CloseActiveMenu()
				},
			)
			menumanager.Manager().Open(g.SavePrompt)
		},
	})
	g.PauseMenu = pm
	menumanager.Init(pm)

	g.visibleTick = make([][]int, g.currentLevel.H)
	g.SeenTiles = make([][]bool, g.currentLevel.H)
	for y := range g.visibleTick {
		g.visibleTick[y] = make([]int, g.currentLevel.W)
		g.SeenTiles[y] = make([]bool, g.currentLevel.W)
	}

	// Load meta progression
	g.Meta = LoadMeta()

	g.editor.Active = true // or toggle with key

	g.HUD = hud.New()
	g.ShowHUD = true
	panelRect := image.Rect(g.w/2-150, g.h/2-185, g.w/2+150, g.h/2+185)
	g.HeroPanel = ui.NewHeroPanel(panelRect, g.player)
	g.InventoryScreen = ui.NewInventoryScreen()
	g.LoreLibrary = ui.NewLoreLibrary(640, 480)
	g.LoreReader = ui.NewLoreReader(640, 480)
	g.ArtifactLibrary = ui.NewArtifactLibrary(640, 480)
	g.ArtifactLoadout = ui.NewArtifactLoadout(640, 480)
	g.Shop = ui.NewShop(640, 480)
	g.UpgradeStation = ui.NewUpgradeStation(640, 480)
	g.EchoShrine = ui.NewEchoShrine(640, 480)
	g.EchoRecorder = &EchoRecorder{}
	g.BehaviorTracker = &BehaviorTracker{}
	g.Transition = NewTransition(640, 480) // resized on first Layout call
	g.ScreenShake = &ScreenShake{}
	g.Particles = NewParticlePool()
	g.Audio = gaudio.NewEngine() // nil if audio context unavailable; all methods nil-safe

	// Wire combat adapter (legacy or new engine) via dev_settings.json.
	devSettings := LoadDevSettings()
	if devSettings.UseLegacyCombat {
		g.CombatAdapt = &LegacyCombatAdapter{}
	} else {
		g.CombatAdapt = &NewCombatAdapter{}
	}

	// Wire spell impact callback so particles emit on hits without a circular import.
	spells.OnSpellImpact = func(wx, wy float64, spellType string) {
		if g.Particles == nil || g.currentLevel == nil {
			return
		}
		// wx/wy is a world ground point (a struck body or an impact tile).
		sx, sy := g.bodyToWindow(wx, wy)
		r, gf, b := SpellParticleColor(spellType)
		g.Particles.Emit(sx, sy, 8, r, gf, b)
	}

	ui.OnTypewriterTick = func() {
		if g.Audio != nil {
			g.Audio.PlaySFX(gaudio.SFXTypewriter)
		}
	}

	if g.TestLevel == "forgotten_sanctuary" {
		l := levels.GenerateForgottenSanctuary(32, 32, g.spriteSheet, 42)
		newWorld := levels.NewLayeredLevel(l)
		g.currentWorld = newWorld
		g.currentLevel = l
		g.State = StatePlaying
		
		g.player.TileX, g.player.TileY = 16, 16
		g.player.MoveController.TargetX, g.player.MoveController.TargetY = 16.5, 16.5
		g.player.MoveController.InterpX, g.player.MoveController.InterpY = 16.5, 16.5
		isoX, isoY := g.cartesianToIso(16.5, 16.5)
		g.camX, g.camY = isoX, -isoY
		g.camScale, g.camScaleTo = 0.75, 0.75
		g.UpdateSeenTiles(*l)
		g.spawnEntitiesFromLevel()
		menumanager.Manager().CloseActiveMenu()
	}

	return g, nil
}

// setPlayer replaces the active player and rebinds UI components that hold player pointers.
func (g *Game) setPlayer(p *entities.Player) {
	g.player = p
	if p == nil {
		return
	}
	if g.HeroPanel != nil {
		g.HeroPanel.SetPlayer(p)
	}
	if g.DevMenu != nil {
		g.DevMenu.SetPlayer(p)
	}
	g.lastPlayerTileX, g.lastPlayerTileY = p.TileX, p.TileY
	g.cachedRays = nil
	if g.HUD != nil {
		g.syncHUDSpellSlots()
	}
}

// ShowHint displays a temporary on-screen message.
func (g *Game) ShowHint(msg string) {
	g.hint = msg
	g.hintTimer = 60
	g.hintX = g.w/2 - 50
	g.hintY = g.h - 20
}

func (g *Game) interactionCenterForTile(tx, ty int) (float64, float64) {
	return float64(tx) + interactionAnchorOffset, float64(ty) + interactionAnchorOffset
}

// ShowHintAt displays a temporary on-screen message at a screen position.
func (g *Game) ShowHintAt(msg string, x, y int) {
	g.hint = msg
	g.hintTimer = 60
	g.hintX = x
	g.hintY = y
}

// openLoreLibrary assembles entries from LoreRegistry + MetaSave and opens the UI.
func (g *Game) openLoreLibrary() {
	if g.LoreLibrary == nil || g.Meta == nil {
		return
	}
	entries := make([]ui.LoreEntry, len(LoreRegistry))
	for i, def := range LoreRegistry {
		entries[i] = ui.LoreEntry{
			ID:       def.ID,
			Title:    def.Title,
			Category: string(def.Category),
			Body:     def.Body,
			Unlocked: IsLoreUnlocked(g.Meta, def.ID),
		}
	}
	g.LoreLibrary.Open(entries)
}

// AddItemToPlayer tries to add an item to the player's inventory.
// If the inventory is full, a hint is shown.
func (g *Game) AddItemToPlayer(it *items.Item) bool {
	if g.player == nil {
		return false
	}
	if g.player.Inventory.AddItem(it) {
		if it.FlavorLine != "" {
			g.pendingToasts = append(g.pendingToasts, it.FlavorLine)
		}
		g.discoverArtifact(it)
		g.autoEquipArtifact(it)
		return true
	}
	g.ShowHint("Inventory full")
	return false
}

// discoverArtifact adds a picked-up artifact to the permanent collection, so it
// can be chosen on the loadout screen in every later run. Finding artifacts in
// the dungeon is the only way the collection grows.
func (g *Game) discoverArtifact(it *items.Item) {
	if g.Meta == nil || it == nil || it.ItemTemplate == nil || !it.IsArtifact {
		return
	}
	if !g.Meta.UnlockArtifact(it.ID) {
		return
	}
	SaveMeta(g.Meta)
	g.pendingToasts = append(g.pendingToasts, "Artifact discovered: "+it.Name+" - added to your library")
	if g.Audio != nil {
		g.Audio.PlaySFX(gaudio.SFXPurchase)
	}
}

// spawnItemDrop places an item into the world at the given tile.
func (g *Game) spawnItemDrop(it *items.Item, x, y int) {
	if it == nil {
		return
	}
	drop := &entities.ItemDrop{TileX: x, TileY: y, Item: *it, BornTick: g.gameTick}
	g.ItemDrops = append(g.ItemDrops, drop)
	if g.currentLevel != nil {
		g.currentLevel.AddEntity(levels.PlacedEntity{
			X: x, Y: y, Type: "ItemDrop", SpriteID: it.ID,
		})
	}
}

// pickupItemsAt transfers any item drops at the given tile into the player's inventory.
func (g *Game) pickupItemsAt(x, y int) {
	if g.player == nil || g.player.Inventory == nil {
		return
	}
	for i := len(g.ItemDrops) - 1; i >= 0; i-- {
		d := g.ItemDrops[i]
		if d.TileX != x || d.TileY != y {
			continue
		}
		it := d.Item
		if g.AddItemToPlayer(&it) {
			g.ItemDrops = append(g.ItemDrops[:i], g.ItemDrops[i+1:]...)
			if g.currentLevel != nil {
				g.currentLevel.RemoveEntityAt(x, y, "ItemDrop", d.Item.ID)
			}
			// Emit pickup sparkle particles at the item's screen position.
			if g.Particles != nil {
				c := coords.TileCenter(x, y)
				sx, sy := g.groundToScreen(c.X, c.Y, g.camScale, float64(g.w/2), float64(g.h/2))
				g.Particles.Emit(sx, sy, 6, 1.0, 1.0, 0.8)
			}
		}
	}
}

// lootRadius is how close (tiles) the player must be to a drop to collect it.
// A ranged build kills from eight tiles away; having to stand on the exact
// tile of every corpse made loot a chore and easy to miss.
const lootRadius = 1.6

// pickupItemsNear collects loot within lootRadius that the player can see.
// Items the player dropped on purpose are left alone (see ItemDrop.Dropped).
func (g *Game) pickupItemsNear() {
	if g.player == nil || g.player.Inventory == nil || len(g.ItemDrops) == 0 {
		return
	}
	px, py := g.player.BodyX(), g.player.BodyY()
	for i := len(g.ItemDrops) - 1; i >= 0; i-- {
		d := g.ItemDrops[i]
		if d.Dropped {
			continue
		}
		dx, dy := float64(d.TileX)+0.5-px, float64(d.TileY)+0.5-py
		if dx*dx+dy*dy > lootRadius*lootRadius {
			continue
		}
		if !g.hasLineOfSight(g.player.TileX, g.player.TileY, d.TileX, d.TileY) {
			continue
		}
		if _, _, free := inventory.FirstEmpty(g.player.Inventory); !free && !d.Item.Stackable {
			continue // bag is full: leave it lying there without nagging every tick
		}
		g.pickupItemsAt(d.TileX, d.TileY)
		return // the slice changed; take the rest next tick
	}
}

// autoEquipArtifact puts a newly found artifact straight into a free
// equipment slot during a run, so finding one changes the build at once: its
// skill appears on the bar, or its passive starts working. With no free slot
// it stays in the bag for the player to swap in by hand.
func (g *Game) autoEquipArtifact(it *items.Item) {
	p := g.player
	if p == nil || it == nil || it.ItemTemplate == nil || !it.IsArtifact {
		return
	}
	if g.RunState == nil || !g.RunState.Active {
		return
	}
	for _, worn := range p.Equipment {
		if worn != nil && worn.ID == it.ID {
			return
		}
	}
	if it.GrantsAbility != "" && p.HasAbility(it.GrantsAbility) {
		return
	}
	for _, slot := range entities.EquipmentSlotOrder {
		if p.Equipment[slot] != nil {
			continue
		}
		if !p.RemoveItemByID(it.ID) {
			return
		}
		p.Equipment[slot] = items.NewItem(it.ID)
		p.RefreshAbilities()
		if g.Meta != nil && g.Meta.Upgrades["innate_dash"] > 0 {
			p.Abilities["dash"] = true
		}
		p.RecalculateStats()
		g.pendingToasts = append(g.pendingToasts, "Equipped "+it.Name)
		return
	}
	g.pendingToasts = append(g.pendingToasts, it.Name+" is in your bag - no free slot (Tab)")
}

// cartesianToIso returns the blit origin (top-left) of a tile-sized sprite cell
// anchored at (x, y). It is for drawing sprites and for camera maths only. To
// find where a world point is on screen use groundToScreen / bodyToScreen
// (worldspace.go) — never this plus a constant.
func (g *Game) cartesianToIso(x, y float64) (float64, float64) {
	tileSize := g.currentLevel.TileSize
	ix := (x - y) * float64(tileSize/2)
	iy := (x + y) * float64(tileSize/4)
	return ix, iy
}

// switchLayer activates the given layer and moves the player to the entry tile.
func (g *Game) switchLayer(index int, entry levels.Point) {
	orig := entry
	g.currentWorld.SwitchToLayer(index, entry)
	g.currentLevel = g.currentWorld.ActiveLayer()
	if g.currentLevel == nil {
		return
	}

	// ensure entry is within bounds of new level
	if entry.X < 0 || entry.Y < 0 || entry.X >= g.currentLevel.W || entry.Y >= g.currentLevel.H {
		entry.X = g.currentLevel.W / 2
		entry.Y = g.currentLevel.H / 2
		// update any links that targeted the out-of-bounds tile so the
		// descending stair in the new layer correctly links back
		for _, link := range g.currentWorld.Stairwells {
			if link.ToLayerIndex == index && link.ToTile == orig {
				link.ToTile = entry
			}
			if link.FromLayerIndex == index && link.FromTile == orig {
				link.FromTile = entry
			}
		}
	}
	if g.player != nil {
		g.player.TileX = entry.X
		g.player.TileY = entry.Y
		g.player.MoveController.InterpX = float64(entry.X)
		g.player.MoveController.InterpY = float64(entry.Y)
		g.player.MoveController.Path = nil
		g.player.MoveController.Stop()
	}

	if g.editor != nil {
		// Update the editor's active layer without triggering its
		// callback to avoid a recursive loop back into this method.
		g.editor.SetActiveLayerSilently(index)
	}
	g.layerSwitchCooldown = 1.0
	g.UpdateSeenTiles(*g.currentLevel)
	g.spawnEntitiesFromLevel()
	g.cachedRays = nil
	g.camX, g.camY = 0, 0
}
func (g *Game) screenToTile() (int, int) {
	cx, cy := ebiten.CursorPosition()
	worldX := float64(cx)/g.camScale + g.camX
	worldY := float64(cy)/g.camScale + g.camY
	tileX := int(worldX) / g.currentLevel.TileSize
	tileY := int(worldY) / g.currentLevel.TileSize
	return tileX, tileY
}

func (g *Game) UpdateSeenTiles(level levels.Level) {
	seen := make([][]bool, level.H)
	tick := make([][]int, level.H)
	for y := range seen {
		seen[y] = make([]bool, level.W)
		tick[y] = make([]int, level.W)
	}
	g.SeenTiles = seen
	g.visibleTick = tick
}

// spawnEntitiesFromLevel creates monsters based on the placed entities in the
// currently loaded level.
func (g *Game) spawnEntitiesFromLevel() {
	g.Monsters = []*entities.Monster{}
	g.ItemDrops = []*entities.ItemDrop{}
	for _, ent := range g.currentLevel.Entities {
		// skip invalid coordinates to avoid crashes
		if ent.X < 0 || ent.Y < 0 || ent.X >= g.currentLevel.W || ent.Y >= g.currentLevel.H {
			continue
		}
		switch ent.Type {
		case "AmbushMonster":
			meta, ok := leveleditor.SpriteRegistry[ent.SpriteID]
			if !ok {
				continue
			}
			m := entities.CreateAmbushMonster(meta.Image, ent.X, ent.Y)
			g.Monsters = append(g.Monsters, m)
		case "ItemDrop":
			if tmpl, ok := items.Registry[ent.SpriteID]; ok {
				it := &items.Item{ItemTemplate: tmpl, Count: 1}
				g.ItemDrops = append(g.ItemDrops, &entities.ItemDrop{TileX: ent.X, TileY: ent.Y, Item: *it})
			}
		}
	}
}

// stairPlaced is triggered by the editor when a stairwell sprite is placed.
func (g *Game) stairPlaced(x, y int, spriteID string) {
	if !g.editor.Active {
		return
	}
	if g.LinkPrompt != nil && g.LinkPrompt.IsVisible() {
		return
	}
	g.LinkPrompt = ui.NewLayerPrompt(g.w, g.h, sprites.WallFlavors,
		func(wd, ht int, flavor string) {
			wss, err := sprites.LoadWallSpriteSheet(flavor)
			if err != nil {
				g.LinkPrompt = nil
				return
			}
			newL := levels.CreateNewBlankLevelWithFloor(wd, ht, g.currentLevel.TileSize, flavor+"_floor", wss.Floor)
			g.currentWorld.AddLayer(newL)
			newIdx := len(g.currentWorld.Layers) - 1
			counterID := "StairsAscending"
			if strings.Contains(strings.ToLower(spriteID), "ascending") {
				counterID = "StairsDecending"
			}
			destX, destY := x, y
			if x < 0 || y < 0 || x >= newL.W || y >= newL.H {
				destX = newL.W / 2
				destY = newL.H / 2
			}
			if meta, ok := leveleditor.SpriteRegistry[counterID]; ok {
				if t := newL.Tile(destX, destY); t != nil {
					t.AddSpriteByID(counterID, meta.Image)
					t.IsWalkable = meta.IsWalkable
				}
			}
			g.currentWorld.Stairwells = append(g.currentWorld.Stairwells, &levels.LayerLink{
				FromLayerIndex: g.currentWorld.ActiveIndex,
				FromTile:       levels.Point{X: x, Y: y},
				ToLayerIndex:   newIdx,
				ToTile:         levels.Point{X: destX, Y: destY},
				TriggerSprite:  spriteID,
			})
			g.currentWorld.Stairwells = append(g.currentWorld.Stairwells, &levels.LayerLink{
				FromLayerIndex: newIdx,
				FromTile:       levels.Point{X: x, Y: y},
				ToLayerIndex:   g.currentWorld.ActiveIndex,
				ToTile:         levels.Point{X: destX, Y: destY},
				TriggerSprite:  counterID,
			})
			g.LinkPrompt = nil
		}, func() { g.LinkPrompt = nil })
	g.LinkPrompt.Show()
}

//This function might be useful for those who want to modify this example.

func (g *Game) Update() error {
	if g.Auto != nil {
		g.Auto.step(g)
		start := time.Now()
		defer func() { g.Auto.afterUpdate(time.Since(start)) }()
	}
	if g.hintTimer > 0 {
		g.hintTimer--
	}
	if g.bossFloorAnnouncement > 0 {
		g.bossFloorAnnouncement--
	}
	if g.noSaveTimer > 0 {
		g.noSaveTimer--
	}

	// Update screen shake.
	if g.ScreenShake != nil {
		g.ScreenShake.Update(g.DeltaTime)
		g.shakeOffsetX, g.shakeOffsetY = g.ScreenShake.Offset()
	}
	// Update transition.
	if g.Transition != nil {
		g.Transition.Update(g.DeltaTime)
	}
	// Update particle system.
	if g.Particles != nil {
		g.Particles.Update(g.DeltaTime)
	}
	// Update camera pan.
	if g.camPanActive {
		g.updateCameraPan(g.DeltaTime)
	}

	switch g.State {
	case StateMainMenu:
		return g.updateMainMenu()
	case StateGameOver:
		return g.updateGameOver()
	case StateDeathScreen:
		return g.updateDeathScreen()
	case StateVictoryScreen:
		return g.updateVictoryScreen()
	case StateLoadGame:
		return g.updateLoadScreen()
	case StateOptions:
		return g.updateOptionsScreen()
	case StatePlaying:
		if g.player != nil && g.player.IsDead {
			if g.RunState != nil && g.RunState.Active {
				g.endRunDeath()
			} else {
				g.State = StateGameOver
			}
			return nil
		}
		return g.updatePlaying()
	default:
		return nil
	}
}

// updateCameraPan smoothly moves the camera toward camPanTargetX/Y, then
// holds briefly before calling activateBoss to start the fight.
func (g *Game) updateCameraPan(dt float64) {
	const panSpeed = 3.0
	g.camX += (g.camPanTargetX - g.camX) * panSpeed * dt
	g.camY += (g.camPanTargetY - g.camY) * panSpeed * dt

	dx := g.camPanTargetX - g.camX
	dy := g.camPanTargetY - g.camY
	if dx*dx+dy*dy < 0.5 {
		g.camX = g.camPanTargetX
		g.camY = g.camPanTargetY
		if g.camPanHold > 0 {
			g.camPanHold -= dt
			if g.camPanHold <= 0 {
				g.camPanActive = false
				g.camRecenter = true
				g.activateBoss()
			}
		} else {
			g.camPanHold = 0.5 // hold for 0.5s
		}
	}
}

// TriggerShake starts a camera shake with the given intensity (max pixel offset).
func (g *Game) TriggerShake(intensity float64) {
	if g.ScreenShake != nil {
		g.ScreenShake.Trigger(intensity)
	}
}

// updateCameraFollow centers the camera on the player's interpolated position
// while the player is moving. When the player stops, the camera stays put.
func (g *Game) updateCameraFollow() {
	if g.player == nil {
		return
	}
	// The boss intro owns the camera while it pans to the boss.
	if g.camPanActive {
		return
	}
	mc := g.player.MoveController
	moving := mc.Moving || len(mc.Path) > 0 || mc.VelocityX != 0 || mc.VelocityY != 0
	if !moving && !g.camRecenter {
		return
	}

	isoX, isoY := g.cartesianToIso(mc.InterpX, mc.InterpY)
	targetX := isoX
	targetY := -isoY
	if g.camRecenter {
		// Returning from the boss intro: glide back even if the player is
		// standing still, then hand control back to the normal follow.
		dx, dy := targetX-g.camX, targetY-g.camY
		if dx*dx+dy*dy < 4 {
			g.camRecenter = false
		}
	}

	g.camX += (targetX - g.camX) * g.camSmooth
	g.camY += (targetY - g.camY) * g.camSmooth

	// Clamp camera within world bounds
	worldWidth := float64(g.currentLevel.W*g.currentLevel.TileSize) / 2
	worldHeight := float64(g.currentLevel.H*g.currentLevel.TileSize) / 2
	if g.camX < -worldWidth {
		g.camX = -worldWidth
	} else if g.camX > worldWidth {
		g.camX = worldWidth
	}
	if g.camY < -worldHeight {
		g.camY = -worldHeight
	} else if g.camY > 0 {
		g.camY = 0
	}
}

func (g *Game) updateMainMenu() error {
	g.Menu.Update()
	g.handleMainMenuInput()
	return nil
}

func (g *Game) updateGameOver() error {
	g.handleLevelHotkeys()
	return nil
}

func (g *Game) updatePlaying() error {
	// Pause handling first
	g.handlePause()
	if g.isPaused {
		if g.SavePrompt != nil && g.SavePrompt.IsVisible() {
			g.SavePrompt.Update()
		} else if g.LoadLevelMenu != nil && g.LoadLevelMenu.Menu.IsVisible() {
			g.LoadLevelMenu.Update()
		} else if g.LoadPlayerMenu != nil && g.LoadPlayerMenu.Menu.IsVisible() {
			g.LoadPlayerMenu.Update()
		} else if g.GenerateMenu != nil && g.GenerateMenu.Menu.IsVisible() {
			g.GenerateMenu.Update()
		} else if g.ProcGenMenu != nil && g.ProcGenMenu.IsVisible() {
			g.ProcGenMenu.Update()
		} else {
			g.PauseMenu.Update()
		}
		return nil
	}

	// Tick active toast; pop next from queue when expired.
	if g.ActiveToast != nil && g.ActiveToast.Update(g.DeltaTime) {
		g.ActiveToast = nil
	}
	if g.ActiveToast == nil && len(g.pendingToasts) > 0 {
		g.ActiveToast = ui.NewToast(g.pendingToasts[0])
		g.pendingToasts = g.pendingToasts[1:]
	}
	// Lore reader: the game holds still while an entry is being read.
	g.updateLoreQueue()
	if g.LoreReader != nil && g.LoreReader.Active {
		g.LoreReader.Update()
		return nil
	}
	// Lore library input guard: consume all input while open.
	if g.LoreLibrary != nil && g.LoreLibrary.Active {
		g.LoreLibrary.Update()
		return nil
	}
	// Artifact library input guard: consume all input while open (hub only).
	if g.ArtifactLibrary != nil && g.ArtifactLibrary.Visible {
		g.ArtifactLibrary.Update()
		return nil
	}
	// Artifact loadout input guard: consume all input while screen is open.
	if g.ArtifactLoadout != nil && g.ArtifactLoadout.Visible {
		g.ArtifactLoadout.Update()
		return nil
	}
	// Hub shop input guard: consume all input while open.
	if g.Shop != nil && g.Shop.Active {
		g.Shop.Update()
		return nil
	}
	// Upgrade station input guard: consume all input while open.
	if g.UpgradeStation != nil && g.UpgradeStation.Active {
		g.UpgradeStation.Update()
		return nil
	}
	// Echo shrine input guard: consume all input while open.
	if g.EchoShrine != nil && g.EchoShrine.Active {
		g.EchoShrine.Update()
		return nil
	}

	if g.LinkPrompt != nil && g.LinkPrompt.IsVisible() {
		g.LinkPrompt.Update()
		return nil
	}

	if g.editor.Active {
		g.editor.Update(g.screenToTile)
	}

	// Handle controls (mouse, keys, etc.)
	g.handleInput()

	// The world waits while the player is reading a dialogue or an event
	// choice, and while the screen fades out to the next floor. Monsters used
	// to keep attacking through all three.
	if g.worldPaused() {
		return nil
	}
	// Hit-stop: a swing that has just connected holds the world for a few
	// updates. Input was read above, so nothing pressed now is lost.
	if g.hitStop > 0 {
		g.hitStop--
		return nil
	}

	// Tick combat adapter (auto-attack state, momentum, status).
	if g.CombatAdapt != nil {
		g.CombatAdapt.ProcessTick(g, g.DeltaTime)
	}
	// Tick HUD animation timers (flash, ready-pulse, streak glow).
	if g.HUD != nil {
		g.HUD.TickAnimations(g.DeltaTime)
	}

	// Update seen/visible memory arrays based on current level size
	//g.UpdateSeenTiles(*g.currentLevel)

	// Rebuild raycast walls (in case the level changed)
	g.RaycastWalls = fov.LevelToWalls(g.currentLevel)

	// Recast whenever the player's interpolated position changes (sub-tile
	// continuous updates for smooth shadow movement).
	shouldRecast := len(g.cachedRays) == 0 ||
		g.player.MoveController.InterpX != g.lastPlayerX ||
		g.player.MoveController.InterpY != g.lastPlayerY

	if g.player != nil && shouldRecast {
		// Offset by +0.5 to centre the ray origin on the player's tile rather
		// than at its top-left iso corner.  In iso space this shifts the shadow
		// apex +16 px in Y (diamond centre), aligning it with the character sprite.
		originX := g.player.MoveController.InterpX + 0.5
		originY := g.player.MoveController.InterpY + 0.5

		g.cachedRays = fov.RayCasting(originX, originY, g.RaycastWalls, g.currentLevel)
		g.lastPlayerX = g.player.MoveController.InterpX
		g.lastPlayerY = g.player.MoveController.InterpY

		// Advance the recast counter only when the visible set actually changes.
		// gameTick is a "recast counter", not a wall-clock frame counter.
		// Keeping it still when the player is stationary means visibleTick[y][x]
		// stays within the fovDecayFrames window and tiles never go gray at rest.
		g.gameTick++

		// Stamp the current tick on each tile hit by a ray.
		// No full-array clear needed — tiles decay naturally once gameTick
		// advances fovDecayFrames beyond their last stamp.
		for _, ray := range g.cachedRays {
			for _, pt := range ray.Path {
				if g.isValidTile(pt.X, pt.Y) {
					g.visibleTick[pt.Y][pt.X] = g.gameTick
					g.SeenTiles[pt.Y][pt.X] = true
				}
			}
		}
	}

	// Reduce stair switch cooldown
	if g.layerSwitchCooldown > 0 {
		g.layerSwitchCooldown -= g.DeltaTime
	}

	// Path preview update (mouse hover A*)
	if g.player != nil {
		prevX, prevY := g.lastPlayerTileX, g.lastPlayerTileY
		g.player.Update(g.currentLevel, g.DeltaTime)
		if g.player.TileX != prevX || g.player.TileY != prevY {
			g.pickupItemsAt(g.player.TileX, g.player.TileY)
			g.lastPlayerTileX, g.lastPlayerTileY = g.player.TileX, g.player.TileY
		}
		g.pickupItemsNear()
		g.updateCameraFollow()

		// Dev cheats.
		if g.GodMode {
			g.player.HP = g.player.MaxHP
		}
		if g.InfMana {
			g.player.Mana = g.player.MaxMana
		}

		if g.HUD != nil {
			g.HUD.HealthPercent = float64(g.player.HP) / float64(g.player.MaxHP)
			g.HUD.ManaPercent = float64(g.player.Mana) / float64(g.player.MaxMana)
			g.HUD.PlayerMana = g.player.Mana
			g.HUD.DashCharges = g.player.DashCharges
			g.HUD.DashEnabled = g.player.HasAbility("dash")
			g.HUD.GrappleEnabled = g.player.HasAbility("grapple")
			maxCD := 0.0
			for _, cd := range g.player.DashCooldowns {
				if cd > maxCD {
					maxCD = cd
				}
			}
			g.HUD.DashCooldown = maxCD
			g.HUD.ExpCurrent = g.player.EXP
			g.HUD.ExpNeeded = progression.EXPToLevel(g.player.Level)
			g.HUD.Gold = g.player.Gold
			g.syncHUDSpellSlots()
		}
		if g.HeroPanel != nil {
			g.HeroPanel.Update()
		}
		if !g.IsInHub {
			g.updateStairs()
		}
		// Check layer links
		if g.layerSwitchCooldown <= 0 {
			for _, link := range g.currentWorld.Stairwells {
				if link.FromLayerIndex == g.currentWorld.ActiveIndex &&
					link.FromTile.X == g.player.TileX && link.FromTile.Y == g.player.TileY {
					g.switchLayer(link.ToLayerIndex, link.ToTile)
					break
				}
			}
		}
	}

	// Tick echo recorder if active.
	if g.EchoRecorder != nil && g.RunState != nil && g.RunState.Active && g.player != nil {
		floor := g.RunState.CurrentFloor
		g.EchoRecorder.Tick(g.DeltaTime,
			g.player.MoveController.InterpX,
			g.player.MoveController.InterpY,
			g.player.HP, floor)
	}

	// Monsters
	for _, m := range g.Monsters {
		wasDead := m.IsDead
		m.Update(g.player, g.currentLevel)
		if !wasDead && m.DiedFromEffect {
			m.DiedFromEffect = false
			g.handleMonsterDeath(m)
		}
	}
	entities.SpreadAlerts(g.Monsters, g.currentLevel)
	g.checkEnemyIntros()

	// Tick death fade-out for recently killed monsters.
	for _, m := range g.Monsters {
		if m.IsDead && m.DyingTicks > 0 {
			m.DyingTicks--
		}
	}

	// Tick HeroEcho lifetime.
	for _, m := range g.Monsters {
		if m != nil && m.IsEcho && m.EchoLifetime > 0 {
			m.EchoLifetime -= g.DeltaTime
			if m.EchoLifetime <= 0 {
				m.IsDead = true
			}
		}
	}

	// Monster projectiles
	g.updateMonsterProjectiles()

	// NPCs
	if g.player != nil {
		for _, npc := range g.NPCs {
			npc.Update(g.player.TileX, g.player.TileY, g.DeltaTime)
		}
	}

	// Boss arena activation: when the player enters the boss room and the boss
	// is not yet active, trigger the encounter (pre-fight dialogue if any, then seal).
	// Skip if a dialogue is already open to avoid re-triggering every frame.
	dialogueOpen := g.DialoguePanel != nil && g.DialoguePanel.Active
	if g.CurrentBoss != nil && !g.CurrentBoss.IsActive && g.BossRoom != nil && !dialogueOpen {
		if g.BossRoom.Contains(g.player.TileX, g.player.TileY) {
			g.triggerBossEncounter()
		}
	}

	// Event room entry check.
	g.checkEventRoomEntry()

	// Boss health bar sync.
	if g.CurrentBoss != nil && g.BossBar != nil && g.CurrentBoss.IsActive {
		g.BossBar.CurrentHP = g.CurrentBoss.Monster.HP
		g.BossBar.Visible = true
		if g.CurrentBoss.Monster.IsDead {
			g.onBossDefeated()
		}
	}

	g.updateSpells()

	if g.DevMenu != nil {
		g.DevMenu.Update()
	}
	if g.DevTools != nil {
		g.DevTools.Update()
	}
	if g.ControlsMenu != nil && g.ControlsMenu.IsVisible() {
		g.ControlsMenu.Update()
	}

	// NPC interaction hints
	g.updateNPCHints()
	g.updateChestHints()

	// Exit entity interaction (run loop)
	if g.ExitEntity != nil && g.RunState != nil && g.RunState.Active {
		g.ExitEntity.Update()
		exitX, exitY := g.interactionCenterForTile(g.ExitEntity.TileX, g.ExitEntity.TileY)
		if g.ExitEntity.IsPlayerNearAt(g.player.MoveController.InterpX, g.player.MoveController.InterpY, exitX, exitY) {
			isoX, isoY := g.cartesianToIso(exitX, exitY)
			ts := float64(g.currentLevel.TileSize)
			hx := int((isoX+ts/2-g.camX)*g.camScale + float64(g.w/2))
			hy := int((isoY+g.camY)*g.camScale + float64(g.h/2) - 32)
			g.ShowHintAt("[E] Descend", hx, hy)
			if g.isActionJustPressed(controls.ActionInteract) {
				g.advanceFloor()
			}
		}
	}

	// Hub-only keyboard shortcuts (L = artifact library, etc.).
	if g.IsInHub {
		g.updateHubInput()
	}

	// Hub portal interaction
	if g.IsInHub && g.hubPortalX >= 0 && g.hubPortalY >= 0 {
		portalX, portalY := g.interactionCenterForTile(g.hubPortalX, g.hubPortalY)
		dx := g.player.MoveController.InterpX - portalX
		dy := g.player.MoveController.InterpY - portalY
		if dx*dx+dy*dy <= hubPortalInteractRadius*hubPortalInteractRadius &&
			g.hasLineOfSight(g.player.TileX, g.player.TileY, g.hubPortalX, g.hubPortalY) {
			isoX, isoY := g.cartesianToIso(portalX, portalY)
			ts := float64(g.currentLevel.TileSize)
			hx := int((isoX+ts/2-g.camX)*g.camScale + float64(g.w/2))
			hy := int((isoY+g.camY)*g.camScale + float64(g.h/2) - 32)
			g.ShowHintAt("[E] Enter the Dungeon", hx, hy)
			if g.isActionJustPressed(controls.ActionInteract) {
				g.StartRun()
			}
		}
	}

	// Debugging / editor / effects
	g.DebugLevelEditor()
	g.handleHitMarkers()
	g.handleDamageNumbers()
	g.handleHealNumbers()
	g.updateSynergyPopups()
	g.updateAnims(g.DeltaTime)
	g.updateDashStrike(g.DeltaTime)
	return nil
}

// worldPaused reports whether gameplay should hold still this tick: a dialogue
// or event panel has the player's attention, or the floor is fading out.
func (g *Game) worldPaused() bool {
	if g.LoreReader != nil && g.LoreReader.Active {
		return true
	}
	if g.DialoguePanel != nil && g.DialoguePanel.Active {
		return true
	}
	if eventPanelOpen && g.ActiveEvent != nil {
		return true
	}
	return g.Transition != nil && g.Transition.Leaving()
}

func (g *Game) getOrCreateOffscreen(size image.Point) *ebiten.Image {
	if g.offscreen != nil && g.offscreen.Bounds().Size() == size {
		return g.offscreen
	}
	if g.offscreen != nil {
		g.offscreen.Deallocate()
	}
	g.offscreen = ebiten.NewImage(size.X, size.Y)
	return g.offscreen
}

// Layout is called when the Game's layout changes.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.w, g.h = outsideWidth, outsideHeight
	fov.ResizeShadowBuffer(g.w, g.h) // Ensures buffer is always the correct size

	// Compact fixed rect for pause/settings menus
	pauseW, pauseH := 300, 400
	pauseX := (g.w - pauseW) / 2
	pauseY := (g.h - pauseH) / 2
	pauseRect := image.Rect(pauseX, pauseY, pauseX+pauseW, pauseY+pauseH)
	if g.PauseMenu != nil {
		if g.PauseMenu.MainMenu != nil {
			g.PauseMenu.MainMenu.SetRect(pauseRect)
		}
		if g.PauseMenu.SettingsMenu != nil {
			g.PauseMenu.SettingsMenu.SetRect(pauseRect)
		}
	}

	// Larger rect for content menus (load/save/generate)
	menuWidth := max(300, g.w/2)
	menuHeight := max(300, g.h/2)
	menuX := (g.w - menuWidth) / 2
	menuY := (g.h - menuHeight) / 2
	newRect := image.Rect(menuX, menuY, menuX+menuWidth, menuY+menuHeight)

	if g.LoadLevelMenu != nil {
		g.LoadLevelMenu.SetRect(newRect)
	}

	if g.LoadPlayerMenu != nil {
		g.LoadPlayerMenu.SetRect(newRect)
	}

	if g.SaveLevelMenu != nil {
		g.SaveLevelMenu.SetRect(newRect)
	}

	if g.GenerateMenu != nil {
		g.GenerateMenu.SetRect(newRect)
	}
	if g.ProcGenMenu != nil {
		g.ProcGenMenu.SetRect(newRect)
	}

	if g.HeroPanel != nil {
		panel := image.Rect(g.w/2-150, g.h/2-185, g.w/2+150, g.h/2+185)
		g.HeroPanel.SetRect(panel)
	}

	// Keep both ControlsMenu instances sized to the actual screen
	if g.ControlsMenu != nil {
		g.ControlsMenu.Resize(g.w, g.h)
	}
	if g.DevTools != nil {
		g.DevTools.Resize(g.w, g.h)
	}
	if g.PauseMenu != nil && g.PauseMenu.ControlsMenu != nil {
		g.PauseMenu.ControlsMenu.Resize(g.w, g.h)
	}
	if g.DialoguePanel != nil {
		g.DialoguePanel.Resize(g.w, g.h)
	}
	if g.LoreLibrary != nil {
		g.LoreLibrary.Resize(g.w, g.h)
	}
	if g.LoreReader != nil {
		g.LoreReader.Resize(g.w, g.h)
	}
	if g.ArtifactLibrary != nil {
		g.ArtifactLibrary.Resize(g.w, g.h)
	}
	if g.ArtifactLoadout != nil {
		g.ArtifactLoadout.Resize(g.w, g.h)
	}
	if g.Shop != nil {
		g.Shop.Resize(g.w, g.h)
	}
	if g.UpgradeStation != nil {
		g.UpgradeStation.Resize(g.w, g.h)
	}
	if g.EchoShrine != nil {
		g.EchoShrine.Resize(g.w, g.h)
	}
	if g.Transition != nil {
		g.Transition.Resize(g.w, g.h)
	}

	if g.editor == nil {
		g.editor = leveleditor.NewLayeredEditor(g.currentWorld, g.w, g.h)
		g.editor.OnLayerChange = g.editorLayerChanged
		g.editor.OnStairPlaced = g.stairPlaced
	}

	return g.w, g.h
}
func (g *Game) isValidTile(x, y int) bool {
	return x >= 0 && x < g.currentLevel.W && y >= 0 && y < g.currentLevel.H
}

// openDoor attempts to open a door at the specified tile coordinates.
// Returns true if the door was opened, false if it couldn't be opened (locked or already open).
func (g *Game) openDoor(x, y int) bool {
	if g.currentLevel == nil {
		return false
	}
	tile := g.currentLevel.Tile(x, y)
	if tile == nil || !tile.HasTag(tiles.TagDoor) {
		return false
	}

	// Locked doors require keys (future: check player inventory for key)
	if tile.DoorState == 0 {
		id := tile.DoorSpriteID
		if id == "" {
			for _, s := range tile.Sprites {
				if isDoorSpriteID(s.ID) {
					id = s.ID
					break
				}
			}
		}
		lower := strings.ToLower(id)
		if strings.Contains(lower, "unlockeddoor") || strings.Contains(lower, "door_unlocked") {
			tile.DoorState = 1
			tile.IsWalkable = true
			g.setDoorSprite(tile, false)
		} else {
			tile.DoorState = 2
			tile.IsWalkable = false
			g.setDoorSprite(tile, true)
		}
	}
	if tile.DoorState == 3 {
		g.ShowHint("Door is locked")
		return false
	}

	// Already open
	if tile.DoorState == 1 {
		return false
	}

	// Open the door (only unlocked doors can be opened)
	if tile.DoorState == 2 {
		tile.DoorState = 1
		tile.IsWalkable = true
		g.setDoorSprite(tile, false)

		g.ShowHint("Door opened")
		return true
	}

	return false
}

// unlockDoor attempts to unlock a locked door and open it.
// Returns true if the door was unlocked/opened.
func (g *Game) unlockDoor(x, y int) bool {
	if g.currentLevel == nil {
		return false
	}
	tile := g.currentLevel.Tile(x, y)
	if tile == nil || !tile.HasTag(tiles.TagDoor) {
		return false
	}
	if tile.DoorState != 3 {
		return false
	}
	tile.DoorState = 2 // unlock (closed)
	tile.IsWalkable = false
	g.setDoorSprite(tile, true)
	return g.openDoor(x, y)
}

// closeDoor closes an open door and restores collision.
func (g *Game) closeDoor(x, y int) bool {
	if g.currentLevel == nil {
		return false
	}
	tile := g.currentLevel.Tile(x, y)
	if tile == nil || !tile.HasTag(tiles.TagDoor) {
		return false
	}
	if tile.DoorState != 1 {
		return false
	}
	tile.DoorState = 2
	tile.IsWalkable = false
	g.setDoorSprite(tile, true)
	g.ShowHint("Door closed")
	return true
}

func (g *Game) setDoorSprite(tile *tiles.Tile, closed bool) {
	if tile == nil {
		return
	}
	id := tile.DoorSpriteID
	if id == "" {
		for _, s := range tile.Sprites {
			if isDoorSpriteID(s.ID) {
				id = s.ID
				break
			}
		}
		if id == "" {
			return
		}
	}
	if closed {
		id = swapDoorSpriteID(id, true)
	} else {
		id = swapDoorSpriteID(id, false)
	}
	meta, ok := leveleditor.SpriteRegistry[id]
	if !ok {
		return
	}
	updated := false
	for i, s := range tile.Sprites {
		if s.ID == tile.DoorSpriteID {
			tile.Sprites[i] = tiles.SpriteRef{ID: id, Image: meta.Image}
			updated = true
			break
		}
	}
	if !updated {
		tile.Sprites = append(tile.Sprites, tiles.SpriteRef{ID: id, Image: meta.Image})
	}
	tile.DoorSpriteID = id
}

func isDoorSpriteID(id string) bool {
	lower := strings.ToLower(id)
	return strings.Contains(lower, "door_locked") || strings.Contains(lower, "door_unlocked") ||
		strings.Contains(lower, "lockeddoor") || strings.Contains(lower, "unlockeddoor")
}

// swapDoorSpriteID maps locked/unlocked variants for both flavored and base door IDs.
// closed=true selects the locked/closed sprite; closed=false selects unlocked/open sprite.
func swapDoorSpriteID(id string, closed bool) string {
	if strings.Contains(id, "_door_locked_") || strings.Contains(id, "_door_unlocked_") {
		if closed {
			return strings.Replace(id, "_door_unlocked_", "_door_locked_", 1)
		}
		return strings.Replace(id, "_door_locked_", "_door_unlocked_", 1)
	}
	if strings.Contains(id, "LockedDoorNW") || strings.Contains(id, "UnlockedDoorNW") {
		if closed {
			return strings.Replace(id, "UnlockedDoorNW", "LockedDoorNW", 1)
		}
		return strings.Replace(id, "LockedDoorNW", "UnlockedDoorNW", 1)
	}
	if strings.Contains(id, "LockedDoorNE") || strings.Contains(id, "UnlockedDoorNE") {
		if closed {
			return strings.Replace(id, "UnlockedDoorNE", "LockedDoorNE", 1)
		}
		return strings.Replace(id, "LockedDoorNE", "UnlockedDoorNE", 1)
	}
	return id
}
