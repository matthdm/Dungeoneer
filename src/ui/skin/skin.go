// Package skin is the one look shared by every menu, panel and HUD element:
// the fonts, the palette and the pieces a screen is built from (framed
// panels, recessed slots, rules, buttons, bars).
//
// It depends on Ebiten only, so ui, hud and game can all draw with it.
// Nothing here reads input or holds state between frames beyond caches.
//
// Text positions are the top-left corner of the line, not the baseline, so a
// call reads the same as the debug-font calls it replaced.
package skin

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Palette. Warm, dark and low in saturation, with gold for what matters and
// blood red for what is selected.
var (
	Ink        = color.NRGBA{12, 10, 10, 255}    // deepest background
	Stone      = color.NRGBA{30, 25, 22, 255}    // panel face, top
	StoneDeep  = color.NRGBA{15, 12, 12, 255}    // panel face, bottom
	Recess     = color.NRGBA{8, 7, 8, 235}       // inside a slot or list
	Gold       = color.NRGBA{214, 178, 104, 255} // titles, frame highlights
	GoldBright = color.NRGBA{255, 226, 150, 255} // hover, selected text
	GoldDim    = color.NRGBA{128, 100, 58, 255}  // inner frame lines, rules
	Bronze     = color.NRGBA{164, 126, 70, 255}  // frame body
	BronzeDark = color.NRGBA{70, 50, 28, 255}    // frame shade
	Parchment  = color.NRGBA{226, 214, 190, 255} // body text
	Dim        = color.NRGBA{150, 138, 120, 255} // secondary text
	Faint      = color.NRGBA{98, 90, 80, 255}    // disabled text, empty slots
	Blood      = color.NRGBA{150, 24, 18, 255}   // selection, danger
	BloodDeep  = color.NRGBA{70, 12, 10, 255}
	Good       = color.NRGBA{120, 210, 110, 255}
	Bad        = color.NRGBA{230, 90, 80, 255}
	Mana       = color.NRGBA{110, 160, 255, 255}
	Shadow     = color.NRGBA{0, 0, 0, 200}
)

var (
	initOnce sync.Once
	white    *ebiten.Image // 1x1 opaque white, the source for flat triangles
	grain    *ebiten.Image // tileable speckle laid over panel faces
	stud     *ebiten.Image // corner ornament

	// Scratch buffers for DrawTriangles; reused so drawing a panel does not
	// allocate.
	triV   []ebiten.Vertex
	triI   []uint16
	triOpt ebiten.DrawTrianglesOptions
)

const (
	grainSize = 128
	studSize  = 13
)

func ensure() {
	initOnce.Do(func() {
		white = ebiten.NewImage(3, 3)
		white.Fill(color.White)
		white = white.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)

		// Grain: sparse light and dark specks. Fixed seed, so the surface is
		// the same every launch.
		rng := rand.New(rand.NewSource(7))
		pix := make([]byte, grainSize*grainSize*4)
		for i := 0; i < grainSize*grainSize; i++ {
			v := rng.Float64()
			var r, g, b, a byte
			switch {
			case v < 0.30: // dark speck
				a = byte(10 + rng.Intn(34))
			case v > 0.78: // light speck (premultiplied warm white)
				a = byte(4 + rng.Intn(14))
				r, g, b = a, byte(int(a)*92/100), byte(int(a)*80/100)
			}
			pix[i*4], pix[i*4+1], pix[i*4+2], pix[i*4+3] = r, g, b, a
		}
		grain = ebiten.NewImage(grainSize, grainSize)
		grain.WritePixels(pix)

		// Corner stud: a small gold diamond with a dark rim and a highlight.
		sp := make([]byte, studSize*studSize*4)
		c := float64(studSize-1) / 2
		for y := 0; y < studSize; y++ {
			for x := 0; x < studSize; x++ {
				d := math.Abs(float64(x)-c) + math.Abs(float64(y)-c)
				var col color.NRGBA
				switch {
				case d > c+0.5:
					continue
				case d > c-1.2:
					col = color.NRGBA{20, 14, 8, 255}
				default:
					// Lit from the top left.
					t := (float64(x) + float64(y)) / (2 * c) // 0 top-left .. 2 bottom-right
					col = lerp(GoldBright, BronzeDark, clamp01(t*0.62))
				}
				i := (y*studSize + x) * 4
				sp[i], sp[i+1], sp[i+2], sp[i+3] = col.R, col.G, col.B, 255
			}
		}
		stud = ebiten.NewImage(studSize, studSize)
		stud.WritePixels(sp)

		triOpt.AntiAlias = false
	})
	ensureFaces()
}

