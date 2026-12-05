package combat

import (
	"math"
	"math/rand/v2"
)

// CombatEngine processes one tick of combat logic.
// Inputs: current state + player actions for this tick.
// Outputs: updated state + events for the game layer to consume.
type CombatEngine interface {
	Tick(state CombatState, actions []Action) (CombatState, []Event)
}

// Event is emitted by the engine and consumed by the game layer to trigger
// visual/audio effects (damage numbers, sounds, particles, screen shake).
type Event struct {
	Type   EventType
	Value  int
	X, Y   float64
	IsCrit bool
	Tag    string // artifact ID, effect name, etc.

	Reason   string  // EventSkillFailed: one of the Fail* constants
	Radius   float64 // EventTaunt: reach in tiles
	Duration float64 // EventTaunt, EventMarkApplied: seconds
	Source   string  // EventDetonation: artifact ID of the skill that detonated
}

// EventType classifies what happened so the game layer knows how to react.
type EventType string

const (
	EventDamageDealt  EventType = "damage_dealt"
	EventDamageTaken  EventType = "damage_taken"
	EventTargetDied   EventType = "target_died"
	EventAutoAttack   EventType = "auto_attack"
	EventSkillFired   EventType = "skill_fired"
	EventStreakChange EventType = "streak_changed"
	EventKillMomentum EventType = "kill_momentum"
	EventHPSpent      EventType = "hp_spent"  // blood_price, hollow_sigil; Value = HP deducted
	EventLevelUp      EventType = "level_up"  // Value = new level; Tag = stat points e.g. "str str vit"
	EventManaChanged  EventType = "mana_changed" // Value = mana spent this activation
	// EventSkillFailed: a skill press was refused because it could not have done
	// anything. Nothing was spent. Tag = artifact ID, Reason = why.
	EventSkillFailed EventType = "skill_failed"
	// EventTaunt: a taunt went off. The game layer forces enemies within Radius
	// tiles of the player to attack the player for Duration seconds.
	EventTaunt EventType = "taunt"
	// EventMarkApplied: the target received a synergy mark. Tag = the mark.
	EventMarkApplied EventType = "mark_applied"
	// EventDetonation: a skill detonated the target's mark. Tag = the
	// detonation, Source = the skill. Value is the detonation's damage: dealt
	// to the target already for Overload, Rend and Ambush; for Collapse and
	// Wildfire it is what the game layer deals to every other enemy within
	// Radius tiles of X, Y.
	EventDetonation EventType = "detonation"
)

// Reasons carried by EventSkillFailed.
const (
	FailNoTarget          = "no_target"
	FailOutOfRange        = "out_of_range"
	FailNoLineOfSight     = "no_line_of_sight"
	FailTargetNotLow      = "target_not_low"
	FailNothingOnCooldown = "nothing_on_cooldown"
)

// dotTickInterval is how often a damaging DoT lands its damage. Damage accrues
// continuously and is dealt in whole points at this cadence, so a 5 DPS burn
// lands as readable 2–3 point ticks rather than rounding to nothing each frame.
const dotTickInterval = 0.5

// DefaultCombatEngine is the concrete implementation of CombatEngine.
// It is pure Go — no Ebiten or game-layer dependencies.
type DefaultCombatEngine struct {
	rng *rand.Rand

	// Set for the length of one skill activation by a detonation (synergy.go):
	// hitMult scales the skill's strikes (0 = unscaled), forceCrit makes them
	// crit, and hitDealt adds up the damage they dealt.
	hitMult   float64
	forceCrit bool
	hitDealt  int
}

// NewDefaultCombatEngine creates a DefaultCombatEngine with the given seed.
// Pass 0 to use a fixed default seed for reproducible simulations.
func NewDefaultCombatEngine(seed uint64) *DefaultCombatEngine {
	if seed == 0 {
		seed = 12345
	}
	return &DefaultCombatEngine{
		rng: rand.New(rand.NewPCG(seed, seed^0xdeadbeef)),
	}
}

// VoidSigilHPCost is what a void skill costs in HP, instead of mana, while
// hollow_sigil is worn.
const VoidSigilHPCost = 2

