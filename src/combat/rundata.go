package combat

// This file is the simulator's copy of the numbers the game uses to build a
// floor: enemy stats per biome, how they scale, which groups of enemies a room
// can hold, how many enemies a floor gets, how each role attacks and what the
// player gains from levels and rest. The combat package cannot import the game
// (it must stay free of Ebiten), so the values are written here and
// game/rundata_parity_test.go fails if either side changes alone. The scaling
// constants and heal percentages are the exception: the game reads those from
// here, so there is only one copy.

// EnemyRoleStats is one enemy of a biome, before floor scaling.
type EnemyRoleStats struct {
	Role       string
	BaseHP     int
	BaseDamage int
	BaseSpeed  int // ticks to walk one tile
	AttackRate int // ticks in one melee attack cycle
}

// BiomeEnemies mirrors game.BiomeConfigs[...].EnemyPool.
var BiomeEnemies = map[string][]EnemyRoleStats{
	"crypt": {
		{"melee", 30, 8, 30, 45}, {"ranged", 20, 6, 35, 60}, {"elite", 80, 15, 25, 40},
		{"swarm", 8, 3, 20, 30}, {"caster", 25, 10, 35, 70}, {"ambush", 40, 12, 25, 40},
	},
	"moss": {
		{"melee", 35, 9, 28, 45}, {"ranged", 22, 7, 32, 55}, {"elite", 100, 18, 22, 50},
		{"swarm", 6, 2, 18, 25}, {"caster", 28, 9, 35, 65}, {"ambush", 45, 14, 22, 40},
	},
	"gallery": {
		{"melee", 32, 10, 28, 42}, {"ranged", 18, 7, 33, 55}, {"elite", 90, 16, 24, 45},
		{"swarm", 7, 3, 20, 28}, {"caster", 24, 11, 36, 68}, {"ambush", 38, 13, 20, 38},
	},
	"brick": {
		{"melee", 28, 8, 30, 45}, {"ranged", 20, 6, 30, 50}, {"elite", 95, 20, 28, 55},
		{"swarm", 8, 4, 22, 30}, {"caster", 30, 12, 34, 65}, {"ambush", 50, 15, 28, 45},
	},
}

// RunBiomes are the biomes a run draws its floors from (game.availableBiomes).
var RunBiomes = []string{"crypt", "moss", "gallery", "brick"}

// enemyByRole returns the biome's enemy for a role, falling back to melee as
// the game does.
func enemyByRole(biome, role string) (EnemyRoleStats, bool) {
	pool, ok := BiomeEnemies[biome]
	if !ok {
		pool = BiomeEnemies["crypt"]
	}
	for _, e := range pool {
		if e.Role == role {
			return e, true
		}
	}
	for _, e := range pool {
		if e.Role == "melee" {
			return e, true
		}
	}
	return EnemyRoleStats{}, false
}

// Regular-enemy scaling: BaseHP and BaseDamage are multiplied by
// base + difficulty*ramp, where difficulty runs from 0 on the first floor to 1
// on the last. The game's encounter spawner reads these.
const (
	EnemyHPBase  = 1.25
	EnemyHPRamp  = 1.0
	EnemyDmgBase = 1.25
	EnemyDmgRamp = 0.75
)

// RunFloors is the length of a run (game.DefaultRunFloors). The last floor is
// the boss floor, which the simulator does not play.
const RunFloors = 7

// FloorDifficulty mirrors RunState.BuildFloorContext: 0 on floor 1, 1 on the
// last floor.
func FloorDifficulty(floor, totalFloors int) float64 {
	if totalFloors <= 1 {
		return 0
	}
	d := float64(floor-1) / float64(totalFloors-1)
	return min(max(d, 0), 1)
}

// ScaledEnemy returns an enemy's HP and damage on a floor, rounded as the
// game rounds them.
func ScaledEnemy(e EnemyRoleStats, difficulty float64) (hp, dmg int) {
	return int(float64(e.BaseHP) * (EnemyHPBase + difficulty*EnemyHPRamp)),
		int(float64(e.BaseDamage) * (EnemyDmgBase + difficulty*EnemyDmgRamp))
}

// Room size ranks, smallest first (levels.RoomSmall/Medium/Large).
const (
	RoomRankSmall = iota
	RoomRankMedium
	RoomRankLarge
)

// EncounterSlot is one or more enemies of a role in an encounter.
type EncounterSlot struct {
	Role  string
	Count int
}

// Encounter mirrors game.EncounterTemplate.
type Encounter struct {
	ID          string
	MinFloor    int
	MinRoomRank int
	Weight      float64
	Slots       []EncounterSlot
}

// Encounters mirrors game.encounterTemplates.
var Encounters = []Encounter{
	{"solo_guardian", 1, RoomRankSmall, 3.0, []EncounterSlot{{"melee", 1}}},
	{"ambush_pair", 1, RoomRankSmall, 2.0, []EncounterSlot{{"melee", 2}}},
	{"firing_line", 1, RoomRankMedium, 2.5, []EncounterSlot{{"ranged", 1}, {"melee", 2}}},
	{"corridor_patrol", 1, RoomRankSmall, 1.5, []EncounterSlot{{"melee", 1}}},
	{"swarm_room", 2, RoomRankMedium, 2.0, []EncounterSlot{{"swarm", 5}}},
	{"elite_and_adds", 3, RoomRankLarge, 1.0, []EncounterSlot{{"elite", 1}, {"melee", 2}}},
	{"caster_den", 2, RoomRankMedium, 2.0, []EncounterSlot{{"caster", 1}, {"melee", 1}}},
	{"ranged_nest", 1, RoomRankSmall, 1.5, []EncounterSlot{{"ranged", 2}}},
}