var facesOnce sync.Once

// ensureFaces loads the fonts. It is separate from ensure because measuring
// and wrapping text must work where no image can be made (in unit tests).
func ensureFaces() { facesOnce.Do(loadFaces) }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func lerp(a, b color.NRGBA, t float64) color.NRGBA {
	return color.NRGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: uint8(float64(a.A) + (float64(b.A)-float64(a.A))*t),
	}
}

// Alpha returns c with its opacity multiplied by a (0..1).
func Alpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(float64(c.A) * clamp01(a))
	return c
}

// Mix blends a toward b by t (0..1).
func Mix(a, b color.NRGBA, t float64) color.NRGBA { return lerp(a, b, clamp01(t)) }

func setVertex(v *ebiten.Vertex, x, y float32, c color.NRGBA) {
	a := float32(c.A) / 255
	v.DstX, v.DstY = x, y
	v.SrcX, v.SrcY = 1, 1
	v.ColorR = float32(c.R) / 255 * a
	v.ColorG = float32(c.G) / 255 * a
	v.ColorB = float32(c.B) / 255 * a
	v.ColorA = a
}

// quad appends a four-colour rectangle (corners in the order top-left,
// top-right, bottom-right, bottom-left) to the scratch buffers.
func quad(x0, y0, x1, y1 float32, tl, tr, br, bl color.NRGBA) {
	n := uint16(len(triV))
	triV = append(triV, ebiten.Vertex{}, ebiten.Vertex{}, ebiten.Vertex{}, ebiten.Vertex{})
	setVertex(&triV[n], x0, y0, tl)
	setVertex(&triV[n+1], x1, y0, tr)
	setVertex(&triV[n+2], x1, y1, br)
	setVertex(&triV[n+3], x0, y1, bl)
	triI = append(triI, n, n+1, n+2, n, n+2, n+3)
}

func flush(dst *ebiten.Image) {
	if len(triI) > 0 {
		dst.DrawTriangles(triV, triI, white, &triOpt)
	}
	triV, triI = triV[:0], triI[:0]
}

// Fill draws a flat rectangle.
func Fill(dst *ebiten.Image, r image.Rectangle, c color.NRGBA) {
	ensure()
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), c, c, c, c)
	flush(dst)
}

// GradientV fills r from top to bottom.
func GradientV(dst *ebiten.Image, r image.Rectangle, top, bottom color.NRGBA) {
	ensure()
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), top, top, bottom, bottom)
	flush(dst)
}

// GradientH fills r from left to right.
func GradientH(dst *ebiten.Image, r image.Rectangle, left, right color.NRGBA) {
	ensure()
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), left, right, right, left)
	flush(dst)
}

// Outline draws a rectangle's border, t pixels thick, inside r.
func Outline(dst *ebiten.Image, r image.Rectangle, t int, c color.NRGBA) {
	ensure()
	x0, y0, x1, y1 := float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y)
	ft := float32(t)
	quad(x0, y0, x1, y0+ft, c, c, c, c)
	quad(x0, y1-ft, x1, y1, c, c, c, c)
	quad(x0, y0+ft, x0+ft, y1-ft, c, c, c, c)
	quad(x1-ft, y0+ft, x1, y1-ft, c, c, c, c)
	flush(dst)
}

// bevel draws a border lit from the top left: the top and left edges in hi,
// the bottom and right in lo.
func bevel(r image.Rectangle, t int, hi, lo color.NRGBA) {
	x0, y0, x1, y1 := float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y)
	ft := float32(t)
	quad(x0, y0, x1, y0+ft, hi, hi, hi, hi)
	quad(x0, y0+ft, x0+ft, y1, hi, hi, lo, lo)
	quad(x0+ft, y1-ft, x1, y1, lo, lo, lo, lo)
	quad(x1-ft, y0+ft, x1, y1-ft, hi, hi, lo, lo)
}

// drawGrain tiles the speckle over r.
func drawGrain(dst *ebiten.Image, r image.Rectangle) {
	triV, triI = triV[:0], triI[:0]
	for y := r.Min.Y; y < r.Max.Y; y += grainSize {
		for x := r.Min.X; x < r.Max.X; x += grainSize {
			w, h := grainSize, grainSize
			if x+w > r.Max.X {
				w = r.Max.X - x
			}
			if y+h > r.Max.Y {
				h = r.Max.Y - y
			}
			n := uint16(len(triV))
			for i := 0; i < 4; i++ {
				dx, dy := 0, 0
				if i == 1 || i == 2 {
					dx = w
				}
				if i >= 2 {
					dy = h
				}
				triV = append(triV, ebiten.Vertex{
					DstX: float32(x + dx), DstY: float32(y + dy),
					SrcX: float32(dx), SrcY: float32(dy),
					ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1,
				})
			}
			triI = append(triI, n, n+1, n+2, n, n+2, n+3)
		}
	}
	if len(triI) > 0 {
		dst.DrawTriangles(triV, triI, grain, &triOpt)
	}
	triV, triI = triV[:0], triI[:0]
}

