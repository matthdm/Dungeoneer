package ui

import (
	"image"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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
	loreReaderLineH  = 19  // height of one line of body text
	loreReaderChrome = 116 // panel height taken by the header, title and footer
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
	if w > 600 {
		w = 600
	}
	if w < 200 {
		w = 200
	}
	// As tall as the text needs, up to what the screen allows.
	maxH := r.screenH - 80
	if maxH > 440 {
		maxH = 440
	}
	h = loreReaderChrome + len(r.lines)*loreReaderLineH
	if h > maxH {
		h = maxH
	}
	if h < 170 {
		h = 170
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
	r.header = header
	r.title = title
	r.lines = append(r.lines[:0], skin.Wrap(body, skin.Body, w-56)...)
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
	skin.Veil(screen, 0.5)

	w, h := r.panelSize()
	x, y := (r.screenW-w)/2, (r.screenH-h)/2
	skin.Panel(screen, image.Rect(x, y, x+w, y+h))

	cx := x + w/2
	skin.TextCentered(screen, r.header, skin.Small, cx, y+16, skin.Dim)
	skin.TextCentered(screen, skin.Fit(r.title, skin.Heading, w-56), skin.Heading, cx, y+34, skin.Gold)
	skin.Rule(screen, x+28, y+66, w-56)

	rows := r.bodyRows()
	for i := 0; i < rows && r.scroll+i < len(r.lines); i++ {
		skin.Text(screen, r.lines[r.scroll+i], skin.Body, x+28, y+78+i*loreReaderLineH, skin.Parchment)
	}
	if len(r.lines) > rows {
		track := image.Rect(x+w-16, y+78, x+w-11, y+78+rows*loreReaderLineH)
		skin.Scrollbar(screen, track, float64(r.scroll)/float64(len(r.lines)-rows), float64(rows)/float64(len(r.lines)))
		skin.HintsRight(screen, x+w-28, y+h-30, "Up/Down", "Scroll", "E", "Close")
	} else {
		skin.HintsRight(screen, x+w-28, y+h-30, "E", "Close")
	}
}
