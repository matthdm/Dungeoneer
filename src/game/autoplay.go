package game

import (
	"dungeoneer/combat"
	"dungeoneer/coords"
	"dungeoneer/entities"
	"dungeoneer/inventory"
	"dungeoneer/pathing"
	"dungeoneer/spells"
	"dungeoneer/tiles"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// AutoPlay is a developer playtest harness: a simple bot that plays a run
// from the main menu, logs what happened and optionally saves screenshots.
// It exists so a change can be watched and measured without a human at the
// keyboard. Enabled with the -autoplay flag; nil in normal play.
//
// The bot drives the same entry points the player's input does (target a
// monster, press a skill slot, walk a path, open a door, descend), so a run it
// completes is a run a player could complete.
//
// Run it from an empty working directory: saves are written relative to the
// working directory, so this keeps the bot's deaths out of the real save.
type AutoPlay struct {
	ShotDir   string // directory for screenshots; "" disables them
	ShotEvery int    // ticks between screenshots
	MaxTicks  int    // exit after this many ticks
	MaxRuns   int    // exit after this many finished runs
	Explore   bool   // visit every room before taking the exit
	// Loadout, when set, is the artifact build the bot starts each run with
	// (up to six item IDs). The artifacts are added to the collection first.
	Loadout []string
	// Interactive is set when the bot is switched on from the dev menu: when
	// it finishes it hands control back to the player instead of exiting.
	Interactive bool

	tick      int
	runs      int
	shotDue   bool
	done      bool
	shotIndex int
	skillSlot int
	detSeen   int // detonations logged this run
	replan    int
	lastFloor int
	visited   map[int]bool // room index → visited (Explore)
	stuck     int
	lastTX    int
	lastTY    int

	blinks      int
	dashes      int
	goalRoom    int  // room index the bot is walking to (Explore); -1 = none
	vaultDone   bool // the floor's vault has been visited, or cannot be reached
	vaultSeen   bool
	fightTarget *entities.Monster
	fightHP     int
	fightTX     int
	fightTY     int
	fightIdle   int
	ignore      map[*entities.Monster]int // monster → tick until which the bot ignores it

	updateTotal time.Duration
	updateMax   time.Duration
	drawTotal   time.Duration
	drawMax     time.Duration
	frames      int
	dmgTaken    int
	lastHP      int
}

// EnableAutoplay switches the game to bot control.
func (g *Game) EnableAutoplay(a *AutoPlay) {
	if a.ShotEvery <= 0 {
		a.ShotEvery = 300
	}
	if a.MaxTicks <= 0 {
		a.MaxTicks = 60 * 60 * 10
	}
	if a.MaxRuns <= 0 {
		a.MaxRuns = 1
	}
	a.ignore = map[*entities.Monster]int{}
	g.Auto = a
}

func (a *AutoPlay) logf(format string, args ...any) {
	fmt.Printf("[auto t=%6d] %s\n", a.tick, fmt.Sprintf(format, args...))
}

func (a *AutoPlay) finish(g *Game, why string) {
	a.logf("exit: %s", why)
	if a.tick > 0 && a.frames > 0 {
		a.logf("perf: update avg %.2fms max %.2fms | draw avg %.2fms max %.2fms",
			float64(a.updateTotal.Microseconds())/float64(a.tick)/1000,
			float64(a.updateMax.Microseconds())/1000,
			float64(a.drawTotal.Microseconds())/float64(a.frames)/1000,
			float64(a.drawMax.Microseconds())/1000)
	}
	if a.Interactive {
		g.Auto = nil
		g.IsAutoAttacking = false
		g.ShowHint("Autoplay off: " + why)
		return
	}
	os.Exit(0)
}

// ToggleAutoplay switches the bot on or off from inside the game (dev menu).
// Unlike the -autoplay flag this plays on the real save: deaths, wins and
// remnants count.
func (g *Game) ToggleAutoplay() {
	if g.Auto != nil {
		g.Auto.finish(g, "switched off")
		return
	}
	g.EnableAutoplay(&AutoPlay{Interactive: true, Explore: true, MaxTicks: 1 << 30})
	g.ShowHint("Autoplay on")
}

func (a *AutoPlay) status(g *Game) string {
	p := g.player
	alive := 0
	for _, m := range g.Monsters {
		if m != nil && !m.IsDead {
			alive++
		}
	}
	floor, kills := 0, 0
	if g.RunState != nil {
		floor, kills = g.RunState.CurrentFloor, g.RunState.KillCount
	}
	return fmt.Sprintf("floor %d hp %d/%d mana %d/%d lvl %d kills %d gold %d monsters %d dmgTaken %d blinks %d dashes %d bar %v",
		floor, p.HP, p.MaxHP, p.Mana, p.MaxMana, p.Level, kills, p.Gold, alive, a.dmgTaken, a.blinks, a.dashes, p.SpellSlots)
}

// step runs once per Update, before the game's own update.
func (a *AutoPlay) step(g *Game) {
	a.tick++
	if a.tick%a.ShotEvery == 0 {
		a.shotDue = true
	}
	if a.tick >= a.MaxTicks {
		a.finish(g, "max ticks; "+a.status(g))
		return
	}

	switch g.State {
	case StateMainMenu:
		if a.tick > 30 {
			g.loadHub()
		}
		return
	case StateDeathScreen, StateVictoryScreen, StateGameOver:
		if a.done {
			return
		}
		result := "DEATH"
		if g.State == StateVictoryScreen {
			result = "VICTORY"
		}
		a.logf("%s %s", result, a.status(g))
		a.runs++
		a.shotDue = true
		if a.runs >= a.MaxRuns {
			// Give Draw one frame to capture the end screen.
			a.MaxTicks = a.tick + 5
			a.done = true
			return
		}
		g.returnToHub()
		a.lastFloor = 0
		return
	case StatePlaying:
	default:
		return
	}

	p := g.player
	if p == nil {
		return
	}
	if a.lastHP > p.HP {
		a.dmgTaken += a.lastHP - p.HP
	}
	a.lastHP = p.HP

	// Modal panels: dismiss them the way a player in a hurry would.
	if g.DialoguePanel != nil && g.DialoguePanel.Active {
		if a.tick%60 == 0 {
			g.DialoguePanel.Close()
		}
		return
	}
	if g.LoreReader != nil && g.LoreReader.Active {
		if a.tick%60 == 0 {
			a.logf("read lore %q", g.LoreReader.Title())
			g.LoreReader.Close()
		}
		return
	}
	if eventPanelOpen {
		if a.tick%60 == 0 {
			g.closeEventPanel()
		}
		return
	}
	if g.ArtifactLoadout != nil && g.ArtifactLoadout.Visible {
		if a.tick%90 == 0 {
			if g.ArtifactLoadout.OnConfirm != nil {
				loadout := g.ArtifactLoadout.Loadout
				if len(a.Loadout) > 0 {
					loadout = [6]string{}
					for i, id := range a.Loadout {
						if i < len(loadout) {
							loadout[i] = id
							g.Meta.UnlockArtifact(id)
						}
					}
					a.logf("loadout %v", a.Loadout)
				}
				g.ArtifactLoadout.OnConfirm(loadout)
			}
			g.ArtifactLoadout.Visible = false
		}
		return
	}
	if g.IsInHub {
		if a.tick%120 == 0 {
			a.logf("starting run %d", a.runs+1)
			a.dmgTaken = 0
			g.StartRun()
		}
		return
	}
	if g.RunState == nil || !g.RunState.Active {
		return
	}
	if g.Transition != nil && g.Transition.Active() {
		return
	}

	if g.RunState.CurrentFloor != a.lastFloor {
		a.lastFloor = g.RunState.CurrentFloor
		a.visited = map[int]bool{}
		a.goalRoom = -1
		a.vaultDone, a.vaultSeen = false, false
		a.ignore = map[*entities.Monster]int{}
		a.shotDue = true
		a.logf("entered %s biome %s rooms %d", a.status(g), g.FloorCtx.Biome, len(g.currentLevel.Rooms))
		lore := 0
		for _, n := range g.NPCs {
			if loreObjectEntry(n) != "" {
				lore++
			}
		}
		a.logf("lore objects on this floor: %d", lore)
	}

	// Spend level-up points the way a cautious mage would.
	for p.UnspentPoints > 0 {
		if p.UnspentPoints%2 == 0 {
			p.Stats.Vitality++
		} else {
			p.Stats.Intelligence++
		}
		p.UnspentPoints--
		p.RecalculateStats()
	}

	// Fight anything in view.
	if target := a.pickTarget(g); target != nil {
		if g.TargetedMonster != target {
			g.TargetedMonster = target
		}
		g.IsAutoAttacking = true
		a.evade(g)
		// No damage dealt and no ground covered for 3 seconds: the target is
		// out of reach (behind a door, across a gap). Ignore it for a while
		// and get on with the floor.
		if target != a.fightTarget || target.HP != a.fightHP || p.TileX != a.fightTX || p.TileY != a.fightTY {
			a.fightTarget, a.fightHP, a.fightTX, a.fightTY, a.fightIdle = target, target.HP, p.TileX, p.TileY, 0
		} else if a.fightIdle++; a.fightIdle > 180 {
			a.logf("giving up on unreachable %s at (%d,%d)", target.Name, target.TileX, target.TileY)
			a.ignore[target] = a.tick + 900
			g.TargetedMonster = nil
			g.IsAutoAttacking = false
			a.fightIdle = 0
		}
		if a.tick%20 == 0 && len(p.SpellSlots) > 0 {
			a.skillSlot = a.nextSkillSlot(g)
			g.CombatAdapt.HandleSkillActivation(g, a.skillSlot)
		}
		return
	}

	// Stuck detection: same tile for 10 seconds with nothing to fight.
	if p.TileX == a.lastTX && p.TileY == a.lastTY {
		a.stuck++
		if a.stuck == 600 {
			a.logf("STUCK at (%d,%d) %s", p.TileX, p.TileY, a.status(g))
			a.logStuck(g)
			a.shotDue = true
		}
		if a.stuck > 1800 {
			a.finish(g, "stuck for 30s")
			return
		}
	} else {
		a.stuck = 0
		a.lastTX, a.lastTY = p.TileX, p.TileY
	}

	gx, gy, ok := a.pickLoot(g)
	if !ok {
		gx, gy, ok = a.pickGoal(g)
	}
	if !ok {
		return
	}
	// Descend when standing next to the exit.
	if g.ExitEntity != nil && gx == g.ExitEntity.TileX && gy == g.ExitEntity.TileY &&
		absInt(p.TileX-gx) <= 1 && absInt(p.TileY-gy) <= 1 {
		a.logf("descending %s", a.status(g))
		g.advanceFloor()
		return
	}
	a.replan--
	if a.replan > 0 && (p.MoveController.Moving || len(p.MoveController.Path) > 0) {
		return
	}
	a.replan = 30
	a.walkToward(g, gx, gy)
}

// logStuck records what the bot was trying to do when it stopped moving: its
// goal, the path to it, and the state of the tiles around the player. It is
// what tells a bot fault (no goal, no path) from a game fault (a path over a
// tile the player cannot enter).
func (a *AutoPlay) logStuck(g *Game) {
	p, lvl := g.player, g.currentLevel
	gx, gy, ok := a.pickLoot(g)
	what := "loot"
	if !ok {
		gx, gy, ok = a.pickGoal(g)
		what = "goal"
	}
	mc := p.MoveController
	a.logf("  %s (%d,%d) ok=%v | interp (%.2f,%.2f) moving=%v path=%d | boss room %v exit %v",
		what, gx, gy, ok, mc.InterpX, mc.InterpY, mc.Moving, len(mc.Path), g.BossRoom != nil, g.ExitEntity != nil)
	if ok {
		path := a.bfsPath(g, gx, gy)
		a.logf("  bfs path len %d", len(path))
		for i, n := range path {
			if i >= 4 {
				break
			}
			t := lvl.Tile(n.X, n.Y)
			a.logf("    step %d (%d,%d) walkable=%v door=%v doorState=%d", i, n.X, n.Y, t.IsWalkable, t.HasTag(tiles.TagDoor), t.DoorState)
		}
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if t := lvl.Tile(p.TileX+dx, p.TileY+dy); t != nil {
				a.logf("    tile (%d,%d) walkable=%v door=%v doorState=%d sprites=%d", p.TileX+dx, p.TileY+dy, t.IsWalkable, t.HasTag(tiles.TagDoor), t.DoorState, len(t.Sprites))
			}
		}
	}
}

