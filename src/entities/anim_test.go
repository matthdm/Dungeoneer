package entities

import (
	"math"
	"testing"
)

const animDT = 1.0 / 60

// Standing still, a character only breathes: it stays on its feet and on its
// spot, and its size changes by a few percent at most.
func TestAnim_StandingOnlyBreathes(t *testing.T) {
	var a Anim
	for i := 0; i < 600; i++ {
		a.Tick(5.5, 5.5, true, animDT)
		p := a.Pose()
		if p.WX != 0 || p.WY != 0 || p.Lift != 0 || p.Rock != 0 || p.Lean != 0 || p.Bright != 1 {
			t.Fatalf("tick %d: a standing character moved: %+v", i, p)
		}
		if math.Abs(p.ScaleY-1) > 0.03 || math.Abs(p.ScaleX-1) > 0.03 {
			t.Fatalf("tick %d: breathing changed the size by more than 3%%: %+v", i, p)
		}
		if p.Flip != 1 {
			t.Fatalf("tick %d: a left-facing character is drawn with flip %g, want 1", i, p.Flip)
		}
	}
}

// Walking hops, rocks from foot to foot and leans the way it is going; the
// walk settles back to standing when it stops. A teleport is not a walk.
func TestAnim_WalkHopsLeansAndSettles(t *testing.T) {
	var a Anim
	x := 5.5
	a.Tick(x, 5.5, false, animDT)
	maxLift, minRock, maxRock := 0.0, 0.0, 0.0
	for i := 0; i < 120; i++ {
		x += 4 * animDT // 4 tiles a second toward +x: screen-right
		a.Tick(x, 5.5, false, animDT)
		p := a.Pose()
		maxLift = math.Max(maxLift, p.Lift)
		minRock, maxRock = math.Min(minRock, p.Rock), math.Max(maxRock, p.Rock)
		if p.Lift < 0 {
			t.Fatalf("tick %d: walking sank the sprite into the floor (lift %g)", i, p.Lift)
		}
	}
	if maxLift < 2 || maxLift > animHopPx+0.01 {
		t.Errorf("walk hop peaked at %g px, want about %g", maxLift, animHopPx)
	}
	if minRock > -0.04 || maxRock < 0.04 {
		t.Errorf("walk rocked between %g and %g, want it to swing both ways", minRock, maxRock)
	}
	if p := a.Pose(); p.Lean <= 0.03 {
		t.Errorf("walking to screen-right leans %g, want a lean to the right", p.Lean)
	}
	for i := 0; i < 60; i++ {
		a.Tick(x, 5.5, false, animDT)
	}
	if p := a.Pose(); p.Lift != 0 || p.Rock != 0 || p.Lean != 0 {
		t.Errorf("a second after stopping the walk has not settled: %+v", p)
	}

	a.Tick(x+6, 5.5, false, animDT) // a blink
	if a.Walk != 0 {
		t.Errorf("a teleport started a walk (%g)", a.Walk)
	}
}

// A turn passes through edge-on instead of flipping in one frame, and ends
// fully turned.
func TestAnim_TurnsThroughEdgeOn(t *testing.T) {
	var a Anim
	a.Tick(5, 5, true, animDT)
	a.Tick(5, 5, false, animDT)
	if f := a.Pose().Flip; f <= -1 || f >= 1 {
		t.Fatalf("one tick into a turn flip is %g, want it part-way", f)
	}
	for i := 0; i < 30; i++ {
		a.Tick(5, 5, false, animDT)
	}
	if f := a.Pose().Flip; f != -1 {
		t.Errorf("half a second after turning flip is %g, want -1", f)
	}
}

// A lunge goes out along its line, never past its reach, and comes all the
// way back; a recoil goes the other way and settles; a flash fades.
func TestAnim_LungeRecoilAndFlashReturnToRest(t *testing.T) {
	var a Anim
	a.Tick(5, 5, true, animDT)
	a.Lunge(3, 0, 0.3, 0.2)
	a.Recoil(0, -2)
	a.Hit()
	if p := a.Pose(); p.Bright <= 1.5 {
		t.Errorf("a struck character is drawn at brightness %g, want a flash", p.Bright)
	}
	far := 0.0
	for i := 0; i < 12; i++ {
		a.Tick(5, 5, true, animDT)
		p := a.Pose()
		far = math.Max(far, p.WX)
		if p.WX < -1e-9 || p.WX > 0.3+1e-9 {
			t.Fatalf("tick %d: lunge is at %g, outside 0..0.3", i, p.WX)
		}
		if p.WY > 1e-9 {
			t.Fatalf("tick %d: recoil toward -y moved the sprite to +y (%g)", i, p.WY)
		}
	}
	if far < 0.25 {
		t.Errorf("lunge reached %g tiles, want close to 0.3", far)
	}
	for i := 0; i < 30; i++ {
		a.Tick(5, 5, true, animDT)
	}
	p := a.Pose()
	if p.WX != 0 || p.WY != 0 || p.Bright != 1 || a.Lunging() {
		t.Errorf("half a second on the character has not come to rest: %+v", p)
	}
}

// Winding up draws the sprite back from its target and crouches it.
func TestAnim_WindupPullsBack(t *testing.T) {
	var a Anim
	a.Tick(5, 5, true, animDT)
	a.AimX, a.AimY = 1, 0
	a.Windup = 1
	p := a.Pose()
	if p.WX >= 0 || p.ScaleY >= 1 {
		t.Errorf("a full wind-up toward +x poses %+v, want it drawn back (WX<0) and crouched", p)
	}
}

// The finisher and the dash strike break a wind-up; an elite shrugs it off.
func TestMonsterStagger(t *testing.T) {
	m := &Monster{Role: "melee", AttackRate: 60, Behavior: nil}
	m.ensureAttack()
	if m.Stagger() {
		t.Error("staggered a monster that was not winding up")
	}
	m.AttackState.Phase, m.AttackState.Ticks = AttackWindup, 10
	if !m.Stagger() {
		t.Fatal("a winding-up monster was not staggered")
	}
	if m.AttackState.Phase != AttackRecover || m.AttackState.Ticks != 0 || m.WindupProgress() != 0 {
		t.Errorf("after a stagger the attack is %v at tick %d, want recovering from 0", m.AttackState.Phase, m.AttackState.Ticks)
	}
	elite := &Monster{Role: "elite", AttackRate: 60}
	elite.AttackState.Phase = AttackWindup
	if elite.Stagger() {
		t.Error("an elite was staggered")
	}
	echo := &Monster{Role: "melee", IsEcho: true}
	echo.AttackState.Phase = AttackWindup
	if echo.Stagger() {
		t.Error("an echo was staggered")
	}
}