// Veil darkens the whole screen behind a panel, heavier toward the edges.
// strength is 0..1; 0.55 suits a panel over the game.
func Veil(dst *ebiten.Image, strength float64) {
	ensure()
	b := dst.Bounds()
	x0, y0, x1, y1 := float32(b.Min.X), float32(b.Min.Y), float32(b.Max.X), float32(b.Max.Y)
	mx, my := (x0+x1)/2, (y0+y1)/2
	edge := color.NRGBA{4, 3, 5, uint8(255 * clamp01(strength+0.25))}
	mid := color.NRGBA{4, 3, 5, uint8(255 * clamp01(strength))}
	quad(x0, y0, mx, my, edge, edge, mid, edge)
	quad(mx, y0, x1, my, edge, edge, edge, mid)
	quad(mx, my, x1, y1, mid, edge, edge, edge)
	quad(x0, my, mx, y1, edge, mid, edge, edge)
	flush(dst)
}

// Panel draws a framed window: a drop shadow, a dark grained face, a bronze
// bevelled frame with an inner line, and a stud at each corner.
func Panel(dst *ebiten.Image, r image.Rectangle) {
	ensure()
	// Drop shadow.
	for i := 3; i >= 1; i-- {
		s := r.Inset(-i * 3).Add(image.Pt(0, 4))
		a := color.NRGBA{0, 0, 0, uint8(26)}
		quad(float32(s.Min.X), float32(s.Min.Y), float32(s.Max.X), float32(s.Max.Y), a, a, a, a)
	}
	// Face.
	face := r.Inset(3)
	top, bot := Alpha(Stone, 0.97), Alpha(StoneDeep, 0.97)
	quad(float32(face.Min.X), float32(face.Min.Y), float32(face.Max.X), float32(face.Max.Y), top, top, bot, bot)
	flush(dst)
	drawGrain(dst, face)

	// Soft darkening toward the frame so the face reads as recessed.
	const vg = 22
	dark, clear := color.NRGBA{0, 0, 0, 110}, color.NRGBA{}
	fx0, fy0, fx1, fy1 := float32(face.Min.X), float32(face.Min.Y), float32(face.Max.X), float32(face.Max.Y)
	quad(fx0, fy0, fx1, fy0+vg, dark, dark, clear, clear)
	quad(fx0, fy1-vg, fx1, fy1, clear, clear, dark, dark)
	quad(fx0, fy0, fx0+vg, fy1, dark, clear, clear, dark)
	quad(fx1-vg, fy0, fx1, fy1, clear, dark, dark, clear)

	// Frame: black edge, bevelled bronze, black edge, gap, thin inner line.
	black := color.NRGBA{0, 0, 0, 255}
	bevel(r, 1, black, black)
	bevel(r.Inset(1), 2, Mix(Bronze, GoldBright, 0.35), BronzeDark)
	bevel(r.Inset(3), 1, black, black)
	bevel(r.Inset(7), 1, Alpha(GoldDim, 0.55), Alpha(GoldDim, 0.30))
	flush(dst)

	// Corner studs sit over the frame's corners.
	for i := 0; i < 4; i++ {
		x, y := r.Min.X-2, r.Min.Y-2
		if i == 1 || i == 2 {
			x = r.Max.X - studSize + 2
		}
		if i >= 2 {
			y = r.Max.Y - studSize + 2
		}
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(x), float64(y))
		dst.DrawImage(stud, &op)
	}
}

// TitleBarH is the height PanelTitled reserves for the title and its rule.
const TitleBarH = 46

// PanelTitled draws a Panel with a centred small-caps title and a rule under
// it, and returns the area left for content.
func PanelTitled(dst *ebiten.Image, r image.Rectangle, title string) image.Rectangle {
	Panel(dst, r)
	TextCentered(dst, title, Heading, (r.Min.X+r.Max.X)/2, r.Min.Y+13, Gold)
	Rule(dst, r.Min.X+18, r.Min.Y+TitleBarH-8, r.Dx()-36)
	return image.Rect(r.Min.X+16, r.Min.Y+TitleBarH, r.Max.X-16, r.Max.Y-14)
}

