package game

import (
	"dungeoneer/controls"
	"dungeoneer/entities"
	"dungeoneer/items"
	"dungeoneer/menumanager"
	"dungeoneer/movement"
	"dungeoneer/pathing"
	"dungeoneer/spells"
	"dungeoneer/tiles"
	"dungeoneer/ui"
	"image"
	"math"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// isActionPressed returns true while the bound key is held down.
func (g *Game) isActionPressed(action controls.ActionID) bool {
	return ebiten.IsKeyPressed(g.Controls.GetBinding(action).Primary)
}

// isActionJustPressed returns true on the first frame the bound key is pressed.
func (g *Game) isActionJustPressed(action controls.ActionID) bool {
	return inpututil.IsKeyJustPressed(g.Controls.GetBinding(action).Primary)
}

func (g *Game) handleMainMenuInput() {
	if g.State != StateMainMenu || g.Menu == nil {
		return
	}

	// Mouse hover and click handling
	mx, my := ebiten.CursorPosition()
	for i, r := range g.Menu.EntryRects {
		if mx >= r.Min.X && mx <= r.Max.X && my >= r.Min.Y && my <= r.Max.Y {
			g.Menu.SelectedIndex = i
			if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
				switch g.Menu.Options[i] {
				case "Continue":
					g.loadHub()
				case "New Game":
					g.loadHub()
				case "Load Game":
					meta, metaErr := LoadMetaSaveWithError()
					runSave, _ := LoadRunSave()
					if metaErr != nil && runSave == nil {
						g.noSaveTimer = 180
					} else {
						loadScreenMeta = meta
						loadScreenRunSave = runSave
						g.State = StateLoadGame
					}
				case "Options":
					g.openOptions()
				case "Exit Game":
					quitGame(2)
				}
				return
			}
			break
		}
	}

	// Confirm selection
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		switch g.Menu.Options[g.Menu.SelectedIndex] {
		case "Continue":
			g.loadHub()
		case "New Game":
			g.loadHub()
		case "Load Game":
			meta, metaErr := LoadMetaSaveWithError()
			runSave, _ := LoadRunSave()
			if metaErr != nil && runSave == nil {
				g.noSaveTimer = 180
			} else {
				loadScreenMeta = meta
				loadScreenRunSave = runSave
				g.State = StateLoadGame
			}
		case "Options":
			g.openOptions()
		case "Exit Game":
			quitGame(2)
		}
	}
}

func (g *Game) handlePause() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.handleEscape()
	}
	g.isPaused = g.State == StatePlaying && menumanager.Manager().IsMenuOpen()
}

// handleEscape gives one press of Escape to exactly one thing: the innermost
// thing that is open. Only when nothing is open does it open the pause menu.
// It used to open the pause menu over whatever was open, which then stayed
// open underneath.
func (g *Game) handleEscape() {
	mm := menumanager.Manager()
	switch {
	case mm.IsMenuOpen():
		// Inside the pause menu, Escape first steps back out of a submenu.
		if g.PauseMenu != nil && mm.Active() == menumanager.Menu(g.PauseMenu) && g.PauseMenu.Back() {
			return
		}
		mm.HandleEscapePress()
	case g.editor != nil && g.editor.PaletteOpen:
		g.editor.TogglePalette()
	case g.editor != nil && g.editor.EntityPaletteOpen:
		g.editor.ToggleEntityPalette()
	case g.modalOpen():
		// The modal reads the key in its own Update, because closing it can
		// mean stepping back first (a context menu, a picker, a dragged item).
	case g.DevMenu != nil && g.DevMenu.IsVisible():
		g.DevMenu.TogglePalette()
	case g.ControlsMenu != nil && g.ControlsMenu.IsVisible():
		// Reads the key itself: Escape may be cancelling a rebind.
	case g.DevTools != nil && g.DevTools.IsVisible():
		g.DevTools.Hide()
	default:
		mm.HandleEscapePress() // nothing open: pause
	}
}

