package combat

// Skill synergies: marks and detonations (plan SY1).
//
// A skill leaves a mark on its target. A skill of a different domain that hits
// a marked target detonates the mark for a named effect and consumes it. The
// six domains form a ring, each setting up the next:
//
//	mark       left by                          detonated by   result
//	Burning    a flame skill that burns         arcane         Overload
//	Charged    an arcane skill                  void           Collapse
//	Hexed      a void skill                     iron           Rend
//	Staggered  an iron skill                    nature         Entangle
//	Rooted     a skill that roots               flame          Wildfire
//	Exposed    any hit made from shadow form    any but shadow Ambush
//
// Rules: a target carries one mark at a time (a new one replaces the old), and
// a hit that detonates leaves no mark of its own. Auto-attacks never detonate;
// they leave a mark only when made from shadow (Exposed) or when they apply a
// passive burn to an unmarked target (Burning).
//
// The engine knows one target, so a mark belongs to the current target. It is
// cleared when the target dies or the state has no target; the game layer
// clears it when the player switches target (ClearMark).

// Mark names. "" means no mark.
const (
	MarkBurning   = "burning"
	MarkCharged   = "charged"
	MarkHexed     = "hexed"
	MarkStaggered = "staggered"
	MarkRooted    = "rooted"
	MarkExposed   = "exposed"
)

// Detonation names, carried in EventDetonation.Tag.
const (
	DetOverload = "overload" // arcane on Burning: the rest of the burn at once, x1.5
	DetCollapse = "collapse" // void on Charged: half the hit to enemies within 2 tiles
	DetRend     = "rend"     // iron on Hexed: guaranteed crit, cooldown cut by 30%
	DetEntangle = "entangle" // nature on Staggered: target rooted, a field lasts twice as long
	DetWildfire = "wildfire" // flame on Rooted: double burn, spreading within 2 tiles
	DetAmbush   = "ambush"   // any other domain on Exposed: +40% damage
)

// BurnSuffix is appended to a skill's ID to name the burn it leaves, both as
// the DoT's source and as the tag on the burn's damage events.
const BurnSuffix = "_burn"

// Synergy numbers.
const (
	markChargedSec   = 4.0
	markHexedSec     = 5.0
	markStaggeredSec = 3.0
	markExposedSec   = 3.0

	overloadMult       = 1.5
	collapseSplashMult = 0.5
	SynergySplashTiles = 2.0 // reach of Collapse and Wildfire, in tiles
	rendCooldownMult   = 0.7
	entangleRootSec    = 3.0
	entangleFieldMult  = 2.0
	wildfireBurnMult   = 2
	ambushDamageMult   = 1.4
)

// MarkLabel returns the display name of a mark, or "".
func MarkLabel(mark string) string {
	switch mark {
	case MarkBurning:
		return "Burning"
	case MarkCharged:
		return "Charged"
	case MarkHexed:
		return "Hexed"
	case MarkStaggered:
		return "Staggered"
	case MarkRooted:
		return "Rooted"
	case MarkExposed:
		return "Exposed"
	}
	return ""
}

// DetonationLabel returns the display name of a detonation, or "".
func DetonationLabel(det string) string {
	switch det {
	case DetOverload:
		return "Overload"
	case DetCollapse:
		return "Collapse"
	case DetRend:
		return "Rend"
	case DetEntangle:
		return "Entangle"
	case DetWildfire:
		return "Wildfire"
	case DetAmbush:
		return "Ambush"
	}
	return ""
}

// MarkLeftBy returns the mark a skill leaves on a target it hits outside shadow
// form, or "" if it leaves none. (Any hit from shadow form leaves Exposed.)
func MarkLeftBy(eff ArtifactEffect) string {
	if eff.IsRoot {
		return MarkRooted
	}
	switch eff.Domain {
	case "flame":
		if eff.BurnDPS > 0 {
			return MarkBurning
		}
	case "arcane":
		if !eff.IsPassive && actsOnTarget(eff) {
			return MarkCharged
		}
	case "void":
		if !eff.IsPassive && actsOnTarget(eff) {
			return MarkHexed
		}
	case "iron":
		if !eff.IsPassive && actsOnTarget(eff) {
			return MarkStaggered
		}
	}
	return ""
}

// MarkDetonatedBy returns the mark a skill detonates, and the detonation's
// name, or "", "" if it detonates nothing. Every non-shadow skill that acts on
// a target also detonates Exposed (Ambush); that is not reported here.
func MarkDetonatedBy(eff ArtifactEffect) (mark, det string) {
	if eff.IsPassive || !(actsOnTarget(eff) || eff.CastsWithoutTarget) {
		return "", ""
	}
	switch eff.Domain {
	case "arcane":
		return MarkBurning, DetOverload
	case "void":
		return MarkCharged, DetCollapse
	case "iron":
		return MarkHexed, DetRend
	case "nature":
		return MarkStaggered, DetEntangle
	case "flame":
		return MarkRooted, DetWildfire
	}
	return "", ""
}

