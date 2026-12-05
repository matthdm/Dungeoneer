package game

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"dungeoneer/entities"
	"dungeoneer/items"
	"dungeoneer/menumanager"
	"dungeoneer/ui"

	"github.com/hajimehoshi/ebiten/v2"
)

// UIShots is a developer harness that opens every menu and panel in turn and
// saves a screenshot of each, so a change to the interface can be looked at
// without clicking through the game. Enabled with the -ui-shots flag; nil in
// normal play. Like the autoplay bot, run it from an empty working directory
// so it does not write to the real save.
type UIShots struct {
	Dir string

	steps []uiShotStep
	i     int
	wait  int
	due   string // name of the shot to take on the next Draw
	// overlay, when set, is drawn over the frame before it is saved (for
	// things that only appear under the cursor, such as a tooltip).
	overlay func(g *Game, screen *ebiten.Image)
}

type uiShotStep struct {
	name    string
	wait    int // ticks to let the screen settle before the shot
	do      func(g *Game)
	overlay func(g *Game, screen *ebiten.Image)
}

// EnableUIShots switches the screenshot script on.
func (g *Game) EnableUIShots(dir string) {
	s := &UIShots{Dir: dir}
	closeAll := func(g *Game) {
		mm := menumanager.Manager()
		for mm.IsMenuOpen() {
			mm.CloseActiveMenu()
		}
		for _, c := range []func(){
			func() { g.InventoryScreen.Close() },
			func() { g.Shop.Close() },
			func() { g.UpgradeStation.Close() },
			func() { g.EchoShrine.Close() },
			func() { g.LoreLibrary.Close() },
			func() { g.LoreReader.Close() },
			func() { g.ArtifactLibrary.Close() },
			func() { g.ArtifactLoadout.Close() },
			func() { g.DevTools.Hide() },
		} {
			c()
		}
		if g.DialoguePanel != nil && g.DialoguePanel.Active {
			g.DialoguePanel.Close()
		}
		if g.ControlsMenu != nil {
			g.ControlsMenu.Hide()
		}
		if g.DevMenu != nil && g.DevMenu.IsVisible() {
			g.DevMenu.TogglePalette()
		}
		if g.State == StateOptions {
			g.State = g.previousState
		}
	}
	add := func(name string, wait int, do func(g *Game)) {
		s.steps = append(s.steps, uiShotStep{name: name, wait: wait, do: func(g *Game) {
			closeAll(g)
			if do != nil {
				do(g)
			}
		}})
	}

	s.steps = append(s.steps, uiShotStep{name: "main_menu", wait: 40})
	add("hub", 90, func(g *Game) { g.loadHub() })
	add("character", 10, func(g *Game) {
		ids := []string{}
		for id := range items.Registry {
			ids = append(ids, id)
		}
		sortStrings(ids)
		for i, id := range ids {
			if i%4 == 0 && i < 48 {
				g.player.AddToInventory(items.NewItem(id))
			}
		}
		g.player.UnspentPoints = 3
		g.player.Gold = 1234
		g.InventoryScreen.Open()
	})
	s.steps = append(s.steps, uiShotStep{name: "tooltip", wait: 5, overlay: func(g *Game, screen *ebiten.Image) {
		for _, row := range g.player.Inventory.Grid {
			for _, it := range row {
				if it != nil && it.Description != "" {
					ui.DrawItemTooltip(screen, it, g.w/2, g.h/3)
					return
				}
			}
		}
	}})
	add("pause", 5, func(g *Game) { menumanager.Manager().Open(g.PauseMenu) })
	add("pause_settings", 5, func(g *Game) {
		menumanager.Manager().Open(g.PauseMenu)
		g.PauseMenu.SwitchToSettings()
	})
	add("pause_controls", 5, func(g *Game) {
		menumanager.Manager().Open(g.PauseMenu)
		g.PauseMenu.SwitchToControls()
	})
	add("load_level", 5, func(g *Game) { menumanager.Manager().Open(g.LoadLevelMenu) })
	add("procgen", 5, func(g *Game) { menumanager.Manager().Open(g.ProcGenMenu) })
	add("save_prompt", 5, func(g *Game) {
		if g.SavePrompt != nil {
			menumanager.Manager().Open(g.SavePrompt)
		}
	})
	add("options", 5, func(g *Game) { g.openOptions() })
	add("shop", 5, func(g *Game) { g.openShop() })
	add("upgrades", 5, func(g *Game) { g.openUpgradeStation() })
	add("echo_shrine", 5, func(g *Game) { g.openEchoShrine() })
	add("lore_library", 5, func(g *Game) {
		for i := range LoreRegistry {
			if i%2 == 0 {
				g.Meta.LoreUnlocked = appendUnique(g.Meta.LoreUnlocked, LoreRegistry[i].ID)
			}
		}
		g.openLoreLibrary()
	})
	add("lore_reader", 5, func(g *Game) {
		if len(LoreRegistry) > 0 {
			g.readLore(LoreRegistry[0].ID)
		}
	})
	add("artifact_library", 5, func(g *Game) { g.ArtifactLibrary.Open(g.Meta.ArtifactCollection) })
	add("dialogue", 60, func(g *Game) {
		for _, n := range g.NPCs {
			if n != nil && n.OnInteract == nil && n.Interactable {
				g.openDialogue(n)
				return
			}
		}
		// Nobody to talk to in a fresh hub: show the panel with stand-in lines.
		g.openDialogue(&entities.NPC{ID: "shots", Name: "Varn", DialogueLines: []string{
			"You came down the same stair I did. It was shorter then.",
			"Keep your light close. The dark here listens.",
		}})
	})
	add("dev_tools", 5, func(g *Game) { g.DevTools.Show() })
	add("dev_items", 5, func(g *Game) {
		if g.DevMenu != nil && !g.DevMenu.IsVisible() {
			g.DevMenu.TogglePalette()
		}
	})
	add("toast", 20, func(g *Game) {
		g.ActiveToast = ui.NewToast("Artifact discovered: Emberheart Sigil - added to your library")
	})
	add("loadout", 5, func(g *Game) { g.StartRun() })
	add("run_hud", 240, func(g *Game) {
		g.StartRun()
		if g.ArtifactLoadout.OnConfirm != nil {
			g.ArtifactLoadout.OnConfirm(g.ArtifactLoadout.Loadout)
		}
		g.ArtifactLoadout.Visible = false
	})
	add("run_hud_hurt", 40, func(g *Game) {
		g.player.HP = g.player.MaxHP / 5
		g.player.Mana = g.player.MaxMana / 2
		for i := 0; i < 3; i++ {
			if g.CombatAdapt != nil {
				g.CombatAdapt.HandleSkillActivation(g, i)
			}
		}
	})
	add("run_character", 5, func(g *Game) { g.InventoryScreen.Open() })
	add("death", 30, func(g *Game) { g.endRunDeath() })
	g.Shots = s
}

