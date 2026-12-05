package game

import (
	"testing"

	"dungeoneer/combat"
	"dungeoneer/coords"
	"dungeoneer/entities"
	"dungeoneer/items"
	"dungeoneer/levels"
	"dungeoneer/progression"
	"dungeoneer/spells"
)

// The benchmarker's run simulator keeps its own copy of the numbers the game
// builds a floor from (combat/rundata.go). These tests fail when one side
// changes without the other, so a build evaluation always describes the game
// that ships.

func TestRunData_EnemyStatsMatchBiomes(t *testing.T) {
	for _, biome := range availableBiomes {
		cfg := BiomeConfigs[biome]
		mirror, ok := combat.BiomeEnemies[string(biome)]
		if !ok {
			t.Errorf("biome %q is missing from combat.BiomeEnemies", biome)
			continue
		}
		if len(mirror) != len(cfg.EnemyPool) {
			t.Errorf("biome %q: %d enemies in the game, %d in the simulator", biome, len(cfg.EnemyPool), len(mirror))
			continue
		}
		for i, def := range cfg.EnemyPool {
			want := combat.EnemyRoleStats{Role: def.Role, BaseHP: def.BaseHP, BaseDamage: def.BaseDamage, BaseSpeed: def.BaseSpeed, AttackRate: def.AttackRate}
			if mirror[i] != want {
				t.Errorf("biome %q enemy %d: game %+v, simulator %+v", biome, i, want, mirror[i])
			}
		}
	}
	if len(combat.RunBiomes) != len(availableBiomes) {
		t.Fatalf("run biomes: game has %d, simulator %d", len(availableBiomes), len(combat.RunBiomes))
	}
	for i, b := range availableBiomes {
		if combat.RunBiomes[i] != string(b) {
			t.Errorf("run biome %d: game %q, simulator %q", i, b, combat.RunBiomes[i])
		}
	}
}

func TestRunData_EncountersMatchTemplates(t *testing.T) {
	rank := map[levels.RoomSize]int{
		levels.RoomSmall: combat.RoomRankSmall, levels.RoomMedium: combat.RoomRankMedium, levels.RoomLarge: combat.RoomRankLarge,
	}
	if len(combat.Encounters) != len(encounterTemplates) {
		t.Fatalf("%d templates in the game, %d in the simulator", len(encounterTemplates), len(combat.Encounters))
	}
	for i, tmpl := range encounterTemplates {
		m := combat.Encounters[i]
		if tmpl.MaxFloor != 0 {
			t.Errorf("template %q has a MaxFloor, which the simulator does not model", tmpl.ID)
		}
		if m.ID != tmpl.ID || m.MinFloor != tmpl.MinFloor || m.MinRoomRank != rank[tmpl.MinRoomSize] || m.Weight != tmpl.Weight {
			t.Errorf("template %d: game {%s floor %d size %s weight %g}, simulator %+v", i, tmpl.ID, tmpl.MinFloor, tmpl.MinRoomSize, tmpl.Weight, m)
		}
		if len(m.Slots) != len(tmpl.Enemies) {
			t.Errorf("template %q: %d slots in the game, %d in the simulator", tmpl.ID, len(tmpl.Enemies), len(m.Slots))
			continue
		}
		for j, slot := range tmpl.Enemies {
			if m.Slots[j].Role != slot.Role || m.Slots[j].Count != slotEnemyCount(slot) {
				t.Errorf("template %q slot %d: game %s x%d, simulator %+v", tmpl.ID, j, slot.Role, slotEnemyCount(slot), m.Slots[j])
			}
		}
	}
}

func TestRunData_FloorRulesMatch(t *testing.T) {
	if combat.RunFloors != DefaultRunFloors {
		t.Errorf("run length: game %d floors, simulator %d", DefaultRunFloors, combat.RunFloors)
	}
	rs := NewRunState(DefaultRunFloors)
	for floor := 1; floor <= DefaultRunFloors; floor++ {
		ctx := rs.BuildFloorContext(floor)
		if d := combat.FloorDifficulty(floor, DefaultRunFloors); d != ctx.Difficulty {
			t.Errorf("floor %d difficulty: game %g, simulator %g", floor, ctx.Difficulty, d)
		}
		// The game adds 0..EnemyBudgetExtra-1 at random.
		for range 50 {
			b := enemyBudget(floor)
			if base := combat.EnemyBudget(floor); b < base || b >= base+combat.EnemyBudgetExtra {
				t.Fatalf("floor %d budget %d outside the simulator's %d..%d", floor, b, base, base+combat.EnemyBudgetExtra-1)
			}
		}
	}
}