// PanelLite is the small frame for tooltips, toasts and context menus: a
// dark face with a single thin border in the given colour.
func PanelLite(dst *ebiten.Image, r image.Rectangle, border color.NRGBA) {
	PanelLiteAlpha(dst, r, border, 1)
}

// PanelLiteAlpha is PanelLite at the given opacity, for things that fade.
func PanelLiteAlpha(dst *ebiten.Image, r image.Rectangle, border color.NRGBA, a float64) {
	ensure()
	s := r.Add(image.Pt(2, 3))
	sh := Alpha(color.NRGBA{0, 0, 0, 90}, a)
	quad(float32(s.Min.X), float32(s.Min.Y), float32(s.Max.X), float32(s.Max.Y), sh, sh, sh, sh)
	top, bot := Alpha(color.NRGBA{26, 22, 22, 245}, a), Alpha(color.NRGBA{12, 10, 12, 245}, a)
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), top, top, bot, bot)
	black := Alpha(color.NRGBA{0, 0, 0, 255}, a)
	border = Alpha(border, a)
	bevel(r, 1, black, black)
	bevel(r.Inset(1), 1, border, Mix(border, black, 0.45))
	flush(dst)
}

// Centered returns a w by h rectangle in the middle of a sw by sh screen,
// shrunk to leave a margin when the screen is smaller.
func Centered(sw, sh, w, h int) image.Rectangle {
	if w > sw-24 {
		w = sw - 24
	}
	if h > sh-24 {
		h = sh - 24
	}
	x, y := (sw-w)/2, (sh-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// Rule draws a horizontal divider that fades out at both ends, with a small
// diamond at its centre.
func Rule(dst *ebiten.Image, x, y, w int) {
	ensure()
	clear := Alpha(GoldDim, 0)
	mid := float32(x) + float32(w)/2
	fy := float32(y)
	quad(float32(x), fy, mid, fy+1, clear, GoldDim, GoldDim, clear)
	quad(mid, fy, float32(x+w), fy+1, GoldDim, clear, clear, GoldDim)
	flush(dst)
	Diamond(dst, float32(mid), fy+0.5, 4, Gold)
}

// RulePlain draws a divider without the diamond.
func RulePlain(dst *ebiten.Image, x, y, w int) {
	ensure()
	clear := Alpha(GoldDim, 0)
	mid := float32(x) + float32(w)/2
	fy := float32(y)
	quad(float32(x), fy, mid, fy+1, clear, GoldDim, GoldDim, clear)
	quad(mid, fy, float32(x+w), fy+1, GoldDim, clear, clear, GoldDim)
	flush(dst)
}

// Diamond draws a filled diamond of half-size s centred on (cx, cy).
func Diamond(dst *ebiten.Image, cx, cy, s float32, c color.NRGBA) {
	ensure()
	n := uint16(len(triV))
	triV = append(triV, ebiten.Vertex{}, ebiten.Vertex{}, ebiten.Vertex{}, ebiten.Vertex{})
	setVertex(&triV[n], cx, cy-s, c)
	setVertex(&triV[n+1], cx+s, cy, c)
	setVertex(&triV[n+2], cx, cy+s, Mix(c, color.NRGBA{0, 0, 0, c.A}, 0.45))
	setVertex(&triV[n+3], cx-s, cy, c)
	triI = append(triI, n, n+1, n+2, n, n+2, n+3)
	flush(dst)
}

// Inset draws a recessed box: dark inside, shaded at the top left, lit at the
// bottom right. Lists, portraits and bars sit in one.
func Inset(dst *ebiten.Image, r image.Rectangle) {
	ensure()
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), Recess, Recess, Recess, Recess)
	bevel(r, 1, color.NRGBA{0, 0, 0, 255}, Alpha(GoldDim, 0.55))
	flush(dst)
}

// Slot draws an item or skill socket. rim is the border colour (an item's
// quality colour, or GoldDim for an empty one); hot marks the slot under the
// cursor.
func Slot(dst *ebiten.Image, r image.Rectangle, rim color.NRGBA, hot bool) {
	ensure()
	in := r.Inset(2)
	top, bot := color.NRGBA{6, 5, 7, 240}, color.NRGBA{24, 20, 20, 240}
	quad(float32(in.Min.X), float32(in.Min.Y), float32(in.Max.X), float32(in.Max.Y), top, top, bot, bot)
	black := color.NRGBA{0, 0, 0, 255}
	bevel(r, 1, black, black)
	bevel(r.Inset(1), 1, Mix(rim, black, 0.15), Mix(rim, black, 0.55))
	if hot {
		glow := Alpha(GoldBright, 0.16)
		quad(float32(in.Min.X), float32(in.Min.Y), float32(in.Max.X), float32(in.Max.Y), glow, glow, Alpha(GoldBright, 0.04), Alpha(GoldBright, 0.04))
		bevel(r.Inset(1), 1, GoldBright, Gold)
	}
	flush(dst)
}