func appendUnique(list []string, id string) []string {
	for _, v := range list {
		if v == id {
			return list
		}
	}
	return append(list, id)
}

func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

// step runs the script: one step, a wait, a shot, the next step.
func (s *UIShots) step(g *Game) {
	if s.due != "" {
		return // waiting for Draw to take the shot
	}
	if s.wait > 0 {
		s.wait--
		if s.wait == 0 {
			s.due = s.steps[s.i].name
			s.overlay = s.steps[s.i].overlay
			s.i++
		}
		return
	}
	if s.i >= len(s.steps) {
		os.Exit(0)
	}
	st := s.steps[s.i]
	if st.do != nil {
		st.do(g)
	}
	s.wait = st.wait
	if s.wait < 1 {
		s.wait = 1
	}
}

func (s *UIShots) afterDraw(g *Game, screen *ebiten.Image) {
	if s.due == "" {
		return
	}
	if s.overlay != nil {
		s.overlay(g, screen)
	}
	name := filepath.Join(s.Dir, fmt.Sprintf("%02d_%s.png", s.i, s.due))
	s.due, s.overlay = "", nil
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		fmt.Println("ui-shots:", err)
		return
	}
	f, err := os.Create(name)
	if err != nil {
		fmt.Println("ui-shots:", err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, screen); err != nil {
		fmt.Println("ui-shots:", err)
	}
}