// evade uses the build's movement skill to get out of melee: blink or dash
// directly away from the closest monster that has reached the player.
func (a *AutoPlay) evade(g *Game) {
	p := g.player
	var threat *entities.Monster
	best := 1.8 * 1.8
	for _, m := range g.Monsters {
		if m == nil || m.IsDead || m.Name == "Hero Echo" {
			continue
		}
		dx, dy := m.BodyX()-p.BodyX(), m.BodyY()-p.BodyY()
		if d := dx*dx + dy*dy; d < best {
			best, threat = d, m
		}
	}
	if threat == nil {
		return
	}
	ax, ay := p.BodyX()-threat.BodyX(), p.BodyY()-threat.BodyY()
	if ax == 0 && ay == 0 {
		ax = 1
	}
	switch {
	case p.HasAbility("blink") && !p.IsAbilityLocked("blink"):
		info := spells.SpellInfo{Name: "blink", Cooldown: 2.0}
		if p.Caster.Ready(info) {
			p.Caster.PutOnCooldown(info)
			g.handleBlink(coords.WorldPos{X: p.BodyX() + ax*4, Y: p.BodyY() + ay*4})
			a.blinks++
		}
	case p.HasAbility("dash") && !p.IsAbilityLocked("dash") && p.DashCharges > 0 && !p.IsDashing:
		p.StartDash(ax, ay)
		a.dashes++
	}
}

