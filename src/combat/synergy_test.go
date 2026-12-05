package combat

import (
	"math"
	"testing"
)

// synergyState is a fight against a target that cannot die, with auto-attacks
// off so only the skills under test touch it.
func synergyState(skills ...string) CombatState {
	s := baseState()
	s.IsAutoAttacking = false
	s.PlayerIntelligence = 10
	s.PlayerStrength = 10
	s.TargetHP, s.TargetMaxHP = 1000000, 1000000
	for i, id := range skills {
		s.EquippedArtifacts[i] = id
	}
	return s
}

// press activates one slot and returns the new state and the tick's events.
func press(e *DefaultCombatEngine, s CombatState, slot int) (CombatState, []Event) {
	s.ArtifactCooldowns[slot] = 0
	return e.Tick(s, []Action{{Type: ActionActivateSkill, SlotIdx: slot}})
}

func detonations(events []Event) []Event {
	var out []Event
	for _, ev := range events {
		if ev.Type == EventDetonation {
			out = append(out, ev)
		}
	}
	return out
}

func damageTagged(events []Event, tag string) (total, hits int) {
	for _, ev := range events {
		if ev.Type == EventDamageDealt && ev.Tag == tag {
			total += ev.Value
			hits++
		}
	}
	return
}

// Plan test 1: a burn followed by an arcane skill deals the rest of the burn
// x1.5 at once and ends the burn; with no burn the arcane skill is unchanged.
func TestOverload_DealsRemainingBurnAtOnce(t *testing.T) {
	e := newEngine()
	s := synergyState("fireball", "lightning")

	s, _ = press(e, s, 0)
	if s.TargetMark != MarkBurning || !s.BurnActive {
		t.Fatalf("after fireball: mark %q, burning %v; want a Burning mark and a burn", s.TargetMark, s.BurnActive)
	}
	want := int(remainingBurn(&s)*overloadMult + 0.5)
	hpBefore := s.TargetHP

	s, events := press(e, s, 1)
	dets := detonations(events)
	if len(dets) != 1 || dets[0].Tag != DetOverload || dets[0].Source != "lightning" {
		t.Fatalf("detonations = %+v, want one Overload by lightning", dets)
	}
	got, hits := damageTagged(events, DetOverload)
	if hits != 1 || got != want || dets[0].Value != want {
		t.Errorf("Overload dealt %d in %d hits (event value %d), want %d in one", got, hits, dets[0].Value, want)
	}
	bolt, _ := damageTagged(events, "lightning")
	if hpBefore-s.TargetHP != got+bolt {
		t.Errorf("target lost %d, want overload %d + lightning %d", hpBefore-s.TargetHP, got, bolt)
	}
	if s.BurnActive || s.TargetMark != "" {
		t.Errorf("after Overload: burning %v, mark %q; want the burn ended and no mark", s.BurnActive, s.TargetMark)
	}

	// No burn: the same skill only deals its own damage.
	plain := synergyState("fireball", "lightning")
	_, events = press(e, plain, 1)
	if n := len(detonations(events)); n != 0 {
		t.Errorf("lightning on an unmarked target detonated %d times", n)
	}
	if _, hits := damageTagged(events, DetOverload); hits != 0 {
		t.Error("lightning on an unmarked target dealt Overload damage")
	}
}

// Plan test 2: a skill does not detonate a mark of its own domain.
func TestMark_NotDetonatedByItsOwnDomain(t *testing.T) {
	e := newEngine()
	s := synergyState("lightning", "arcane_bolt", "shroud_cloak")
	s, _ = press(e, s, 0)
	if s.TargetMark != MarkCharged {
		t.Fatalf("mark %q after an arcane skill, want Charged", s.TargetMark)
	}
	s, events := press(e, s, 1)
	if len(detonations(events)) != 0 || s.TargetMark != MarkCharged {
		t.Errorf("an arcane skill detonated or removed Charged (mark now %q)", s.TargetMark)
	}

	// Exposed is not detonated by a shadow skill either.
	s, _ = press(e, s, 2) // blink strike: a hit from shadow form
	if s.TargetMark != MarkExposed {
		t.Fatalf("mark %q after a hit from shadow, want Exposed", s.TargetMark)
	}
	s, events = press(e, s, 2)
	if len(detonations(events)) != 0 || s.TargetMark != MarkExposed {
		t.Errorf("a shadow skill detonated Exposed (mark now %q)", s.TargetMark)
	}
}

