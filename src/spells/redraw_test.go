package spells

import (
	"math"
	"testing"
)

// A fireball keeps a bounded tail, scorches the floor once and only after it
// lands, and its burst lasts fireballImpactTicks updates.
func TestFireball_TailMarkAndBurst(t *testing.T) {
	fb := testFireball(2, 2, 12, 2)
	fb.HomeOn(12, 2)
	for i := 0; i < 5; i++ {
		fb.Update(nil, homingDT)
	}
	if fb.trailN != 5 {
		t.Errorf("tail holds %d points after 5 updates, want 5", fb.trailN)
	}
	if _, _, _, ok := fb.TakeGroundMark(); ok {
		t.Error("scorched the floor while still flying")
	}
	for i := 0; i < 600 && !fb.Impact; i++ {
		fb.Update(nil, homingDT)
	}
	if !fb.Impact {
		t.Fatal("never landed")
	}
	if fb.trailN != fireballTrailLen {
		t.Errorf("tail holds %d points, want it capped at %d", fb.trailN, fireballTrailLen)
	}
	x, y, r, ok := fb.TakeGroundMark()
	if !ok || x != 12 || y != 2 || r <= 0 {
		t.Errorf("mark (%g,%g r %g ok %v), want one under the burst", x, y, r, ok)
	}
	if _, _, _, ok := fb.TakeGroundMark(); ok {
		t.Error("a second mark")
	}
	ticks := 0
	for ; ticks < 100 && !fb.Finished; ticks++ {
		if g := fb.AppendGlows(nil); len(g) != 1 || g[0].Strength < 0 || g[0].Strength > 1.3 {
			t.Fatalf("burst tick %d: glow %+v", ticks, g)
		}
		fb.Update(nil, homingDT)
	}
	if ticks != fireballImpactTicks {
		t.Errorf("burst lasted %d updates, want %d", ticks, fireballImpactTicks)
	}

	// One that bursts inside a wall leaves nothing on the floor.
	wall := testFireball(2, 2, 12, 2)
	wall.Impact, wall.hitWall = true, true
	if _, _, _, ok := wall.TakeGroundMark(); ok {
		t.Error("a fireball that burst in a wall scorched the floor")
	}
}

// The spray's light swells when the channel starts and outlives the channel
// by a moment; the spray is not finished until it has died.
func TestArcaneSpray_PowerRampsAndDies(t *testing.T) {
	as := NewArcaneSpray(SpellInfo{}, 5, 5, 8, 5)
	as.Channeling = false // no particles: Update then needs no level
	as.power = 1
	as.Update(nil, 0.01)
	if as.Finished {
		t.Fatal("finished while its light was still up")
	}
	if len(as.AppendGlows(nil)) != 1 {
		t.Error("no floor light while fading")
	}
	for i := 0; i < 100 && !as.Finished; i++ {
		as.Update(nil, 0.01)
	}
	if !as.Finished || as.power != 0 {
		t.Errorf("finished=%v power=%g after a second without the channel", as.Finished, as.power)
	}
}

// The cone that is lit on the floor is the cone that is tested: a point just
// inside its rim and angular limits is hit, one just outside is not.
func TestArcaneSpray_LitConeIsTheHitCone(t *testing.T) {
	for _, dir := range []float64{0, 1.1, math.Pi, -2} {
		as := NewArcaneSpray(SpellInfo{}, 5, 5, 5+math.Cos(dir), 5+math.Sin(dir))
		for _, k := range []float64{-0.98, -0.5, 0, 0.5, 0.98} {
			a := as.DirAngle + k*as.ConeAngle
			in := as.Range * 0.99
			out := as.Range * 1.01
			if !as.IsInCone(5+math.Cos(a)*in, 5+math.Sin(a)*in) {
				t.Errorf("dir %g edge %g: point inside the lit rim is not hit", dir, k)
			}
			if as.IsInCone(5+math.Cos(a)*out, 5+math.Sin(a)*out) {
				t.Errorf("dir %g edge %g: point beyond the lit rim is hit", dir, k)
			}
		}
		a := as.DirAngle + 1.05*as.ConeAngle
		if as.IsInCone(5+math.Cos(a), 5+math.Sin(a)) {
			t.Errorf("dir %g: point outside the lit wedge is hit", dir)
		}
	}
}

