package ui

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// LoreReader shows one lore entry in a panel over the game, at the moment the
// entry is found. The game holds still while it is open.
type LoreReader struct {
	Active bool

	title  string
	header string // small line above the title, e.g. "New entry - History"
	lines  []string
	scroll int

	screenW, screenH int
}

const (
	loreReaderCharW  = 6   // width of one debug-font character
	loreReaderLineH  = 16  // height of one line of body text
	loreReaderChrome = 100 // panel height taken by the header, title and footer
)

// loreReaderPunct maps the typographic punctuation the lore is written with
// to characters the debug font can draw.
var loreReaderPunct = strings.NewReplacer(
	"—", " - ", "–", "-", "‘", "'", "’", "'",
	"“", "\"", "”", "\"", "…", "...",
)

// NewLoreReader creates a closed reader sized to the given screen.
func NewLoreReader(w, h int) *LoreReader {
	return &LoreReader{screenW: w, screenH: h}
}

// Resize updates the screen dimensions and re-wraps nothing: the text is
// wrapped when the reader opens.
func (r *LoreReader) Resize(w, h int) {
	r.screenW, r.screenH = w, h
}

func (r *LoreReader) panelSize() (w, h int) {
	w = r.screenW - 80
	if w > 560 {
		w = 560
	}
	if w < 200 {
		w = 200
	}
	// As tall as the text needs, up to what the screen allows.
	maxH := r.screenH - 80
	if maxH > 360 {
		maxH = 360
	}
	h = loreReaderChrome + len(r.lines)*loreReaderLineH
	if h > maxH {
		h = maxH
	}
	if h < 140 {
		h = 140
	}
	return w, h
}

// bodyRows is how many lines of body text fit in the panel.
func (r *LoreReader) bodyRows() int {
	_, h := r.panelSize()
	rows := (h - loreReaderChrome) / loreReaderLineH
	if rows < 1 {
		rows = 1
	}
	return rows
}

// Open shows an entry. header is the small line above the title.
func (r *LoreReader) Open(header, title, body string) {
	w, _ := r.panelSize()
	r.header = loreReaderPunct.Replace(header)
	r.title = loreReaderPunct.Replace(title)
	r.lines = r.lines[:0]
	for _, para := range strings.Split(loreReaderPunct.Replace(body), "\n") {
		if strings.TrimSpace(para) == "" {
			r.lines = append(r.lines, "")
			continue
		}
		r.lines = append(r.lines, WrapText(para, (w-40)/loreReaderCharW)...)
	}
	r.scroll = 0
	r.Active = true
}

// Close hides the reader.
func (r *LoreReader) Close() {
	r.Active = false
}

// Title returns the title of the entry being shown.
func (r *LoreReader) Title() string {
	return r.title
}

// Update handles input. Call only while the reader is active.
func (r *LoreReader) Update() {
	for _, k := range [...]ebiten.Key{ebiten.KeyEscape, ebiten.KeyE, ebiten.KeyEnter, ebiten.KeySpace} {
		if inpututil.IsKeyJustPressed(k) {
			r.Active = false
			return
		}
	}
	maxScroll := len(r.lines) - r.bodyRows()
	if maxScroll < 0 {
		maxScroll = 0
	}
	down := inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS)
	up := inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW)
	_, wheel := ebiten.Wheel()
	if (down || wheel < 0) && r.scroll < maxScroll {
		r.scroll++
	}
	if (up || wheel > 0) && r.scroll > 0 {
		r.scroll--
	}
}

// Draw renders the reader over the game.
func (r *LoreReader) Draw(screen *ebiten.Image) {
	if !r.Active {
		return
	}
	sw, sh := float32(r.screenW), float32(r.screenH)
	vector.DrawFilledRect(screen, 0, 0, sw, sh, color.NRGBA{0, 0, 0, 150}, false)

	w, h := r.panelSize()
	x, y := (r.screenW-w)/2, (r.screenH-h)/2
	fx, fy, fw, fh := float32(x), float32(y), float32(w), float32(h)
	vector.DrawFilledRect(screen, fx, fy, fw, fh, color.NRGBA{18, 15, 24, 245}, false)
	vector.StrokeRect(screen, fx, fy, fw, fh, 2, color.NRGBA{150, 120, 70, 255}, false)
	vector.StrokeRect(screen, fx+4, fy+4, fw-8, fh-8, 1, color.NRGBA{80, 64, 40, 255}, false)

	ebitenutil.DebugPrintAt(screen, r.header, x+20, y+14)
	DrawBigText(screen, r.title, x+20, y+30, 1.5, color.NRGBA{230, 200, 140, 255})
	vector.StrokeLine(screen, fx+20, fy+56, fx+fw-20, fy+56, 1, color.NRGBA{80, 64, 40, 255}, false)

	rows := r.bodyRows()
	for i := 0; i < rows && r.scroll+i < len(r.lines); i++ {
		ebitenutil.DebugPrintAt(screen, r.lines[r.scroll+i], x+20, y+64+i*loreReaderLineH)
	}

	footer := "[E] Close"
	if len(r.lines) > rows {
		footer = "[Up/Down] Scroll   [E] Close"
	}
	ebitenutil.DebugPrintAt(screen, footer, x+w-20-len(footer)*loreReaderCharW, y+h-24)
}
