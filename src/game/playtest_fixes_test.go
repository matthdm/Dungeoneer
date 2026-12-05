package game

import (
	"testing"

	"dungeoneer/entities"
)

func TestMigrateMetaSave_NewSaveOwnsStarterArtifactsAndLoadout(t *testing.T) {
	m := &MetaSave{}
	migrateMetaSave(m)
	for _, id := range StarterArtifacts {
		if !m.HasArtifact(id) {
			t.Errorf("new save is missing starter artifact %q", id)
		}
	}
	if m.ArtifactLoadout[0] == "" {
		t.Error("new save has an empty loadout; a run would start with no abilities")
	}
}

func TestMigrateMetaSave_KeepsAChosenLoadout(t *testing.T) {
	m := &MetaSave{}
	m.ArtifactLoadout[3] = "shroud_cloak"
	migrateMetaSave(m)
	if m.ArtifactLoadout[0] != "" || m.ArtifactLoadout[3] != "shroud_cloak" {
		t.Errorf("chosen loadout was overwritten: %v", m.ArtifactLoadout)
	}
}

func TestMigrateMetaSave_IsIdempotentAndDedupesEchoFiles(t *testing.T) {
	m := &MetaSave{EchoFiles: []string{"echoes/run_1.json", "echoes/run_1.json", "echoes/run_2.json"}}
	migrateMetaSave(m)
	migrateMetaSave(m)
	if len(m.ArtifactCollection) != len(StarterArtifacts) {
		t.Errorf("collection has %d entries after two migrations, want %d", len(m.ArtifactCollection), len(StarterArtifacts))
	}
	if len(m.EchoFiles) != 2 {
		t.Errorf("echo files = %v, want the two distinct paths", m.EchoFiles)
	}
}

func TestUnlockArtifact_ReportsOnlyNewOnes(t *testing.T) {
	m := &MetaSave{}
	if !m.UnlockArtifact("shroud_cloak") {
		t.Error("first unlock should report new")
	}
	if m.UnlockArtifact("shroud_cloak") {
		t.Error("second unlock should not report new")
	}
	if m.UnlockArtifact("") {
		t.Error("empty id should not unlock")
	}
}

func TestApplyMetaUpgrades_DoesNotStackWhenCalledTwice(t *testing.T) {
	g := &Game{
		player: &entities.Player{Equipment: entities.NewEquipmentSlots()},
		Meta:   &MetaSave{Upgrades: map[string]int{"iron_constitution": 2, "innate_dash": 1}},
	}
	g.applyMetaUpgrades()
	g.applyMetaUpgrades()
	if got, want := g.player.Stats.Vitality, 1+2*2; got != want {
		t.Errorf("Vitality = %d after applying upgrades twice, want %d", got, want)
	}
}

func TestAdvanceFloor_IgnoresRepeatPressesDuringTheFade(t *testing.T) {
	g := &Game{
		RunState:   NewRunState(7),
		Transition: &Transition{fadeOutDur: 0.4, holdDur: 0.05, fadeInDur: 0.4},
	}
	g.advanceFloor()
	g.advanceFloor()
	g.advanceFloor()
	if g.RunState.FloorsCleared != 1 {
		t.Errorf("FloorsCleared = %d after three presses during one fade, want 1", g.RunState.FloorsCleared)
	}
}

func TestWorldPaused_WhileLeavingAFloor(t *testing.T) {
	g := &Game{Transition: &Transition{fadeOutDur: 0.4, holdDur: 0.05, fadeInDur: 0.4}}
	if g.worldPaused() {
		t.Error("idle transition should not pause the world")
	}
	g.Transition.Start(func() {})
	if !g.worldPaused() {
		t.Error("world should hold still while fading out")
	}
	g.Transition.StartFadeIn()
	if g.worldPaused() {
		t.Error("world should run again while fading back in")
	}
}