// pickLoot returns the nearest item drop in view, so the bot walks over to
// what it killed the way a player would.
func (a *AutoPlay) pickLoot(g *Game) (int, int, bool) {
	p := g.player
	if _, _, free := inventory.FirstEmpty(p.Inventory); !free {
		return 0, 0, false
	}
	bx, by, best := 0, 0, -1
	for _, d := range g.ItemDrops {
		if d.Dropped || !g.isTileVisible(d.TileX, d.TileY) {
			continue
		}
		dist := absInt(d.TileX-p.TileX) + absInt(d.TileY-p.TileY)
		if dist > 14 || (best >= 0 && dist >= best) {
			continue
		}
		if a.bfsPath(g, d.TileX, d.TileY) == nil && dist > 0 {
			continue
		}
		bx, by, best = d.TileX, d.TileY, dist
	}
	return bx, by, best >= 0
}

// pickTarget returns the nearest living hostile monster the player can see.
func (a *AutoPlay) pickTarget(g *Game) *entities.Monster {
	var best *entities.Monster
	bestD := 0.0
	for _, m := range g.Monsters {
		if m == nil || m.IsDead || m.Doomed() || m.Name == "Hero Echo" || a.ignore[m] > a.tick {
			continue
		}
		if !g.isTileVisible(m.TileX, m.TileY) {
			continue
		}
		dx, dy := m.BodyX()-g.player.BodyX(), m.BodyY()-g.player.BodyY()
		d := dx*dx + dy*dy
		if d > 10*10 {
			continue
		}
		if best == nil || d < bestD {
			best, bestD = m, d
		}
	}
	return best
}

