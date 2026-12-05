package entities

import "math"

// Anim is the drawing-only motion of a character whose sprite is a single
// still image: it walks with a hop and a rock, breathes when it stands, turns
// round instead of flipping, draws back before it strikes, lunges, recoils
// when struck and flashes. None of it moves the character in the world or
// changes what it can hit: Pose is applied to the sprite when it is drawn and
// to nothing else.
//
// The game calls Tick once an update, and Lunge, Recoil, Hit and Casting when
// those things happen.
type Anim struct {
	started      bool
	lastX, lastY float64

	T      float64 // seconds alive, offset so that no two characters breathe in step
	Walk   float64 // 0 standing .. 1 walking, eased
	Stride float64 // radians; one full turn is two steps
	Travel float64 // -1..1: how far the walk heads to screen-left or screen-right
	Facing float64 // -1 the sprite as drawn (facing left) .. 1 mirrored; eased through 0 on a turn

	// AimX, AimY is the unit world direction to whatever the character is
	// attacking. The wind-up pulls back along it.
	AimX, AimY float64
	Windup     float64 // 0..1, how far through an attack's wind-up it is

	lungeT, lungeDur       float64
	lungeX, lungeY, lungeR float64 // unit world direction and reach in tiles
	recoilT                float64
	recoilX, recoilY       float64
	flash                  float64
	cast                   float64

	// Edge detectors the game keeps here, so that it need not keep a second
	// structure per character.
	PrevFlashTicks int
	PrevWindup     float64
	PrevHP         int
}

const (
	animWalkEase      = 12.0 // per second: how fast Walk follows starting and stopping
	animTurnRate      = 13.0 // per second: a full turn takes about 0.15 s
	animStridePerTile = 2 * math.Pi
	animHopPx         = 3.0
	animRock          = 0.07 // radians of side-to-side rock at a full walk
	animLean          = 0.10 // skew toward the direction of travel
	animBreath        = 0.02 // share of height gained on an in-breath
	animRecoilSec     = 0.22
	animRecoilTiles   = 0.22
	animFlashSec      = 0.14
	animCastSec       = 0.30
	animPullback      = 0.14 // tiles drawn back at the end of a wind-up
	animLungeOut      = 0.35 // share of a lunge spent going out; the rest comes back
)

// Pose is how the sprite is drawn this frame, relative to standing still.
type Pose struct {
	WX, WY         float64 // offset on the floor, in tiles (world axes)
	Lift           float64 // pixels above the floor
	ScaleX, ScaleY float64 // about the feet
	Flip           float64 // horizontal scale from facing: -1 mirrored .. 1 as drawn
	Lean           float64 // skew, radians; positive leans the head to screen-right
	Rock           float64 // rotation about the feet, radians
	Bright         float64 // colour multiplier, 1 = unchanged
}

// Tick advances the animation. x, y is the character's world position and
// leftFacing the way its sprite should face.
func (a *Anim) Tick(x, y float64, leftFacing bool, dt float64) {
	want := 1.0
	if leftFacing {
		want = -1
	}
	if !a.started {
		a.started = true
		a.lastX, a.lastY = x, y
		a.Facing = want
		// A steady offset from where it started, so a room of monsters does
		// not breathe as one.
		a.T = math.Mod(math.Abs(x*7.31+y*3.17), 10)
	}
	a.T += dt

	dx, dy := x-a.lastX, y-a.lastY
	a.lastX, a.lastY = x, y
	dist := math.Hypot(dx, dy)
	walking := 0.0
	// A jump of more than a tile in one update is a teleport, not a walk.
	if dist > 1e-4 && dist < 1 {
		walking = 1
		a.Stride += dist * animStridePerTile
		// Screen-right is world +x and -y.
		side := (dx - dy) / (dist * math.Sqrt2)
		a.Travel += (side - a.Travel) * math.Min(1, animWalkEase*dt)
	}
	a.Walk += (walking - a.Walk) * math.Min(1, animWalkEase*dt)
	if a.Walk < 0.01 && walking == 0 {
		a.Walk = 0
		a.Stride = 0
	}

	step := animTurnRate * dt
	if a.Facing < want {
		a.Facing = math.Min(want, a.Facing+step)
	} else {
		a.Facing = math.Max(want, a.Facing-step)
	}

	if a.lungeDur > 0 {
		if a.lungeT += dt; a.lungeT >= a.lungeDur {
			a.lungeDur = 0
		}
	}
	a.recoilT = math.Max(0, a.recoilT-dt)
	a.flash = math.Max(0, a.flash-dt/animFlashSec)
	a.cast = math.Max(0, a.cast-dt/animCastSec)
}