const (
	baseCritChance     = 0.05  // 5% base crit chance (Luck not yet wired in)
	critMultiplier     = 1.5   // 1.5× damage on crit
	skillStubCooldown  = 3.0   // fallback cooldown for skills not in ArtifactEffects (seconds)
	streakResetTime    = 5.0   // seconds before kill streak decays
	momentumPctPerKill = 0.05  // 5% attack interval reduction per streak level
	maxMomentumPct     = 0.25  // cap at 25% total reduction
)

// scanArtifacts calls fn for every registered artifact the player carries —
// active slots first, then slot-less passives from worn equipment. fn returns
// false to stop the scan early.
func scanArtifacts(state *CombatState, fn func(id string, eff ArtifactEffect) bool) {
	for _, id := range state.EquippedArtifacts {
		if eff, ok := ArtifactEffects[id]; ok {
			if !fn(id, eff) {
				return
			}
		}
	}
	for _, id := range state.PassiveArtifacts {
		if eff, ok := ArtifactEffects[id]; ok {
			if !fn(id, eff) {
				return
			}
		}
	}
}

// applyKillPassives checks equipped artifacts for on-kill passives (e.g. soul_harvest)
// and applies their effects. Call this immediately after any kill event is recorded.
// Multiple heal-on-kill artifacts each contribute — there is no break.
func applyKillPassives(state *CombatState, events *[]Event) {
	totalHeal := 0
	scanArtifacts(state, func(_ string, eff ArtifactEffect) bool {
		if !eff.IsPassive {
			return true
		}
		if eff.HealOnKillPct > 0 {
			healAmt := int(float64(state.PlayerMaxHP) * float64(eff.HealOnKillPct) / 100.0)
			if state.EnemyHealReductionPct > 0 {
				healAmt = int(float64(healAmt) * (1.0 - float64(state.EnemyHealReductionPct)/100.0))
				if healAmt < 0 {
					healAmt = 0
				}
			}
			totalHeal += healAmt
		}
		if eff.HealOnKillFlat > 0 {
			healAmt := eff.HealOnKillFlat
			if state.EnemyHealReductionPct > 0 {
				healAmt = int(float64(healAmt) * (1.0 - float64(state.EnemyHealReductionPct)/100.0))
				if healAmt < 0 {
					healAmt = 0
				}
			}
			totalHeal += healAmt
		}
		return true
	})
	if totalHeal > 0 {
		state.PlayerHP += totalHeal
		if state.PlayerHP > state.PlayerMaxHP {
			state.PlayerHP = state.PlayerMaxHP
		}
		*events = append(*events, Event{Type: EventDamageTaken, Value: -totalHeal}) // negative = heal
	}
}

// recordKill marks the target as dead, increments the kill streak, and emits
// the standard kill events. It also fires applyKillPassives.
func recordKill(state *CombatState, events *[]Event) {
	state.TargetHP = 0
	state.TargetIsDead = true
	state.IsAutoAttacking = false
	clearDoTs(state) // lingering effects belong to the target that just died
	ClearMark(state)
	state.KillStreak++
	state.StreakTimer = streakResetTime
	*events = append(*events, Event{Type: EventTargetDied, Value: state.KillStreak})
	*events = append(*events, Event{Type: EventStreakChange, Value: state.KillStreak})
	applyKillPassives(state, events)
}

// PassiveDamageMult is what the wearer's passives multiply a weapon hit by
// (marrow_ring, hollow_sigil, blood_vow_amulet, resonance_crystal). The game
// layer applies it to the click attack, which it runs outside the engine.
func PassiveDamageMult(state *CombatState) float64 { return passiveDmgBonusMult(state) }

// applyPassiveBurn sets the target alight if a worn passive burns on a weapon
// hit (ember_mantle).
func applyPassiveBurn(state *CombatState, events *[]Event) {
	scanArtifacts(state, func(id string, eff ArtifactEffect) bool {
		if eff.IsPassive && eff.BurnDPS > 0 {
			durationMult := 1.0 + float64(state.SkillDurationPct)/100.0
			applyDoT(state, id, eff.BurnDPS, eff.BurnDurationSec*durationMult)
			// The burn marks a target that carries no other mark.
			if state.TargetHP > 0 && (state.TargetMark == "" || state.TargetMark == MarkBurning) {
				setMark(state, events, MarkBurning, eff.BurnDurationSec*durationMult)
			}
			return false
		}
		return true
	})
}