// pickGoal chooses where to walk: unvisited rooms first when exploring, then
// the exit, or the boss room when there is no exit yet.
func (a *AutoPlay) pickGoal(g *Game) (int, int, bool) {
	p := g.player
	// In the vault: open the chest, then climb back out. The vault is a level
	// of its own, so the floor's room list does not apply down here.
	if v := g.Vault; v != nil && v.Inside {
		if !a.vaultSeen {
			a.vaultSeen, a.shotDue = true, true
			a.logf("in the vault (%d rooms, lore %q) %s", len(v.Level.Rooms), v.LoreID, a.status(g))
		}
		for _, c := range g.Chests {
			if c.Opened || c.Locked {
				continue
			}
			if c.IsPlayerInRange(float64(p.TileX), float64(p.TileY)) {
				g.openChest(c)
				a.logf("opened the vault chest")
				return 0, 0, false
			}
			return c.TileX, c.TileY, true
		}
		a.vaultDone = true
		return a.stairGoal(g, v.Link.BX, v.Link.BY)
	}
	if a.Explore {
		// Stay with the room already chosen until it is reached. Re-picking
		// the nearest room on every re-plan made the bot turn around whenever
		// walking toward one room brought another slightly closer.
		if a.goalRoom >= 0 && a.goalRoom < len(g.currentLevel.Rooms) && !a.visited[a.goalRoom] {
			r := &g.currentLevel.Rooms[a.goalRoom]
			if r.Contains(p.TileX, p.TileY) {
				a.visited[a.goalRoom] = true
			} else if a.bfsPath(g, r.CenterX, r.CenterY) != nil {
				return r.CenterX, r.CenterY, true
			} else {
				a.visited[a.goalRoom] = true
			}
		}
		a.goalRoom = -1
		best, bestD := -1, 0
		for i := range g.currentLevel.Rooms {
			r := &g.currentLevel.Rooms[i]
			if a.visited[i] {
				continue
			}
			if r.Contains(p.TileX, p.TileY) || !g.currentLevel.IsWalkable(r.CenterX, r.CenterY) {
				a.visited[i] = true
				continue
			}
			d := absInt(r.CenterX-p.TileX) + absInt(r.CenterY-p.TileY)
			if best < 0 || d < bestD {
				best, bestD = i, d
			}
		}
		if best >= 0 {
			r := &g.currentLevel.Rooms[best]
			if a.bfsPath(g, r.CenterX, r.CenterY) == nil {
				a.visited[best] = true // unreachable; skip it
			} else {
				a.goalRoom = best
				return r.CenterX, r.CenterY, true
			}
		}
	}
	// The vault: take the stair down once the rooms are done.
	if v := g.Vault; v != nil && a.Explore && !a.vaultDone {
		if p.TileX == v.Link.AX && p.TileY == v.Link.AY || a.bfsPath(g, v.Link.AX, v.Link.AY) != nil {
			return a.stairGoal(g, v.Link.AX, v.Link.AY)
		}
		a.vaultDone = true
	}
	if g.ExitEntity != nil {
		return g.ExitEntity.TileX, g.ExitEntity.TileY, true
	}
	if g.CurrentBoss != nil && !g.CurrentBoss.Monster.IsDead {
		return g.CurrentBoss.Monster.TileX, g.CurrentBoss.Monster.TileY, true
	}
	return 0, 0, false
}

