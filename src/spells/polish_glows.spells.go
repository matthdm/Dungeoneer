package spells

import "math"

// Floor light and scorch marks for the spells and artifact skills that were
// not part of the first polish pass (VP1 Phase 2). Each AppendGlows is the
// light the effect throws on the floor this frame; each TakeGroundMark is the
// scorch it leaves, handed out once, at the moment it strikes.
//
// A glow is short and cheap: one or two per effect, a few tiles across. None
// of this changes what a spell does.

// fade is 1 at the start of an effect and 0 at its end.
func fade(age, duration float64) float64 {
	if duration <= 0 {
		return 0
	}
	return clamp01(1 - age/duration)
}

// ── Arcane Spray ────────────────────────────────────────────────────────────

// AppendGlows lights the floor violet in front of the caster while the spray
// is held, with a quick flicker.
func (as *ArcaneSpray) AppendGlows(dst []Glow) []Glow {
	if as.Finished || as.power <= 0 {
		return dst
	}
	reach := as.Range * 0.5
	flick := 0.85 + 0.15*math.Sin(as.age*31)
	return append(dst, Glow{
		X: as.OriginX + math.Cos(as.DirAngle)*reach, Y: as.OriginY + math.Sin(as.DirAngle)*reach,
		Radius: as.Range*0.5 + 1.5, R: 0.6, G: 0.5, B: 1.0, Strength: float32(0.75 * flick * as.power),
	})
}

// ── Arcane Bolt ─────────────────────────────────────────────────────────────

// AppendGlows gives the bolt a small light that travels with it and flares
// where it lands.
func (ab *ArcaneBolt) AppendGlows(dst []Glow) []Glow {
	if ab.Finished {
		return dst
	}
	g := Glow{X: ab.X, Y: ab.Y, Radius: 2.2, R: 0.6, G: 0.5, B: 1.0, Strength: 0.45}
	if ab.Impact {
		g.Radius, g.Strength = 3, 0.8
	}
	return append(dst, g)
}

// ── Fractal Canopy ──────────────────────────────────────────────────────────

// AppendGlows lights the canopy's ground green as it grows, fading out over
// its last second.
func (fc *FractalCanopy) AppendGlows(dst []Glow) []Glow {
	if fc.Finished || fc.Radius <= 0 {
		return dst
	}
	left := fc.MaxGrowTime + fc.MaxDuration - fc.Age
	return append(dst, Glow{X: fc.X, Y: fc.Y, Radius: fc.Radius + 1.5, R: 0.3, G: 1.0, B: 0.45, Strength: float32(0.5 * clamp01(left))})
}

// ── Blink ───────────────────────────────────────────────────────────────────

// AppendGlows flashes pale blue where the caster left and where they arrive.
func (b *BlinkEffect) AppendGlows(dst []Glow) []Glow {
	if b.Finished {
		return dst
	}
	f := fade(b.age, b.Duration)
	dst = append(dst, Glow{X: b.StartX, Y: b.StartY, Radius: 2.5, R: 0.55, G: 0.75, B: 1.0, Strength: float32(0.4 * f)})
	return append(dst, Glow{X: b.EndX, Y: b.EndY, Radius: 3, R: 0.55, G: 0.75, B: 1.0, Strength: float32(0.7 * f)})
}

// ── Ironbreaker Gauntlets ───────────────────────────────────────────────────

// AppendGlows flashes hot white at the point of impact.
func (s *GroundSlam) AppendGlows(dst []Glow) []Glow {
	if s.Finished {
		return dst
	}
	return append(dst, Glow{X: s.OriginX, Y: s.OriginY, Radius: s.Radius + 2, R: 1.0, G: 0.85, B: 0.6, Strength: float32(1.0 * fade(s.age, s.Duration))})
}

// TakeGroundMark hands out the cracked ground under the slam, once.
func (s *GroundSlam) TakeGroundMark() (x, y, radius float64, ok bool) {
	if s.marked {
		return 0, 0, 0, false
	}
	s.marked = true
	return s.OriginX, s.OriginY, 0.5 * s.Radius, true
}

// ── Shroud Cloak ────────────────────────────────────────────────────────────

// AppendGlows flashes violet where the strike lands.
func (s *ShadowStrike) AppendGlows(dst []Glow) []Glow {
	if s.Finished {
		return dst
	}
	return append(dst, Glow{X: s.EndX, Y: s.EndY, Radius: 3, R: 0.7, G: 0.4, B: 1.0, Strength: float32(0.8 * fade(s.age, s.Duration))})
}

// ── Warden's Medallion ──────────────────────────────────────────────────────

