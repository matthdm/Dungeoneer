package combat

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func runScenario(arts []string, rot []string, goal int) Scenario {
	return Scenario{
		Name: "t", Class: "mage", Artifacts: arts, SkillRotation: rot,
		Floor: goal, Iterations: 60, Mode: ModeRun, StatPriority: []string{"int", "vit", "int"},
	}
}

func TestRunMode_SameSeedSameResult(t *testing.T) {
	s := runScenario([]string{"arcane_bolt", "fireball"}, []string{"slot_1", "slot_2"}, 4)
	a := Simulate(s, SimOptions{Seed: 7})
	b := Simulate(s, SimOptions{Seed: 7})
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("same scenario and seed gave different results:\n%+v\n%+v", a, b)
	}
	if c := Simulate(s, SimOptions{Seed: 8}); reflect.DeepEqual(a, c) {
		t.Error("a different seed gave an identical result")
	}
}

func TestRunMode_BuildWithNoSkillsDoesNotFinishARun(t *testing.T) {
	res := Simulate(runScenario(nil, nil, LastSimFloor), SimOptions{})
	if res.SurvivalRate > 0.02 {
		t.Errorf("a mage with only its basic attack cleared floor %d in %.0f%% of runs", LastSimFloor, res.SurvivalRate*100)
	}
	if res.FloorClearRate[0] < res.FloorClearRate[len(res.FloorClearRate)-1] {
		t.Errorf("floor clear rates must not rise with depth: %v", res.FloorClearRate)
	}
}

func TestRunMode_RoomWithNoEnemiesCostsNoHP(t *testing.T) {
	s := runScenario([]string{"arcane_bolt"}, []string{"slot_1"}, 1)
	r := newRunSim(s, NewDefaultCombatEngine(1), rand.New(rand.NewPCG(1, 2)), &simTotals{dmgByTag: map[string]int64{}}, SimOptions{}, false)
	hp := r.state.PlayerHP
	r.floor, r.biome = 1, "crypt"
	r.walk()
	r.spawn(Encounter{ID: "empty"})
	if !r.fight() {
		t.Fatal("an empty room was not cleared")
	}
	if r.state.PlayerHP != hp || r.stats.dmgTaken != 0 {
		t.Errorf("an empty room cost HP: %d -> %d", hp, r.state.PlayerHP)
	}
}

func TestRunMode_StartsAtTheGamesStartingStats(t *testing.T) {
	s := runScenario([]string{"lightning"}, []string{"slot_1"}, 1) // an item with no stats
	s.Stats = BaseStats{Strength: 30, Vitality: 30, Intelligence: 30}
	r := newRunSim(s, NewDefaultCombatEngine(1), rand.New(rand.NewPCG(1, 2)), &simTotals{dmgByTag: map[string]int64{}}, SimOptions{}, false)
	st := r.state
	hat := ArtifactItemStats[ClassPrimary("mage")] // every mage wears its basic attack's item
	if st.PlayerMaxHP != PlayerMaxHP(StartingStat+hat.Vit) || st.PlayerDamage != PlayerBaseDamage(StartingStat+hat.Str) ||
		st.PlayerMaxMana != PlayerMaxMana(StartingStat+hat.Int)+hat.Mana {
		t.Errorf("run mode must ignore scenario stats: HP %d damage %d mana %d", st.PlayerMaxHP, st.PlayerDamage, st.PlayerMaxMana)
	}
}

func TestRunMode_FloorEncountersRespectBudgetAndFloor(t *testing.T) {
	s := runScenario(nil, nil, 1)
	r := newRunSim(s, NewDefaultCombatEngine(1), rand.New(rand.NewPCG(3, 4)), &simTotals{dmgByTag: map[string]int64{}}, SimOptions{}, false)
	for floor := 1; floor <= LastSimFloor; floor++ {
		r.floor = floor
		for range 200 {
			total := 0
			for _, enc := range r.floorEncounters() {
				if enc.MinFloor > floor {
					t.Fatalf("floor %d drew %q, which starts on floor %d", floor, enc.ID, enc.MinFloor)
				}
				total += enc.size()
			}
			if limit := EnemyBudget(floor) + EnemyBudgetExtra - 1; total > limit {
				t.Fatalf("floor %d holds %d enemies, budget is at most %d", floor, total, limit)
			}
		}
	}
}

func TestRunMode_LevelUpHealsAndAddsStats(t *testing.T) {
	s := runScenario([]string{"arcane_bolt"}, []string{"slot_1"}, 1)
	s.StatPriority = []string{"vit", "vit", "str"}
	r := newRunSim(s, NewDefaultCombatEngine(1), rand.New(rand.NewPCG(1, 2)), &simTotals{dmgByTag: map[string]int64{}}, SimOptions{}, false)
	r.floor = 1
	r.state.PlayerHP = 10
	r.state.PlayerEXP = r.state.PlayerEXPToNext - 1
	maxHP, dmg := r.state.PlayerMaxHP, r.state.PlayerDamage
	r.killed(false)
	if r.state.PlayerLevel != 2 || r.state.PlayerMaxHP != maxHP+10 || r.state.PlayerDamage != dmg+2 {
		t.Fatalf("level %d, max HP %d (was %d), damage %d (was %d)", r.state.PlayerLevel, r.state.PlayerMaxHP, maxHP, r.state.PlayerDamage, dmg)
	}
	if want := 10 + r.state.PlayerMaxHP*LevelUpHealPct/100; r.state.PlayerHP != want {
		t.Errorf("HP after level-up %d, want %d", r.state.PlayerHP, want)
	}
}

func TestRunMode_ClickAttackIsUsedWhenNoSkillIsReady(t *testing.T) {
	for _, class := range []string{"mage", "knight"} {
		s := runScenario(nil, nil, 2)
		s.Class = class
		res := Simulate(s, SimOptions{})
		if res.Skills[ClassPrimary(class)].DamageShare < 0.3 {
			t.Errorf("%s: the click attack dealt %.0f%% of the damage; a build with no skills should lean on it",
				class, res.Skills[ClassPrimary(class)].DamageShare*100)
		}
	}
}
