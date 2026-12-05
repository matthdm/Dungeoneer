package spells

import (
	"image/color"
	"math"

	"dungeoneer/levels"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// BlinkMaxDistance is the maximum blink range in tiles.
const BlinkMaxDistance = 4.0

// FindBlinkTarget walks from start toward the cursor direction, stepping
// through tiles and stopping at the last walkable position. The player
// can never blink into, through, or past walls.
func FindBlinkTarget(level *levels.Level, startX, startY, targetX, targetY float64) (float64, float64) {
	dx := targetX - startX
	dy := targetY - startY
	dist := math.Hypot(dx, dy)
	if dist == 0 {
		return startX, startY
	}

	// Normalize direction.
	dx /= dist
	dy /= dist

	// Clamp to max blink distance.
	if dist > BlinkMaxDistance {
		dist = BlinkMaxDistance
	}

	// Walk the path in small steps, checking walkability.
	stepSize := 0.25
	steps := int(math.Ceil(dist / stepSize))
	lastX, lastY := startX, startY
	lastTX, lastTY := int(math.Floor(startX)), int(math.Floor(startY))

	for i := 1; i <= steps; i++ {
		t := float64(i) * stepSize
		if t > dist {
			t = dist
		}
		x := startX + dx*t
		y := startY + dy*t
		tx := int(math.Floor(x))
		ty := int(math.Floor(y))
		if !level.IsWalkable(tx, ty) {
			break
		}
		// Stepping diagonally between two tiles passes the corner they share.
		// If either tile beside that corner is a wall, the way is a crack
		// between two walls, not a gap: stop here.
		if tx != lastTX && ty != lastTY && (!level.IsWalkable(tx, lastTY) || !level.IsWalkable(lastTX, ty)) {
			break
		}
		lastX = x
		lastY = y
		lastTX, lastTY = tx, ty
	}

	return lastX, lastY
}

// BlinkEffect is a purely visual spell: the caster folds out of the world at
// the start point, a thread of light crosses to the end point, and they
// unfold there.
type BlinkEffect struct {
	StartX, StartY float64
	EndX, EndY     float64
	age            float64
	Duration       float64
	Finished       bool
}

const (
	blinkMotes   = 9
	blinkSegs    = 10
	blinkRingMax = 0.9 // tiles: the rings at both ends
)

var (
	blinkViolet = color.NRGBA{R: 160, G: 120, B: 255, A: 255}
	blinkPale   = color.NRGBA{R: 215, G: 200, B: 255, A: 255}
)

func NewBlinkEffect(startX, startY, endX, endY float64) *BlinkEffect {
	return &BlinkEffect{
		StartX:   startX,
		StartY:   startY,
		EndX:     endX,
		EndY:     endY,
		Duration: 0.42,
	}
}

func (b *BlinkEffect) Update(level *levels.Level, dt float64) {
	b.age += dt
	if b.age >= b.Duration {
		b.Finished = true
	}
}

func (b *BlinkEffect) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if b.Finished {
		return
	}
	t := b.age / b.Duration
	left := 1 - t
	out := easeOut(t)
	// at projects a world point at body height.
	at := func(wx, wy float64) (float64, float64) {
		sx, sy := bodyIso(wx, wy, tileSize)
		return (sx-camX)*camScale + cx, (sy+camY)*camScale + cy
	}
	seed := b.StartX*3.7 + b.StartY*9.1 + b.EndX

	// Where they left: a ring closing on the spot, and the light going out.
	ring := blinkViolet
	ring.A = alpha8(0.8 * left)
	strokeGroundRing(screen, b.StartX, b.StartY, blinkRingMax*(1-out), tileSize, camX, camY, camScale, cx, cy, float32(2*camScale), ring)
	sx1, sy1 := at(b.StartX, b.StartY)
	DrawSoftDot(screen, sx1, sy1, (22-16*out)*camScale, blinkViolet, 0.8*left*left)

	// The crossing: a thread of light, brightest toward where they arrive,
	// with motes shaken off it that drift up and go out.
	sx2, sy2 := at(b.EndX, b.EndY)
	px, py := sx1, sy1
	for i := 1; i <= blinkSegs; i++ {
		k := float64(i) / blinkSegs
		qx, qy := sx1+(sx2-sx1)*k, sy1+(sy2-sy1)*k
		strokeGlow(screen, float32(px), float32(py), float32(qx), float32(qy), float32((0.8+2.2*k)*camScale), blinkViolet, left*left*(0.25+0.75*k))
		px, py = qx, qy
	}
	for i := 0; i < blinkMotes; i++ {
		k := hash01(i, seed)
		mx := sx1 + (sx2-sx1)*k + (hash01(i+20, seed)-0.5)*14*camScale
		my := sy1 + (sy2-sy1)*k + (hash01(i+40, seed)-0.5)*10*camScale - 16*out*camScale
		DrawSoftDot(screen, mx, my, (2+2.5*hash01(i+60, seed))*camScale, blinkPale, 0.9*left)
	}

	// Where they arrive: a flash on the floor, a ring thrown out, a column of
	// light that thins as it rises.
	fillGroundFan(screen, b.EndX, b.EndY, blinkRingMax*out, 0, 2*math.Pi, tileSize, camX, camY, camScale, cx, cy, blinkViolet, 0.5*left*left, 0)
	ring = blinkPale
	ring.A = alpha8(0.9 * left)
	strokeGroundRing(screen, b.EndX, b.EndY, blinkRingMax*out, tileSize, camX, camY, camScale, cx, cy, float32((2.5-1.5*t)*camScale), ring)
	gx, gy := screenCoordsFromWorldTile(b.EndX, b.EndY, tileSize, camX, camY, camScale, cx, cy)
	strokeGlow(screen, float32(gx), float32(gy), float32(gx), float32(gy-(30+40*out)*camScale), float32(5*left*camScale), blinkViolet, 0.8*left)
	DrawSoftDot(screen, sx2, sy2, (14+16*out)*camScale, blinkPale, left*left)
}