// AppendGlows spreads gold light over the taunt's reach.
func (t *TauntPulse) AppendGlows(dst []Glow) []Glow {
	if t.Finished {
		return dst
	}
	return append(dst, Glow{X: t.X, Y: t.Y, Radius: math.Min(t.Radius+1, 5.5), R: 1.0, G: 0.82, B: 0.35, Strength: float32(0.8 * fade(t.age, t.Duration))})
}

// ── Ashbound Chain ──────────────────────────────────────────────────────────

// AppendGlows gives the closing chains a dull ember light.
func (r *RootBind) AppendGlows(dst []Glow) []Glow {
	if r.Finished {
		return dst
	}
	return append(dst, Glow{X: r.X, Y: r.Y, Radius: 2.5, R: 1.0, G: 0.5, B: 0.25, Strength: float32(0.5 * fade(r.age, r.Duration))})
}

// ── Grave Reaper ────────────────────────────────────────────────────────────

// AppendGlows flashes void violet, harder when the execute kills.
func (e *ReaperExecute) AppendGlows(dst []Glow) []Glow {
	if e.Finished {
		return dst
	}
	strength := 0.6
	if e.Killed {
		strength = 1.0
	}
	return append(dst, Glow{X: e.X, Y: e.Y, Radius: 3.2, R: 0.65, G: 0.3, B: 1.0, Strength: float32(strength * fade(e.age, e.Duration))})
}

// ── Arcane Surge ────────────────────────────────────────────────────────────

// surgeDetonateAt is the share of the surge's life spent converging before
// it detonates.
const surgeDetonateAt = 0.6

// AppendGlows is dim while the bolts converge and flares when they meet.
func (n *ArcaneSurgeNuke) AppendGlows(dst []Glow) []Glow {
	if n.Finished || n.Duration <= 0 {
		return dst
	}
	t := n.age / n.Duration
	g := Glow{X: n.X, Y: n.Y, Radius: 3, R: 0.5, G: 0.6, B: 1.0, Strength: float32(0.3 * t / surgeDetonateAt)}
	if t >= surgeDetonateAt {
		g.Radius = 4.5
		g.Strength = float32(1.2 * (1 - (t-surgeDetonateAt)/(1-surgeDetonateAt)))
	}
	return append(dst, g)
}

// TakeGroundMark hands out the scorch under the detonation, once it happens.
func (n *ArcaneSurgeNuke) TakeGroundMark() (x, y, radius float64, ok bool) {
	if n.marked || n.Duration <= 0 || n.age/n.Duration < surgeDetonateAt {
		return 0, 0, 0, false
	}
	n.marked = true
	return n.X, n.Y, 0.9, true
}

// ── Blood Price ─────────────────────────────────────────────────────────────

// AppendGlows starts red at the caster, where the price is paid, and ends
// red at the target, where it lands.
func (b *BloodPriceStrike) AppendGlows(dst []Glow) []Glow {
	if b.Finished || b.Duration <= 0 {
		return dst
	}
	t := clamp01(b.age / b.Duration)
	dst = append(dst, Glow{X: b.CasterX, Y: b.CasterY, Radius: 2.5, R: 1.0, G: 0.15, B: 0.15, Strength: float32(0.7 * (1 - t))})
	return append(dst, Glow{X: b.TargetX, Y: b.TargetY, Radius: 3.2, R: 1.0, G: 0.15, B: 0.2, Strength: float32(0.9 * math.Sin(math.Pi*t) * t)})
}

// TakeGroundMark hands out the lance's mark under the target, once the lance
// has crossed.
func (b *BloodPriceStrike) TakeGroundMark() (x, y, radius float64, ok bool) {
	if b.marked || b.Duration <= 0 || b.age/b.Duration < 0.5 {
		return 0, 0, 0, false
	}
	b.marked = true
	return b.TargetX, b.TargetY, 0.6, true
}

// ── Void Rift ───────────────────────────────────────────────────────────────

// AppendGlows swells and dies with the rift.
func (v *VoidRift) AppendGlows(dst []Glow) []Glow {
	if v.Finished || v.Duration <= 0 {
		return dst
	}
	return append(dst, Glow{X: v.X, Y: v.Y, Radius: 3.5, R: 0.6, G: 0.3, B: 1.0, Strength: float32(0.85 * math.Sin(math.Pi*clamp01(v.age/v.Duration)))})
}

// TakeGroundMark hands out the rift's scar, once.
func (v *VoidRift) TakeGroundMark() (x, y, radius float64, ok bool) {
	if v.marked {
		return 0, 0, 0, false
	}
	v.marked = true
	return v.X, v.Y, 0.8, true
}
