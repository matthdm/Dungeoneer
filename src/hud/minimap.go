package hud

import (
	"image"
	"image/color"

	"dungeoneer/levels"
	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	minimapTileSize = 4 // pixels per tile on minimap
	minimapPadding  = 8 // screen edge padding
)

// Minimap renders a small room-level overview in a screen corner.
type Minimap struct {
	Visible bool
}

// ToggleOnKeyPress checks for M key and toggles visibility.
func (m *Minimap) ToggleOnKeyPress() {
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		m.Visible = !m.Visible
	}
}

// Draw renders the minimap if visible.
// rooms: all rooms on the current level.
// seenTiles: [y][x] bool grid from Game.SeenTiles.
// playerTX, playerTY: player tile position.
// exitTX, exitTY: exit portal tile position (-1,-1 if unknown).
// screenW, screenH: screen dimensions for corner placement.
func (m *Minimap) Draw(
	screen *ebiten.Image,
	rooms []levels.Room,
	seenTiles [][]bool,
	playerTX, playerTY int,
	exitTX, exitTY int,
	screenW, screenH int,
) {
	if !m.Visible || len(rooms) == 0 {
		return
	}

	// Find level bounds from rooms.
	minX, minY, maxX, maxY := 9999, 9999, 0, 0
	for _, r := range rooms {
		if r.X < minX {
			minX = r.X
		}
		if r.Y < minY {
			minY = r.Y
		}
		if r.X+r.W > maxX {
			maxX = r.X + r.W
		}
		if r.Y+r.H > maxY {
			maxY = r.Y + r.H
		}
	}

	mapW := (maxX - minX) * minimapTileSize
	mapH := (maxY - minY) * minimapTileSize

	// Clamp to reasonable size.
	const maxMapPx = 160
	scaleX, scaleY := 1.0, 1.0
	if mapW > maxMapPx {
		scaleX = float64(maxMapPx) / float64(mapW)
	}
	if mapH > maxMapPx {
		scaleY = float64(maxMapPx) / float64(mapH)
	}
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}

	tilePixels := int(float64(minimapTileSize) * scale)
	if tilePixels < 1 {
		tilePixels = 1
	}

	renderW := (maxX - minX) * tilePixels
	renderH := (maxY - minY) * tilePixels

	// Position: bottom-right corner.
	// Top right, clear of the orbs and the skill bar.
	originX := screenW - renderW - minimapPadding - 8
	originY := minimapPadding + 30
	_ = screenH

	frame := image.Rect(originX-6, originY-6, originX+renderW+6, originY+renderH+6)
	skin.PanelLite(screen, frame, skin.Bronze)

	// Draw seen rooms.
	for _, r := range rooms {
		seen := false
		for ty := r.Y; ty < r.Y+r.H && !seen; ty++ {
			for tx := r.X; tx < r.X+r.W && !seen; tx++ {
				if ty < len(seenTiles) && tx < len(seenTiles[ty]) && seenTiles[ty][tx] {
					seen = true
				}
			}
		}
		if !seen {
			continue
		}
		rx := originX + (r.X-minX)*tilePixels
		ry := originY + (r.Y-minY)*tilePixels
		rw := max(r.W*tilePixels, 1)
		rh := max(r.H*tilePixels, 1)
		room := image.Rect(rx, ry, rx+rw, ry+rh)
		skin.Fill(screen, room, color.NRGBA{112, 98, 80, 235})
		if rw > 2 && rh > 2 {
			skin.Outline(screen, room, 1, color.NRGBA{58, 48, 38, 255})
		}
	}

	// Exit: a gold diamond.
	if exitTX >= 0 && exitTY >= 0 {
		ex := originX + (exitTX-minX)*tilePixels + tilePixels/2
		ey := originY + (exitTY-minY)*tilePixels + tilePixels/2
		skin.Diamond(screen, float32(ex), float32(ey), 4, skin.GoldBright)
	}

	// Player: a white dot with a dark rim.
	px := originX + (playerTX-minX)*tilePixels + tilePixels/2
	py := originY + (playerTY-minY)*tilePixels + tilePixels/2
	skin.Circle(screen, float32(px), float32(py), 3.5, color.NRGBA{0, 0, 0, 255})
	skin.Circle(screen, float32(px), float32(py), 2.5, color.NRGBA{255, 255, 255, 255})
}
