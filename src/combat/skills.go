package combat

// ArtifactEffect describes the engine-side behaviour of one artifact.
// Visual and audio reactions are handled by the game layer via events.
type ArtifactEffect struct {
	Cooldown            float64 // seconds; 0 = passive (no active use)
	Domain              string
	DamageMultiplier    float64
	AOERadius           float64
	IsBlinkStrike       bool
	IsTaunt             bool
	IsRoot              bool
	IsExecute           bool
	IsPassive           bool
	ExecuteThresholdPct int
	DurationSec         float64
	BurnDPS             int
	BurnDurationSec     float64
	DamageReductionPct  int

	// New fields for meta-build artifacts
	DamageCapPct         int     // stone_skin_idol: incoming damage capped at N% of max HP
	ShroudCooldownReset  float64 // shadows_return: reduce Shroud Cloak CD by N seconds on hit during shadow
	SkillDurationPct     int     // void_mirror_pendant / voidweave_wraps: +N% to all skill durations
	CooldownReductionPct int     // arcane_tempo_ring: -N% to all active cooldowns
	HPCostPct            int     // blood_price: costs N% of current HP on activation
	DamageFlat           int     // blood_price: flat void damage dealt
	HealOnKillPct        int     // soul_harvest: restore N% max HP on each kill
	HealOnKillFlat       int     // lifedrinker_robe: restore N flat HP on each kill
	SurgeDmgPerCooldown  int     // arcane_surge: damage per artifact currently on cooldown

	// Stat bonuses applied from ALL equipped items (passive or active with a Cooldown).
	// These are always-on bonuses regardless of whether the item has an active skill.
	AttackSpeedPct int // quicksilver_talisman: +N% attack speed (reduces attack interval)
	MaxHPBonus     int // flat +N max HP (stone_skin_idol, wardens_medallion, lifedrinker_robe, etc.)
	MaxHPMod       int // flat modifier to max HP, can be negative (marrow_ring: −15)
	StrBonus       int // iron_will_band: +N Strength (increases auto-attack damage)

	// Offensive passive bonuses
	DamageBonusPct     int // marrow_ring: flat +N% to all damage always
	DamageBonusLowHPPct int // blood_vow_amulet: +N% damage when player HP < 50%
	HPDrainPerSec      int // blood_vow_amulet: drain N HP per second (passive)
	DoTDmgBonusPct     int // resonance_crystal: +N% spell damage per active DoT stack

	// hollow_sigil routing
	VoidCostsHP bool // hollow_sigil: void-domain skill costs HP instead of mana

	// ManaCost is deducted on activation when the state models mana
	// (PlayerMaxMana > 0). Sims that don't populate mana are unaffected,
	// so benchmark results stay comparable.
	ManaCost int

	// CastRange is how far away (tiles) the target may be. 0 means the skill
	// uses the player's basic attack reach (CombatState.TargetInRange). Every
	// skill that acts on the target also needs line of sight to it.
	CastRange float64
	// CastsWithoutTarget marks a skill that is placed on the ground rather
	// than on an enemy (fractal_canopy): it always fires, and only damages a
	// target that happens to be valid.
	CastsWithoutTarget bool
	// TauntRadius is how far (tiles) an IsTaunt skill reaches. Enemies inside
	// it are forced onto the player by the game layer for the taunt's duration.
	TauntRadius float64

	// Spell-type fields — registered game spells (fireball, lightning, etc.).
	// Visuals stay in spells.game.go; the engine owns damage calculation.
	IsProjectile      bool    // single-target projectile (fireball, arcane_bolt)
	IsChain           bool    // chains to multiple targets (lightning)
	IsAOEField        bool    // persistent AoE field (lightning_storm, fractal_canopy)
	ChainCount        int     // targets hit by IsChain spells
	SpellDamageBase   int     // base spell damage before stat scaling
	SpellDamagePerINT float64 // damage per point of Intelligence
	SpellDamagePerSTR float64 // damage per point of Strength (slash_combo)

	// ThornsPct (thornweave_vest): a melee attacker takes this share of the
	// blow it lands, before the player's own protections. Thorns wound but
	// never kill. Applied where enemy hits land: entities.Monster's attack in
	// the game, enemyStrikes in the simulator.
	ThornsPct int

	// Healing field (fractal_canopy): for HealFieldSec seconds the caster,
	// standing in it, is healed once a second by an amount that grows from
	// HealPerSecMin to HealPerSecMax over HealGrowSec. The game layer applies
	// it (the field is a spell on the ground); the simulator mirrors it.
	HealPerSecMin int
	HealPerSecMax int
	HealGrowSec   float64
	HealFieldSec  float64
}