// Lunge throws the sprite reach tiles along the world direction (dx, dy) and
// brings it back, over seconds.
func (a *Anim) Lunge(dx, dy, reach, seconds float64) {
	d := math.Hypot(dx, dy)
	if d == 0 || seconds <= 0 {
		return
	}
	a.lungeX, a.lungeY, a.lungeR = dx/d, dy/d, reach
	a.lungeT, a.lungeDur = 0, seconds
}

// Recoil knocks the sprite back along the world direction (dx, dy).
func (a *Anim) Recoil(dx, dy float64) {
	d := math.Hypot(dx, dy)
	if d == 0 {
		return
	}
	a.recoilX, a.recoilY = dx/d, dy/d
	a.recoilT = animRecoilSec
}

// Hit flashes the sprite.
func (a *Anim) Hit() { a.flash = 1 }

// Casting makes the sprite rise and brighten for a moment.
func (a *Anim) Casting() { a.cast = 1 }

// Lunging reports whether a lunge is under way.
func (a *Anim) Lunging() bool { return a.lungeDur > 0 }

// lungeCurve is how far out a lunge is, 0..1, at the share k of its time:
// out fast, back slower.
func lungeCurve(k float64) float64 {
	if k <= 0 || k >= 1 {
		return 0
	}
	if k < animLungeOut {
		u := 1 - k/animLungeOut
		return 1 - u*u*u
	}
	u := (k - animLungeOut) / (1 - animLungeOut)
	return (1 - u) * (1 - u)
}

// Pose returns how to draw the sprite now.
func (a *Anim) Pose() Pose {
	p := Pose{ScaleX: 1, ScaleY: 1, Flip: -a.Facing, Bright: 1}

	// Standing: breathe.
	still := 1 - a.Walk
	breath := math.Sin(a.T * 2.3)
	p.ScaleY += animBreath * breath * still
	p.ScaleX -= animBreath * 0.6 * breath * still

	// Walking: a hop for each step, squashing as the foot lands, rocking
	// from foot to foot and leaning into the way it is going.
	if a.Walk > 0 {
		hop := math.Abs(math.Sin(a.Stride))
		p.Lift += animHopPx * hop * a.Walk
		p.ScaleY += 0.07 * (hop - 0.55) * a.Walk
		p.ScaleX -= 0.05 * (hop - 0.55) * a.Walk
		p.Rock += animRock * math.Sin(a.Stride) * a.Walk
		p.Lean += animLean * a.Travel * a.Walk
	}

	// Winding up: crouch and draw back from the target, trembling near the end.
	if w := a.Windup; w > 0 {
		p.WX -= a.AimX * animPullback * w
		p.WY -= a.AimY * animPullback * w
		p.ScaleY -= 0.10 * w
		p.ScaleX += 0.08 * w
		p.Lean -= 0.12 * w * screenSide(a.AimX, a.AimY)
		if w > 0.65 {
			p.Rock += 0.03 * math.Sin(a.T*70)
		}
	}

	// Lunging: out along the line of attack, stretched and leaning into it.
	if a.lungeDur > 0 {
		k := lungeCurve(a.lungeT / a.lungeDur)
		p.WX += a.lungeX * a.lungeR * k
		p.WY += a.lungeY * a.lungeR * k
		p.ScaleX += 0.08 * k
		p.ScaleY -= 0.05 * k
		p.Lean += 0.22 * k * screenSide(a.lungeX, a.lungeY)
		p.Lift += 2 * k
	}

	// Struck: thrown back and squeezed, settling.
	if a.recoilT > 0 {
		k := a.recoilT / animRecoilSec
		k *= k
		p.WX += a.recoilX * animRecoilTiles * k
		p.WY += a.recoilY * animRecoilTiles * k
		p.ScaleX -= 0.12 * k
		p.ScaleY += 0.08 * k
		p.Lean += 0.25 * k * screenSide(a.recoilX, a.recoilY)
	}

	if a.cast > 0 {
		k := math.Sin(math.Pi * a.cast)
		p.ScaleY += 0.09 * k
		p.ScaleX -= 0.05 * k
		p.Lift += 2 * k
		p.Bright += 0.35 * a.cast
	}
	p.Bright += 1.5 * a.flash
	return p
}

// screenSide is how far a world direction points to screen-right (-1..1).
func screenSide(dx, dy float64) float64 {
	return (dx - dy) / math.Sqrt2
}
