package ui

import (
	"dungeoneer/ui/skin"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// OptionsScreen renders fullscreen toggle and volume slider.
// Key bindings are handled by ControlsMenu shown via onControls.
type OptionsScreen struct {
	Fullscreen  *bool
	Volume      *float64
	OnSave      func() // called whenever a setting changes (to persist)
	OnControls  func() // called when Controls row is activated
	OnBack      func()
	rect        image.Rectangle
	selectedRow int // 0=Fullscreen, 1=Volume, 2=Controls, 3=Back
	style       MenuStyle
}

func NewOptionsScreen(w, h int, fullscreen *bool, volume *float64, onSave, onControls, onBack func()) *OptionsScreen {
	sw, sh := 520, 290
	return &OptionsScreen{
		Fullscreen:  fullscreen,
		Volume:      volume,
		OnSave:      onSave,
		OnControls:  onControls,
		OnBack:      onBack,
		rect:        image.Rect((w-sw)/2, (h-sh)/2, (w+sw)/2, (h+sh)/2),
		selectedRow: 0,
		style:       DefaultMenuStyles(),
	}
}

func (os *OptionsScreen) Resize(w, h int) {
	sw, sh := 520, 290
	os.rect = image.Rect((w-sw)/2, (h-sh)/2, (w+sw)/2, (h+sh)/2)
}

func (os *OptionsScreen) Update() {
	// Row navigation
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		os.selectedRow = (os.selectedRow + 1) % 4
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		os.selectedRow = (os.selectedRow + 3) % 4
	}

	// Activate selected row
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		os.activateRow(os.selectedRow)
	}

	// Shortcut: F toggles fullscreen, +/- adjust volume
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		*os.Fullscreen = !*os.Fullscreen
		if os.OnSave != nil {
			os.OnSave()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
		*os.Volume = min(1.0, *os.Volume+0.1)
		if os.OnSave != nil {
			os.OnSave()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) {
		*os.Volume = max(0.0, *os.Volume-0.1)
		if os.OnSave != nil {
			os.OnSave()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if os.OnBack != nil {
			os.OnBack()
		}
	}
}

func (os *OptionsScreen) activateRow(row int) {
	switch row {
	case 0:
		*os.Fullscreen = !*os.Fullscreen
		if os.OnSave != nil {
			os.OnSave()
		}
	case 1:
		// Volume row: Enter nudges volume up.
		*os.Volume = min(1.0, *os.Volume+0.1)
		if os.OnSave != nil {
			os.OnSave()
		}
	case 2:
		if os.OnControls != nil {
			os.OnControls()
		}
	case 3:
		if os.OnBack != nil {
			os.OnBack()
		}
	}
}

func (os *OptionsScreen) Draw(screen *ebiten.Image) {
	skin.Veil(screen, 0.65)
	body := skin.PanelTitled(screen, os.rect, "Options")

	rowLabels := [4]string{"Fullscreen", "Volume", "Controls", "Back"}
	const rowH = 40
	y := body.Min.Y + 10
	valX := body.Min.X + body.Dx()/2

	for i := 0; i < 4; i++ {
		row := image.Rect(body.Min.X, y, body.Max.X, y+rowH-6)
		clr := skin.Parchment
		if i == os.selectedRow {
			skin.SelectRow(screen, row)
			clr = skin.GoldBright
		}
		ty := y + (rowH-6-skin.LineHeight(skin.Body))/2
		skin.Text(screen, rowLabels[i], skin.Body, row.Min.X+14, ty, clr)

		switch i {
		case 0: // a two-state switch
			sw := image.Rect(valX, y+8, valX+52, y+26)
			skin.Inset(screen, sw)
			knob := image.Rect(sw.Min.X+2, sw.Min.Y+2, sw.Min.X+26, sw.Max.Y-2)
			state, stateClr := "Off", skin.Dim
			if *os.Fullscreen {
				knob = knob.Add(image.Pt(24, 0))
				state, stateClr = "On", skin.Good
				skin.Fill(screen, sw.Inset(2), skin.Alpha(skin.Good, 0.25))
			}
			skin.GradientV(screen, knob, skin.Gold, skin.BronzeDark)
			skin.Text(screen, state, skin.Body, sw.Max.X+12, ty, stateClr)
		case 1: // a slider
			bar := image.Rect(valX, y+12, body.Max.X-70, y+22)
			skin.Bar(screen, bar, *os.Volume, skin.Gold)
			kx := bar.Min.X + int(float64(bar.Dx())**os.Volume)
			skin.Diamond(screen, float32(kx), float32(y+17), 8, skin.GoldBright)
			skin.TextRight(screen, fmt.Sprintf("%d%%", int(*os.Volume*100+0.5)), skin.Body, body.Max.X-14, ty, skin.Parchment)
		case 2:
			skin.TextRight(screen, "Rebind keys  ›", skin.Body, body.Max.X-14, ty, skin.Dim)
		}
		y += rowH
	}

	skin.RulePlain(screen, os.rect.Min.X+18, os.rect.Max.Y-40, os.rect.Dx()-36)
	skin.HintsCentered(screen, (os.rect.Min.X+os.rect.Max.X)/2, os.rect.Max.Y-30,
		"W/S", "Select", "Enter", "Change", "+/-", "Volume", "Esc", "Back")
}