// modalOpen reports whether a screen that takes all input is open. Each of
// them closes itself on Escape.
func (g *Game) modalOpen() bool {
	switch {
	case g.LoreReader != nil && g.LoreReader.Active,
		g.LoreLibrary != nil && g.LoreLibrary.Active,
		g.ArtifactLibrary != nil && g.ArtifactLibrary.Visible,
		g.ArtifactLoadout != nil && g.ArtifactLoadout.Visible,
		g.Shop != nil && g.Shop.Active,
		g.UpgradeStation != nil && g.UpgradeStation.Active,
		g.EchoShrine != nil && g.EchoShrine.Active,
		g.LinkPrompt != nil && g.LinkPrompt.IsVisible(),
		g.DialoguePanel != nil && g.DialoguePanel.Active,
		eventPanelOpen && g.ActiveEvent != nil,
		g.InventoryScreen != nil && g.InventoryScreen.Active:
		return true
	}
	return false
}

// uiHasPointer reports whether the cursor is over a panel that floats above
// the game, so a click or a turn of the wheel belongs to the panel and must
// not also attack, walk or zoom the camera.
func (g *Game) uiHasPointer() bool {
	if g.DevMenu != nil && g.DevMenu.IsVisible() {
		return true // dims the whole screen
	}
	if g.ControlsMenu != nil && g.ControlsMenu.IsVisible() {
		return true
	}
	if g.editor != nil && g.editor.Active && (g.editor.PaletteOpen || g.editor.EntityPaletteOpen) {
		return true
	}
	mx, my := ebiten.CursorPosition()
	if g.DevTools != nil && g.DevTools.IsVisible() && image.Pt(mx, my).In(g.DevTools.Bounds()) {
		return true
	}
	return false
}

func (g *Game) resumeGame() {
	menumanager.Manager().CloseActiveMenu()
	g.isPaused = false
}

func (g *Game) handleZoom() {
	var scrollY float64
	if ebiten.IsKeyPressed(ebiten.KeyPageDown) {
		scrollY = -0.25
	} else if ebiten.IsKeyPressed(ebiten.KeyPageUp) {
		scrollY = 0.25
	} else if !g.uiHasPointer() {
		_, scrollY = ebiten.Wheel()
		scrollY = math.Max(-1, math.Min(1, scrollY))
	}
	g.camScaleTo += scrollY * (g.camScaleTo / 7)
	g.camScaleTo = math.Max(g.minCamScale, math.Min(100, g.camScaleTo))

	div := 10.0
	if g.camScaleTo > g.camScale {
		g.camScale += (g.camScaleTo - g.camScale) / div
	} else {
		g.camScale -= (g.camScale - g.camScaleTo) / div
	}
}

func (g *Game) handlePan() {
	pan := 7.0 / g.camScale
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.camX -= pan
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.camX += pan
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		g.camY -= pan
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		g.camY += pan
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButton3) {
		if g.mousePanX == math.MinInt32 {
			g.mousePanX, g.mousePanY = ebiten.CursorPosition()
		} else {
			x, y := ebiten.CursorPosition()
			dx := float64(g.mousePanX - x)
			dy := float64(g.mousePanY - y)
			g.camX -= dx * (pan / 100)
			g.camY += dy * (pan / 100)
		}
	} else {
		g.mousePanX, g.mousePanY = math.MinInt32, math.MinInt32
	}

	// Clamp camera
	worldWidth := float64(g.currentLevel.W * g.currentLevel.TileSize / 2)
	worldHeight := float64(g.currentLevel.H * g.currentLevel.TileSize / 2)
	g.camX = math.Max(-worldWidth, math.Min(worldWidth, g.camX))
	g.camY = math.Max(-worldHeight, math.Min(0, g.camY))
}

