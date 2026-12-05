package spells

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Shared pieces of the spell polish pass: the light a spell throws on the
// floor, the mark it leaves there, and two drawing helpers.

// Glow is light a spell throws on the tiles around a world ground point.
type Glow struct {
	X, Y     float64
	Radius   float64 // tiles
	R, G, B  float32
	Strength float32 // 0..1 and a little over for a flash
}

// Glower is a spell that lights the floor while it lives. AppendGlows adds
// this frame's lights to dst and returns it, so the caller can reuse a buffer.
type Glower interface {
	AppendGlows(dst []Glow) []Glow
}

// GroundMarker is a spell that scorches the floor. TakeGroundMark reports the
// mark once, the first time it is called after the spell has struck.
type GroundMarker interface {
	TakeGroundMark() (x, y, radius float64, ok bool)
}

// easeOut runs 0..1 fast at first and settles (cubic).
func easeOut(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := 1 - t
	return 1 - u*u*u
}

func clamp01(t float64) float64 {
	return math.Max(0, math.Min(1, t))
}

func alpha8(a float64) uint8 {
	return uint8(255 * clamp01(a))
}

// strokeGlow draws a line of light: a wide soft halo, a coloured body and a
// thin near-white core. width is the body's width in screen pixels.
func strokeGlow(screen *ebiten.Image, x1, y1, x2, y2, width float32, col color.NRGBA, alpha float64) {
	halo := col
	halo.A = alpha8(alpha * 0.22)
	vector.StrokeLine(screen, x1, y1, x2, y2, width*3, halo, true)
	body := col
	body.A = alpha8(alpha * 0.85)
	vector.StrokeLine(screen, x1, y1, x2, y2, width, body, true)
	core := color.NRGBA{R: 255, G: 255, B: 255, A: alpha8(alpha)}
	vector.StrokeLine(screen, x1, y1, x2, y2, max(1, width*0.4), core, true)
}

// groundRingSegments is how many straight pieces a ground ring is drawn with.
const groundRingSegments = 20

// strokeGroundRing draws a circle of the given radius (tiles) lying on the
// floor around the world ground point (wx, wy). Every vertex is projected, so
// the ring is the true isometric ellipse of that circle.
func strokeGroundRing(screen *ebiten.Image, wx, wy, radius float64, tileSize int, camX, camY, camScale, cx, cy float64, width float32, col color.NRGBA) {
	if radius <= 0 || col.A == 0 {
		return
	}
	px, py := screenCoordsFromWorldTile(wx+radius, wy, tileSize, camX, camY, camScale, cx, cy)
	for i := 1; i <= groundRingSegments; i++ {
		a := 2 * math.Pi * float64(i) / groundRingSegments
		qx, qy := screenCoordsFromWorldTile(wx+radius*math.Cos(a), wy+radius*math.Sin(a), tileSize, camX, camY, camScale, cx, cy)
		vector.StrokeLine(screen, float32(px), float32(py), float32(qx), float32(qy), width, col, true)
		px, py = qx, qy
	}
}

// softDotSize is the side of the soft light sprite, in pixels.
const softDotSize = 64

var softDotImg *ebiten.Image

// softDot returns a shared white disc whose brightness falls off smoothly to
// nothing at its edge. It is built once.
func softDot() *ebiten.Image {
	if softDotImg != nil {
		return softDotImg
	}
	pix := make([]byte, softDotSize*softDotSize*4)
	c := float64(softDotSize-1) / 2
	for y := 0; y < softDotSize; y++ {
		for x := 0; x < softDotSize; x++ {
			d := math.Hypot(float64(x)-c, float64(y)-c) / c
			k := clamp01(1 - d)
			v := uint8(255 * k * k)
			i := (y*softDotSize + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, v, v
		}
	}
	softDotImg = ebiten.NewImage(softDotSize, softDotSize)
	softDotImg.WritePixels(pix)
	return softDotImg
}

// DrawSoftDot adds a soft round light of the given radius (screen pixels) at a
// screen point. It only ever brightens what is under it.
func DrawSoftDot(screen *ebiten.Image, x, y, radius float64, col color.NRGBA, alpha float64) {
	if radius <= 0 || alpha <= 0 {
		return
	}
	a := float32(clamp01(alpha))
	k := radius * 2 / softDotSize
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x-radius, y-radius)
	op.ColorScale.Scale(float32(col.R)/255*a, float32(col.G)/255*a, float32(col.B)/255*a, a)
	op.Blend = ebiten.BlendLighter
	op.Filter = ebiten.FilterLinear
	screen.DrawImage(softDot(), op)
}

// fanSegments is the most pieces a floor fan is drawn with.
const fanSegments = 24

var (
	fanVerts   [fanSegments + 2]ebiten.Vertex
	fanIndices [fanSegments * 3]uint16
	fanOpts    = ebiten.DrawTrianglesOptions{Blend: ebiten.BlendLighter}
)

func setVertex(v *ebiten.Vertex, x, y float64, col color.NRGBA, alpha float64) {
	a := float32(clamp01(alpha))
	v.DstX, v.DstY = float32(x), float32(y)
	v.SrcX, v.SrcY = 0, 0
	v.ColorR, v.ColorG, v.ColorB, v.ColorA = float32(col.R)/255*a, float32(col.G)/255*a, float32(col.B)/255*a, a
}

// fillGroundFan adds light to a wedge of floor: the part of the circle of the
// given radius (tiles) around the world ground point (wx, wy) between the
// angles from and to (radians, world space). The light is centreAlpha at the
// centre and rimAlpha at the rim. Every vertex is projected, so the wedge on
// screen is the wedge on the floor.
func fillGroundFan(screen *ebiten.Image, wx, wy, radius, from, to float64, tileSize int, camX, camY, camScale, cx, cy float64, col color.NRGBA, centreAlpha, rimAlpha float64) {
	if radius <= 0 {
		return
	}
	n := int(math.Ceil(math.Abs(to-from) / (2 * math.Pi) * fanSegments))
	n = max(2, min(n, fanSegments))
	sx, sy := screenCoordsFromWorldTile(wx, wy, tileSize, camX, camY, camScale, cx, cy)
	setVertex(&fanVerts[0], sx, sy, col, centreAlpha)
	for i := 0; i <= n; i++ {
		a := from + (to-from)*float64(i)/float64(n)
		px, py := screenCoordsFromWorldTile(wx+radius*math.Cos(a), wy+radius*math.Sin(a), tileSize, camX, camY, camScale, cx, cy)
		setVertex(&fanVerts[i+1], px, py, col, rimAlpha)
	}
	for i := 0; i < n; i++ {
		fanIndices[i*3], fanIndices[i*3+1], fanIndices[i*3+2] = 0, uint16(i+1), uint16(i+2)
	}
	screen.DrawTriangles(fanVerts[:n+2], fanIndices[:n*3], aoePixel(), &fanOpts)
}

// hash01 turns an index and a seed into a steady number in [0, 1): the same
// inputs always give the same answer, so an effect can scatter its pieces
// without storing them.
func hash01(i int, seed float64) float64 {
	v := math.Sin(float64(i)*12.9898+seed*78.233) * 43758.5453
	return v - math.Floor(v)
}