// Plan test 3: a detonating hit leaves no mark; the next primer does.
func TestDetonatingHit_LeavesNoMark(t *testing.T) {
	e := newEngine()
	s := synergyState("fireball", "lightning")
	s, _ = press(e, s, 0)
	s, events := press(e, s, 1)
	if len(detonations(events)) != 1 || s.TargetMark != "" {
		t.Fatalf("after detonating: %d detonations, mark %q; want 1 and none", len(detonations(events)), s.TargetMark)
	}
	s, events = press(e, s, 1)
	if len(detonations(events)) != 0 || s.TargetMark != MarkCharged {
		t.Errorf("the next arcane skill: %d detonations, mark %q; want 0 and Charged", len(detonations(events)), s.TargetMark)
	}
}

// Plan test 4: a second primer replaces the first mark; one detonation follows.
func TestSecondPrimer_ReplacesMark(t *testing.T) {
	e := newEngine()
	s := synergyState("lightning", "chaos_ray", "ironbreaker_gauntlets")
	total := 0
	s, events := press(e, s, 0) // Charged
	total += len(detonations(events))
	s, events = press(e, s, 2) // iron does not detonate Charged; Staggered replaces it
	total += len(detonations(events))
	if s.TargetMark != MarkStaggered {
		t.Fatalf("mark %q, want Staggered to have replaced Charged", s.TargetMark)
	}
	s, events = press(e, s, 1) // void: Charged is gone, so no Collapse; Hexed
	total += len(detonations(events))
	if total != 0 || s.TargetMark != MarkHexed {
		t.Fatalf("%d detonations so far, mark %q; want 0 and Hexed", total, s.TargetMark)
	}
	s, events = press(e, s, 2) // iron on Hexed: Rend
	total += len(detonations(events))
	_, events = press(e, s, 2) // nothing left to detonate
	total += len(detonations(events))
	if total != 1 {
		t.Errorf("%d detonations, want exactly 1", total)
	}
}

// Plan test 5: marks expire on their timers and are cleared when the target
// dies or there is no target.
func TestMark_ExpiresAndClears(t *testing.T) {
	e := newEngine()
	s := synergyState("lightning")
	s, events := press(e, s, 0)
	applied := 0
	for _, ev := range events {
		if ev.Type == EventMarkApplied && ev.Tag == MarkCharged {
			applied++
		}
	}
	if applied != 1 {
		t.Errorf("%d mark events for one mark, want 1", applied)
	}
	for i := 0; i < int(markChargedSec*60)-5; i++ {
		s, _ = e.Tick(s, nil)
	}
	if s.TargetMark != MarkCharged {
		t.Fatalf("Charged gone before its %gs were up", markChargedSec)
	}
	for i := 0; i < 10; i++ {
		s, _ = e.Tick(s, nil)
	}
	if s.TargetMark != "" || s.MarkTimer != 0 {
		t.Errorf("mark %q (%.2fs) after its timer ran out", s.TargetMark, s.MarkTimer)
	}

	// The target dies.
	s, _ = press(e, s, 0)
	s.TargetHP = 1
	s, _ = press(e, s, 0)
	if !s.TargetIsDead || s.TargetMark != "" {
		t.Errorf("dead %v, mark %q; a dead target keeps no mark", s.TargetIsDead, s.TargetMark)
	}

	// The target is dropped.
	s = synergyState("lightning")
	s, _ = press(e, s, 0)
	s.HasTarget = false
	s, _ = e.Tick(s, nil)
	if s.TargetMark != "" {
		t.Errorf("mark %q with no target", s.TargetMark)
	}

	// The game layer switches target.
	s = synergyState("lightning")
	s, _ = press(e, s, 0)
	ClearMark(&s)
	if s.TargetMark != "" || s.MarkTimer != 0 {
		t.Error("ClearMark left a mark")
	}
}