// ArtifactEffects is the engine's registry of known artifact IDs → effects.
// The game layer populates this via RegisterArtifact during startup so that
// artifacts defined in JSON are available to the simulation without importing
// game packages.
var ArtifactEffects = map[string]ArtifactEffect{
	// ── Wave 1: melee artifacts ────────────────────────────────────────────
	"ironbreaker_gauntlets": {
		Cooldown:         3.0,
		Domain:           "iron",
		DamageMultiplier: 1.8,
		AOERadius:        1.5,
		CastRange:        2.0, // a slam around the caster, whatever the class's own reach
	},
	"shroud_cloak": {
		Cooldown:         12.0,
		Domain:           "shadow",
		DamageMultiplier: 1.2,
		IsBlinkStrike:    true,
		CastRange:        5.0, // gap-closer: a 4-tile blink plus reach
		DurationSec:      1.0, // shadow window; shadows_return shortens the cooldown for each hit landed in it
	},
	"wardens_medallion": {
		Cooldown:           12.0,
		Domain:             "nature",
		IsTaunt:            true,
		TauntRadius:        4.0,
		DurationSec:        4.0,
		DamageReductionPct: 15,
		MaxHPBonus:         8,
		// The taunt is also a shield bash: it strikes a target in reach, and
		// still goes off (for the damage reduction) when nothing is.
		DamageMultiplier:   1.0,
		CastsWithoutTarget: true,
	},
	"ashbound_chain": {
		Cooldown:         10.0,
		Domain:           "void",
		IsRoot:           true,
		CastRange:        6.0,
		DurationSec:      1.5,
		DamageMultiplier: 1.0, // the chain lashes as it binds
	},
	"grave_reaper": {
		Cooldown:            6.0,
		Domain:              "void",
		IsExecute:           true,
		ExecuteThresholdPct: 30,
		CastRange:           3.0,
	},
	// Void Rift VFX pilot pair (2026-07-26)
	"void_rift_catalyst": {
		Cooldown:         8.0,
		Domain:           "void",
		DamageMultiplier: 1.8,
		AOERadius:        2.0, // the rift tears at everything beside the target
		IsRoot:           true,
		DurationSec:      1.0,
	},
	"voidbound_pendant": {
		Cooldown:         0,
		Domain:           "void",
		IsPassive:        true,
		SkillDurationPct: 15,
	},
	"ember_mantle": {
		Cooldown:        0,
		Domain:          "flame",
		IsPassive:       true,
		BurnDPS:         16,
		BurnDurationSec: 4.0,
	},

	// ── Wave 2: meta-build skill artifacts ────────────────────────────────

	// "The 55" tank core: incoming damage cannot exceed 12% of max HP
	"stone_skin_idol": {
		Cooldown:     0,
		Domain:       "nature",
		IsPassive:    true,
		DamageCapPct: 15,
		MaxHPBonus:   8,
	},
	// Perma-Shadow enabler: hitting an enemy while in shadow reduces Shroud Cloak CD by 3s
	"shadows_return": {
		Cooldown:            0,
		Domain:              "shadow",
		IsPassive:           true,
		ShroudCooldownReset: 0.5,
	},
	// Duration extender: passive +20% to all skill durations
	"void_mirror_pendant": {
		Cooldown:         0,
		Domain:           "void",
		IsPassive:        true,
		SkillDurationPct: 20,
	},
	// Surge Nuke elite: deal 12 × (artifacts currently on cooldown) arcane damage
	"arcane_surge": {
		Cooldown:            8.0,
		Domain:              "arcane",
		SurgeDmgPerCooldown: 18,
		CastRange:           8.0,
	},
	// CDR ring: passive -10% to all active cooldowns
	"arcane_tempo_ring": {
		Cooldown:             0,
		Domain:               "arcane",
		IsPassive:            true,
		CooldownReductionPct: 10,
	},
	// Sacrifice nuke: spend 25% current HP → 200 void damage
	"blood_price": {
		Cooldown:   12.0,
		Domain:     "void",
		HPCostPct:  6,
		DamageFlat: 90,
		AOERadius:  2.0, // the blood bursts around the target
		CastRange:  6.0,
	},
	// Sacrifice sustain: passive on-kill heal (20% max HP)
	"soul_harvest": {
		Cooldown:      0,
		Domain:        "void",
		IsPassive:     true,
		HealOnKillPct: 2,
	},

	// ── Game spells (registered for engine damage; visuals stay in spells.game.go) ──
	// Mana costs match the legacy spellManaCost table so the HUD's cost display
	// stays truthful whichever combat path is live.
	"fireball": {
		Cooldown: 3.0, Domain: "flame", IsProjectile: true, AOERadius: 2.0,
		SpellDamageBase: 22, SpellDamagePerINT: 1.6, ManaCost: 8, CastRange: 8.0,
		// The burn is what makes fireball a primer (Burning) and what Wildfire
		// doubles. Added with the synergy system (SY1).
		BurnDPS: 6, BurnDurationSec: 4.0,
	},
	// arcane_bolt and slash_combo are the classes' left-click attacks. The game
	// fires them from its own click handler, not through an engine slot, and
	// reads these numbers (handleArcaneBolt, handleSlashCombo); the simulator
	// presses them whenever no skill is ready. They are extra to the engine's
	// automatic basic attack, which keeps running while a target is selected.
	"arcane_bolt": {
		Cooldown: 0.3, Domain: "arcane", IsProjectile: true,
		SpellDamageBase: 3, SpellDamagePerINT: 0.5, ManaCost: 2, CastRange: 8.0,
	},
	// arcane_spray is a held channel the game runs outside the engine: every
	// 0.25 s it deals 3 + INT/2 to everything in its cone and it drains its
	// mana cost per second. This entry is one second of that channel, so the
	// simulator and the tooltips describe what the game does.
	"arcane_spray": {
		Cooldown: 1.0, Domain: "arcane", AOERadius: 2.0,
		SpellDamageBase: 12, SpellDamagePerINT: 2.0, ManaCost: 5, CastRange: 5.0,
	},
	"lightning": {
		Cooldown: 2.5, Domain: "arcane", IsChain: true, ChainCount: 3,
		SpellDamageBase: 14, SpellDamagePerINT: 1.0, ManaCost: 6, CastRange: 8.0,
	},
	// AoE fields: SpellDamageBase is DPS; engine applies DPS × DurationSec as one
	// hit, and the field then counts as an active DoT on the target for
	// DurationSec (resonance_crystal).
	"lightning_storm": {
		Cooldown: 6.0, Domain: "arcane", IsAOEField: true, DurationSec: 3.0,
		SpellDamageBase: 11, SpellDamagePerINT: 0.7, ManaCost: 20, CastRange: 8.0,
	},
	"fractal_bloom": {
		Cooldown: 3.0, Domain: "nature", AOERadius: 2.0,
		SpellDamageBase: 14, SpellDamagePerINT: 0.7, ManaCost: 12, CastRange: 8.0,
	},
	// fractal_canopy: nature AoE field, 4s; total dmg = DPS × duration
	"fractal_canopy": {
		Cooldown: 16.0, Domain: "nature", IsAOEField: true, DurationSec: 4.0,
		SpellDamageBase: 8, SpellDamagePerINT: 0.6, ManaCost: 15, CastRange: 8.0,
		CastsWithoutTarget: true, // a healing field placed by the cursor
		HealPerSecMin: 1, HealPerSecMax: 2, HealGrowSec: 3, HealFieldSec: 5,
	},
	// chaos_ray: high-damage void beam (elite-tier)
	"chaos_ray": {
		Cooldown: 5.0, Domain: "void",
		SpellDamageBase: 34, SpellDamagePerINT: 2.0, ManaCost: 12, CastRange: 10.0,
	},
	// slash_combo: the knight's three-swing combo. One entry stands for the
	// average swing: spells.SlashComboHits gives the real cooldown and damage
	// of each (1.0x, 1.2x and 1.8x weapon damage over 0.95 s), and every swing
	// hits whatever stands in its arc.
	"slash_combo": {
		Cooldown: 0.32, Domain: "iron", DamageMultiplier: 1.33, AOERadius: 1.5,
	},

	// ── Build-enabling stat items ───────────────────────────────────────────────
	// arcane_tempo_belt: CDR belt (pairs with arcane_tempo_ring in mage builds)
	"arcane_tempo_belt": {IsPassive: true, Domain: "arcane", CooldownReductionPct: 10},
	// quicksilver_talisman: iron speed talisman — +15% attack speed
	"quicksilver_talisman": {IsPassive: true, Domain: "iron", AttackSpeedPct: 30},
	// iron_will_band: +2 STR ring; adrenaline stacking is future work
	"iron_will_band": {IsPassive: true, Domain: "iron", StrBonus: 3},
	// lifedrinker_robe: +10 MaxHP robe, heal 6 HP flat on kill
	"lifedrinker_robe": {IsPassive: true, Domain: "nature", MaxHPBonus: 10, HealOnKillFlat: 1},
	// hollow_sigil: +6 MaxMana sigil; void skills cost HP instead of mana
	"hollow_sigil": {IsPassive: true, Domain: "void", VoidCostsHP: true, DamageBonusPct: 25},
	// blood_vow_amulet: drain 5 HP/s passively; +20% damage when below 50% HP
	"blood_vow_amulet": {IsPassive: true, Domain: "void", DamageBonusLowHPPct: 30},
	// marrow_ring: −15 max HP, +12% damage always
	"marrow_ring": {IsPassive: true, Domain: "void", MaxHPMod: -10, DamageBonusPct: 20},
	// resonance_crystal: CDR + skill duration + 8% spell damage per active DoT
	"resonance_crystal": {IsPassive: true, Domain: "arcane", CooldownReductionPct: 8, SkillDurationPct: 10, DoTDmgBonusPct: 25},
	// thornweave_vest: +8 MaxHP; thorn return damage is future work
	"thornweave_vest": {IsPassive: true, Domain: "nature", MaxHPBonus: 8, ThornsPct: 80},
	// voidweave_wraps: +12 MaxHP, +20% skill duration
	"voidweave_wraps": {IsPassive: true, Domain: "void", MaxHPBonus: 12, SkillDurationPct: 20},
}

