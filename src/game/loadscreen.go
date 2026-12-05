package game

import (
	"dungeoneer/ui/skin"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// loadScreenMeta and loadScreenRunSave hold data for the current load screen session.
var loadScreenMeta *MetaSave
var loadScreenRunSave *RunSave

// updateLoadScreen handles input on the load game screen.
func (g *Game) updateLoadScreen() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if loadScreenRunSave != nil {
			// Resume mid-run session.
			rs := loadScreenRunSave
			loadScreenRunSave = nil
			loadScreenMeta = nil
			g.resumeFromSave(rs)
		} else {
			// Load meta only — enter hub.
			if loadScreenMeta != nil {
				g.Meta = loadScreenMeta
			}
			loadScreenMeta = nil
			loadScreenRunSave = nil
			g.loadHub()
		}
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		loadScreenMeta = nil
		loadScreenRunSave = nil
		g.State = StateMainMenu
	}
	return nil
}

// drawLoadScreen renders the load game screen.
func (g *Game) drawLoadScreen(screen *ebiten.Image) {
	var rows []summaryRow
	if loadScreenRunSave != nil {
		rows = append(rows,
			summaryRow{label: "Run in progress", value: fmt.Sprintf("Floor %d of %d",
				loadScreenRunSave.RunState.CurrentFloor, loadScreenRunSave.RunState.TotalFloors), clr: skin.GoldBright},
			summaryRow{})
	}
	if loadScreenMeta != nil {
		rows = append(rows,
			summaryRow{label: "Total runs", value: fmt.Sprintf("%d", loadScreenMeta.RunCount)},
			summaryRow{label: "Deepest floor", value: fmt.Sprintf("%d", loadScreenMeta.BestFloor)},
			summaryRow{label: "Remnants", value: fmt.Sprintf("%d", loadScreenMeta.Remnants)})
	}
	drawSummary(screen, "Load Game", skin.Gold, rows, "Enter", "Continue", "Esc", "Back")
}
