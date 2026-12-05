package spells

import "testing"

// Every polished effect lights the floor while it lives, with sane numbers,
// and stops when it is finished.
func TestAppendGlows_LiveEffectsGlowFinishedOnesDoNot(t *testing.T) {
	spray := NewArcaneSpray(SpellInfo{}, 5, 5, 8, 5)
	canopy := &FractalCanopy{X: 5, Y: 5, Radius: 2, MaxGrowTime: 1, MaxDuration: 3, Age: 1}
	bolt := &ArcaneBolt{X: 5, Y: 5}
	type effect struct {
		name   string
		glower Glower
		finish func()
	}
	slam := NewGroundSlam(5, 5, 1.5)
	shadow := NewShadowStrike(2, 2, 5, 5)
	taunt := NewTauntPulse(5, 5, 4)
	root := NewRootBind(5, 5)
	reaper := NewReaperExecute(5, 5, true)
	surge := NewArcaneSurgeNuke(5, 5)
	blood := NewBloodPriceStrike(2, 2, 5, 5)
	rift := NewVoidRift(5, 5)
	blink := NewBlinkEffect(2, 2, 5, 5)
	// A little into each effect's life, so the ones that build up are lit.
	for _, sp := range []Spell{slam, shadow, taunt, root, reaper, surge, blood, rift, blink} {
		sp.Update(nil, 0.1)
	}
	spray.power = 1 // as after the first moments of the channel
	effects := []effect{
		{"arcane spray", spray, func() { spray.Finished = true }},
		{"fractal canopy", canopy, func() { canopy.Finished = true }},
		{"arcane bolt", bolt, func() { bolt.Finished = true }},
		{"ground slam", slam, func() { slam.Finished = true }},
		{"shadow strike", shadow, func() { shadow.Finished = true }},
		{"taunt pulse", taunt, func() { taunt.Finished = true }},
		{"root bind", root, func() { root.Finished = true }},
		{"reaper execute", reaper, func() { reaper.Finished = true }},
		{"arcane surge", surge, func() { surge.Finished = true }},
		{"blood price", blood, func() { blood.Finished = true }},
		{"void rift", rift, func() { rift.Finished = true }},
		{"blink", blink, func() { blink.Finished = true }},
	}
	for _, e := range effects {
		glows := e.glower.AppendGlows(nil)
		if len(glows) == 0 {
			t.Errorf("%s: no glow while live", e.name)
		}
		lit := false
		for _, g := range glows {
			if g.Radius <= 0 || g.Radius > 6 || g.Strength < 0 || g.Strength > 1.3 {
				t.Errorf("%s: glow out of range: %+v", e.name, g)
			}
			lit = lit || g.Strength > 0
		}
		if !lit {
			t.Errorf("%s: every glow has no strength", e.name)
		}
		e.finish()
		if n := len(e.glower.AppendGlows(nil)); n != 0 {
			t.Errorf("%s: %d glows after it finished", e.name, n)
		}
	}
}

// A ground mark is handed out exactly once, and not before the effect strikes.
func TestTakeGroundMark_OnceAndNotEarly(t *testing.T) {
	slam := NewGroundSlam(5, 5, 1.5)
	rift := NewVoidRift(5, 5)
	for name, mk := range map[string]GroundMarker{"ground slam": slam, "void rift": rift} {
		if _, _, r, ok := mk.TakeGroundMark(); !ok || r <= 0 {
			t.Errorf("%s: no mark on the first call", name)
		}
		if _, _, _, ok := mk.TakeGroundMark(); ok {
			t.Errorf("%s: a second mark", name)
		}
	}

	surge := NewArcaneSurgeNuke(5, 5)
	blood := NewBloodPriceStrike(2, 2, 5, 5)
	late := map[string]interface {
		Spell
		GroundMarker
	}{"arcane surge": surge, "blood price": blood}
	for name, sp := range late {
		if _, _, _, ok := sp.TakeGroundMark(); ok {
			t.Errorf("%s: marked the ground before it struck", name)
		}
		sp.Update(nil, 0.4)
		x, y, r, ok := sp.TakeGroundMark()
		if !ok || r <= 0 || x != 5 || y != 5 {
			t.Errorf("%s: mark (%g,%g r %g ok %v) after striking, want one at the target", name, x, y, r, ok)
		}
		if _, _, _, ok := sp.TakeGroundMark(); ok {
			t.Errorf("%s: a second mark", name)
		}
	}
}
