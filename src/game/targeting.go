package game

import (
	"image"
	"dungeoneer/ui/skin"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// drawTargetRing draws a pulsing red ring on the floor around the targeted
// monster's feet (its BodyCenter() in world space).
func (g *Game) drawTargetRing(target *ebiten.Image, scale, cx, cy float64) {
	if g.TargetedMonster == nil || g.TargetedMonster.IsDead {
		return
	}
	m := g.TargetedMonster

	gx, gy := g.groundToScreen(m.BodyX(), m.BodyY(), scale, cx, cy)
	sx, sy := float32(gx), float32(gy)

	// Horizontal radius in screen pixels: 0.5 tiles wide in iso space.
	ts := float64(g.currentLevel.TileSize)
	rx := float32(ts * 0.5 * scale)
	// Iso projection halves the Y axis, so vertical radius is ~half horizontal.
	ry := rx * 0.5

	// Pulse: simple sine wave on game tick.
	pulse := float32(0.7 + 0.3*math.Sin(float64(g.gameTick)*0.18))
	alpha := uint8(200 * pulse)

	ringColor := color.NRGBA{R: 220, G: 40, B: 40, A: alpha}

	// Draw an ellipse approximated by line segments.
	const segments = 32
	var prevX, prevY float32
	for i := 0; i <= segments; i++ {
		t := 2 * math.Pi * float64(i) / float64(segments)
		ex := sx + rx*float32(math.Cos(t))
		ey := sy + ry*float32(math.Sin(t))
		if i > 0 {
			vector.StrokeLine(target, prevX, prevY, ex, ey, 1.5, ringColor, false)
		}
		prevX, prevY = ex, ey
	}
}

// drawTargetPanel draws the target health/name panel at the top-center of the screen.
// Called from drawPlaying during the UI layer draw (after HUD, before toast).
//
// Panel: 280px wide, 36px tall, centered horizontally, 8px from top.
// Shows: monster name (left-aligned), health bar (right section).
func (g *Game) drawTargetPanel(screen *ebiten.Image) {
	if g.TargetedMonster == nil {
		return
	}
	m := g.TargetedMonster

	const panelW = 300
	const panelH = 42
	panelX := (g.w - panelW) / 2
	panelY := 10
	skin.PanelLite(screen, image.Rect(panelX, panelY, panelX+panelW, panelY+panelH), skin.Blood)

	hpPct := 1.0
	if m.MaxHP > 0 {
		hpPct = math.Max(0, math.Min(1.0, float64(m.HP)/float64(m.MaxHP)))
	}
	skin.Bar(screen, image.Rect(panelX+8, panelY+panelH-16, panelX+panelW-8, panelY+panelH-7), hpPct, color.NRGBA{190, 36, 30, 255})

	// Name on the left, level on the right.
	skin.Text(screen, skin.Fit(m.Name, skin.Bold, panelW-80), skin.Bold, panelX+10, panelY+5, skin.Parchment)
	if m.Level > 0 {
		skin.TextRight(screen, fmt.Sprintf("Level %d", m.Level), skin.Small, panelX+panelW-10, panelY+7, skin.Dim)
	}

	// Kill streak counter drawn inside the panel (bottom-right corner).
	g.drawKillStreak(screen)
}

// drawKillStreak draws the current kill streak counter.
// It is called from drawTargetPanel which is already in the draw loop.
// Colour escalation: white (3–4), orange (5–9), red (10+).
func (g *Game) drawKillStreak(screen *ebiten.Image) {
	if g.KillStreak < 3 {
		return
	}

	label := fmt.Sprintf("x%d", g.KillStreak)

	var col color.NRGBA
	switch {
	case g.KillStreak >= 10:
		col = color.NRGBA{R: 220, G: 40, B: 40, A: 255} // red
	case g.KillStreak >= 5:
		col = color.NRGBA{R: 255, G: 160, B: 30, A: 255} // orange
	default:
		col = color.NRGBA{R: 240, G: 240, B: 240, A: 255} // white
	}

	// A small chip beside the target panel.
	chipX := (g.w+300)/2 + 8
	chipY := 10
	chipW := skin.Width(label, skin.Bold) + 16
	skin.PanelLite(screen, image.Rect(chipX, chipY, chipX+chipW, chipY+24), col)
	skin.Text(screen, label, skin.Bold, chipX+8, chipY+3, col)
}