// passiveDmgBonusMult returns the cumulative passive damage multiplier from all
// equipped artifacts. Call once per damage event to apply marrow_ring, blood_vow_amulet, etc.
func passiveDmgBonusMult(state *CombatState) float64 {
	bonus := 0
	scanArtifacts(state, func(_ string, eff ArtifactEffect) bool {
		if eff.IsPassive {
			bonus += eff.DamageBonusPct
			if eff.DamageBonusLowHPPct > 0 && state.PlayerHP*2 < state.PlayerMaxHP {
				bonus += eff.DamageBonusLowHPPct
			}
			if eff.DoTDmgBonusPct > 0 && state.ActiveDoTCount > 0 {
				bonus += eff.DoTDmgBonusPct * state.ActiveDoTCount
			}
		}
		return true
	})
	return 1.0 + float64(bonus)/100.0
}

// ── Lingering effects (DoTs) ─────────────────────────────────────────────────

// applyDoT puts a lingering effect from source on the target, or refreshes it
// if that source already has one. dps may be 0 for effects whose damage was
// dealt up front but which still count as active (AoE fields).
func applyDoT(state *CombatState, source string, dps int, duration float64) {
	if duration <= 0 {
		return
	}
	free := -1
	for i := range state.DoTs {
		d := &state.DoTs[i]
		if d.Source == source {
			d.DPS = dps
			d.Remaining = duration
			syncDoTMirrors(state)
			return
		}
		if d.Source == "" && free < 0 {
			free = i
		}
	}
	if free >= 0 {
		state.DoTs[free] = DoT{Source: source, DPS: dps, Remaining: duration}
	}
	syncDoTMirrors(state)
}

func clearDoTs(state *CombatState) {
	state.DoTs = [MaxDoTs]DoT{}
	syncDoTMirrors(state)
}

// syncDoTMirrors refreshes the legacy summary fields from the DoT list.
func syncDoTMirrors(state *CombatState) {
	state.ActiveDoTCount = 0
	state.BurnActive = false
	state.BurnDPS = 0
	state.BurnTimer = 0
	for i := range state.DoTs {
		d := &state.DoTs[i]
		if d.Source == "" {
			continue
		}
		state.ActiveDoTCount++
		if d.DPS > 0 && !state.BurnActive {
			state.BurnActive = true
			state.BurnDPS = d.DPS
			state.BurnTimer = d.Remaining
		}
	}
}

// tickDoTs advances every lingering effect by dt and lands any damage due.
func tickDoTs(state *CombatState, events *[]Event, dt float64) {
	for i := range state.DoTs {
		d := &state.DoTs[i]
		if d.Source == "" {
			continue
		}
		d.Remaining -= dt
		expired := d.Remaining <= 0
		if d.DPS > 0 {
			d.accum += float64(d.DPS) * dt
			d.tickTimer += dt
			if expired || d.tickTimer >= dotTickInterval-1e-9 {
				d.tickTimer = 0
				dmg := int(d.accum + 1e-9)
				if expired {
					dmg = int(math.Round(d.accum)) // settle the remainder
				}
				d.accum -= float64(dmg)
				if dmg > 0 {
					source := d.Source
					*events = append(*events, Event{Type: EventDamageDealt, Value: dmg, X: state.TargetX, Y: state.TargetY, Tag: source})
					state.TargetHP -= dmg
					if state.TargetHP <= 0 && !state.TargetIsDead {
						recordKill(state, events) // clears every DoT
						return
					}
				}
			}
		}
		if expired {
			*d = DoT{}
		}
	}
}

// ── Cast validation ──────────────────────────────────────────────────────────

// actsOnTarget reports whether a skill does something to the enemy target.
func actsOnTarget(eff ArtifactEffect) bool {
	return eff.DamageMultiplier > 0 || eff.IsExecute || eff.IsRoot || eff.IsBlinkStrike ||
		eff.SurgeDmgPerCooldown > 0 || eff.DamageFlat > 0 ||
		eff.SpellDamageBase > 0 || eff.SpellDamagePerINT > 0 || eff.SpellDamagePerSTR > 0
}

