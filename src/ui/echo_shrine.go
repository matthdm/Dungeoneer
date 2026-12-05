package ui

import (
	"fmt"
	"image"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// EchoEntry is the display model for one stored echo run.
type EchoEntry struct {
	Path       string
	RunIndex   int
	DeathCause string
	DeathFloor int
}

// EchoShrine is the hub UI for viewing and banishing stored echo runs.
type EchoShrine struct {
	Active      bool
	Entries     []EchoEntry
	SelectedIdx int
	screenW     int
	screenH     int
	OnBanish    func(path string) // called when player banishes an echo
}

// NewEchoShrine creates a new, closed EchoShrine sized to the given screen dimensions.
func NewEchoShrine(w, h int) *EchoShrine {
	return &EchoShrine{screenW: w, screenH: h}
}

// Open shows the shrine with the given entries.
func (e *EchoShrine) Open(entries []EchoEntry) {
	e.Entries = entries
	e.Active = true
	e.SelectedIdx = 0
}

// Close hides the shrine.
func (e *EchoShrine) Close() { e.Active = false }

// Resize updates screen dimensions (call on window resize).
func (e *EchoShrine) Resize(w, h int) { e.screenW = w; e.screenH = h }

// Update handles input. Call only when shrine is active.
func (e *EchoShrine) Update() {
	if !e.Active {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		e.Active = false
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && e.SelectedIdx < len(e.Entries)-1 {
		e.SelectedIdx++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && e.SelectedIdx > 0 {
		e.SelectedIdx--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyX) && len(e.Entries) > 0 {
		if e.OnBanish != nil {
			e.OnBanish(e.Entries[e.SelectedIdx].Path)
		}
	}
}

// Draw renders the echo shrine UI.
func (e *EchoShrine) Draw(screen *ebiten.Image) {
	if !e.Active {
		return
	}
	win, body := listWindow(screen, e.screenW, e.screenH, "Echo Shrine")
	skin.HintsCentered(screen, (win.Min.X+win.Max.X)/2, listFooterY(win), "Up/Down", "Select", "X", "Banish", "Esc", "Close")

	if len(e.Entries) == 0 {
		cx, cy := (win.Min.X+win.Max.X)/2, (body.Min.Y+body.Max.Y)/2
		skin.TextCentered(screen, "No echoes linger here yet.", skin.Body, cx, cy-10, skin.Parchment)
		skin.TextCentered(screen, "Finish a run, in death or in victory, to leave one.", skin.Small, cx, cy+12, skin.Dim)
		return
	}

	const rowH = 46
	y := body.Min.Y + 4
	for i, entry := range e.Entries {
		if y+rowH > body.Max.Y {
			break
		}
		row := image.Rect(body.Min.X, y, body.Max.X, y+rowH-4)
		selected := i == e.SelectedIdx
		tx, ty := listRow(screen, row, selected)

		nameClr := skin.Parchment
		if selected {
			nameClr = skin.GoldBright
		}
		skin.Text(screen, fmt.Sprintf("Run %d", entry.RunIndex), skin.Bold, tx, ty, nameClr)
		fate, fateClr := "Fell to "+entry.DeathCause, skin.Dim
		if entry.DeathCause == "" {
			fate, fateClr = "Victorious", skin.Good
		}
		skin.Text(screen, fate, skin.Small, tx, ty+18, fateClr)
		skin.TextRight(screen, fmt.Sprintf("Floor %d", entry.DeathFloor), skin.Body, row.Max.X-14, ty+8, skin.Parchment)
		y += rowH
	}
}
