package ui

import (
	"fmt"
	"image"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// LoreEntry is the display model for a lore entry — passed from game layer.
type LoreEntry struct {
	ID       string
	Title    string
	Category string
	Body     string
	Unlocked bool
}

var loreCategories = []string{"character", "cosmology", "history", "fragment"}
var loreCategoryLabels = []string{"Characters", "Cosmology", "History", "Fragments"}

// LoreLibrary is a full-screen lore reading UI with category tabs and scroll.
type LoreLibrary struct {
	Active         bool
	Entries        []LoreEntry
	ActiveCategory string
	ScrollOffset   int
	screenW        int
	screenH        int
}

// NewLoreLibrary creates a closed lore library sized to the given screen dimensions.
func NewLoreLibrary(w, h int) *LoreLibrary {
	return &LoreLibrary{
		screenW:        w,
		screenH:        h,
		ActiveCategory: "character",
	}
}

// Open shows the library with the given entries.
func (l *LoreLibrary) Open(entries []LoreEntry) {
	l.Entries = entries
	l.Active = true
	l.ScrollOffset = 0
}

// Close hides the library.
func (l *LoreLibrary) Close() {
	l.Active = false
}

// Resize updates screen dimensions (call on window resize).
func (l *LoreLibrary) Resize(w, h int) {
	l.screenW = w
	l.screenH = h
}

// Update handles input. Call only when library is active.
func (l *LoreLibrary) Update() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		l.Active = false
		return
	}
	// One entry per press or wheel notch. Holding the key used to scroll an
	// entry every tick, which threw the list off the end at once.
	_, wheel := ebiten.Wheel()
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) || wheel < 0 {
		l.ScrollOffset++ // Draw clamps it to the category's length
	}
	if (inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) || wheel > 0) && l.ScrollOffset > 0 {
		l.ScrollOffset--
	}
	for i, cat := range loreCategories {
		key := ebiten.Key(int(ebiten.Key1) + i)
		if inpututil.IsKeyJustPressed(key) {
			l.ActiveCategory = cat
			l.ScrollOffset = 0
		}
	}
}

// Draw renders the lore library UI.
func (l *LoreLibrary) Draw(screen *ebiten.Image) {
	if !l.Active {
		return
	}
	win, body := listWindow(screen, l.screenW, l.screenH, "Lore Library")
	skin.HintsCentered(screen, (win.Min.X+win.Max.X)/2, listFooterY(win), "1-4", "Category", "Up/Down", "Scroll", "Esc", "Close")

	// Category tabs.
	tabW := body.Dx() / len(loreCategories)
	for i, cat := range loreCategories {
		tab := image.Rect(body.Min.X+i*tabW, body.Min.Y, body.Min.X+(i+1)*tabW-6, body.Min.Y+26)
		clr := skin.Dim
		if cat == l.ActiveCategory {
			skin.Inset(screen, tab)
			skin.Fill(screen, image.Rect(tab.Min.X+1, tab.Max.Y-3, tab.Max.X-1, tab.Max.Y-1), skin.Gold)
			clr = skin.GoldBright
		}
		skin.Text(screen, fmt.Sprintf("%d", i+1), skin.Small, tab.Min.X+8, tab.Min.Y+6, skin.Faint)
		skin.TextCentered(screen, loreCategoryLabels[i], skin.Label, (tab.Min.X+tab.Max.X)/2, tab.Min.Y+4, clr)
	}

	// Entry list.
	const entryH = 86
	bodyLineH := skin.LineHeight(skin.Small)
	y := body.Min.Y + 38
	shown, total := 0, 0
	for _, entry := range l.Entries {
		if entry.Category == l.ActiveCategory {
			total++
		}
	}
	if l.ScrollOffset > total-1 && total > 0 {
		l.ScrollOffset = total - 1
	}
	for _, entry := range l.Entries {
		if entry.Category != l.ActiveCategory {
			continue
		}
		shown++
		if shown-1 < l.ScrollOffset {
			continue
		}
		if y+entryH > body.Max.Y {
			break
		}
		row := image.Rect(body.Min.X, y, body.Max.X-12, y+entryH-6)
		tx, ty := listRow(screen, row, false)

		if entry.Unlocked {
			skin.Text(screen, entry.Title, skin.Label, tx, ty-2, skin.Gold)
			lines := skin.Wrap(entry.Body, skin.Small, row.Dx()-28)
			for i, ln := range lines {
				if i == 3 {
					break
				}
				if i == 2 && len(lines) > 3 {
					ln = skin.Fit(ln+" …", skin.Small, row.Dx()-28)
				}
				skin.Text(screen, ln, skin.Small, tx, ty+20+i*bodyLineH, skin.Parchment)
			}
		} else {
			skin.Text(screen, "Undiscovered", skin.Label, tx, ty-2, skin.Faint)
			skin.Text(screen, "Found through exploration or in conversation.", skin.Small, tx, ty+20, skin.Faint)
		}
		y += entryH
	}

	if total == 0 {
		skin.TextCentered(screen, "Nothing recorded here yet.", skin.Body, (win.Min.X+win.Max.X)/2, (body.Min.Y+body.Max.Y)/2, skin.Dim)
		return
	}
	visible := (body.Max.Y - body.Min.Y - 38) / entryH
	if total > visible {
		track := image.Rect(body.Max.X-6, body.Min.Y+38, body.Max.X, body.Max.Y-4)
		skin.Scrollbar(screen, track, float64(l.ScrollOffset)/float64(total-1), float64(visible)/float64(total))
	}
}
