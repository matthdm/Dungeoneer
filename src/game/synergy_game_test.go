package game

import (
	"testing"

	"dungeoneer/combat"
	"dungeoneer/entities"
	"dungeoneer/levels"
)

func openLevel(w, h int) *levels.Level {
	lvl := levels.NewEmptyLevel(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			lvl.Tiles[y][x].IsWalkable = true
		}
	}
	return lvl
}

func monsterAt(x, y, hp int) *entities.Monster {
	m := testMonster(hp)
	m.TileX, m.TileY, m.InterpX, m.InterpY = x, y, float64(x), float64(y)
	return m
}

// Collapse and Wildfire reach every other enemy within their radius and in
// sight, and not the target itself, which the engine has already hit.
func TestOnDetonation_SplashesEnemiesInReach(t *testing.T) {
	lvl := openLevel(20, 12)
	for y := 0; y < 12; y++ {
		lvl.Tiles[y][8].IsWalkable = false // a wall east of the target
	}
	target := monsterAt(5, 5, 100)
	near := monsterAt(6, 6, 100)
	far := monsterAt(5, 9, 100)
	walled := monsterAt(9, 5, 100) // close in a straight line, behind the wall
	_ = walled
	behind := monsterAt(7, 5, 100)
	g := &Game{currentLevel: lvl, Monsters: []*entities.Monster{target, near, far, behind}}

	g.onDetonation(combat.Event{
		Type: combat.EventDetonation, Tag: combat.DetCollapse, Source: "chaos_ray",
		Value: 30, Radius: combat.SynergySplashTiles, X: target.BodyX(), Y: target.BodyY(),
	}, target)

	if target.HP != 100 {
		t.Errorf("target HP %d: the splash must not hit the target again", target.HP)
	}
	if near.HP != 70 || behind.HP != 70 {
		t.Errorf("enemies in reach at HP %d and %d, want 70 each", near.HP, behind.HP)
	}
	if far.HP != 100 {
		t.Errorf("enemy 4 tiles away at HP %d, want untouched", far.HP)
	}
	if len(g.synergyPopups) != 1 || g.synergyPopups[0].Text != "COLLAPSE" {
		t.Fatalf("popups = %+v, want one COLLAPSE", g.synergyPopups)
	}

	// A detonation with no radius only shows itself.
	g.onDetonation(combat.Event{Type: combat.EventDetonation, Tag: combat.DetRend, Value: 50, X: 5.5, Y: 5.5}, target)
	if near.HP != 70 {
		t.Errorf("Rend splashed: enemy at HP %d", near.HP)
	}

	for i := 0; i < synergyPopupTicks; i++ {
		g.updateSynergyPopups()
	}
	if len(g.synergyPopups) != 0 {
		t.Errorf("%d popups left after their time", len(g.synergyPopups))
	}
}

// A wall stops the splash.
func TestOnDetonation_WallStopsSplash(t *testing.T) {
	lvl := openLevel(20, 12)
	for y := 0; y < 12; y++ {
		lvl.Tiles[y][6].IsWalkable = false
	}
	target := monsterAt(5, 5, 100)
	walled := monsterAt(7, 5, 100)
	g := &Game{currentLevel: lvl, Monsters: []*entities.Monster{target, walled}}
	g.onDetonation(combat.Event{Tag: combat.DetWildfire, Value: 30, Radius: combat.SynergySplashTiles, X: target.BodyX(), Y: target.BodyY()}, target)
	if walled.HP != 100 {
		t.Errorf("enemy behind a wall at HP %d, want untouched", walled.HP)
	}
}

// A detonation set off by a projectile waits for the projectile to land.
func TestProjectileDetonation_WaitsForLanding(t *testing.T) {
	target := monsterAt(5, 5, 100)
	near := monsterAt(6, 5, 100)
	g := &Game{currentLevel: openLevel(20, 12), Monsters: []*entities.Monster{target, near}}
	proj := &fakeHomer{}
	g.queueProjectileHit(target, 10, "fireball", proj)
	det := combat.Event{Tag: combat.DetWildfire, Source: "fireball", Value: 48, Radius: combat.SynergySplashTiles}
	g.pendingHits[0].det = &det

	g.resolvePendingHits(false)
	if len(g.synergyPopups) != 0 || near.HP != 100 {
		t.Fatalf("the detonation showed before the fireball landed (popups %d, HP %d)", len(g.synergyPopups), near.HP)
	}
	proj.landed = true
	g.resolvePendingHits(false)
	if len(g.synergyPopups) != 1 || g.synergyPopups[0].Text != "WILDFIRE" {
		t.Fatalf("popups = %+v, want one WILDFIRE on landing", g.synergyPopups)
	}
	// 10 from the fireball's own area hit, 48 from Wildfire.
	if near.HP != 100-10-48 {
		t.Errorf("neighbour HP %d, want %d", near.HP, 100-10-48)
	}
}

// The mark shown is the one on the monster it was put on, and no other.
func TestTargetMark_OnlyOnTheMarkedMonster(t *testing.T) {
	a := &NewCombatAdapter{}
	m, other := monsterAt(5, 5, 100), monsterAt(6, 5, 100)
	g := &Game{CombatAdapt: a, TargetedMonster: m}
	a.markTarget = m
	a.combatState.TargetMark, a.combatState.MarkTimer = combat.MarkHexed, 3
	if got := g.targetMark(); got != combat.MarkHexed {
		t.Fatalf("targetMark = %q, want hexed", got)
	}
	g.TargetedMonster = other
	if got := g.targetMark(); got != "" {
		t.Errorf("targetMark = %q on a monster that was never marked", got)
	}
	g.TargetedMonster = m
	a.combatState.MarkTimer = 0
	if got := g.targetMark(); got != "" {
		t.Errorf("targetMark = %q after the mark ran out", got)
	}
}
