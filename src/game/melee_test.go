package game

import (
	"math"
	"testing"

	"dungeoneer/entities"
	"dungeoneer/movement"
	"dungeoneer/spells"
)

func meleeTestGame() *Game {
	p := &entities.Player{TileX: 5, TileY: 5, MoveController: movement.NewMovementController(5), Damage: 10, HP: 100, MaxHP: 100}
	p.MoveController.InterpX, p.MoveController.InterpY = 5, 5
	p.Caster = spells.NewCaster()
	return &Game{player: p, ScreenShake: &ScreenShake{}}
}

func meleeTestMonster(x, y int) *entities.Monster {
	m := &entities.Monster{TileX: x, TileY: y, InterpX: float64(x), InterpY: float64(y), HP: 1000, MaxHP: 1000, Role: "melee", AttackRate: 60}
	m.AttackState.Phase = entities.AttackWindup
	return m
}

// The combo runs sweep, sweep, slam; a swing during or just after a dash is
// the dash strike, once per dash, and opens the combo at its second hit.
func TestSlashCombo_OrderAndDashStrike(t *testing.T) {
	g := meleeTestGame()
	p := g.player
	swing := func() int {
		p.Caster.Cooldowns = map[string]float64{}
		before := len(g.ActiveSpells)
		g.handleSlashCombo(p.BodyX()+1, p.BodyY())
		if len(g.ActiveSpells) != before+1 {
			t.Fatal("no swing")
		}
		return g.ActiveSpells[before].(*spells.SlashArc).ComboHit
	}
	for i, want := range []int{0, 1, spells.SlashFinisher, 0} {
		if got := swing(); got != want {
			t.Fatalf("swing %d is hit %d, want %d", i, got, want)
		}
	}

	p.IsDashing = true
	g.updateDashStrike(1.0 / 60)
	if got := swing(); got != spells.SlashThrust {
		t.Fatalf("a swing out of a dash is hit %d, want the dash strike", got)
	}
	g.updateDashStrike(1.0 / 60)
	if got := swing(); got != 1 {
		t.Errorf("the swing after a dash strike is hit %d, want the combo's second (and no second strike from one dash)", got)
	}

	// The window stays open for a moment after the dash, then shuts.
	p.IsDashing = false
	for i := 0; i < 5; i++ {
		g.updateDashStrike(1.0 / 60)
	}
	p.IsDashing = true
	g.updateDashStrike(1.0 / 60)
	p.IsDashing = false
	g.updateDashStrike(0.1)
	if g.nextSlashHit() != spells.SlashThrust {
		t.Error("0.1 s after a dash the dash strike is gone")
	}
	g.updateDashStrike(dashStrikeWindow)
	if g.nextSlashHit() == spells.SlashThrust {
		t.Error("the dash strike is still there well after the dash")
	}
}

