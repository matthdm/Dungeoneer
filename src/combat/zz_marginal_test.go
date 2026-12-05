package combat

import (
	"os"
	"path/filepath"
	"strings"
	"fmt"
	"sort"
	"testing"
)

func TestZZMarginal(t *testing.T) {
	ids := make([]string, 0, len(ArtifactEffects))
	for id := range ArtifactEffects {
		if id != "arcane_bolt" && id != "slash_combo" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, class := range []string{"knight", "mage"} {
		prio := []string{"str", "vit", "str"}
		if class == "mage" {
			prio = []string{"int", "vit", "int"}
		}
		var sc []Scenario
		sc = append(sc, Scenario{Name: class + " bare", Class: class, Floor: 6, Iterations: 200, Mode: ModeRun, StatPriority: prio})
		for _, id := range ids {
			s := Scenario{Name: class + " " + id, Class: class, Floor: 6, Iterations: 200, Mode: ModeRun, StatPriority: prio, Artifacts: []string{id}}
			if eff := ArtifactEffects[id]; !(eff.IsPassive && eff.Cooldown == 0) {
				s.SkillRotation = []string{"slot_1"}
			}
			sc = append(sc, s)
		}
		for _, r := range SimulateAll(sc, SimOptions{}) {
			fmt.Printf("ZZ %-32s clears %5.1f%%  floors %.2f  dmgIn %.2f heal %.2f\n", r.ScenarioName, r.SurvivalRate*100, r.AvgFloorsCleared, r.DamageTakenPerSec, r.HealingPerSec)
		}
	}
}

func TestZZAblate(t *testing.T) {
	files, _ := filepath.Glob("../cmd/benchmarker/scenarios/*.json")
	for _, f := range files {
		want := os.Getenv("ZZ")
		if want != "" && !strings.Contains(f, want) {
			continue
		}
		base, err := LoadScenario(f)
		if err != nil || base.Mode != ModeRun {
			continue
		}
		base.Iterations = 300
		sc := []Scenario{base}
		for i, id := range base.Artifacts {
			if id == "" {
				continue
			}
			s := base
			s.Name = "  -" + id
			s.Artifacts = append([]string(nil), base.Artifacts...)
			s.Artifacts[i] = ""
			sc = append(sc, s)
		}
		for _, r := range SimulateAll(sc, SimOptions{}) {
			fmt.Printf("ZZ %-40s clears %5.1f%%  dmgIn %.2f heal %.2f dps %.1f\n", r.ScenarioName, r.SurvivalRate*100, r.DamageTakenPerSec, r.HealingPerSec, r.DPS)
		}
	}
}