// The tree never has more limbs than canopyMaxDepth generations give, only
// its last generation carries leaves, it stands above the floor, and growing
// it does not allocate once it is planted.
func TestFractalCanopy_TreeIsBoundedAndUpright(t *testing.T) {
	for _, at := range [][2]float64{{5.5, 5.5}, {12.5, 3.5}, {40.5, 61.5}} {
		fv := NewFractalCanopyVisual(at[0], at[1], 10)
		if fv.MaxDepth != canopyMaxDepth {
			t.Fatalf("depth %d, want it capped at %d", fv.MaxDepth, canopyMaxDepth)
		}
		room := cap(fv.Branches)
		for i := 0; i < 1200; i++ {
			fv.Update(1.0 / 60)
		}
		want := 1<<(canopyMaxDepth+1) - 1
		if len(fv.Branches) != want {
			t.Errorf("%d limbs, want %d", len(fv.Branches), want)
		}
		if cap(fv.Branches) != room {
			t.Errorf("the limb slice grew from %d to %d", room, cap(fv.Branches))
		}
		leaves := 0
		for i, b := range fv.Branches {
			if b.Leaf != (b.Depth == canopyMaxDepth) {
				t.Fatalf("limb %d of generation %d: leaf=%v", i, b.Depth, b.Leaf)
			}
			if b.Leaf {
				leaves++
			}
			if b.V2 <= 0 {
				t.Errorf("tree at %v: limb %d ends at height %g, at or under the floor", at, i, b.V2)
			}
		}
		if leaves != 1<<canopyMaxDepth {
			t.Errorf("%d leaves, want %d", leaves, 1<<canopyMaxDepth)
		}
	}
}

// The healing ground fades out over the canopy's last second.
func TestFractalCanopy_PresenceFadesAtTheEnd(t *testing.T) {
	fc := &FractalCanopy{MaxGrowTime: 5, MaxDuration: 10, Age: 3}
	if fc.presence() != 1 {
		t.Errorf("presence %g mid-life, want 1", fc.presence())
	}
	fc.Age = 14.5
	if p := fc.presence(); math.Abs(p-0.5) > 1e-9 {
		t.Errorf("presence %g half a second from the end, want 0.5", p)
	}
}

// Only the slam that ends the combo cracks the floor, once; every hit of the
// combo lights it while it lasts.
func TestSlashArc_SlamMarksSweepsDoNot(t *testing.T) {
	for hit := 0; hit < 3; hit++ {
		s := NewSlashArc(SpellInfo{}, 5.5, 5.5, 0.4, hit)
		if g := s.AppendGlows(nil); len(g) != 1 || g[0].Strength <= 0 || g[0].Radius > 6 {
			t.Errorf("hit %d: glow %+v", hit, g)
		}
		_, _, r, ok := s.TakeGroundMark()
		if ok != (hit == 2) || (ok && r <= 0) {
			t.Errorf("hit %d: ground mark ok=%v r=%g", hit, ok, r)
		}
		if _, _, _, again := s.TakeGroundMark(); again {
			t.Errorf("hit %d: a second mark", hit)
		}
		// The crescent is drawn from the arc points, and they must fit the
		// shared vertex buffer.
		if n := len(s.ArcPoints); n*2 > len(slashVerts) || (n-1)*6 > len(slashIndices) {
			t.Errorf("hit %d: %d arc points do not fit the crescent's buffers", hit, n)
		}
		for i, p := range s.ArcPoints {
			if d := math.Hypot(p.X-5.5, p.Y-5.5); math.Abs(d-s.Radius) > 1e-9 {
				t.Errorf("hit %d: arc point %d is %g from the origin, want the hit radius %g", hit, i, d, s.Radius)
			}
		}
		s.Finished = true
		if len(s.AppendGlows(nil)) != 0 {
			t.Errorf("hit %d: glows after it finished", hit)
		}
	}
}