// stairGoal is the goal for taking the stair at (sx, sy). A stair the player
// arrived on does nothing until they step off it, so a bot already standing
// on one walks to the tile beside it first. (Without this a bot that fled the
// vault mid-fight stood on the stair for good: its goal was its own tile.)
func (a *AutoPlay) stairGoal(g *Game, sx, sy int) (int, int, bool) {
	p := g.player
	if p.TileX != sx || p.TileY != sy || g.stairsArmed {
		return sx, sy, true
	}
	for _, d := range [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
		if g.currentLevel.IsWalkable(sx+d[0], sy+d[1]) {
			return sx + d[0], sy + d[1], true
		}
	}
	return sx, sy, true
}

// bfsPath finds a 4-directional path from the player to (gx, gy) that may pass
// through doors, open or not.
func (a *AutoPlay) bfsPath(g *Game, gx, gy int) []pathing.PathNode {
	lvl := g.currentLevel
	w, h := lvl.W, lvl.H
	sx, sy := g.player.TileX, g.player.TileY
	if sx < 0 || sy < 0 || sx >= w || sy >= h || gx < 0 || gy < 0 || gx >= w || gy >= h {
		return nil
	}
	prev := make([]int, w*h)
	for i := range prev {
		prev[i] = -1
	}
	start, goal := sy*w+sx, gy*w+gx
	prev[start] = start
	queue := []int{start}
	for len(queue) > 0 && prev[goal] < 0 {
		cur := queue[0]
		queue = queue[1:]
		cx, cy := cur%w, cur/w
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := cx+d[0], cy+d[1]
			if !lvl.IsPassable(nx, ny) {
				continue
			}
			ni := ny*w + nx
			if prev[ni] >= 0 {
				continue
			}
			prev[ni] = cur
			queue = append(queue, ni)
		}
	}
	if prev[goal] < 0 {
		return nil
	}
	var rev []pathing.PathNode
	for cur := goal; cur != start; cur = prev[cur] {
		rev = append(rev, pathing.PathNode{X: cur % w, Y: cur / w})
	}
	path := make([]pathing.PathNode, len(rev))
	for i := range rev {
		path[i] = rev[len(rev)-1-i]
	}
	return path
}