// Plan test 6: each of the six detonations produces its event exactly once,
// with its effect.
func TestEachDetonation_OnceWithItsEffect(t *testing.T) {
	cases := []struct {
		det            string
		primer, second string
		check          func(t *testing.T, s CombatState, ev Event, events []Event)
	}{
		{DetOverload, "fireball", "lightning", func(t *testing.T, s CombatState, ev Event, _ []Event) {
			if ev.Value <= 0 || s.BurnActive {
				t.Errorf("Overload value %d, burning %v", ev.Value, s.BurnActive)
			}
		}},
		{DetCollapse, "lightning", "chaos_ray", func(t *testing.T, _ CombatState, ev Event, events []Event) {
			hit, _ := damageTagged(events, "chaos_ray")
			if ev.Radius != SynergySplashTiles || ev.Value != int(float64(hit)*collapseSplashMult) {
				t.Errorf("Collapse value %d radius %g, want half of %d within %g tiles", ev.Value, ev.Radius, hit, SynergySplashTiles)
			}
		}},
		{DetRend, "chaos_ray", "ironbreaker_gauntlets", func(t *testing.T, s CombatState, _ Event, events []Event) {
			crit := false
			for _, e := range events {
				if e.Type == EventDamageDealt && e.Tag == "ironbreaker_gauntlets" {
					crit = e.IsCrit
				}
			}
			if !crit {
				t.Error("Rend did not crit")
			}
			want := 3.0*rendCooldownMult - s.DeltaTime
			if math.Abs(s.ArtifactCooldowns[1]-want) > 1e-6 {
				t.Errorf("Rend cooldown %.3f, want %.3f (30%% shorter)", s.ArtifactCooldowns[1], want)
			}
		}},
		{DetEntangle, "slash_combo", "fractal_canopy", func(t *testing.T, s CombatState, _ Event, _ []Event) {
			if !s.TargetRooted || s.RootTimer < entangleRootSec-0.1 {
				t.Errorf("Entangle: rooted %v for %.2fs, want %gs", s.TargetRooted, s.RootTimer, entangleRootSec)
			}
			field := 0.0
			for _, d := range s.DoTs {
				if d.Source == "fractal_canopy" {
					field = d.Remaining
				}
			}
			if field < 4.0*entangleFieldMult-0.1 {
				t.Errorf("Entangle: field lasts %.2fs, want twice 4s", field)
			}
		}},
		{DetWildfire, "ashbound_chain", "fireball", func(t *testing.T, s CombatState, ev Event, _ []Event) {
			if s.BurnDPS != 6*wildfireBurnMult {
				t.Errorf("Wildfire burn %d a second, want %d", s.BurnDPS, 6*wildfireBurnMult)
			}
			if ev.Radius != SynergySplashTiles || ev.Value != 6*wildfireBurnMult*4 {
				t.Errorf("Wildfire spreads %d within %g tiles, want %d within %g", ev.Value, ev.Radius, 6*wildfireBurnMult*4, SynergySplashTiles)
			}
		}},
		{DetAmbush, "shroud_cloak", "ironbreaker_gauntlets", func(t *testing.T, s CombatState, ev Event, events []Event) {
			hit, _ := damageTagged(events, "ironbreaker_gauntlets")
			base := int(float64(s.PlayerDamage) * 1.5 * ambushDamageMult)
			if hit != base && hit != int(float64(base)*critMultiplier) {
				t.Errorf("Ambush hit for %d, want %d (or its crit)", hit, base)
			}
			if ev.Value != hit {
				t.Errorf("Ambush event value %d, want the hit %d", ev.Value, hit)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.det, func(t *testing.T) {
			e := newEngine()
			s := synergyState(c.primer, c.second)
			s, events := press(e, s, 0)
			if n := len(detonations(events)); n != 0 {
				t.Fatalf("the primer detonated %d times", n)
			}
			if s.TargetMark == "" {
				t.Fatalf("%s left no mark", c.primer)
			}
			s, events = press(e, s, 1)
			dets := detonations(events)
			if len(dets) != 1 || dets[0].Tag != c.det || dets[0].Source != c.second {
				t.Fatalf("detonations = %+v, want one %s by %s", dets, c.det, c.second)
			}
			if s.TargetMark != "" {
				t.Errorf("mark %q left after the detonation", s.TargetMark)
			}
			c.check(t, s, dets[0], events)
		})
	}
}

// Auto-attacks never detonate. They mark only from shadow form (Exposed) or
// with a passive burn on an unmarked target (Burning).
func TestAutoAttack_MarksButNeverDetonates(t *testing.T) {
	e := newEngine()
	s := synergyState("lightning")
	s.PassiveArtifacts = []string{"ember_mantle"}
	s.IsAutoAttacking = true
	s, events := e.Tick(s, nil)
	if s.TargetMark != MarkBurning || len(detonations(events)) != 0 {
		t.Fatalf("mark %q after a burning auto-attack, want Burning", s.TargetMark)
	}

	// A burn does not overwrite another mark.
	s.TargetMark, s.MarkTimer = MarkHexed, 5
	s.AutoAttackTimer = 0
	s, events = e.Tick(s, nil)
	if s.TargetMark != MarkHexed || len(detonations(events)) != 0 {
		t.Errorf("mark %q after a burning auto-attack on a Hexed target, want Hexed kept", s.TargetMark)
	}

	// From shadow, the hit leaves Exposed whatever was there.
	s.InShadow, s.ShadowTimer = true, 3
	s.AutoAttackTimer = 0
	s, _ = e.Tick(s, nil)
	if s.TargetMark != MarkExposed {
		t.Errorf("mark %q after an auto-attack from shadow, want Exposed", s.TargetMark)
	}
}

// A hit dealt outside the engine (the channelled arcane spray) follows the
// same rules.
func TestExternalHit_DetonatesOrMarks(t *testing.T) {
	e := newEngine()
	s := synergyState("fireball")
	hit := []Action{{Type: ActionExternalHit, Tag: "arcane_spray", Value: 10}}

	s, events := e.Tick(s, hit)
	if s.TargetMark != MarkCharged || len(detonations(events)) != 0 {
		t.Fatalf("mark %q after a spray tick on an unmarked target, want Charged", s.TargetMark)
	}
	s, events = e.Tick(s, hit)
	for _, ev := range events {
		if ev.Type == EventMarkApplied {
			t.Error("re-marking the same mark raised a second event")
		}
	}

	ClearMark(&s)
	s, _ = press(e, s, 0)
	want := int(remainingBurn(&s)*overloadMult + 0.5)
	s, events = e.Tick(s, hit)
	dets := detonations(events)
	if len(dets) != 1 || dets[0].Tag != DetOverload || dets[0].Value != want || dets[0].Source != "arcane_spray" {
		t.Fatalf("detonations = %+v, want one Overload of %d by arcane_spray", dets, want)
	}
	if s.BurnActive || s.TargetMark != "" {
		t.Errorf("after the spray's Overload: burning %v, mark %q", s.BurnActive, s.TargetMark)
	}

	// Unknown skills and missing targets are ignored.
	s.HasTarget = false
	if _, events = e.Tick(s, hit); len(events) != 0 {
		t.Errorf("an external hit with no target raised %d events", len(events))
	}
}

// The tooltip helpers agree with the engine's table.
func TestMarkTables_AgreeWithDetonationFor(t *testing.T) {
	for id, eff := range ArtifactEffects {
		mark, det := MarkDetonatedBy(eff)
		if mark != "" && detonationFor(mark, eff.Domain) != det {
			t.Errorf("%s: MarkDetonatedBy says %s/%s, detonationFor disagrees", id, mark, det)
		}
		if left := MarkLeftBy(eff); left != "" {
			if detonationFor(left, eff.Domain) != "" {
				t.Errorf("%s leaves %s and would detonate it itself", id, left)
			}
			if MarkLabel(left) == "" {
				t.Errorf("%s leaves %q, which has no label", id, left)
			}
		}
		if det != "" && DetonationLabel(det) == "" {
			t.Errorf("%s detonates %q, which has no label", id, det)
		}
	}
}

// Plan test 7, in small: the primer-first policy lays a primer before its
// detonator and detonates, and a build with no pair is unchanged by it.
func TestPrimerFirst_HelpsAPairAndLeavesOthersAlone(t *testing.T) {
	pair := knightScenario()
	pair.Class = "mage"
	pair.Stats = BaseStats{Vitality: 1000, Intelligence: 18}
	pair.Artifacts = []string{"fireball", "lightning"}
	// The rotation names only the detonator. Pressed as written the fireball is
	// never cast; primer-first lays it before each lightning.
	pair.SkillRotation = []string{"slot_2", "auto"}
	pair.Iterations = 40
	plain := Simulate(pair, SimOptions{DurationSec: 60})
	pair.PrimerFirst = true
	primed := Simulate(pair, SimOptions{DurationSec: 60})
	if primed.DPS <= plain.DPS {
		t.Errorf("primer-first DPS %.1f, pressed as written %.1f: want primer-first higher", primed.DPS, plain.DPS)
	}

	solo := knightScenario()
	solo.Stats = BaseStats{Strength: 10, Vitality: 1000}
	solo.Iterations = 40
	a := Simulate(solo, SimOptions{DurationSec: 60})
	solo.PrimerFirst = true
	b := Simulate(solo, SimOptions{DurationSec: 60})
	if a.DPS != b.DPS {
		t.Errorf("a build with no pair changed under primer-first: %.2f then %.2f", a.DPS, b.DPS)
	}
}