func (e Encounter) size() int {
	n := 0
	for _, s := range e.Slots {
		n += max(s.Count, 1)
	}
	return n
}

// EnemyBudget mirrors game.enemyBudget without its random 0–3 extra.
func EnemyBudget(floor int) int {
	return min(8+floor*3, 25)
}

// EnemyBudgetExtra is the exclusive upper bound of the random extra enemies
// the game adds to a floor's budget.
const EnemyBudgetExtra = 4

// What the level generator produces, measured over 90 generated floors
// (2026-12-05): about 25 rooms a floor whatever the floor number, of which
// roughly 40% are small, 32% medium and 28% large. That is far more rooms than
// the enemy budget fills, so the budget decides how many enemies a floor has.
// game/rundata_parity_test.go re-measures these.
const (
	FloorRooms      = 25
	RoomShareSmall  = 0.40
	RoomShareMedium = 0.32
)

// MeleeReach is the body-to-body distance a melee blow reaches (coords.MeleeRange).
const MeleeReach = 1.5

// EnemyAttack mirrors entities.AttackDef: how one role attacks.
type EnemyAttack struct {
	Ranged       bool
	WindupTicks  int
	RecoverTicks int
	StartRange   float64 // begins a wind-up within this distance
	HitRange     float64 // a melee blow lands within this distance
}

// EnemyAttackForRole mirrors entities.AttackDefForRole.
func EnemyAttackForRole(role string, attackRate int) EnemyAttack {
	melee := func(windup, minRecover int, hitRange float64) EnemyAttack {
		return EnemyAttack{WindupTicks: windup, RecoverTicks: max(attackRate-windup, minRecover), StartRange: MeleeReach, HitRange: hitRange}
	}
	switch role {
	case "elite":
		return melee(45, 15, 2.0)
	case "swarm":
		return melee(15, 10, MeleeReach)
	case "ambush":
		return melee(20, 12, MeleeReach)
	case "ranged":
		return EnemyAttack{Ranged: true, WindupTicks: 20, RecoverTicks: 40, StartRange: 6}
	case "caster":
		return EnemyAttack{Ranged: true, WindupTicks: 40, RecoverTicks: 50, StartRange: 7}
	}
	return melee(30, 12, MeleeReach)
}

// Enemy behaviour the simulator copies from entities (monster.go,
// ranged.monster.go, caster.monster.go). An engaged melee enemy sprints, one
// step in half the time but never under ChargeMinTicks, while it is more than
// ChargeMinTiles from the player. Ranged enemies and casters open fire from
// RangedEnemyReach, whatever their attack's own StartRange says.
const (
	ChargeMinTiles   = 3
	ChargeMinTicks   = 8
	RangedEnemyReach = 8.0
)

// Player rules the game and the simulator share.
const (
	// FloorRestHealPct is the share of max HP restored on descending a floor.
	FloorRestHealPct = 25
	// LevelUpHealPct is the share of max HP restored on gaining a level.
	LevelUpHealPct = 40
	// StatPointsPerLevel is how many stat points a level grants.
	StatPointsPerLevel = 3
	// StartingStat is every stat's value at the start of a run.
	StartingStat = 1

	// Auto-attack reach (tiles) and interval (seconds) by class, as the game's
	// combat adapter sets them.
	KnightAttackRange    = 1.5
	KnightAttackInterval = 0.8
	MageAttackRange      = 8.0
	MageAttackInterval   = 1.0
)

// PlayerMaxHP, PlayerBaseDamage and PlayerMaxMana mirror
// entities.Player.RecalculateStats for a player with no stat gear.
func PlayerMaxHP(vitality int) int      { return 100 + vitality*5 }
func PlayerBaseDamage(strength int) int { return 5 + strength*2 }
func PlayerMaxMana(intelligence int) int {
	return baseMana + intelligence*manaPerINT
}

// ItemStats is what wearing an artifact's item adds to the player. Mana is
// flat mana ("+N Max Mana"); MaxHP bonuses are part of ArtifactEffect.
type ItemStats struct {
	Str, Vit, Int, Mana int
}

// ArtifactItemStats mirrors the Stats of the item that grants each artifact,
// keyed by engine artifact ID. Run mode applies them, since a build wears its
// items from the first floor.
var ArtifactItemStats = map[string]ItemStats{
	"slash_combo":           {Str: 2, Vit: 1},
	"arcane_bolt":           {Int: 2},
	"arcane_spray":          {Int: 2},
	"fireball":              {Str: 1, Int: 1},
	"lightning_storm":       {Int: 1},
	"fractal_bloom":         {Vit: 2, Int: 2},
	"fractal_canopy":        {Int: 3},
	"ironbreaker_gauntlets": {Str: 2},
	"ashbound_chain":        {Mana: 4},
	"grave_reaper":          {Mana: 6},
	"void_rift_catalyst":    {Mana: 6},
	"voidbound_pendant":     {Mana: 6},
	"ember_mantle":          {Int: 1},
	"void_mirror_pendant":   {Mana: 6},
	"arcane_surge":          {Mana: 10},
	"arcane_tempo_ring":     {Int: 4},
	"blood_price":           {Mana: 6},
	"soul_harvest":          {Mana: 8},
	"resonance_crystal":     {Int: 2},
	"arcane_tempo_belt":     {Mana: 8},
	"hollow_sigil":          {Mana: 6},
	"iron_will_band":        {Str: 3}, // the same bonus as its ArtifactEffect.StrBonus; counted once
}
