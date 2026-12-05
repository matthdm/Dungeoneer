package game

import (
	"image/color"
	"math"

	"dungeoneer/entities"
	"dungeoneer/spells"
)

// Melee, as it is felt. The slash combo's rules are in handleSlashCombo and
// spells.SlashComboHits; this file is what makes a swing land: the knight
// lunges into it, the world holds for a few frames when steel meets something,
// the struck enemy is thrown back (entities.Anim), the finisher and the dash
// strike knock enemies out of the attacks they are winding up, and the
// engine's automatic swings are drawn like the ones the player clicks.

const (
	// Hit-stop: updates the world holds still when a swing connects.
	hitStopSweep    = 2
	hitStopFinisher = 4
	hitStopThrust   = 3
	hitStopKill     = 1 // added when the swing kills
	hitStopMax      = 6

	meleeLungeTiles    = 0.30 // how far the knight's sprite goes into a swing
	meleeLungeFinisher = 0.18 // the slam is planted, not thrown
	meleeLungeThrust   = 0.55
	meleeLungeSec      = 0.20
	meleeHitShake      = 1.2

	// dashStrikeWindow is how long after a dash a swing is still a dash strike.
	dashStrikeWindow = 0.25
)

var (
	staggerColor    = color.NRGBA{215, 215, 225, 255}
	dashStrikeColor = color.NRGBA{130, 215, 255, 255}
)

// addHitStop holds the world for some updates, up to hitStopMax.
func (g *Game) addHitStop(ticks int) {
	g.hitStop = min(g.hitStop+ticks, hitStopMax)
}

// nextSlashHit is the hit of the combo the next swing will be: the dash
// strike if the knight is dashing or has only just stopped, else the combo's
// own next hit.
func (g *Game) nextSlashHit() int {
	if g.dashStrikeT > 0 {
		return spells.SlashThrust
	}
	if hit := g.player.ComboHit; hit >= 0 && hit <= spells.SlashFinisher {
		return hit
	}
	return 0
}

// updateDashStrike keeps the dash strike's window open while the knight
// dashes and for a moment after.
func (g *Game) updateDashStrike(dt float64) {
	if g.player == nil {
		return
	}
	if g.player.IsDashing {
		if !g.dashStrikeUsed {
			g.dashStrikeT = dashStrikeWindow
		}
		return
	}
	g.dashStrikeT = math.Max(0, g.dashStrikeT-dt)
	if g.dashStrikeT == 0 {
		g.dashStrikeUsed = false
	}
}

// faceToward turns the player's sprite to face a world direction.
func (g *Game) faceToward(dx, dy float64) {
	if side := dx - dy; side != 0 {
		g.player.LeftFacing = side < 0
	}
}

// swingFeel is everything a swing does besides its damage. hit is the index
// into SlashComboHits, struck the monsters it hit and kills how many of them
// died.
func (g *Game) swingFeel(slash *spells.SlashArc, struck []*entities.Monster, kills int) {
	p := g.player
	dx, dy := math.Cos(slash.DirAngle), math.Sin(slash.DirAngle)
	g.faceToward(dx, dy)
	reach := meleeLungeTiles
	stop := hitStopSweep
	switch slash.ComboHit {
	case spells.SlashFinisher:
		reach, stop = meleeLungeFinisher, hitStopFinisher
	case spells.SlashThrust:
		reach, stop = meleeLungeThrust, hitStopThrust
	}
	p.Anim.Lunge(dx, dy, reach, meleeLungeSec)

	if len(struck) == 0 {
		return
	}
	if kills > 0 {
		stop += hitStopKill
	}
	g.addHitStop(stop)
	if slash.ComboHit != spells.SlashFinisher { // the slam shakes when it marks the floor
		g.TriggerShake(meleeHitShake)
	}

	// The heavy hits break an enemy's attack.
	if slash.ComboHit == spells.SlashFinisher || slash.ComboHit == spells.SlashThrust {
		for _, m := range struck {
			if m.Stagger() {
				g.popup(m.BodyX(), m.BodyY(), "STAGGER", staggerColor)
			}
		}
	}
	if slash.ComboHit == spells.SlashThrust {
		g.popup(p.BodyX(), p.BodyY(), "DASH STRIKE", dashStrikeColor)
	}
}

// popup floats a word up from a world point, like a detonation's name.
func (g *Game) popup(wx, wy float64, word string, clr color.NRGBA) {
	g.synergyPopups = append(g.synergyPopups, synergyPopup{X: wx, Y: wy, Text: word, Clr: clr, Ticks: synergyPopupTicks, MaxTicks: synergyPopupTicks})
}

// autoSwing draws one of the combat engine's automatic melee attacks: the
// engine has dealt the damage to the target at (tx, ty); this is the swing
// that did it. The two sweeps alternate; the slam and the thrust are kept for
// the swings the player throws.
func (g *Game) autoSwing(tx, ty float64) {
	p := g.player
	bx, by := p.BodyX(), p.BodyY()
	dx, dy := tx-bx, ty-by
	if dx == 0 && dy == 0 {
		return
	}
	g.autoSwingHit = 1 - g.autoSwingHit
	slash := spells.NewSlashArc(spells.SpellInfo{Name: "slash_combo"}, bx, by, math.Atan2(dy, dx), g.autoSwingHit)
	slash.HitTargets = append(slash.HitTargets, spells.Point{X: tx, Y: ty})
	g.ActiveSpells = append(g.ActiveSpells, slash)
	g.faceToward(dx, dy)
	p.Anim.Lunge(dx, dy, meleeLungeTiles, meleeLungeSec)
	g.addHitStop(1)
	if spells.OnSpellImpact != nil {
		spells.OnSpellImpact(tx, ty, "iron")
	}
}
