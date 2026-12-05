package ui

import (
	"fmt"
	"image"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ShopEntry is the display model for one shop item.
type ShopEntry struct {
	ItemID    string
	Name      string
	Cost      int
	Purchased int
	StockMax  int
	CanAfford bool
}

// Shop is the hub shop UI.
type Shop struct {
	Active      bool
	Entries     []ShopEntry
	SelectedIdx int
	Remnants    int // player's current balance
	screenW     int
	screenH     int
	OnPurchase  func(itemID string, cost int) bool // returns true if purchase succeeded
}

// NewShop creates a closed shop sized to the given screen dimensions.
func NewShop(w, h int) *Shop {
	return &Shop{screenW: w, screenH: h}
}

// Open shows the shop with the given entries and current remnant balance.
func (s *Shop) Open(entries []ShopEntry, remnants int) {
	s.Entries = entries
	s.Remnants = remnants
	s.Active = true
	s.SelectedIdx = 0
}

// Close hides the shop.
func (s *Shop) Close() { s.Active = false }

// Resize updates screen dimensions (call on window resize).
func (s *Shop) Resize(w, h int) { s.screenW = w; s.screenH = h }

// Update handles input. Returns early if shop is not active.
func (s *Shop) Update() {
	if !s.Active {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		s.Active = false
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && s.SelectedIdx < len(s.Entries)-1 {
		s.SelectedIdx++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && s.SelectedIdx > 0 {
		s.SelectedIdx--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) && len(s.Entries) > 0 {
		entry := &s.Entries[s.SelectedIdx]
		if entry.CanAfford && (entry.StockMax == 0 || entry.Purchased < entry.StockMax) {
			if s.OnPurchase != nil && s.OnPurchase(entry.ItemID, entry.Cost) {
				entry.Purchased++
				s.Remnants -= entry.Cost
				// Refresh affordability for all entries.
				for i := range s.Entries {
					s.Entries[i].CanAfford = s.Remnants >= s.Entries[i].Cost
				}
			}
		}
	}
}

// Draw renders the shop UI.
func (s *Shop) Draw(screen *ebiten.Image) {
	if !s.Active {
		return
	}
	win, body := listWindow(screen, s.screenW, s.screenH, "Provisioner")
	drawRemnants(screen, win, s.Remnants)
	skin.HintsCentered(screen, (win.Min.X+win.Max.X)/2, listFooterY(win), "Up/Down", "Select", "E", "Buy", "Esc", "Close")

	if len(s.Entries) == 0 {
		skin.TextCentered(screen, "Nothing is for sale.", skin.Body, (win.Min.X+win.Max.X)/2, (body.Min.Y+body.Max.Y)/2, skin.Dim)
		return
	}

	const rowH = 46
	y := body.Min.Y + 4
	for i, entry := range s.Entries {
		if y+rowH > body.Max.Y {
			break
		}
		row := image.Rect(body.Min.X, y, body.Max.X, y+rowH-4)
		selected := i == s.SelectedIdx
		tx, ty := listRow(screen, row, selected)
		soldOut := entry.StockMax > 0 && entry.Purchased >= entry.StockMax

		nameClr := skin.Parchment
		switch {
		case soldOut || !entry.CanAfford:
			nameClr = skin.Faint
		case selected:
			nameClr = skin.GoldBright
		}
		skin.Text(screen, entry.Name, skin.Bold, tx, ty, nameClr)

		sub, subClr := "", skin.Dim
		switch {
		case soldOut:
			sub = "Sold out"
		case !entry.CanAfford:
			sub, subClr = "Not enough remnants", skin.Bad
		case entry.StockMax > 0:
			sub = fmt.Sprintf("%d of %d bought", entry.Purchased, entry.StockMax)
		}
		skin.Text(screen, sub, skin.Small, tx, ty+18, subClr)

		costClr := skin.GoldBright
		if !entry.CanAfford {
			costClr = skin.Bad
		}
		skin.TextRight(screen, fmt.Sprintf("%d", entry.Cost), skin.Bold, row.Max.X-14, ty+8, costClr)
		y += rowH
	}
}