// targetBlockReason returns why the skill cannot reach the current target, or
// "" if it can: there must be a live target, in line of sight, within the
// skill's CastRange (or within basic attack reach when CastRange is 0).
func targetBlockReason(state *CombatState, eff ArtifactEffect) string {
	if !state.HasTarget || state.TargetIsDead {
		return FailNoTarget
	}
	if state.TargetLOSBlocked {
		return FailNoLineOfSight
	}
	if eff.CastRange > 0 {
		if state.TargetDist > eff.CastRange {
			return FailOutOfRange
		}
	} else if !state.TargetInRange {
		return FailOutOfRange
	}
	return ""
}

// surgeCount is how many OTHER artifact slots are on cooldown (arcane_surge).
func surgeCount(state *CombatState, selfID string) int {
	n := 0
	for i, cd := range state.ArtifactCooldowns {
		if cd > 0 && state.EquippedArtifacts[i] != selfID {
			n++
		}
	}
	return n
}

// executeThreshold is the target HP at or below which an execute kills.
func executeThreshold(state *CombatState, eff ArtifactEffect) int {
	return int(float64(state.TargetMaxHP) * float64(eff.ExecuteThresholdPct) / 100.0)
}

// checkCast decides whether pressing a skill should do anything. A cast that
// could have no effect is refused before any mana, HP or cooldown is spent.
// targetOK reports whether the target can be acted on (always true for a skill
// that needs one and was not refused; may be false for ground/self casts).
func checkCast(state *CombatState, id string, eff ArtifactEffect) (targetOK bool, failReason string) {
	block := targetBlockReason(state, eff)
	if block != "" && actsOnTarget(eff) && !eff.CastsWithoutTarget {
		return false, block
	}
	targetOK = block == ""
	if eff.IsExecute && state.TargetHP > executeThreshold(state, eff) {
		return targetOK, FailTargetNotLow
	}
	if eff.SurgeDmgPerCooldown > 0 && surgeCount(state, id) == 0 {
		return targetOK, FailNothingOnCooldown
	}
	return targetOK, ""
}

// strike lands one hit of skill damage on the target. Every damaging skill
// goes through here, so they all share the same rules: passive damage bonuses
// apply, the hit can crit, and a kill is recorded once.
func (e *DefaultCombatEngine) strike(state *CombatState, events *[]Event, base float64, guaranteedCrit bool, tag string) {
	if !state.HasTarget || state.TargetIsDead {
		return
	}
	if e.hitMult > 0 {
		base *= e.hitMult
	}
	dmg, isCrit := e.calcDamage(int(base*passiveDmgBonusMult(state)), guaranteedCrit || e.forceCrit)
	e.hitDealt += dmg
	*events = append(*events, Event{
		Type:   EventDamageDealt,
		Value:  dmg,
		X:      state.TargetX,
		Y:      state.TargetY,
		IsCrit: isCrit,
		Tag:    tag,
	})
	state.TargetHP -= dmg
	if state.TargetHP <= 0 {
		recordKill(state, events)
	}
}

