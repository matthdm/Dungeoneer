package ui

import (
	"fmt"
	"image"

	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// UpgradeEntry is the display model for one upgrade.
type UpgradeEntry struct {
	ID           string
	Name         string
	Description  string
	CurrentLevel int
	MaxLevel     int
	NextCost     int
	CanAfford    bool
}

// UpgradeStation is the hub upgrade station UI.
type UpgradeStation struct {
	Active      bool
	Entries     []UpgradeEntry
	SelectedIdx int
	Remnants    int
	screenW     int
	screenH     int
	OnUpgrade   func(upgradeID string, cost int) bool
}

// NewUpgradeStation creates a closed upgrade station sized to the given screen dimensions.
func NewUpgradeStation(w, h int) *UpgradeStation {
	return &UpgradeStation{screenW: w, screenH: h}
}

// Open shows the upgrade station with the given entries and current remnant balance.
func (u *UpgradeStation) Open(entries []UpgradeEntry, remnants int) {
	u.Entries = entries
	u.Remnants = remnants
	u.Active = true
	u.SelectedIdx = 0
}

// Close hides the upgrade station.
func (u *UpgradeStation) Close() { u.Active = false }

// Resize updates screen dimensions (call on window resize).
func (u *UpgradeStation) Resize(w, h int) { u.screenW = w; u.screenH = h }

// Update handles input. Returns early if upgrade station is not active.
func (u *UpgradeStation) Update() {
	if !u.Active {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		u.Active = false
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && u.SelectedIdx < len(u.Entries)-1 {
		u.SelectedIdx++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && u.SelectedIdx > 0 {
		u.SelectedIdx--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) && len(u.Entries) > 0 {
		entry := &u.Entries[u.SelectedIdx]
		if entry.CanAfford && entry.CurrentLevel < entry.MaxLevel {
			if u.OnUpgrade != nil && u.OnUpgrade(entry.ID, entry.NextCost) {
				entry.CurrentLevel++
				u.Remnants -= entry.NextCost
				for i := range u.Entries {
					u.Entries[i].CanAfford = u.Remnants >= u.Entries[i].NextCost
				}
			}
		}
	}
}

// Draw renders the upgrade station UI.
func (u *UpgradeStation) Draw(screen *ebiten.Image) {
	if !u.Active {
		return
	}
	win, body := listWindow(screen, u.screenW, u.screenH, "Upgrades")
	drawRemnants(screen, win, u.Remnants)
	skin.HintsCentered(screen, (win.Min.X+win.Max.X)/2, listFooterY(win), "Up/Down", "Select", "E", "Upgrade", "Esc", "Close")

	const rowH = 50
	y := body.Min.Y + 4
	for i, entry := range u.Entries {
		if y+rowH > body.Max.Y {
			break
		}
		row := image.Rect(body.Min.X, y, body.Max.X, y+rowH-4)
		selected := i == u.SelectedIdx
		tx, ty := listRow(screen, row, selected)
		maxed := entry.CurrentLevel >= entry.MaxLevel

		nameClr := skin.Parchment
		if selected {
			nameClr = skin.GoldBright
		}
		skin.Text(screen, entry.Name, skin.Bold, tx, ty, nameClr)
		skin.Text(screen, skin.Fit(entry.Description, skin.Small, row.Dx()-220), skin.Small, tx, ty+19, skin.Dim)

		// Level pips, then the cost.
		px := row.Max.X - 170
		for l := 0; l < entry.MaxLevel && l < 10; l++ {
			c := skin.Alpha(skin.GoldDim, 0.5)
			if l < entry.CurrentLevel {
				c = skin.Gold
			}
			skin.Diamond(screen, float32(px+l*12), float32(row.Min.Y+row.Dy()/2), 5, c)
		}
		switch {
		case maxed:
			skin.TextRight(screen, "Complete", skin.Small, row.Max.X-14, ty+9, skin.Good)
		case entry.CanAfford:
			skin.TextRight(screen, fmt.Sprintf("%d", entry.NextCost), skin.Bold, row.Max.X-14, ty+8, skin.GoldBright)
		default:
			skin.TextRight(screen, fmt.Sprintf("%d", entry.NextCost), skin.Bold, row.Max.X-14, ty+8, skin.Bad)
		}
		y += rowH
	}
}
