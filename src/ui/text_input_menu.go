package ui

import (
	"image"
	"strings"
	"unicode"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type TextInputMenu struct {
	rect         image.Rectangle
	Title        string
	Prompt       string
	input        string
	visible      bool
	onSubmit     func(text string)
	onCancel     func()
	Instructions []string
}

func NewTextInputMenu(rect image.Rectangle, title, prompt string, onSubmit func(string), onCancel func()) *TextInputMenu {
	return &TextInputMenu{
		rect:     rect,
		Title:    title,
		Prompt:   prompt,
		onSubmit: onSubmit,
		onCancel: onCancel,
		Instructions: []string{
			"Type and press Enter to confirm",
			"Esc to cancel",
		},
	}
}

func (t *TextInputMenu) Update() {
	if !t.visible {
		return
	}

	// Accept letters, digits, dashes, underscores, dots
	for _, r := range ebiten.InputChars() {
		if r == '\n' || r == '\r' {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("-_.", r) {
			t.input += string(r)
		}
	}

	if (inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || inpututil.KeyPressDuration(ebiten.KeyBackspace) > 25) && len(t.input) > 0 {
		t.input = t.input[:len(t.input)-1]
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		t.Hide()
		if t.onCancel != nil {
			t.onCancel()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && len(t.input) > 0 {
		if t.Title != "NEW LAYER" {
			if !isValidFilename(t.input) {
				t.Instructions = []string{"Invalid filename. Use a-z, 0-9, _, -, and end with .json"}
				return
			}
		}

		t.Hide()
		if t.onSubmit != nil {
			t.onSubmit(t.input)
		}
	}
}

func (t *TextInputMenu) Draw(screen *ebiten.Image) {
	if !t.visible {
		return
	}
	skin.Veil(screen, 0.55)
	body := skin.PanelTitled(screen, t.rect, t.Title)

	skin.Text(screen, t.Prompt, skin.Body, body.Min.X+6, body.Min.Y+6, skin.Parchment)
	field := image.Rect(body.Min.X+6, body.Min.Y+32, body.Max.X-6, body.Min.Y+60)
	skin.Inset(screen, field)
	shown := skin.Fit(t.input, skin.Body, field.Dx()-24)
	skin.Text(screen, shown, skin.Body, field.Min.X+8, field.Min.Y+6, skin.GoldBright)
	// Caret.
	cx := field.Min.X + 9 + skin.Width(shown, skin.Body)
	skin.Fill(screen, image.Rect(cx, field.Min.Y+6, cx+1, field.Max.Y-6), skin.Gold)

	for i, inst := range t.Instructions {
		skin.TextCentered(screen, inst, skin.Small, (t.rect.Min.X+t.rect.Max.X)/2, t.rect.Max.Y-46+i*16, skin.Dim)
	}
}

func (t *TextInputMenu) Show()           { t.visible = true }
func (t *TextInputMenu) Hide()           { t.visible = false }
func (t *TextInputMenu) IsVisible() bool { return t.visible }
func (t *TextInputMenu) SetRect(r image.Rectangle) {
	t.rect = r
}
