package main

import (
	"dungeoneer/game"
	"dungeoneer/gamedata"
	"dungeoneer/images"
	"flag"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	testLevel := flag.String("test-level", "", "Load a specific level for testing")
	screenshotFile := flag.String("screenshot", "", "File path to save the first frame as a PNG and exit")
	autoplay := flag.Bool("autoplay", false, "Dev: let a bot play a run and log the result")
	autoShots := flag.String("autoplay-shots", "", "Dev: directory for autoplay screenshots")
	autoEvery := flag.Int("autoplay-shot-every", 300, "Dev: ticks between autoplay screenshots")
	autoTicks := flag.Int("autoplay-ticks", 36000, "Dev: stop autoplay after this many ticks")
	autoRuns := flag.Int("autoplay-runs", 1, "Dev: stop autoplay after this many runs")
	autoExplore := flag.Bool("autoplay-explore", true, "Dev: autoplay visits every room before the exit")
	autoLoadout := flag.String("autoplay-loadout", "", "Dev: comma-separated artifact IDs the bot starts with")
	autoSpeed := flag.Int("autoplay-speed", 1, "Dev: autoplay speed multiplier")
	uiShots := flag.String("ui-shots", "", "Dev: directory to save a screenshot of every menu to, then exit")
	flag.Parse()

	ebiten.SetWindowTitle("Dungeoneer")
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	images.SetDefaultWindowIcon()
	gamedata.Register(dataFS)

	g, err := game.NewGame(*testLevel, *screenshotFile)
	if err != nil {
		log.Fatal(err)
	}

	if *autoplay {
		g.EnableAutoplay(&game.AutoPlay{
			ShotDir: *autoShots, ShotEvery: *autoEvery, MaxTicks: *autoTicks,
			MaxRuns: *autoRuns, Explore: *autoExplore,
			Loadout: splitList(*autoLoadout),
		})
		if *autoSpeed > 1 {
			ebiten.SetTPS(60 * *autoSpeed)
		}
	}

	if *uiShots != "" {
		g.EnableUIShots(*uiShots)
	}

	if err = ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

// splitList splits a comma-separated flag value, dropping empty entries.
func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