// walkToward walks the player toward (gx, gy), opening the first closed door
// on the way once the player is beside it.
func (a *AutoPlay) walkToward(g *Game, gx, gy int) {
	path := a.bfsPath(g, gx, gy)
	if len(path) == 0 {
		return
	}
	lvl := g.currentLevel
	for i, n := range path {
		t := lvl.Tile(n.X, n.Y)
		if t == nil || !t.HasTag(tiles.TagDoor) || lvl.IsWalkable(n.X, n.Y) {
			continue
		}
		// Closed or locked door at path[i].
		if i == 0 {
			if !g.openDoor(n.X, n.Y) {
				g.unlockDoor(n.X, n.Y)
			}
			return
		}
		path = path[:i]
		break
	}
	g.player.MoveController.SetPath(path)
}

// afterUpdate and afterDraw record frame costs.
func (a *AutoPlay) afterUpdate(d time.Duration) {
	a.updateTotal += d
	if d > a.updateMax && a.tick > 120 {
		a.updateMax = d
	}
}

func (a *AutoPlay) afterDraw(screen *ebiten.Image, d time.Duration) {
	a.frames++
	a.drawTotal += d
	if d > a.drawMax && a.frames > 120 {
		a.drawMax = d
	}
	if !a.shotDue || a.ShotDir == "" {
		a.shotDue = false
		return
	}
	a.shotDue = false
	a.shotIndex++
	name := filepath.Join(a.ShotDir, fmt.Sprintf("shot_%03d_t%06d.png", a.shotIndex, a.tick))
	f, err := os.Create(name)
	if err != nil {
		a.logf("screenshot: %v", err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, screen); err != nil {
		a.logf("screenshot: %v", err)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// nextSkillSlot picks the spell-bar slot to press. The bot plays for skill
// synergies the way a player would: if the target carries a mark and a skill
// that detonates it is ready, that skill; if it carries none and a ready
// skill leaves a mark another equipped skill detonates, that primer;
// otherwise the next slot in turn.
func (a *AutoPlay) nextSkillSlot(g *Game) int {
	slots := g.player.SpellSlots
	next := (a.skillSlot + 1) % len(slots)
	na, ok := g.CombatAdapt.(*NewCombatAdapter)
	if !ok || g.TargetedMonster == nil {
		return next
	}
	effect := func(i int) (combat.ArtifactEffect, bool) {
		eff, ok := combat.ArtifactEffects[artifactIDForAbility(slots[i])]
		if cd, mapped := na.BarCooldown(i); !ok || eff.IsPassive || !mapped || cd > 0 {
			return eff, false
		}
		return eff, true
	}
	mark := g.targetMark()
	for i := range slots {
		eff, ready := effect(i)
		if !ready {
			continue
		}
		if mark != "" {
			if m, _ := combat.MarkDetonatedBy(eff); m == mark || (mark == combat.MarkExposed && eff.Domain != "shadow") {
				return i
			}
			continue
		}
		left := combat.MarkLeftBy(eff)
		if left == "" {
			continue
		}
		for j := range slots {
			other, ok := combat.ArtifactEffects[artifactIDForAbility(slots[j])]
			if m, _ := combat.MarkDetonatedBy(other); ok && j != i && m == left {
				return i
			}
		}
	}
	return next
}

// noteDetonation logs a detonation and asks for a screenshot of the first few.
func (a *AutoPlay) noteDetonation(ev combat.Event) {
	a.detSeen++
	a.logf("detonation %s by %s (%d)", ev.Tag, ev.Source, ev.Value)
	if a.detSeen <= 6 {
		a.shotDue = true
	}
}
