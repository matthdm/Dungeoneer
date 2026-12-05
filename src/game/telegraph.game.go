package game

import (
	"dungeoneer/entities"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

// This file draws what an enemy is about to do, so that a hit the player takes
// is one they could have seen coming: a ground ring or aim line while an
// attack winds up, and a mark over the head while an enemy is noticing,
// engaging or searching. The state itself lives in entities (perception.go,
// attack.go); everything here is drawn from world points through
// groundToScreen / bodyToScreen.

// engagedCueTicks is how long the "!" stays up after an enemy engages.
const engagedCueTicks = 30

// cueVisible reports whether cues for this monster should be drawn: it is
// alive, on the map and in the player's field of view, like its sprite.
func (g *Game) cueVisible(m *entities.Monster) bool {
	if m == nil || m.IsDead {
		return false
	}
	if m.TileX < 0 || m.TileY < 0 || m.TileX >= g.currentLevel.W || m.TileY >= g.currentLevel.H {
		return false
	}
	return g.isTileVisible(m.TileX, m.TileY)
}

// windupColor runs from amber at the start of a wind-up to red at the strike,
// growing more opaque as it goes.
func windupColor(progress float64) color.NRGBA {
	return color.NRGBA{
		R: 255,
		G: uint8(190 - 150*progress),
		B: uint8(40 - 10*progress),
		A: uint8(110 + 145*progress),
	}
}

// drawEnemyGroundCues draws attack wind-ups on the floor. Call it before the
// actors are drawn so bodies stand on top of the marks.
func (g *Game) drawEnemyGroundCues(target *ebiten.Image, scale, cx, cy float64) {
	if g.currentLevel == nil || g.player == nil {
		return
	}
	for _, m := range g.Monsters {
		if !g.cueVisible(m) || m.AttackState.Phase != entities.AttackWindup {
			continue
		}
		progress := m.WindupProgress()
		c := windupColor(progress)
		width := float32(1 + 2*progress)
		def := m.AttackState.Def()

		switch def.Kind {
		case entities.AttackMelee:
			// Outer ring: the reach of the swing. Inner ring: grows out to
			// meet it, arriving as the swing lands.
			g.drawWorldCircle(target, m.BodyX(), m.BodyY(), def.HitRange, scale, cx, cy, c, width, false)
			g.drawWorldCircle(target, m.BodyX(), m.BodyY(), def.HitRange*progress, scale, cx, cy, c, 1, false)
		case entities.AttackProjectile:
			// Aimed when it is loosed, so the line follows the player.
			g.drawAimLine(target, m.BodyX(), m.BodyY(), g.player.BodyX(), g.player.BodyY(), scale, cx, cy, c, width)
		case entities.AttackSpell:
			// Aimed when the wind-up began: the line and mark do not move.
			g.drawAimLine(target, m.BodyX(), m.BodyY(), m.AttackState.AimX, m.AttackState.AimY, scale, cx, cy, c, width)
			g.drawWorldCircle(target, m.AttackState.AimX, m.AttackState.AimY, 0.5, scale, cx, cy, c, width, false)
		}
	}
}

// drawAimLine draws a body-height line between two world points.
func (g *Game) drawAimLine(target *ebiten.Image, x1, y1, x2, y2, scale, cx, cy float64, c color.NRGBA, width float32) {
	sx1, sy1 := g.bodyToScreen(x1, y1, scale, cx, cy)
	sx2, sy2 := g.bodyToScreen(x2, y2, scale, cx, cy)
	vector.StrokeLine(target, float32(sx1), float32(sy1), float32(sx2), float32(sy2), width, c, false)
}

// drawEnemyAlertCues draws the mark over an enemy's head: "?" while it is
// noticing the player or searching for them, "!" for a moment when it engages.
// Call it after the actors are drawn.
func (g *Game) drawEnemyAlertCues(target *ebiten.Image, scale, cx, cy float64) {
	if g.currentLevel == nil {
		return
	}
	for _, m := range g.Monsters {
		if !g.cueVisible(m) {
			continue
		}
		a := &m.Awareness
		var mark string
		var c color.NRGBA
		switch a.State {
		case entities.AlertNoticing:
			// Fades in over the reaction delay.
			t := 1.0
			if a.Senses.ReactionTicks > 0 {
				t = float64(a.StateTicks) / float64(a.Senses.ReactionTicks)
			}
			if t > 1 {
				t = 1
			}
			mark, c = "?", color.NRGBA{255, 220, 60, uint8(100 + 155*t)}
		case entities.AlertEngaged:
			if a.StateTicks >= engagedCueTicks {
				continue
			}
			fade := 1.0
			if left := engagedCueTicks - a.StateTicks; left < 10 {
				fade = float64(left) / 10
			}
			mark, c = "!", color.NRGBA{255, 60, 40, uint8(255 * fade)}
		case entities.AlertSearching:
			mark, c = "?", color.NRGBA{170, 180, 200, 190}
		default:
			continue
		}
		x, y := g.overheadTextPos(m.BodyX(), m.BodyY(), scale, cx, cy)
		// overheadTextPos is nudged for two-digit numbers; one glyph sits 3px
		// further right. Lift it a glyph-height clear of damage numbers.
		text.Draw(target, mark, basicfont.Face7x13, int(x)+3, int(y)-10, c)
	}
}
