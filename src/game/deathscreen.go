package game

import (
	"dungeoneer/ui/skin"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// updateDeathScreen handles input on the death summary screen.
func (g *Game) updateDeathScreen() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.returnToHub()
	}
	return nil
}

// updateVictoryScreen handles input on the victory summary screen.
func (g *Game) updateVictoryScreen() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.returnToHub()
	}
	return nil
}

// drawDeathScreen renders the run summary after the player dies.
func (g *Game) drawDeathScreen(screen *ebiten.Image) {
	var rows []summaryRow
	if g.RunState != nil && g.Meta != nil {
		rows = []summaryRow{
			{label: "Floors cleared", value: fmt.Sprintf("%d of %d", g.RunState.FloorsCleared, g.RunState.TotalFloors)},
			{label: "Monsters slain", value: fmt.Sprintf("%d", g.RunState.KillCount)},
			{label: "Gold lost", value: fmt.Sprintf("%d", g.RunState.GoldEarned), clr: skin.Bad},
			{label: "Remnants earned", value: fmt.Sprintf("+%d", g.RunState.RemnantEarned), clr: skin.GoldBright},
			{},
			{label: "Total remnants", value: fmt.Sprintf("%d", g.Meta.Remnants)},
			{label: "Total runs", value: fmt.Sprintf("%d", g.Meta.RunCount)},
			{label: "Deepest floor", value: fmt.Sprintf("%d", g.Meta.BestFloor)},
		}
	}
	drawSummary(screen, "You Have Fallen", color.NRGBA{196, 40, 30, 255}, rows, "Enter", "Return to the Threshold")
}

// drawVictoryScreen renders the run summary after the player wins.
func (g *Game) drawVictoryScreen(screen *ebiten.Image) {
	var rows []summaryRow
	if g.RunState != nil && g.Meta != nil {
		rows = []summaryRow{
			{label: "Floors cleared", value: fmt.Sprintf("%d of %d", g.RunState.FloorsCleared, g.RunState.TotalFloors)},
			{label: "Monsters slain", value: fmt.Sprintf("%d", g.RunState.KillCount)},
			{label: "Gold earned", value: fmt.Sprintf("%d", g.RunState.GoldEarned)},
			{label: "Remnants earned (doubled)", value: fmt.Sprintf("+%d", g.RunState.RemnantEarned), clr: skin.GoldBright},
			{},
			{label: "Total remnants", value: fmt.Sprintf("%d", g.Meta.Remnants)},
			{label: "Total runs", value: fmt.Sprintf("%d", g.Meta.RunCount)},
			{label: "Deepest floor", value: fmt.Sprintf("%d", g.Meta.BestFloor)},
		}
	}
	drawSummary(screen, "Victory", skin.GoldBright, rows, "Enter", "Return to the Threshold")
}
