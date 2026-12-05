package game

import (
	"image/color"
	"math"
	"strings"

	"dungeoneer/combat"
	"dungeoneer/entities"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

// Skill synergies, game side. The combat engine owns the rules (combat/
// synergy.go): which skill leaves which mark and which skill detonates it.
// This file shows them: the mark's name over the marked enemy, the
// detonation's name bursting off it with a shake, and the damage Collapse and
// Wildfire do to the enemies around the target, which the single-target
// engine cannot reach.

// synergyPopup is a detonation's name floating up from where it happened.
type synergyPopup struct {
	X, Y     float64 // world point (a body centre)
	Text     string
	Clr      color.NRGBA
	Ticks    int
	MaxTicks int
}

const (
	synergyPopupTicks = 70
	synergyShake      = 4.0
)

// synergyColor is the colour of a mark or of the detonation that consumes it.
func synergyColor(name string) color.NRGBA {
	switch name {
	case combat.MarkBurning, combat.DetOverload:
		return color.NRGBA{255, 150, 60, 255}
	case combat.MarkCharged, combat.DetCollapse:
		return color.NRGBA{130, 190, 255, 255}
	case combat.MarkHexed, combat.DetRend:
		return color.NRGBA{200, 120, 255, 255}
	case combat.MarkStaggered, combat.DetEntangle:
		return color.NRGBA{215, 215, 225, 255}
	case combat.MarkRooted, combat.DetWildfire:
		return color.NRGBA{130, 230, 120, 255}
	case combat.MarkExposed, combat.DetAmbush:
		return color.NRGBA{255, 225, 120, 255}
	}
	return color.NRGBA{255, 255, 255, 255}
}

// targetMark returns the synergy mark on the targeted monster, or "".
func (g *Game) targetMark() string {
	na, ok := g.CombatAdapt.(*NewCombatAdapter)
	if !ok || g.TargetedMonster == nil || g.TargetedMonster != na.markTarget || na.combatState.MarkTimer <= 0 {
		return ""
	}
	return na.combatState.TargetMark
}

// noteExternalHit tells the combat engine that a skill run outside it hit the
// current target, so the hit detonates or leaves a mark like any other.
func (g *Game) noteExternalHit(artifactID string, damage int) {
	if na, ok := g.CombatAdapt.(*NewCombatAdapter); ok {
		na.pendingActions = append(na.pendingActions, combat.Action{
			Type: combat.ActionExternalHit, Tag: artifactID, Value: damage,
		})
	}
}

// notePrimaryHit tells the combat engine the click attack struck the current
// target, so a worn passive that burns on a weapon hit applies to it.
func (g *Game) notePrimaryHit() {
	if na, ok := g.CombatAdapt.(*NewCombatAdapter); ok {
		na.pendingActions = append(na.pendingActions, combat.Action{Type: combat.ActionPrimaryHit})
	}
}

// passiveDamageMult is what the worn passives multiply a click attack by.
func (g *Game) passiveDamageMult() float64 {
	if na, ok := g.CombatAdapt.(*NewCombatAdapter); ok {
		return combat.PassiveDamageMult(&na.combatState)
	}
	return 1
}

// onDetonation shows a detonation and deals what it does to the enemies
// around the target m (which may have died from the hit, or be nil).
func (g *Game) onDetonation(ev combat.Event, m *entities.Monster) {
	clr := synergyColor(ev.Tag)
	g.synergyPopups = append(g.synergyPopups, synergyPopup{
		X: ev.X, Y: ev.Y, Clr: clr, MaxTicks: synergyPopupTicks,
		Text: strings.ToUpper(combat.DetonationLabel(ev.Tag)),
	})
	g.TriggerShake(synergyShake)
	if g.Auto != nil {
		g.Auto.noteDetonation(ev)
	}
	if g.Particles != nil && g.currentLevel != nil {
		sx, sy := g.bodyToWindow(ev.X, ev.Y)
		g.Particles.Emit(sx, sy, 36, float32(clr.R)/255, float32(clr.G)/255, float32(clr.B)/255)
	}
	if ev.Radius <= 0 || ev.Value <= 0 {
		return
	}
	// Collapse and Wildfire: every other enemy within reach, in sight of the
	// point of impact.
	for _, other := range g.Monsters {
		if other == nil || other.IsDead || other == m {
			continue
		}
		if math.Hypot(other.BodyX()-ev.X, other.BodyY()-ev.Y) > ev.Radius {
			continue
		}
		if !g.hasLineOfSight(int(math.Floor(ev.X)), int(math.Floor(ev.Y)), other.TileX, other.TileY) {
			continue
		}
		if other.TakeDamage(ev.Value, &g.HitMarkers, &g.DamageNumbers) {
			g.handleMonsterDeath(other)
		}
	}
}

func (g *Game) updateSynergyPopups() {
	n := 0
	for _, p := range g.synergyPopups {
		p.Ticks++
		if p.Ticks < p.MaxTicks {
			g.synergyPopups[n] = p
			n++
		}
	}
	g.synergyPopups = g.synergyPopups[:n]
}

// drawSynergy draws the mark on the targeted enemy and the detonation names.
func (g *Game) drawSynergy(target *ebiten.Image, scale, cx, cy float64) {
	if g.currentLevel == nil {
		return
	}
	if mark := g.targetMark(); mark != "" {
		m := g.TargetedMonster
		label := combat.MarkLabel(mark)
		x, y := g.overheadTextPos(m.BodyX(), m.BodyY(), scale, cx, cy)
		x -= float64(len(label)*7)/2 - 6
		y -= 14
		clr := synergyColor(mark)
		// A pip beside the name, so a mark reads at a glance even when the
		// text is small.
		vector.DrawFilledCircle(target, float32(x-7), float32(y-4), 3, clr, true)
		text.Draw(target, label, basicfont.Face7x13, int(x)+1, int(y)+1, color.NRGBA{0, 0, 0, 200})
		text.Draw(target, label, basicfont.Face7x13, int(x), int(y), clr)
	}
	for _, p := range g.synergyPopups {
		t := float64(p.Ticks) / float64(p.MaxTicks)
		x, y := g.overheadTextPos(p.X, p.Y, scale, cx, cy)
		y -= 26 + 28*t
		// Larger than a damage number: it starts big and settles.
		size := 2.0 - 0.6*math.Min(t*4, 1)
		alpha := 1.0
		if t > 0.6 {
			alpha = (1 - t) / 0.4
		}
		drawScaledText(target, p.Text, x+6, y, size, color.NRGBA{0, 0, 0, uint8(200 * alpha)}, 1)
		clr := p.Clr
		clr.A = uint8(255 * alpha)
		drawScaledText(target, p.Text, x+6, y, size, clr, 0)
	}
}

// synergyTextImg is scratch space for drawScaledText.
var synergyTextImg *ebiten.Image

// drawScaledText draws s centred on x, scaled, with its baseline at y. off
// shifts it down and right, for a drop shadow.
func drawScaledText(dst *ebiten.Image, s string, x, y, size float64, clr color.NRGBA, off float64) {
	if s == "" {
		return
	}
	w := len(s) * 7
	if synergyTextImg == nil || synergyTextImg.Bounds().Dx() < w {
		synergyTextImg = ebiten.NewImage(max(w, 112), 16)
	}
	synergyTextImg.Clear()
	text.Draw(synergyTextImg, s, basicfont.Face7x13, 0, 12, color.White)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(size, size)
	op.GeoM.Translate(x-float64(w)*size/2+off, y-12*size+off)
	op.ColorScale.ScaleWithColor(clr)
	dst.DrawImage(synergyTextImg, op)
}
