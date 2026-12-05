package hud

import (
	"image"
	"image/color"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
)

// BossHealthBar renders a wide health bar at the top of the screen for boss fights.
type BossHealthBar struct {
	Name         string
	Title        string
	MaxHP        int
	CurrentHP    int
	PhaseMarkers []float64 // HP% markers showing phase thresholds
	Visible      bool
}

// Draw renders the boss bar at the top-center of the screen.
func (b *BossHealthBar) Draw(screen *ebiten.Image, screenW int) {
	if !b.Visible || b.MaxHP <= 0 {
		return
	}

	barW := screenW * 55 / 100
	x := (screenW - barW) / 2
	y := 58

	// Name and title above the bar.
	skin.TextCentered(screen, b.Name, skin.Heading, screenW/2, y-44, skin.GoldBright)
	if b.Title != "" {
		skin.TextCentered(screen, b.Title, skin.Small, screenW/2, y-20, skin.Dim)
	}

	hpPct := float64(b.CurrentHP) / float64(b.MaxHP)
	if hpPct < 0 {
		hpPct = 0
	}
	bar := image.Rect(x, y, x+barW, y+14)
	skin.Outline(screen, bar.Inset(-2), 2, skin.Bronze)
	skin.Outline(screen, bar.Inset(-3), 1, color.NRGBA{0, 0, 0, 255})
	c := bossBarColor(hpPct)
	skin.Bar(screen, bar, hpPct, color.NRGBA{c.R, c.G, c.B, 255})

	// Phase markers (notches).
	for _, pct := range b.PhaseMarkers {
		mx := x + int(pct*float64(barW))
		skin.Fill(screen, image.Rect(mx-1, y-3, mx+1, y+17), skin.GoldBright)
	}
	// End caps.
	skin.Diamond(screen, float32(x-4), float32(y+7), 7, skin.Gold)
	skin.Diamond(screen, float32(x+barW+4), float32(y+7), 7, skin.Gold)
}

// bossBarColor returns a fill color based on HP percentage.
func bossBarColor(pct float64) color.RGBA {
	switch {
	case pct > 0.6:
		return color.RGBA{180, 30, 30, 255} // deep red
	case pct > 0.25:
		return color.RGBA{200, 120, 20, 255} // orange
	default:
		return color.RGBA{200, 40, 40, 255} // bright red
	}
}