// detonationFor returns the detonation a hit of the given domain sets off on
// the mark, or "".
func detonationFor(mark, domain string) string {
	switch {
	case mark == "" || domain == "":
		return ""
	case mark == MarkBurning && domain == "arcane":
		return DetOverload
	case mark == MarkCharged && domain == "void":
		return DetCollapse
	case mark == MarkHexed && domain == "iron":
		return DetRend
	case mark == MarkStaggered && domain == "nature":
		return DetEntangle
	case mark == MarkRooted && domain == "flame":
		return DetWildfire
	case mark == MarkExposed && domain != "shadow":
		return DetAmbush
	}
	return ""
}

// ClearMark removes the target's mark. The game layer calls it when the player
// switches to another target.
func ClearMark(state *CombatState) {
	state.TargetMark = ""
	state.MarkTimer = 0
}

// setMark puts a mark on the target, replacing any other, and reports it when
// the kind of mark changed.
func setMark(state *CombatState, events *[]Event, mark string, seconds float64) {
	if mark == "" || seconds <= 0 || !state.HasTarget || state.TargetIsDead {
		return
	}
	changed := state.TargetMark != mark
	state.TargetMark = mark
	state.MarkTimer = seconds
	if changed {
		*events = append(*events, Event{Type: EventMarkApplied, Tag: mark, X: state.TargetX, Y: state.TargetY, Duration: seconds})
	}
}

// markDuration is how long the mark a skill leaves lasts.
func markDuration(state *CombatState, mark string, eff ArtifactEffect) float64 {
	switch mark {
	case MarkBurning:
		return eff.BurnDurationSec * (1.0 + float64(state.SkillDurationPct)/100.0)
	case MarkRooted:
		return state.RootTimer
	case MarkCharged:
		return markChargedSec
	case MarkHexed:
		return markHexedSec
	case MarkStaggered:
		return markStaggeredSec
	case MarkExposed:
		return markExposedSec
	}
	return 0
}

// leaveMark puts on the target the mark a skill that just hit it leaves.
func leaveMark(state *CombatState, events *[]Event, eff ArtifactEffect) {
	mark := MarkLeftBy(eff)
	if state.InShadow {
		mark = MarkExposed
	}
	setMark(state, events, mark, markDuration(state, mark, eff))
}

// remainingBurn is the damage the target's burns have still to deal.
func remainingBurn(state *CombatState) float64 {
	total := 0.0
	for i := range state.DoTs {
		d := &state.DoTs[i]
		if d.Source != "" && d.DPS > 0 {
			total += float64(d.DPS)*d.Remaining + d.accum
		}
	}
	return total
}

// clearBurns removes every damaging DoT from the target.
func clearBurns(state *CombatState) {
	for i := range state.DoTs {
		if state.DoTs[i].Source != "" && state.DoTs[i].DPS > 0 {
			state.DoTs[i] = DoT{}
		}
	}
	syncDoTMirrors(state)
}

// synergyDamage lands a detonation's own damage on the target. It is neither
// scaled by passives nor able to crit: the number is the detonation's.
func synergyDamage(state *CombatState, events *[]Event, dmg int, det string) {
	if dmg <= 0 || !state.HasTarget || state.TargetIsDead {
		return
	}
	*events = append(*events, Event{Type: EventDamageDealt, Value: dmg, X: state.TargetX, Y: state.TargetY, Tag: det})
	state.TargetHP -= dmg
	if state.TargetHP <= 0 {
		recordKill(state, events)
	}
}

// overload deals the rest of the target's burn at once, x1.5, and ends the
// burn. It returns the damage dealt.
func overload(state *CombatState, events *[]Event) int {
	dmg := int(remainingBurn(state)*overloadMult + 0.5)
	clearBurns(state)
	synergyDamage(state, events, dmg, DetOverload)
	return dmg
}

// externalHit applies the mark rules for a hit the game layer dealt outside
// the engine (a channelled spell). value is the damage that hit did.
func externalHit(state *CombatState, events *[]Event, tag string, value int) {
	eff, ok := ArtifactEffects[tag]
	if !ok || !state.HasTarget || state.TargetIsDead {
		return
	}
	x, y := state.TargetX, state.TargetY
	det := ""
	if state.MarkTimer > 0 {
		det = detonationFor(state.TargetMark, eff.Domain)
	}
	if det == "" {
		leaveMark(state, events, eff)
		return
	}
	ClearMark(state)
	ev := Event{Type: EventDetonation, Tag: det, X: x, Y: y, Source: tag}
	switch det {
	case DetOverload:
		ev.Value = overload(state, events)
	case DetCollapse:
		ev.Value = int(float64(value) * collapseSplashMult)
		ev.Radius = SynergySplashTiles
	case DetAmbush:
		ev.Value = int(float64(value) * (ambushDamageMult - 1))
		synergyDamage(state, events, ev.Value, det)
	case DetEntangle:
		state.TargetRooted = true
		state.RootTimer = entangleRootSec
	}
	*events = append(*events, ev)
}