// The simulator deals rooms out by measured shares; re-measure them.
func TestRunData_RoomCountAndSizesMatchGenerator(t *testing.T) {
	const floors = 24
	rooms := 0
	sizes := map[levels.RoomSize]int{}
	for i := range floors {
		rs := NewRunState(DefaultRunFloors)
		lvl := levels.Generate64x64(rs.BuildFloorContext(1 + i%combat.LastSimFloor).GenParams)
		rooms += len(lvl.Rooms)
		for _, r := range lvl.Rooms {
			sizes[r.Size]++
		}
	}
	if avg := float64(rooms) / floors; avg < combat.FloorRooms-4 || avg > combat.FloorRooms+4 {
		t.Errorf("the generator makes %.1f rooms a floor, the simulator assumes %d", avg, combat.FloorRooms)
	}
	small := float64(sizes[levels.RoomSmall]) / float64(rooms)
	medium := float64(sizes[levels.RoomMedium]) / float64(rooms)
	if d := small - combat.RoomShareSmall; d < -0.12 || d > 0.12 {
		t.Errorf("small rooms are %.0f%% of a floor, the simulator assumes %.0f%%", small*100, combat.RoomShareSmall*100)
	}
	if d := medium - combat.RoomShareMedium; d < -0.12 || d > 0.12 {
		t.Errorf("medium rooms are %.0f%% of a floor, the simulator assumes %.0f%%", medium*100, combat.RoomShareMedium*100)
	}
}

func TestRunData_EnemyAttacksMatch(t *testing.T) {
	if combat.MeleeReach != coords.MeleeRange {
		t.Errorf("melee reach: game %g, simulator %g", coords.MeleeRange, combat.MeleeReach)
	}
	for _, role := range []string{"melee", "ranged", "elite", "swarm", "caster", "ambush", ""} {
		for _, rate := range []int{25, 40, 45, 70} {
			def := entities.AttackDefForRole(role, rate)
			m := combat.EnemyAttackForRole(role, rate)
			ranged := def.Kind != entities.AttackMelee
			if m.Ranged != ranged || m.WindupTicks != def.WindupTicks || m.RecoverTicks != def.RecoverTicks ||
				m.StartRange != def.StartRange || (!ranged && m.HitRange != def.HitRange) {
				t.Errorf("role %q rate %d: game %+v, simulator %+v", role, rate, def, m)
			}
		}
	}
}

func TestRunData_PlayerRulesMatch(t *testing.T) {
	p := entities.NewPlayer(nil)
	if s := p.Stats; s.Strength != combat.StartingStat || s.Vitality != combat.StartingStat || s.Intelligence != combat.StartingStat {
		t.Errorf("starting stats %+v, simulator starts every stat at %d", s, combat.StartingStat)
	}
	for _, v := range []int{1, 5, 12} {
		p.Stats.Strength, p.Stats.Vitality, p.Stats.Intelligence = v, v, v
		p.RecalculateStats()
		if p.MaxHP != combat.PlayerMaxHP(v) || p.Damage != combat.PlayerBaseDamage(v) || p.MaxMana != combat.PlayerMaxMana(v) {
			t.Errorf("stats %d: game HP %d damage %d mana %d, simulator %d %d %d", v, p.MaxHP, p.Damage, p.MaxMana,
				combat.PlayerMaxHP(v), combat.PlayerBaseDamage(v), combat.PlayerMaxMana(v))
		}
	}
	before := p.UnspentPoints
	p.AddEXP(progression.EXPToLevel(p.Level))
	if got := p.UnspentPoints - before; got != combat.StatPointsPerLevel {
		t.Errorf("a level grants %d points in the game, %d in the simulator", got, combat.StatPointsPerLevel)
	}
}

func TestRunData_ItemStatsMatchItems(t *testing.T) {
	if err := items.LoadDefaultItems(); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for id, it := range items.Registry {
		key := id
		if _, ok := combat.ArtifactEffects[key]; !ok {
			key = it.GrantsAbility
			if _, ok := combat.ArtifactEffects[key]; !ok {
				continue
			}
		}
		want := combat.ItemStats{Str: it.Stats["Strength"], Vit: it.Stats["Vitality"], Int: it.Stats["Intelligence"], Mana: it.Stats["MaxMana"]}
		if got := combat.ArtifactItemStats[key]; got != want {
			t.Errorf("%s (item %s): game %+v, simulator %+v", key, id, want, got)
		}
		seen[key] = true
	}
	for key := range combat.ArtifactItemStats {
		if !seen[key] {
			t.Errorf("simulator has item stats for %q, which no item grants", key)
		}
	}
}

// The registry's slash_combo entry stands for the average swing of the combo
// the game actually plays.
func TestRunData_SlashComboMatchesItsSwings(t *testing.T) {
	var cd, mult float64
	for _, hit := range spells.SlashComboHits[:3] {
		cd += hit.SweepTime + hit.FadeTime
		mult += hit.DamageMult
	}
	cd, mult = cd/3, mult/3
	eff := combat.ArtifactEffects["slash_combo"]
	if d := eff.Cooldown - cd; d < -0.02 || d > 0.02 {
		t.Errorf("slash_combo cooldown %.3f, the swings average %.3f", eff.Cooldown, cd)
	}
	if d := eff.DamageMultiplier - mult; d < -0.02 || d > 0.02 {
		t.Errorf("slash_combo multiplier %.3f, the swings average %.3f", eff.DamageMultiplier, mult)
	}
}