// ClassPrimary is the artifact ID of a class's left-click attack.
func ClassPrimary(class string) string {
	if class == "knight" {
		return "slash_combo"
	}
	return "arcane_bolt"
}

// PrimaryDamage is the damage of one left-click attack before any crit.
func PrimaryDamage(eff ArtifactEffect, weaponDamage, strength, intelligence int) int {
	return eff.SpellDamageBase + int(float64(intelligence)*eff.SpellDamagePerINT) +
		int(float64(strength)*eff.SpellDamagePerSTR) + int(float64(weaponDamage)*eff.DamageMultiplier)
}

// RegisterArtifact adds or replaces an entry in the engine registry.
// Call this from the game layer after loading artifact JSON so the simulation
// uses real cooldown values rather than the stub fallback.
func RegisterArtifact(id string, effect ArtifactEffect) {
	ArtifactEffects[id] = effect
}

// MaxCooldownReductionPct caps total cooldown reduction, matching the cap the
// legacy spell path has always used.
const MaxCooldownReductionPct = 80

// EffectiveCooldown returns a skill's cooldown after cooldown reduction: N%
// reduction makes the cooldown N% shorter. The HUD uses the same function so
// its sweep matches the engine.
func EffectiveCooldown(base float64, reductionPct int) float64 {
	if reductionPct <= 0 {
		return base
	}
	if reductionPct > MaxCooldownReductionPct {
		reductionPct = MaxCooldownReductionPct
	}
	return base * (1.0 - float64(reductionPct)/100.0)
}

// calcDamage returns the final damage value and whether the hit was a crit.
// baseDmg already includes Strength (baked in by the game layer).
// Crit chance is 5% base; Luck integration is stubbed until the stat is wired.
// Pass guaranteedCrit=true to force a crit (e.g. from shroud_cloak blink).
func (e *DefaultCombatEngine) calcDamage(baseDmg int, guaranteedCrit bool) (int, bool) {
	isCrit := guaranteedCrit || e.rng.Float64() < baseCritChance
	dmg := baseDmg
	if isCrit {
		dmg = int(float64(baseDmg) * critMultiplier)
	}
	return dmg, isCrit
}
