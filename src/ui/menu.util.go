package ui

import (
	"image"
	"image/color"
	"strings"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
)

// Default colors and constants for styling. The colours are kept for callers
// that still read them; drawing goes through the skin package.
var (
	DefaultOverlayColor     = color.RGBA{0, 0, 0, 128}
	DefaultBackgroundColor  = color.RGBA{10, 10, 10, 255}
	DefaultBorderColor      = color.RGBA{150, 20, 15, 255}
	DefaultTextColor        = color.White
	DefaultSelectionBGColor = color.RGBA{80, 75, 70, 255}
)

const (
	DefaultBorderThickness       float32 = 3
	DefaultTitleHeight           float32 = 56 // Space reserved for title from top of menu
	DefaultOptionTextHeight      float32 = 32 // Height of each option line
	DefaultOptionPaddingX        float32 = 28 // Horizontal padding for option text from menu edge
	DefaultOptionTextOffsetX     float32 = 5  // Small offset for option text
	DefaultOptionInternalPadY    float32 = 7  // Vertical padding for selection background around text
	DefaultInstructionTextHeight float32 = 62 // Space at the bottom for instructions
)

func DefaultMenuStyles() MenuStyle {
	return MenuStyle{
		overlayColor:            DefaultOverlayColor,
		backgroundColor:         DefaultBackgroundColor,
		borderColor:             DefaultBorderColor,
		titleColor:              DefaultTextColor,
		optionTextColor:         DefaultTextColor,
		selectedOptionTextColor: DefaultTextColor,
		selectionBGColor:        DefaultSelectionBGColor,
		borderThickness:         DefaultBorderThickness,
		titleHeight:             DefaultTitleHeight,
		optionTextHeight:        DefaultOptionTextHeight,
		optionPaddingX:          DefaultOptionPaddingX,
		optionTextOffsetX:       DefaultOptionTextOffsetX,
		optionInternalPaddingY:  DefaultOptionInternalPadY,
		instructionTextHeight:   DefaultInstructionTextHeight,
	}
}

// DrawMenuOverlay dims the screen behind a menu.
func DrawMenuOverlay(screen *ebiten.Image, _ color.Color) {
	skin.Veil(screen, 0.55)
}

// DrawMenuWindow draws the framed window every menu sits in.
func DrawMenuWindow(screen *ebiten.Image, _ *MenuStyle, menuX, menuY, menuW, menuH float32) {
	skin.Panel(screen, image.Rect(int(menuX), int(menuY), int(menuX+menuW), int(menuY+menuH)))
}

// DrawMenuTitleText draws the centred title and the rule under it.
func DrawMenuTitleText(screen *ebiten.Image, title string, menuX, menuY, menuW, _ float32) {
	if title == "" {
		return
	}
	cx := int(menuX + menuW/2)
	skin.TextCentered(screen, title, skin.Heading, cx, int(menuY)+13, skin.Gold)
	skin.Rule(screen, int(menuX)+18, int(menuY)+skin.TitleBarH-8, int(menuW)-36)
}

// drawMenuRow draws one option row. textY is the top of the row's text line;
// the highlight band is the same band the mouse hit test uses.
func drawMenuRow(screen *ebiten.Image, style *MenuStyle, label string, selected bool, menuX, menuW, textY float32) {
	band := image.Rect(
		int(menuX+style.optionPaddingX/2), int(textY-style.optionInternalPaddingY),
		int(menuX+menuW-style.optionPaddingX/2), int(textY-style.optionInternalPaddingY+style.optionTextHeight)-2,
	)
	x := int(menuX + style.optionPaddingX + style.optionTextOffsetX)
	y := band.Min.Y + (band.Dy()-skin.LineHeight(skin.Body))/2
	label = skin.Fit(label, skin.Body, band.Dx()-int(style.optionPaddingX))
	if selected {
		skin.SelectRow(screen, band)
		skin.Text(screen, label, skin.Bold, x, y, skin.GoldBright)
		return
	}
	skin.Text(screen, label, skin.Body, x, y, skin.Parchment)
}

// drawMenuInstructions draws the footer lines under a thin rule.
func drawMenuInstructions(screen *ebiten.Image, style *MenuStyle, lines []string, menuX, menuY, menuW, menuH float32) {
	if len(lines) == 0 {
		return
	}
	top := int(menuY + menuH - style.instructionTextHeight)
	skin.RulePlain(screen, int(menuX)+18, top-4, int(menuW)-36)
	cx := int(menuX + menuW/2)
	// More lines than the footer holds: run them together on as few rows as fit.
	if rows := int(style.instructionTextHeight-4) / 16; len(lines) > rows && rows >= 1 {
		lines = skin.Wrap(strings.Join(lines, "   ·   "), skin.Small, int(menuW)-40)
	}
	for i, line := range lines {
		skin.TextCentered(screen, line, skin.Small, cx, top+2+i*16, skin.Dim)
	}
}

// Draws the list of selectable options
func DrawMenuOptions(screen *ebiten.Image, m *Menu, menuX, menuY, menuW float32) {
	if len(m.options) == 0 || m.selectedOptionIndex == -1 {
		return
	}
	start := menuY + m.style.titleHeight
	for i, option := range m.options {
		drawMenuRow(screen, &m.style, option.Text, i == m.selectedOptionIndex, menuX, menuW, start+float32(i)*m.style.optionTextHeight)
	}
}