// Tick advances combat by one step (state.DeltaTime seconds).
func (e *DefaultCombatEngine) Tick(state CombatState, actions []Action) (CombatState, []Event) {
	var events []Event
	dt := state.DeltaTime

	// 1. Process actions.
	for _, a := range actions {
		switch a.Type {
		case ActionSelectTarget:
			state.HasTarget = true
			state.TargetX = a.TargetX
			state.TargetY = a.TargetY
			state.IsAutoAttacking = true

		case ActionClearTarget:
			state.HasTarget = false
			state.IsAutoAttacking = false
			state.TargetIsDead = false

		case ActionTargetNearest:
			// Game layer must have pre-populated TargetX/TargetY when it sends
			// this action. Here we simply accept the target.
			state.HasTarget = true
			state.IsAutoAttacking = true

		case ActionMoveToAttack:
			// Game layer handles pathing; engine acknowledges intent.
			state.IsAutoAttacking = true

		case ActionExternalHit:
			externalHit(&state, &events, a.Tag, a.Value)

		case ActionPrimaryHit:
			if state.HasTarget && !state.TargetIsDead {
				applyPassiveBurn(&state, &events)
			}

		case ActionActivateSkill:
			idx := a.SlotIdx
			if idx < 0 || idx >= len(state.EquippedArtifacts) {
				break
			}
			artifactID := state.EquippedArtifacts[idx]
			if artifactID == "" {
				break
			}
			if state.ArtifactCooldowns[idx] > 0 {
				break // still on cooldown
			}
			// Silencer: block skill if player is within enemy silence radius.
			if state.EnemySilenceRadius > 0 {
				dx := state.PlayerX - state.TargetX
				dy := state.PlayerY - state.TargetY
				distSq := dx*dx + dy*dy
				r := state.EnemySilenceRadius
				if distSq <= r*r {
					break // silenced — skill does not fire
				}
			}
			// Gravity Warden: block blink-strike skills.
			if state.EnemyBlockBlink {
				if eff, ok := ArtifactEffects[artifactID]; ok && eff.IsBlinkStrike {
					break // blink blocked
				}
			}
			effect, hasEffect := ArtifactEffects[artifactID]

			// Refuse a press that could not do anything — no target, target out
			// of reach or behind a wall, execute on a healthy enemy, surge with
			// nothing on cooldown — before spending mana, HP or the cooldown.
			targetOK := false
			if hasEffect {
				var failReason string
				targetOK, failReason = checkCast(&state, artifactID, effect)
				if failReason != "" {
					events = append(events, Event{Type: EventSkillFailed, Tag: artifactID, Reason: failReason})
					break
				}
			}

			// Mana: enforced only when the state models mana (PlayerMaxMana > 0),
			// so simulations without a mana model are unaffected. hollow_sigil
			// void skills pay HP instead (charged in the VoidCostsHP block below).
			if hasEffect && effect.ManaCost > 0 && state.PlayerMaxMana > 0 {
				voidPaysHP := false
				if effect.Domain == "void" && effect.HPCostPct == 0 {
					scanArtifacts(&state, func(_ string, eqEff ArtifactEffect) bool {
						if eqEff.VoidCostsHP {
							voidPaysHP = true
							return false
						}
						return true
					})
				}
				if !voidPaysHP {
					cost := effect.ManaCost
					if state.ManaCostReductionPct > 0 {
						cost = int(float64(cost) * (1.0 - float64(state.ManaCostReductionPct)/100.0))
						if cost < 0 {
							cost = 0
						}
					}
					if state.PlayerMana < cost {
						break // not enough mana — skill does not fire
					}
					if cost > 0 {
						state.PlayerMana -= cost
						events = append(events, Event{Type: EventManaChanged, Value: cost, Tag: artifactID})
					}
				}
			}

			// Cooldown from the registry (fall back to the stub), shortened by
			// cooldown reduction.
			cd := skillStubCooldown
			if hasEffect {
				cd = effect.Cooldown
			}
			state.ArtifactCooldowns[idx] = EffectiveCooldown(cd, state.CooldownReductionPct)
			events = append(events, Event{
				Type: EventSkillFired,
				Tag:  artifactID,
				X:    a.TargetX,
				Y:    a.TargetY,
			})

			// Synergy: a skill that hits a marked target may detonate the mark.
			hits := hasEffect && targetOK && (actsOnTarget(effect) || effect.CastsWithoutTarget)
			det := ""
			if hits && state.MarkTimer > 0 {
				det = detonationFor(state.TargetMark, effect.Domain)
			}
			detX, detY := state.TargetX, state.TargetY
			e.hitMult, e.forceCrit, e.hitDealt = 0, false, 0
			if det != "" {
				ClearMark(&state)
				switch det {
				case DetAmbush:
					e.hitMult = ambushDamageMult
				case DetRend:
					e.forceCrit = true
					state.ArtifactCooldowns[idx] *= rendCooldownMult
				}
			}

			// Apply skill effects.
			if hasEffect {
				// Duration modifier from SkillDurationPct
				durationMult := 1.0 + float64(state.SkillDurationPct)/100.0

				if effect.IsBlinkStrike {
					// Enter shadow + guarantee next crit
					state.InShadow = true
					state.ShadowTimer = effect.DurationSec * durationMult
					state.NextCritGuaranteed = true
				}
				if effect.IsTaunt {
					state.DamageReductionPct = effect.DamageReductionPct
					state.TauntTimer = effect.DurationSec * durationMult
					events = append(events, Event{
						Type:     EventTaunt,
						Tag:      artifactID,
						Radius:   effect.TauntRadius,
						Duration: state.TauntTimer,
					})
				}
				if effect.IsRoot {
					state.TargetRooted = true
					state.RootTimer = effect.DurationSec * durationMult
				}
				if effect.IsExecute {
					// checkCast guaranteed the target is at or below the threshold.
					events = append(events, Event{Type: EventDamageDealt, Value: state.TargetHP, X: state.TargetX, Y: state.TargetY, Tag: artifactID})
					recordKill(&state, &events)
				}
				if effect.SurgeDmgPerCooldown > 0 {
					// surgeCount excludes this slot, whose cooldown was just set.
					e.strike(&state, &events, float64(effect.SurgeDmgPerCooldown*surgeCount(&state, artifactID)), false, artifactID)
				}
				if effect.HPCostPct > 0 && effect.DamageFlat > 0 {
					// Blood price: spend % of current HP, deal flat damage
					hpCost := int(float64(state.PlayerHP) * float64(effect.HPCostPct) / 100.0)
					if hpCost < 1 {
						hpCost = 1
					}
					state.PlayerHP -= hpCost
					if state.PlayerHP < 1 {
						state.PlayerHP = 1 // don't let it kill you
					}
					events = append(events, Event{Type: EventHPSpent, Value: hpCost})
					e.strike(&state, &events, float64(effect.DamageFlat), false, artifactID)
				}
				// Spell damage: registered game spells with INT/STR scaling.
				// AoE fields use DurationSec as a time multiplier (total = DPS × secs).
				// targetOK is only ever false here for ground casts (fractal_canopy).
				if (effect.SpellDamageBase > 0 || effect.SpellDamagePerINT > 0 || effect.SpellDamagePerSTR > 0) && targetOK {
					spellDmg := effect.SpellDamageBase
					spellDmg += int(float64(state.PlayerIntelligence) * effect.SpellDamagePerINT)
					spellDmg += int(float64(state.PlayerStrength) * effect.SpellDamagePerSTR)
					if effect.IsAOEField && effect.DurationSec > 0 {
						spellDmg = int(float64(spellDmg) * effect.DurationSec)
					}
					e.strike(&state, &events, float64(spellDmg), false, artifactID)
					// The field lingers on the target as an active effect for its
					// duration (its damage was dealt above, so DPS is 0).
					if effect.IsAOEField && state.HasTarget && !state.TargetIsDead {
						applyDoT(&state, artifactID, 0, effect.DurationSec*durationMult)
					}
				}
				// DamageMultiplier: melee/physical skills that strike for N× base weapon damage.
				// IsBlinkStrike sets NextCritGuaranteed before this runs, so the blink strike crits.
				if effect.DamageMultiplier > 0 && targetOK {
					e.strike(&state, &events, float64(state.PlayerDamage)*effect.DamageMultiplier, state.NextCritGuaranteed, artifactID)
					state.NextCritGuaranteed = false
				}

				// An active skill that burns (fireball) sets the target alight.
				if effect.BurnDPS > 0 && !effect.IsPassive && hits && state.HasTarget && !state.TargetIsDead {
					dps := effect.BurnDPS
					if det == DetWildfire {
						dps *= wildfireBurnMult
					}
					// Its own source name: burn ticks carry it as their tag, and a
					// tick must not be mistaken for the skill's area hit.
					applyDoT(&state, artifactID+BurnSuffix, dps, effect.BurnDurationSec*durationMult)
				}

				// Synergy: finish the detonation, or leave this skill's mark.
				if det != "" {
					ev := Event{Type: EventDetonation, Tag: det, Source: artifactID, X: detX, Y: detY}
					alive := state.HasTarget && !state.TargetIsDead
					switch det {
					case DetOverload:
						ev.Value = overload(&state, &events)
					case DetCollapse:
						ev.Value = int(float64(e.hitDealt) * collapseSplashMult)
						ev.Radius = SynergySplashTiles
					case DetRend, DetAmbush:
						ev.Value = e.hitDealt
					case DetEntangle:
						if alive {
							state.TargetRooted = true
							if t := entangleRootSec * durationMult; t > state.RootTimer {
								state.RootTimer = t
							}
							for i := range state.DoTs {
								if d := &state.DoTs[i]; d.Source == artifactID && d.DPS == 0 {
									d.Remaining *= entangleFieldMult
								}
							}
						}
					case DetWildfire:
						ev.Value = int(float64(effect.BurnDPS*wildfireBurnMult) * effect.BurnDurationSec * durationMult)
						ev.Radius = SynergySplashTiles
					}
					events = append(events, ev)
				} else if hits && state.HasTarget && !state.TargetIsDead {
					leaveMark(&state, &events, effect)
				}
				e.hitMult, e.forceCrit = 0, false

				// hollow_sigil: void-domain skills cost HP instead of mana.
				// Skip skills that already pay an HP cost via HPCostPct (e.g. blood_price)
				// to avoid double-charging the same activation.
				if effect.Domain == "void" && effect.HPCostPct == 0 {
					scanArtifacts(&state, func(_ string, eqEff ArtifactEffect) bool {
						if eqEff.VoidCostsHP {
							const voidHPCost = VoidSigilHPCost
							state.PlayerHP -= voidHPCost
							if state.PlayerHP < 1 {
								state.PlayerHP = 1
							}
							events = append(events, Event{Type: EventHPSpent, Value: voidHPCost, Tag: "hollow_sigil"})
							return false // one hollow_sigil is enough; don't double-charge
						}
						return true
					})
				}
			}
		}
	}

	// 2. Tick down artifact cooldowns. Cooldown reduction was already applied
	// when each cooldown started (EffectiveCooldown).
	for i := range state.ArtifactCooldowns {
		if state.ArtifactCooldowns[i] > 0 {
			state.ArtifactCooldowns[i] -= dt
			if state.ArtifactCooldowns[i] < 0 {
				state.ArtifactCooldowns[i] = 0
			}
		}
	}

	// 3. Auto-attack tick.
	if state.HasTarget && state.TargetInRange && state.IsAutoAttacking && !state.TargetIsDead {
		// Apply kill momentum: reduce attack interval up to maxMomentumPct.
		effectiveInterval := state.PlayerAttackInterval
		if state.KillStreak > 0 {
			reduction := float64(state.KillStreak) * momentumPctPerKill
			if reduction > maxMomentumPct {
				reduction = maxMomentumPct
			}
			effectiveInterval = state.PlayerAttackInterval * (1.0 - reduction)
		}

		// Apply AttackSpeedPct bonus.
		if state.AttackSpeedPct > 0 {
			effectiveInterval = effectiveInterval / (1.0 + float64(state.AttackSpeedPct)/100.0)
		}

		state.AutoAttackTimer -= dt
		if state.AutoAttackTimer <= 0 {
			// Compute damage (with passive bonuses from marrow_ring, blood_vow_amulet, etc.).
			dmgBonusMult := passiveDmgBonusMult(&state)
			baseDmg := int(float64(state.PlayerDamage) * dmgBonusMult)
			dmg, isCrit := e.calcDamage(baseDmg, state.NextCritGuaranteed)
			state.NextCritGuaranteed = false // consume the guaranteed crit

			// Deal damage.
			state.TargetHP -= dmg
			events = append(events, Event{
				Type: EventAutoAttack,
				X:    state.TargetX,
				Y:    state.TargetY,
			})
			events = append(events, Event{
				Type:   EventDamageDealt,
				Value:  dmg,
				X:      state.TargetX,
				Y:      state.TargetY,
				IsCrit: isCrit,
			})

			// Reset timer using the momentum-reduced interval.
			state.AutoAttackTimer = effectiveInterval

			applyPassiveBurn(&state, &events)

			// A hit made from shadow form leaves the target Exposed.
			if state.InShadow && state.TargetHP > 0 {
				setMark(&state, &events, MarkExposed, markExposedSec)
			}

			// Check for shadow hit → shroud_cloak cooldown reset (shadows_return).
			if state.InShadow {
				scanArtifacts(&state, func(_ string, eff ArtifactEffect) bool {
					if eff.ShroudCooldownReset > 0 {
						// Find shroud_cloak slot and reduce its cooldown.
						for j, sid := range state.EquippedArtifacts {
							if sid == "shroud_cloak" && state.ArtifactCooldowns[j] > 0 {
								state.ArtifactCooldowns[j] -= eff.ShroudCooldownReset
								if state.ArtifactCooldowns[j] < 0 {
									state.ArtifactCooldowns[j] = 0
								}
							}
						}
					}
					return true
				})
			}

			// Check kill from auto-attack.
			if state.TargetHP <= 0 && !state.TargetIsDead {
				recordKill(&state, &events)

				// Emit kill-momentum event when streak provides a bonus.
				if state.KillStreak > 0 {
					reduction := float64(state.KillStreak) * momentumPctPerKill
					if reduction > maxMomentumPct {
						reduction = maxMomentumPct
					}
					events = append(events, Event{
						Type:  EventKillMomentum,
						Value: int(reduction * 100), // e.g. 5, 10, 25 ...
					})
				}
			}
		}
	}

	// 4. Tick down streak timer; reset streak when it expires.
	if state.KillStreak > 0 {
		state.StreakTimer -= dt
		if state.StreakTimer <= 0 {
			state.KillStreak = 0
			state.StreakTimer = 0
			events = append(events, Event{
				Type:  EventStreakChange,
				Value: 0,
			})
		}
	}

	// 5. Tick shadow timer. Veilbane ejects player from shadow if within detection radius.
	if state.InShadow {
		if state.EnemyDetectionRadius > 0 {
			dx := state.PlayerX - state.TargetX
			dy := state.PlayerY - state.TargetY
			distSq := dx*dx + dy*dy
			r := state.EnemyDetectionRadius
			if distSq <= r*r {
				state.InShadow = false
				state.ShadowTimer = 0
			}
		}
		if state.InShadow {
			state.ShadowTimer -= dt
			if state.ShadowTimer <= 0 {
				state.InShadow = false
				state.ShadowTimer = 0
			}
		}
	}

	// 6. Tick root timer.
	if state.TargetRooted {
		state.RootTimer -= dt
		if state.RootTimer <= 0 {
			state.TargetRooted = false
			state.RootTimer = 0
		}
	}

	// 6b. Tick the synergy mark.
	if state.MarkTimer > 0 {
		state.MarkTimer -= dt
		if state.MarkTimer <= 0 {
			ClearMark(&state)
		}
	}

	// 7. Tick taunt timer.
	if state.TauntTimer > 0 {
		state.TauntTimer -= dt
		if state.TauntTimer <= 0 {
			state.DamageReductionPct = 0
			state.TauntTimer = 0
		}
	}

	// 8. Passive HP drain (blood_vow_amulet: 5 HP/s).
	// We accumulate fractional drain per tick to avoid int(5 * 1/60) = 0 truncation.
	scanArtifacts(&state, func(_ string, eff ArtifactEffect) bool {
		if eff.IsPassive && eff.HPDrainPerSec > 0 {
			state.HPDrainAccum += float64(eff.HPDrainPerSec) * dt
			if state.HPDrainAccum >= 1.0 {
				drain := int(state.HPDrainAccum)
				state.HPDrainAccum -= float64(drain)
				state.PlayerHP -= drain
				if state.PlayerHP < 1 {
					state.PlayerHP = 1 // passive drain can't kill the player
				}
			}
		}
		return true
	})

	// 9. Lingering effects (burn, AoE fields). They cannot outlive their target:
	// if the target is gone, drop them so a future target doesn't inherit them.
	if !state.HasTarget {
		clearDoTs(&state)
		ClearMark(&state)
	} else if !state.TargetIsDead {
		tickDoTs(&state, &events, dt)
	}
	syncDoTMirrors(&state)

	return state, events
}
