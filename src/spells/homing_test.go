package spells

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

const homingDT = 1.0 / 60

func testFireball(sx, sy, tx, ty float64) *Fireball {
	sprites := make([][]*ebiten.Image, 8)
	for i := range sprites {
		sprites[i] = make([]*ebiten.Image, 1)
	}
	return NewFireball(SpellInfo{}, sx, sy, tx, ty, sprites, nil)
}

// homingCases builds one of each homing projectile, flying from (2,2) toward
// (8,2).
func homingCases() map[string]Homer {
	fb := testFireball(2, 2, 8, 2)
	fb.HomeOn(8, 2)
	ab := NewArcaneBolt(SpellInfo{}, 2, 2, 8, 2)
	ab.HomeOn(8, 2)
	return map[string]Homer{"fireball": fb, "arcane_bolt": ab}
}

func homerPos(h Homer) (float64, float64) {
	switch p := h.(type) {
	case *Fireball:
		return p.X, p.Y
	case *ArcaneBolt:
		return p.X, p.Y
	}
	return math.NaN(), math.NaN()
}

// A homing projectile lands on its target even when the target moves after
// the cast. No level is needed: it does not stop at walls.
func TestHomingProjectileReachesAMovingTarget(t *testing.T) {
	for name, h := range homingCases() {
		tx, ty := 8.0, 2.0
		for i := 0; i < 600 && !h.Landed(); i++ {
			ty += 0.05 // the target walks sideways, slower than the projectile
			h.SetDest(tx, ty)
			h.Update(nil, homingDT)
		}
		if !h.Landed() {
			t.Fatalf("%s: never landed", name)
		}
		if x, y := homerPos(h); math.Hypot(x-tx, y-ty) > 1e-9 {
			t.Errorf("%s: landed at (%g,%g), target at (%g,%g)", name, x, y, tx, ty)
		}
	}
}

// When the destination stops being refreshed (the target died), the
// projectile lands exactly there: every step brings it closer, and it never
// flies past.
func TestHomingProjectileLandsOnLastPositionAndNeverPassesIt(t *testing.T) {
	for name, h := range homingCases() {
		const tx, ty = 5.3, 3.1
		h.SetDest(tx, ty)
		x, y := homerPos(h)
		prev := math.Hypot(x-tx, y-ty)
		for i := 0; i < 600 && !h.Landed(); i++ {
			h.Update(nil, homingDT)
			x, y = homerPos(h)
			d := math.Hypot(x-tx, y-ty)
			if d >= prev {
				t.Fatalf("%s: step %d moved away from the target (%g -> %g)", name, i, prev, d)
			}
			prev = d
		}
		if !h.Landed() {
			t.Fatalf("%s: never landed", name)
		}
		if prev > 1e-9 {
			t.Errorf("%s: landed %g tiles from the target", name, prev)
		}
		// It stays put while its impact plays out.
		for i := 0; i < 30; i++ {
			h.Update(nil, homingDT)
		}
		if x, y = homerPos(h); math.Hypot(x-tx, y-ty) > 1e-9 {
			t.Errorf("%s: drifted to (%g,%g) after landing", name, x, y)
		}
	}
}

// A homing fireball is drawn on an arc: on its line when it leaves and when
// it lands, lifted in between, never by more than fireballArcPx. A fireball
// that can miss is never lifted.
func TestOnlyAHomingFireballArcs(t *testing.T) {
	fb := testFireball(2, 2, 10, 2)
	fb.HomeOn(10, 2)
	if lift := fb.ArcLift(); lift != 0 {
		t.Errorf("lift %g at the start, want 0", lift)
	}
	peak := 0.0
	for i := 0; i < 600 && !fb.Landed(); i++ {
		fb.Update(nil, homingDT)
		lift := fb.ArcLift()
		if lift < 0 || lift > fireballArcPx+1e-9 {
			t.Fatalf("lift %g out of range at step %d", lift, i)
		}
		peak = math.Max(peak, lift)
	}
	if peak < fireballArcPx*0.9 {
		t.Errorf("peak lift %g over an 8-tile throw, want about %g", peak, fireballArcPx)
	}
	if lift := fb.ArcLift(); lift != 0 {
		t.Errorf("lift %g after landing, want 0", lift)
	}

	flat := testFireball(2, 2, 10, 2)
	for i := 0; i < 10; i++ {
		flat.X += 0.25 // in flight; no level needed
		if lift := flat.ArcLift(); lift != 0 {
			t.Fatalf("untargeted fireball lifted %g", lift)
		}
	}
}

// An untargeted cast is not homing and still stops at the first wall.
func TestUntargetedProjectilesAreNotHoming(t *testing.T) {
	if testFireball(2, 2, 8, 2).IsHoming() {
		t.Error("a new fireball is homing before HomeOn")
	}
	if NewArcaneBolt(SpellInfo{}, 2, 2, 8, 2).IsHoming() {
		t.Error("a new arcane bolt is homing before HomeOn")
	}
}
