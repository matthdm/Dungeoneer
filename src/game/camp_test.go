package game

import (
	"testing"

	"dungeoneer/entities"
	"dungeoneer/movement"
	"dungeoneer/sprites"

	"github.com/hajimehoshi/ebiten/v2"
)

func campTestGame(meta *MetaSave) *Game {
	img := ebiten.NewImage(1, 1)
	ss := &sprites.SpriteSheet{
		Floor: img, Glyph: img, Portal: img, Campfire: img, DeathMarker: img, GlyphStatue: img,
		DragonStatue: img, EnchantedWater: img, Statue: img,
	}
	g := &Game{spriteSheet: ss, Meta: meta, player: &entities.Player{TileX: campSpawn[0], TileY: campSpawn[1], MoveController: movement.NewMovementController(5)}}
	g.currentLevel = g.buildCamp()
	g.dressCamp()
	return g
}

// Whatever the meta save holds, the player can walk from the fire to the
// portal and to every spot a person or station stands on.
func TestCamp_EverySpotReachable(t *testing.T) {
	full := &MetaSave{TotalDeaths: 99, CompletedRuns: 99,
		NPCMeta:  map[string]*NPCMetaState{"varn": {Met: true}},
		HubState: map[string]bool{MilestoneEchoShrine: true, MilestoneLoreLibrary: true}}
	for name, meta := range map[string]*MetaSave{"nil": nil, "new": {}, "full": full} {
		g := campTestGame(meta)
		got := reachable(g)
		for spot, p := range campSpots {
			if !got[p] {
				t.Errorf("%s: %s at %v cannot be reached from the fire", name, spot, p)
			}
		}
		next := false
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			next = next || got[[2]int{campDescent.x + d[0], campDescent.y + d[1]}]
		}
		if !next && !got[[2]int{campDescent.x, campDescent.y}] {
			t.Errorf("%s: the portal cannot be reached", name)
		}
	}
}

// Graves follow the death count, up to the cap, and never repeat a tile.
func TestCamp_GravesFollowDeaths(t *testing.T) {
	count := func(g *Game) int {
		n := 0
		for _, row := range g.currentLevel.Tiles {
			for _, tile := range row {
				for _, s := range tile.Sprites {
					if s.ID == propStatuePrefix+"gravemarker" {
						n++
					}
				}
			}
		}
		return n
	}
	if len(campGraveSlots()) < campGraveMax {
		t.Fatalf("only %d grave slots for a cap of %d", len(campGraveSlots()), campGraveMax)
	}
	for deaths, want := range map[int]int{0: 0, 3: 3, 500: campGraveMax} {
		if got := count(campTestGame(&MetaSave{TotalDeaths: deaths})); got != want {
			t.Errorf("%d deaths: %d graves, want %d", deaths, got, want)
		}
	}
}
