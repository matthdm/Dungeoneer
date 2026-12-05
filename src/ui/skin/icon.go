package skin

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Icon draws an item or skill icon centred in r, as large as r allows.
func Icon(dst *ebiten.Image, img *ebiten.Image, r image.Rectangle, alpha float32) {
	var cs ebiten.ColorScale
	cs.ScaleAlpha(alpha)
	IconTinted(dst, img, r, cs)
}

// IconTinted is Icon with a colour scale, for a drained or locked icon.
func IconTinted(dst *ebiten.Image, img *ebiten.Image, r image.Rectangle, cs ebiten.ColorScale) {
	if img == nil {
		return
	}
	// Icons come in several sizes and many sit in a corner of a larger
	// transparent canvas: draw the painted part, scaled to fill the socket.
	b := iconArt(img)
	if b.Empty() {
		return
	}
	room := r.Dx()
	if h := r.Dy(); h < room {
		room = h
	}
	side := b.Dx()
	if b.Dy() > side {
		side = b.Dy()
	}
	scale := float64(room) / float64(side)
	if scale > 1 {
		scale = math.Floor(scale) // whole multiples keep pixel art crisp
	}
	w, h := float64(b.Dx())*scale, float64(b.Dy())*scale
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(math.Round(float64(r.Min.X)+(float64(r.Dx())-w)/2), math.Round(float64(r.Min.Y)+(float64(r.Dy())-h)/2))
	op.ColorScale = cs
	if scale < 1 {
		op.Filter = ebiten.FilterLinear
	}
	dst.DrawImage(img.SubImage(b).(*ebiten.Image), &op)
}

// iconArtCache holds, per icon, the rectangle that is actually painted.
var iconArtCache = map[*ebiten.Image]image.Rectangle{}

// iconArt returns the painted part of an icon. It reads the pixels once per
// icon and remembers the answer.
func iconArt(img *ebiten.Image) image.Rectangle {
	if r, ok := iconArtCache[img]; ok {
		return r
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	px := make([]byte, 4*w*h)
	img.ReadPixels(px)
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if px[4*(y*w+x)+3] < 16 {
				continue
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	r := image.Rectangle{}
	if maxX >= 0 {
		r = image.Rect(minX, minY, maxX+1, maxY+1).Add(b.Min)
	}
	iconArtCache[img] = r
	return r
}