// SelectRow draws the highlight behind the selected row of a list: a blood
// red band that fades toward the right, with a gold edge on the left.
func SelectRow(dst *ebiten.Image, r image.Rectangle) {
	ensure()
	l, m := Alpha(Blood, 0.78), Alpha(BloodDeep, 0.30)
	mid := float32(r.Min.X) + float32(r.Dx())*0.55
	quad(float32(r.Min.X), float32(r.Min.Y), mid, float32(r.Max.Y), l, m, m, l)
	quad(mid, float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), m, Alpha(BloodDeep, 0), Alpha(BloodDeep, 0), m)
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Min.X+2), float32(r.Max.Y), GoldBright, GoldBright, Gold, Gold)
	line := Alpha(Gold, 0.35)
	quad(float32(r.Min.X), float32(r.Min.Y), mid, float32(r.Min.Y+1), line, Alpha(Gold, 0), Alpha(Gold, 0), line)
	quad(float32(r.Min.X), float32(r.Max.Y-1), mid, float32(r.Max.Y), line, Alpha(Gold, 0), Alpha(Gold, 0), line)
	flush(dst)
}

// HoverRow is the quieter highlight for a row under the cursor that is not
// the selection.
func HoverRow(dst *ebiten.Image, r image.Rectangle) {
	ensure()
	l := Alpha(Gold, 0.14)
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), l, Alpha(Gold, 0), Alpha(Gold, 0), l)
	flush(dst)
}

// Button draws a push button with a centred label.
func Button(dst *ebiten.Image, r image.Rectangle, label string, hot, disabled bool) {
	ensure()
	top, bot := color.NRGBA{58, 44, 30, 255}, color.NRGBA{28, 20, 14, 255}
	txt := Parchment
	switch {
	case disabled:
		top, bot = color.NRGBA{30, 28, 26, 255}, color.NRGBA{18, 16, 16, 255}
		txt = Faint
	case hot:
		top, bot = color.NRGBA{112, 30, 20, 255}, color.NRGBA{52, 14, 10, 255}
		txt = GoldBright
	}
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), top, top, bot, bot)
	black := color.NRGBA{0, 0, 0, 255}
	bevel(r, 1, black, black)
	hi, lo := Bronze, BronzeDark
	if hot && !disabled {
		hi, lo = GoldBright, Bronze
	}
	bevel(r.Inset(1), 1, hi, lo)
	flush(dst)
	TextCentered(dst, label, Bold, (r.Min.X+r.Max.X)/2, r.Min.Y+(r.Dy()-LineHeight(Bold))/2, txt)
}

// Bar draws a recessed progress bar filled to frac (0..1) in the given
// colour, with a glossy top half.
func Bar(dst *ebiten.Image, r image.Rectangle, frac float64, fill color.NRGBA) {
	Inset(dst, r)
	in := r.Inset(1)
	w := int(float64(in.Dx()) * clamp01(frac))
	if w <= 0 {
		return
	}
	f := image.Rect(in.Min.X, in.Min.Y, in.Min.X+w, in.Max.Y)
	hi := Mix(fill, color.NRGBA{255, 255, 255, fill.A}, 0.35)
	lo := Mix(fill, color.NRGBA{0, 0, 0, fill.A}, 0.45)
	quad(float32(f.Min.X), float32(f.Min.Y), float32(f.Max.X), float32(f.Max.Y), hi, hi, lo, lo)
	flush(dst)
}

// Scrollbar draws a vertical track in r with a thumb. pos is the scroll
// position 0..1 and visible the fraction of the content on screen.
func Scrollbar(dst *ebiten.Image, r image.Rectangle, pos, visible float64) {
	if visible >= 1 {
		return
	}
	Inset(dst, r)
	th := int(float64(r.Dy()) * clamp01(visible))
	if th < 14 {
		th = 14
	}
	ty := r.Min.Y + int(float64(r.Dy()-th)*clamp01(pos))
	t := image.Rect(r.Min.X+1, ty, r.Max.X-1, ty+th)
	GradientH(dst, t, Bronze, BronzeDark)
}

// Circle draws a filled, antialiased circle.
func Circle(dst *ebiten.Image, cx, cy, radius float32, c color.NRGBA) {
	vector.DrawFilledCircle(dst, cx, cy, radius, c, true)
}
