package ui

import (
	"fmt"
	"image"
	"image/color"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
)

// listWindow draws the window the hub's list screens share (shop, upgrades,
// echo shrine, lore library): the screen dimmed, a titled panel in the
// middle, and a rule above the footer. It returns the window and the area
// left for rows.
func listWindow(screen *ebiten.Image, sw, sh int, title string) (win, body image.Rectangle) {
	skin.Veil(screen, 0.6)
	win = skin.Centered(sw, sh, 780, 540)
	body = skin.PanelTitled(screen, win, title)
	body.Max.Y -= 30
	skin.RulePlain(screen, win.Min.X+18, body.Max.Y+4, win.Dx()-36)
	return win, body
}

// listFooterY is where a list window's hint row is drawn.
func listFooterY(win image.Rectangle) int { return win.Max.Y - 32 }

// drawRemnants draws the hub currency in a list window's title bar.
func drawRemnants(screen *ebiten.Image, win image.Rectangle, remnants int) {
	txt := fmt.Sprintf("%d", remnants)
	right := win.Max.X - 22
	skin.TextRight(screen, txt, skin.Bold, right, win.Min.Y+16, skin.GoldBright)
	x := right - skin.Width(txt, skin.Bold) - 12
	skin.Diamond(screen, float32(x), float32(win.Min.Y+25), 6, color.NRGBA{176, 120, 255, 255})
	skin.TextRight(screen, "Remnants", skin.Small, x-12, win.Min.Y+18, skin.Dim)
}

// listRow draws the backing of one row and returns where its text starts.
func listRow(screen *ebiten.Image, r image.Rectangle, selected bool) (x, y int) {
	if selected {
		skin.SelectRow(screen, r)
	} else {
		skin.Fill(screen, r, color.NRGBA{255, 240, 210, 7})
	}
	return r.Min.X + 14, r.Min.Y + 6
}
