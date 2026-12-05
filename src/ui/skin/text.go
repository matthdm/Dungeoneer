package skin

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/opentype"
)

// The faces. They come from the Go font family that ships inside
// golang.org/x/image, so they are compiled into the binary and need no file
// on disk and no new dependency (the browser build included).
var (
	Small   font.Face // 12 px: key hints, footers, captions
	Body    font.Face // 14 px: everything that is read
	Bold    font.Face // 14 px bold: values, button labels
	Label   font.Face // 15 px small caps: section labels inside a panel
	Heading font.Face // 19 px small caps: panel titles
	Title   font.Face // 28 px small caps: screen titles
	Display font.Face // 46 px small caps: death, victory, floor banners
)

func mustFace(ttf []byte, size float64) font.Face {
	f, err := opentype.Parse(ttf)
	if err != nil {
		return basicfont.Face7x13
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return basicfont.Face7x13
	}
	return face
}

// The faces are package variables that callers pass as arguments, so they
// must exist before the first call into this package: load them at start-up.
func init() { ensureFaces() }

func loadFaces() {
	Small = mustFace(goregular.TTF, 12)
	Body = mustFace(goregular.TTF, 14)
	Bold = mustFace(gobold.TTF, 14)
	Label = mustFace(gosmallcaps.TTF, 15)
	Heading = mustFace(gosmallcaps.TTF, 19)
	Title = mustFace(gosmallcaps.TTF, 28)
	Display = mustFace(gosmallcaps.TTF, 46)
}

// typographic maps punctuation the faces draw poorly, or that older call
// sites wrote for the debug font, to something they draw well.
var typographic = strings.NewReplacer("\t", "    ")

// LineHeight is the distance between the tops of two lines of a face.
func LineHeight(f font.Face) int {
	ensureFaces()
	m := f.Metrics()
	return (m.Ascent + m.Descent).Ceil() + 2
}

// Width measures one line of text in pixels.
func Width(s string, f font.Face) int {
	ensureFaces()
	return font.MeasureString(f, s).Ceil()
}

// Text draws s with its top-left corner at (x, y), over a soft one-pixel
// shadow so it stays readable on any background. Newlines start a new line.
func Text(dst *ebiten.Image, s string, f font.Face, x, y int, c color.Color) {
	ensure()
	if s == "" {
		return
	}
	asc := f.Metrics().Ascent.Ceil()
	lh := LineHeight(f)
	for len(s) > 0 {
		line := s
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			line, s = s[:i], s[i+1:]
		} else {
			s = ""
		}
		if line != "" {
			if strings.IndexByte(line, '\t') >= 0 {
				line = typographic.Replace(line)
			}
			text.Draw(dst, line, f, x+1, y+asc+1, Shadow)
			text.Draw(dst, line, f, x, y+asc, c)
		}
		y += lh
	}
}

// TextCentered draws one line centred on cx.
func TextCentered(dst *ebiten.Image, s string, f font.Face, cx, y int, c color.Color) {
	Text(dst, s, f, cx-Width(s, f)/2, y, c)
}

// TextRight draws one line ending at rightX.
func TextRight(dst *ebiten.Image, s string, f font.Face, rightX, y int, c color.Color) {
	Text(dst, s, f, rightX-Width(s, f), y, c)
}

// Print draws body text in the default colour. It is the drop-in for the
// debug font: same anchor, same handling of newlines.
func Print(dst *ebiten.Image, s string, x, y int) {
	Text(dst, s, Body, x, y, Parchment)
}

// Wrap breaks s into lines no wider than maxW pixels. Blank lines in s are
// kept as paragraph breaks.
func Wrap(s string, f font.Face, maxW int) []string {
	ensureFaces()
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if Width(line+" "+w, f) > maxW {
				out = append(out, line)
				line = w
			} else {
				line += " " + w
			}
		}
		out = append(out, line)
	}
	return out
}

// Fit shortens s with an ellipsis until it is no wider than maxW.
func Fit(s string, f font.Face, maxW int) string {
	if Width(s, f) <= maxW {
		return s
	}
	r := []rune(s)
	for len(r) > 1 {
		r = r[:len(r)-1]
		if t := string(r) + "…"; Width(t, f) <= maxW {
			return t
		}
	}
	return string(r)
}

// Key draws a key cap (a small raised tab with the key's name) with its
// top-left at (x, y) and returns its width.
func Key(dst *ebiten.Image, label string, x, y int) int {
	ensure()
	w := Width(label, Small) + 10
	if w < 20 {
		w = 20
	}
	r := image.Rect(x, y, x+w, y+LineHeight(Small)+3)
	top, bot := color.NRGBA{64, 52, 40, 255}, color.NRGBA{30, 24, 20, 255}
	quad(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y), top, top, bot, bot)
	black := color.NRGBA{0, 0, 0, 255}
	bevel(r, 1, black, black)
	bevel(r.Inset(1), 1, Alpha(Gold, 0.7), Alpha(BronzeDark, 0.9))
	flush(dst)
	TextCentered(dst, label, Small, x+w/2, y+1, GoldBright)
	return w
}

// Hints draws a row of key caps with what each does: Hints(dst, x, y, "E",
// "Buy", "Esc", "Close"). It returns the row's width.
func Hints(dst *ebiten.Image, x, y int, pairs ...string) int {
	start := x
	for i := 0; i+1 < len(pairs); i += 2 {
		x += Key(dst, pairs[i], x, y) + 5
		Text(dst, pairs[i+1], Small, x, y+1, Dim)
		x += Width(pairs[i+1], Small) + 16
	}
	return x - start
}

// HintsWidth measures what Hints would draw.
func HintsWidth(pairs ...string) int {
	w := 0
	for i := 0; i+1 < len(pairs); i += 2 {
		kw := Width(pairs[i], Small) + 10
		if kw < 20 {
			kw = 20
		}
		w += kw + 5 + Width(pairs[i+1], Small) + 16
	}
	return w - 16
}

// HintsCentered draws a Hints row centred on cx.
func HintsCentered(dst *ebiten.Image, cx, y int, pairs ...string) {
	Hints(dst, cx-HintsWidth(pairs...)/2, y, pairs...)
}

// HintsRight draws a Hints row ending at rightX.
func HintsRight(dst *ebiten.Image, rightX, y int, pairs ...string) {
	Hints(dst, rightX-HintsWidth(pairs...), y, pairs...)
}