func (g *Game) handleClicks() {
	if g.uiHasPointer() {
		return
	}
	// Handle player movement (right-click)
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		tx, ty := g.hoverTileX, g.hoverTileY
		if g.player.CanMoveTo(tx, ty, g.currentLevel) {
			path := pathing.AStar(g.currentLevel, g.player.TileX, g.player.TileY, tx, ty)
			if len(path) > 0 {
				// Same rationale as handlePlayerVelocity: a manual right-click
				// move is the player breaking engagement, not the engine's
				// forced approach-to-range — stop auto-attacking so ProcessTick
				// doesn't overwrite this path back toward the old target.
				g.IsAutoAttacking = false
				g.player.MoveController.SetPath(path)
				g.player.PathPreview = nil
			}
		}
	}

	// Handle player attacking monster or opening doors
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		ground := g.cursorGround()
		cx, cy := ground.TileX(), ground.TileY()
		// Attacks and target picks act on bodies, so they aim through the
		// cursor at body height.
		aim := g.cursorAim()
		tx, ty := aim.X, aim.Y

		// Check if clicking on a door first
		if g.currentLevel != nil && g.isValidTile(cx, cy) {
			tile := g.currentLevel.Tile(cx, cy)
			if tile != nil && tile.HasTag(tiles.TagDoor) {
				if entities.IsAdjacentRanged(g.player.TileX, g.player.TileY, cx, cy, 2) {
					if tile.DoorState == 1 {
						if g.closeDoor(cx, cy) {
							return // Door closed, skip monster attack check
						}
					} else {
						if g.openDoor(cx, cy) {
							return // Door opened, skip monster attack check
						}
					}
				}
			}
		}

		// Notify combat adapter of the click position (cartesian tile-unit space).
		// LegacyCombatAdapter no-ops this; NewCombatAdapter uses it for targeting.
		if g.CombatAdapt != nil {
			g.CombatAdapt.HandleTargetSelect(g, tx, ty)
		}

		// Primary attack dispatch — ability determines attack type.
		g.handlePrimaryAttack(tx, ty, cx, cy)
	}
}

func (g *Game) handleHoverTile() {
	ground := g.cursorGround()
	g.hoverTileX, g.hoverTileY = ground.TileX(), ground.TileY()

	// Update path preview. The path only changes when one of its ends does;
	// the periodic refresh picks up doors opening and closing.
	if g.player != nil {
		key := [4]int{g.player.TileX, g.player.TileY, g.hoverTileX, g.hoverTileY}
		g.hoverPathAge++
		if key != g.hoverPathKey || g.hoverPathAge >= 30 {
			g.hoverPathKey = key
			g.hoverPathAge = 0
			path := pathing.AStar(g.currentLevel, key[0], key[1], key[2], key[3])
			if len(path) > 0 {
				g.player.PathPreview = path
			} else {
				g.player.PathPreview = nil
			}
		}
	}
}

func (g *Game) handleLevelHotkeys() {
	if g.isActionJustPressed(controls.ActionToggleKeybind) {
		if g.ControlsMenu != nil {
			if g.ControlsMenu.IsVisible() {
				g.ControlsMenu.Hide()
			} else {
				g.ControlsMenu.Show()
			}
		}
	}

	if g.isActionJustPressed(controls.ActionToggleKeybind) {
		controlToggle = !controlToggle
	}
	if g.isActionJustPressed(controls.ActionShowHUD) {
		g.ShowHUD = !g.ShowHUD
	}
	// F3 — toggle level editor (hardcoded dev shortcut, not in player controls)
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		if g.editor != nil {
			g.editor.Active = !g.editor.Active
		}
	}
	// F12 — open/close dev tools overlay
	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		if g.DevTools != nil {
			g.DevTools.Toggle()
		}
	}
	// Skill activation: route through the active combat adapter.
	// LegacyCombatAdapter.HandleSkillActivation delegates to castSpellSlot;
	// NewCombatAdapter queues the action for the new engine.
	spellActions := []controls.ActionID{
		controls.ActionSpell1, controls.ActionSpell2, controls.ActionSpell3,
		controls.ActionSpell4, controls.ActionSpell5, controls.ActionSpell6,
	}
	for i, action := range spellActions {
		if g.isActionJustPressed(action) && g.player != nil {
			if g.CombatAdapt != nil {
				g.CombatAdapt.HandleSkillActivation(g, i)
			} else {
				g.castSpellSlot(i)
			}
		}
	}
	if g.State == StateGameOver && ebiten.IsKeyPressed(ebiten.KeyV) {
		g.returnToHub()
	}
}

