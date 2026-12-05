package ui

import (
	"image"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
)

const toastDuration = 3.0

// Toast is a transient text overlay shown for toastDuration seconds then faded.
type Toast struct {
	Message string
	TTL     float64
}

// NewToast creates a toast with the default display duration.
func NewToast(msg string) *Toast {
	return &Toast{Message: msg, TTL: toastDuration}
}

// Update ticks the toast TTL down by dt seconds. Returns true when expired.
func (t *Toast) Update(dt float64) bool {
	t.TTL -= dt
	return t.TTL <= 0
}

// Draw renders the toast above the skill bar, fading out at the end.
// Draw draws the toast centred, with its top edge at top.
func (t *Toast) Draw(screen *ebiten.Image, screenW, top int) {
	if t.TTL <= 0 {
		return
	}
	alpha := 1.0
	if t.TTL < 0.5 {
		alpha = t.TTL / 0.5
	}
	// Slides down a little as it appears.
	rise := 0
	if age := toastDuration - t.TTL; age < 0.2 {
		rise = -int((0.2 - age) / 0.2 * 10)
	}

	const padX, padY = 18, 9
	textW := skin.Width(t.Message, skin.Body)
	panelW := textW + padX*2
	panelH := skin.LineHeight(skin.Body) + padY*2
	panelX := (screenW - panelW) / 2
	panelY := top + rise

	r := image.Rect(panelX, panelY, panelX+panelW, panelY+panelH)
	skin.PanelLiteAlpha(screen, r, skin.Gold, alpha)
	skin.Text(screen, t.Message, skin.Body, panelX+padX, panelY+padY, skin.Alpha(skin.Parchment, alpha))
}