func (b *BlinkEffect) IsFinished() bool { return b.Finished }

// DashBurst is a purely visual spell: the kick of a dash. Dust is thrown back
// from the heel and streaks of air trail the way the dasher came from.
type DashBurst struct {
	X, Y       float64 // where the dash began (world ground point)
	DirX, DirY float64 // unit world direction of the dash
	age        float64
	Duration   float64
	Finished   bool
}

const dashStreaks = 6

var dashDust = color.NRGBA{R: 200, G: 215, B: 235, A: 255}

func NewDashBurst(x, y, dirX, dirY float64) *DashBurst {
	if d := math.Hypot(dirX, dirY); d > 0 {
		dirX, dirY = dirX/d, dirY/d
	}
	return &DashBurst{X: x, Y: y, DirX: dirX, DirY: dirY, Duration: 0.3}
}

func (d *DashBurst) Update(level *levels.Level, dt float64) {
	d.age += dt
	if d.age >= d.Duration {
		d.Finished = true
	}
}

func (d *DashBurst) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if d.Finished {
		return
	}
	t := d.age / d.Duration
	left := 1 - t
	out := easeOut(t)

	// Dust: a ring kicked back from the heel, low on the floor.
	ring := dashDust
	ring.A = alpha8(0.55 * left)
	bx, by := d.X-d.DirX*0.35*out, d.Y-d.DirY*0.35*out
	strokeGroundRing(screen, bx, by, 0.25+0.45*out, tileSize, camX, camY, camScale, cx, cy, float32(2*camScale), ring)
	fillGroundFan(screen, bx, by, 0.25+0.45*out, 0, 2*math.Pi, tileSize, camX, camY, camScale, cx, cy, dashDust, 0.25*left, 0)

	// Streaks of air along the dash, at body height, each its own length.
	seed := d.X*5.1 + d.Y*2.3
	for i := 0; i < dashStreaks; i++ {
		side := (hash01(i, seed) - 0.5) * 0.8
		start := -0.2 + 1.6*out*hash01(i+10, seed)
		length := (0.5 + 0.9*hash01(i+20, seed)) * left
		wx := d.X + d.DirX*start - d.DirY*side
		wy := d.Y + d.DirY*start + d.DirX*side
		x1, y1 := bodyIso(wx, wy, tileSize)
		x2, y2 := bodyIso(wx+d.DirX*length, wy+d.DirY*length, tileSize)
		lift := (hash01(i+30, seed) - 0.5) * 18
		col := dashDust
		col.A = alpha8(0.6 * left)
		vector.StrokeLine(screen,
			float32((x1-camX)*camScale+cx), float32((y1+lift+camY)*camScale+cy),
			float32((x2-camX)*camScale+cx), float32((y2+lift+camY)*camScale+cy),
			float32(1.3*camScale), col, true)
	}
}

func (d *DashBurst) IsFinished() bool { return d.Finished }