func (g *Game) handleInput() {
	switch g.State {
	case StateMainMenu:
		g.handleMainMenuInput()
	case StatePlaying:
		g.handleInputPlaying()
	case StateGameOver:
		g.handleInputGameOver()
	}
}

func (g *Game) handleInputPlaying() {
	// updatePlaying has already handled Escape and the pause menu this tick.
	// Reading Escape a second time here reopened the menu it had just closed.
	if g.isPaused {
		return
	}
	// Dialogue panel blocks all other input when active
	if g.DialoguePanel != nil && g.DialoguePanel.Active {
		g.DialoguePanel.Update()
		return
	}

	// The event panel reads its own keys (event_room.go); W/S must not also
	// walk the player around behind it.
	if eventPanelOpen && g.ActiveEvent != nil {
		return
	}
	if g.Transition != nil && g.Transition.Leaving() {
		return
	}

	if g.InventoryScreen != nil && g.InventoryScreen.Active {
		// The keys that open the character screen also close it.
		if (g.isActionJustPressed(controls.ActionInventory) || g.isActionJustPressed(controls.ActionHeroPanel)) && g.InventoryScreen.CanClose() {
			g.InventoryScreen.Close()
			return
		}
		g.InventoryScreen.Update(g.player, g.ShowHint, func(it *items.Item) {
			g.spawnItemDrop(it, g.player.TileX, g.player.TileY)
			if n := len(g.ItemDrops); n > 0 {
				g.ItemDrops[n-1].Dropped = true
			}
		})
		return
	}
	if g.isActionJustPressed(controls.ActionInventory) || g.isActionJustPressed(controls.ActionHeroPanel) {
		g.InventoryScreen.Open()
		return
	}

	// NPC interaction (E key) — check before other E-key handlers
	if g.isActionJustPressed(controls.ActionInteract) {
		if npc := g.findNearbyNPC(); npc != nil {
			if npc.OnInteract != nil {
				npc.OnInteract()
			} else {
				g.openDialogue(npc)
			}
			return
		}
		if chest := g.findNearbyChest(); chest != nil {
			g.openChest(chest)
			return
		}
		if g.interactNearbyDoor() {
			return
		}
	}

	g.handleZoom()
	g.handlePan()
	g.handleDash()
	g.handleGrapple()
	g.handlePlayerVelocity()
	g.handleHoverTile()
	g.handleDoorInteract()
	g.handleClicks()
	g.handleCombatAdapterInput()
	g.handleLevelHotkeys()
}

func (g *Game) handleDoorInteract() {
	if g.player == nil || g.currentLevel == nil {
		return
	}
	if !g.isValidTile(g.hoverTileX, g.hoverTileY) {
		return
	}
	tile := g.currentLevel.Tile(g.hoverTileX, g.hoverTileY)
	if tile == nil || !tile.HasTag(tiles.TagDoor) {
		return
	}
	if tile.DoorState == 0 {
		lower := ""
		for _, s := range tile.Sprites {
			if isDoorSpriteID(s.ID) {
				lower = strings.ToLower(s.ID)
				break
			}
		}
		if strings.Contains(lower, "unlockeddoor") || strings.Contains(lower, "door_unlocked") {
			tile.DoorState = 1
			tile.IsWalkable = true
		} else if strings.Contains(lower, "door_locked") || strings.Contains(lower, "lockeddoor") {
			tile.DoorState = 3
			tile.IsWalkable = false
		}
	}
	if !entities.IsAdjacentRanged(g.player.TileX, g.player.TileY, g.hoverTileX, g.hoverTileY, 2) {
		return
	}

	isoX, isoY := g.cartesianToIso(float64(g.hoverTileX), float64(g.hoverTileY))
	hx := int((isoX-g.camX)*g.camScale + float64(g.w/2))
	hy := int((isoY+g.camY)*g.camScale + float64(g.h/2) - 18)

	if g.hintTimer == 0 {
		switch tile.DoorState {
		case 3:
			g.ShowHintAt("Locked door. Press E to unlock", hx, hy)
		case 2:
			g.ShowHintAt("Closed door. E or click to open", hx, hy)
		case 1:
			g.ShowHintAt("Open door. Click to close", hx, hy)
		default:
			g.ShowHintAt("Closed door. E or click to open", hx, hy)
		}
	}
	if tile.DoorState == 3 && inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		if g.unlockDoor(g.hoverTileX, g.hoverTileY) {
			g.ShowHintAt("Door unlocked", hx, hy)
		}
	}
}