// A swing that connects holds the world, marks every body it struck and
// lunges the knight; only the finisher and the dash strike break a wind-up;
// a swing at nothing does none of it.
func TestSwingFeel_HitStopStaggerAndLunge(t *testing.T) {
	g := meleeTestGame()
	p := g.player
	near := meleeTestMonster(6, 5)
	g.Monsters = []*entities.Monster{near}

	p.Caster.Cooldowns = map[string]float64{}
	g.handleSlashCombo(p.BodyX()+1, p.BodyY()) // sweep 1
	sweep := g.ActiveSpells[0].(*spells.SlashArc)
	if len(sweep.HitTargets) != 1 || near.HP != 990 {
		t.Fatalf("sweep struck %d bodies, monster hp %d; want 1 and 990", len(sweep.HitTargets), near.HP)
	}
	if g.hitStop != hitStopSweep {
		t.Errorf("hit-stop %d after a sweep that connected, want %d", g.hitStop, hitStopSweep)
	}
	if !p.Anim.Lunging() {
		t.Error("the knight did not lunge into the swing")
	}
	if near.AttackState.Phase != entities.AttackWindup {
		t.Error("an ordinary sweep broke the monster's wind-up")
	}

	p.Caster.Cooldowns = map[string]float64{}
	g.handleSlashCombo(p.BodyX()+1, p.BodyY()) // sweep 2
	p.Caster.Cooldowns = map[string]float64{}
	g.handleSlashCombo(p.BodyX()+1, p.BodyY()) // the slam
	if near.AttackState.Phase != entities.AttackRecover {
		t.Error("the finisher did not break the monster's wind-up")
	}
	if g.hitStop > hitStopMax {
		t.Errorf("hit-stop %d, over the cap of %d", g.hitStop, hitStopMax)
	}
	if len(g.synergyPopups) != 1 || g.synergyPopups[0].Text != "STAGGER" {
		t.Errorf("popups %+v, want one STAGGER", g.synergyPopups)
	}

	// Nothing in reach: no hold.
	g2 := meleeTestGame()
	g2.handleSlashCombo(g2.player.BodyX()+1, g2.player.BodyY())
	if g2.hitStop != 0 {
		t.Errorf("hit-stop %d after a swing at empty air", g2.hitStop)
	}
}

// The dash strike reaches further than a sweep, along a narrow line.
func TestDashStrike_LongAndNarrow(t *testing.T) {
	s := spells.NewSlashArc(spells.SpellInfo{}, 5.5, 5.5, 0, spells.SlashThrust)
	if !s.IsInArc(5.5+2.6, 5.5) {
		t.Error("the dash strike misses a target 2.6 tiles straight ahead")
	}
	if s.IsInArc(5.5+3.0, 5.5) {
		t.Error("the dash strike hits past its reach")
	}
	side := 25 * math.Pi / 180
	if s.IsInArc(5.5+math.Cos(side)*2, 5.5+math.Sin(side)*2) {
		t.Error("the dash strike hits a target 25 degrees off its line")
	}
	if sweep := spells.NewSlashArc(spells.SpellInfo{}, 5.5, 5.5, 0, 0); sweep.IsInArc(5.5+2.6, 5.5) {
		t.Error("a sweep reaches as far as the dash strike")
	}
}

// One of the engine's automatic swings is drawn: an arc at the target with a
// cut on it, alternating sweeps, never the slam.
func TestAutoSwing_DrawsASweepAtTheTarget(t *testing.T) {
	g := meleeTestGame()
	for i := 0; i < 4; i++ {
		g.autoSwing(6.5, 5.5)
		s := g.ActiveSpells[i].(*spells.SlashArc)
		if s.ComboHit != 0 && s.ComboHit != 1 {
			t.Fatalf("automatic swing %d is drawn as hit %d", i, s.ComboHit)
		}
		if i > 0 && s.ComboHit == g.ActiveSpells[i-1].(*spells.SlashArc).ComboHit {
			t.Errorf("automatic swings %d and %d are the same sweep", i-1, i)
		}
		if len(s.HitTargets) != 1 || s.HitTargets[0] != (spells.Point{X: 6.5, Y: 5.5}) {
			t.Errorf("automatic swing %d cuts %v, want the target", i, s.HitTargets)
		}
		if !s.IsInArc(6.5, 5.5) {
			t.Errorf("automatic swing %d is not aimed at its target", i)
		}
	}
}

// An afterimage list never grows past its cap, and empties itself.
func TestGhosts_CappedAndFade(t *testing.T) {
	g := meleeTestGame()
	for i := 0; i < 100; i++ {
		g.addGhost(1, 1, 1, 0.2)
	}
	if len(g.ghosts) != ghostMax {
		t.Fatalf("%d ghosts, want the cap of %d", len(g.ghosts), ghostMax)
	}
	for i := 0; i < 20; i++ {
		g.updateGhosts(1.0 / 60)
	}
	if len(g.ghosts) != 0 {
		t.Errorf("%d ghosts a third of a second after their life of 0.2 s", len(g.ghosts))
	}
}
