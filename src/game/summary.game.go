package game

import (
	"image"
	"image/color"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
)

// summaryRow is one line of a summary screen. An empty label is a gap.
type summaryRow struct {
	label, value string
	clr          color.NRGBA // value colour; zero means the default
}

// drawSummary draws the layout the death, victory and load screens share: a
// large title, a framed list of label/value rows and a row of key hints.
func drawSummary(screen *ebiten.Image, title string, titleClr color.NRGBA, rows []summaryRow, hints ...string) {
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
	skin.Veil(screen, 0.72)

	const rowH = 24
	bodyH := 28
	for _, r := range rows {
		if r.label == "" {
			bodyH += 12
		} else {
			bodyH += rowH
		}
	}
	panel := skin.Centered(w, h+60, 440, bodyH)
	titleY := panel.Min.Y - 84

	skin.TextCentered(screen, title, skin.Display, w/2, titleY, titleClr)
	skin.Rule(screen, w/2-220, titleY+62, 440)

	if len(rows) > 0 {
		skin.Panel(screen, panel)
		y := panel.Min.Y + 16
		for _, r := range rows {
			if r.label == "" {
				skin.RulePlain(screen, panel.Min.X+24, y+5, panel.Dx()-48)
				y += 12
				continue
			}
			clr := r.clr
			if clr.A == 0 {
				clr = skin.Parchment
			}
			skin.Text(screen, r.label, skin.Body, panel.Min.X+28, y, skin.Dim)
			skin.TextRight(screen, r.value, skin.Bold, panel.Max.X-28, y, clr)
			y += rowH
		}
	}
	skin.HintsCentered(screen, w/2, panel.Max.Y+22, hints...)
}

// drawHintLabel draws a short prompt ("[E] Descend") centred on a point in
// the world, on a small dark plate so it reads over any floor.
func drawHintLabel(screen *ebiten.Image, msg string, x, y int) {
	tw := skin.Width(msg, skin.Body)
	// x is where the old debug-font hint began; keep the text starting there.
	r := image.Rect(x-8, y-4, x+tw+8, y+skin.LineHeight(skin.Body)+3)
	skin.PanelLite(screen, r, skin.GoldDim)
	skin.Text(screen, msg, skin.Body, x, y, skin.Parchment)
}