// doorNeedsOpening reports whether the tile holds a door that is shut, and
// whether that door is locked.
func (g *Game) doorNeedsOpening(x, y int) (shut, locked bool) {
	if g.currentLevel == nil || !g.isValidTile(x, y) {
		return false, false
	}
	tile := g.currentLevel.Tile(x, y)
	if tile == nil || !tile.HasTag(tiles.TagDoor) || tile.DoorState == 1 {
		return false, false
	}
	if tile.DoorState == 0 && g.currentLevel.IsWalkable(x, y) {
		return false, false // unresolved door that already lets the player through
	}
	return true, tile.DoorState == 3
}

// interactNearbyDoor opens (or unlocks) the shut door closest to the player,
// if one is within reach. It is the keyboard way to open a door; clicking the
// door still works. Returns whether a door was opened.
func (g *Game) interactNearbyDoor() bool {
	if g.player == nil || g.currentLevel == nil {
		return false
	}
	px, py := g.player.BodyX(), g.player.BodyY()
	bestX, bestY, bestD := 0, 0, -1.0
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			x, y := g.player.TileX+dx, g.player.TileY+dy
			if shut, _ := g.doorNeedsOpening(x, y); !shut {
				continue
			}
			ddx, ddy := float64(x)+0.5-px, float64(y)+0.5-py
			d := ddx*ddx + ddy*ddy
			if d > 1.8*1.8 {
				continue
			}
			if bestD < 0 || d < bestD {
				bestX, bestY, bestD = x, y, d
			}
		}
	}
	if bestD < 0 {
		return false
	}
	if _, locked := g.doorNeedsOpening(bestX, bestY); locked {
		return g.unlockDoor(bestX, bestY)
	}
	return g.openDoor(bestX, bestY)
}

// bumpOpenDoor opens an unlocked door the player is walking into, so moving
// through the dungeon does not mean stopping to click every door.
func (g *Game) bumpOpenDoor(dirX, dirY float64) {
	mag := math.Hypot(dirX, dirY)
	if mag == 0 || g.player == nil {
		return
	}
	x := int(math.Floor(g.player.BodyX() + dirX/mag*0.8))
	y := int(math.Floor(g.player.BodyY() + dirY/mag*0.8))
	if shut, locked := g.doorNeedsOpening(x, y); shut && !locked {
		g.openDoor(x, y)
	}
}

func (g *Game) handlePlayerVelocity() {
	if g.player.IsDashing || g.player.Grapple.Active {
		return
	}
	dx, dy := 0.0, 0.0

	// In isometric view each action maps to a diagonal tile-space direction.
	if g.isActionPressed(controls.ActionMoveLeft) {
		dx -= 1
		dy += 1
	}
	if g.isActionPressed(controls.ActionMoveRight) {
		dx += 1
		dy -= 1
	}
	if g.isActionPressed(controls.ActionMoveUp) {
		dx -= 1
		dy -= 1
	}
	if g.isActionPressed(controls.ActionMoveDown) {
		dx += 1
		dy += 1
	}

	// Update facing direction based on horizontal movement
	if dx < 0 {
		g.player.LeftFacing = true
	} else if dx > 0 {
		g.player.LeftFacing = false
	}

	// Only enable velocity mode if a direction is pressed
	if dx != 0 || dy != 0 {
		// Manual movement breaks engagement: without this, ProcessTick's
		// forced-approach (new_adapter.go, "move toward target if out of
		// range and auto-attacking") re-issues an A* path back to the target
		// every single tick this stays true, fighting the player's own input
		// and producing a rubberband. The target itself stays selected (HUD
		// panel/ring persist) — only the forced chase/auto-attack stops.
		g.IsAutoAttacking = false
		g.bumpOpenDoor(dx, dy)
		g.player.MoveController.SetVelocityFromInput(dx, dy)
		g.player.MoveController.Mode = movement.VelocityMode
		mag := math.Hypot(dx, dy)
		if mag != 0 {
			g.player.LastMoveDirX = dx / mag
			g.player.LastMoveDirY = dy / mag
		}
	} else if g.player.MoveController.Mode == movement.VelocityMode {
		// Stop smoothly when keys released
		g.player.MoveController.Stop()
	}
}

func (g *Game) handleGrapple() {
	if g.player == nil {
		return
	}
	g.noteGrappleLatch()
	if g.isActionJustPressed(controls.ActionGrapple) {
		if g.player.IsAbilityLocked("grapple") {
			return
		}
		if g.player.Grapple.Active {
			g.player.CancelGrapple()
		} else if g.player.HasAbility("grapple") {
			g.player.StartGrapple(float64(g.hoverTileX), float64(g.hoverTileY))
		}
	}
}

func (g *Game) handleDash() {
	if g.player == nil {
		return
	}
	if g.player.Grapple.Active {
		return
	}
	if !g.isActionJustPressed(controls.ActionDash) {
		return
	}

	px := g.player.MoveController.InterpX
	py := g.player.MoveController.InterpY

	// Blink: mage movement — teleport toward cursor, wall-safe. 2s cooldown.
	if g.player.HasAbility("blink") {
		if g.player.IsAbilityLocked("blink") {
			return
		}
		blinkInfo := spells.SpellInfo{Name: "blink", Cooldown: 2.0}
		if g.player.Caster.Ready(blinkInfo) && g.handleBlink(g.cursorGround()) {
			g.player.Caster.PutOnCooldown(blinkInfo)
		}
		return
	}

	// Dash: knight movement — directional burst.
	if g.player.HasAbility("dash") && g.player.DashCharges > 0 && !g.player.IsDashing {
		if g.player.IsAbilityLocked("dash") {
			return
		}
		dirX, dirY := 0.0, 0.0
		if g.player.MoveController.Mode == movement.VelocityMode {
			dirX = g.player.MoveController.VelocityX
			dirY = g.player.MoveController.VelocityY
		} else if g.player.MoveController.Mode == movement.PathingMode {
			if g.player.MoveController.Moving {
				dirX = g.player.MoveController.TargetX - px
				dirY = g.player.MoveController.TargetY - py
			} else if len(g.player.MoveController.Path) > 0 {
				next := g.player.MoveController.Path[0]
				dirX = float64(next.X) - px
				dirY = float64(next.Y) - py
			}
		}
		if dirX == 0 && dirY == 0 {
			dirX = g.player.LastMoveDirX
			dirY = g.player.LastMoveDirY
		}
		wasDashing := g.player.IsDashing
		g.player.StartDash(dirX, dirY)
		if g.player.IsDashing && !wasDashing {
			g.ActiveSpells = append(g.ActiveSpells, spells.NewDashBurst(g.player.BodyX(), g.player.BodyY(), g.player.LastMoveDirX, g.player.LastMoveDirY))
		}
	}
}

func (g *Game) handleCombatAdapterInput() {
	if g.CombatAdapt == nil {
		return
	}

	// C key — target nearest enemy.
	if g.isActionJustPressed(controls.ActionTargetNearest) {
		g.CombatAdapt.HandleTargetNearest(g)
	}

	// Space — move to target and begin auto-attacking.
	// Only fires during gameplay, not when menus/dialogues are blocking input
	// (those states return early in handleInputPlaying before we get here).
	if g.isActionJustPressed(controls.ActionMoveToAttack) {
		g.CombatAdapt.HandleMoveToAttack(g)
	}
}

func (g *Game) handleInputGameOver() {
	g.handleLevelHotkeys()
}

// quitGame closes the game. In a browser there is nothing to close, and
// exiting would only freeze the page, so it does nothing there.
func quitGame(code int) {
	if ui.CanQuit {
		os.Exit(code)
	}
}
