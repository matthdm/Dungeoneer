package spells

import (
	"dungeoneer/constants"
	"dungeoneer/coords"
	"dungeoneer/images"
	"dungeoneer/levels"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// FireballSprites holds animations for all 8 directions.
// Indexed by [direction][frame]
var FireballSprites [][]*ebiten.Image

func LoadFireballSprites() ([][]*ebiten.Image, error) {
	sheet, err := images.LoadEmbeddedImage(images.Fireball_0_png)
	if err != nil {
		return nil, err
	}
	const dirs = 8
	const framesPerDir = 8
	const size = 64
	sprites := make([][]*ebiten.Image, dirs)
	spriteAt := func(x, y int) *ebiten.Image {
		rect := image.Rect(x*size, y*size, (x+1)*size, (y+1)*size)
		return sheet.SubImage(rect).(*ebiten.Image)
	}
	for d := 0; d < dirs; d++ {
		sprites[d] = make([]*ebiten.Image, framesPerDir)
		for f := 0; f < framesPerDir; f++ {
			sprites[d][f] = spriteAt(f, d)
		}
	}
	return sprites, nil
}

// Fireball projectile
type Fireball struct {
	Info       SpellInfo
	X, Y       float64
	DirX, DirY float64
	Speed      float64

	Angle float64

	// Radius defines the hitbox for proximity checks
	Radius float64

	dirIndex   int
	frame      int
	tick       int
	Impact      bool
	impactTick  int
	ImpactImg   *ebiten.Image
	Finished    bool
	MonsterCast bool // true if cast by a monster (hits player, not monsters)
	VisualOnly  bool // true when damage is owned by the combat engine; the projectile only animates

	// Homing: the fireball steers to DestX/DestY, ignores walls and other
	// bodies, and lands exactly there (see Homer).
	Homing       bool
	DestX, DestY float64
	flown        float64 // tiles travelled while homing, for the arc

	// BurstRadius is how far the burst reaches on the floor, in tiles. The
	// game layer sets it to the spell level's blast area.
	BurstRadius float64

	// Drawing state. None of it affects where the fireball is or what it hits.
	age       float64
	seed      float64 // scatters this fireball's embers and sparks
	trail     [fireballTrailLen]trailPoint
	trailN    int
	trailHead int
	hitWall   bool // it burst inside a wall tile: no ring or scorch on the floor
	marked    bool // the ground mark has been handed out
}

// trailPoint is where the fireball was a moment ago, and how high its arc
// had lifted it there.
type trailPoint struct{ x, y, lift float64 }

const (
	fireballTrailLen    = 10
	fireballImpactTicks = 22 // updates the burst lasts
	fireballEmbers      = 5
	fireballSparks      = 10
)

var (
	fireRed    = color.NRGBA{R: 255, G: 70, B: 20, A: 255}
	fireOrange = color.NRGBA{R: 255, G: 150, B: 50, A: 255}
	fireYellow = color.NRGBA{R: 255, G: 215, B: 130, A: 255}
	fireWhite  = color.NRGBA{R: 255, G: 240, B: 205, A: 255}
)

// TakeGroundMark hands out the scorch under the burst, once, when the
// fireball lands on open floor.
func (f *Fireball) TakeGroundMark() (x, y, radius float64, ok bool) {
	if f.marked || !f.Impact || f.hitWall {
		return 0, 0, 0, false
	}
	f.marked = true
	return f.X, f.Y, 0.3 * f.BurstRadius, true
}

// fireballArcPx is how high a homing fireball rises above its straight line
// at the top of its arc, in unscaled pixels; a short throw rises less.
const (
	fireballArcPx        = 14.0
	fireballArcPxPerTile = 3.0
)

// ArcLift is how far above its body-height line the fireball is drawn, in
// unscaled pixels. Only a homing fireball arcs: it is certain to land on its
// target, so drawing it off its line misleads nobody. Anything that can miss
// or be dodged flies flat, so that it is drawn exactly where it is.
func (f *Fireball) ArcLift() float64 {
	if !f.Homing || f.Impact {
		return 0
	}
	total := f.flown + math.Hypot(f.DestX-f.X, f.DestY-f.Y)
	if total <= 0 {
		return 0
	}
	return math.Sin(math.Pi*f.flown/total) * math.Min(fireballArcPx, total*fireballArcPxPerTile)
}

// AppendGlows lights the floor under the fireball as it flies, and flares
// when it bursts.
func (f *Fireball) AppendGlows(dst []Glow) []Glow {
	if f.Finished {
		return dst
	}
	g := Glow{X: f.X, Y: f.Y, Radius: 3.5, R: 1.0, G: 0.55, B: 0.2, Strength: 0.7}
	if f.Impact {
		g.Radius = 4.5
		g.Strength = float32(1.2 * (1 - float64(f.impactTick)/fireballImpactTicks))
	}
	return append(dst, g)
}

// Homer is a projectile that always lands on its destination. The game layer
// moves the destination with the target while the target lives, and applies
// the hit when Landed reports true.
type Homer interface {
	Update(level *levels.Level, dt float64)
	IsHoming() bool
	SetDest(x, y float64)
	Landed() bool
}

// homeStep moves (x, y) up to step tiles toward (destX, destY). It returns
// the new position, the unit direction travelled, and whether it arrived.
func homeStep(x, y, destX, destY, step float64) (nx, ny, dirX, dirY float64, arrived bool) {
	dx, dy := destX-x, destY-y
	dist := math.Hypot(dx, dy)
	if dist <= step || dist == 0 {
		return destX, destY, 0, 0, true
	}
	dirX, dirY = dx/dist, dy/dist
	return x + dirX*step, y + dirY*step, dirX, dirY, false
}

// HomeOn makes the fireball home on a world point.
func (f *Fireball) HomeOn(x, y float64) {
	f.Homing = true
	f.DestX, f.DestY = x, y
}

func (f *Fireball) IsHoming() bool       { return f.Homing }
func (f *Fireball) SetDest(x, y float64) { f.DestX, f.DestY = x, y }
func (f *Fireball) Landed() bool         { return f.Impact }

func NewFireball(info SpellInfo, startX, startY, targetX, targetY float64, sprites [][]*ebiten.Image, impact *ebiten.Image) *Fireball {
	dx := targetX - startX
	dy := targetY - startY
	dist := math.Hypot(dx, dy)
	if dist == 0 {
		dist = 1
	}
	dx /= dist
	dy /= dist
	// Compute angle in world space (0 rad = east, counter-clockwise)
	// Use negative Y because screen Y increases downward
	angle := math.Atan2(-dy, dx)
	fb := &Fireball{
		Info:      info,
		X:         startX,
		Y:         startY,
		DirX:      dx,
		DirY:      dy,
		Speed:     15,
		Angle:     angle,
		ImpactImg: impact,
		Radius:    constants.FireballHitRadius,

		BurstRadius: 1.5,
		seed:        rand.Float64() * 100,
	}
	fb.dirIndex = angleToDir(angle)
	FireballSprites = sprites
	return fb
}

func angleToDir(a float64) int {
	if a < 0 {
		a += 2 * math.Pi
	}
	seg := math.Pi / 4 // 45 degrees per segment
	idx := int(math.Round(a/seg)) % 8
	mapping := []int{5, 4, 3, 2, 1, 0, 7, 6}
	return mapping[idx]
}

func (f *Fireball) Update(level *levels.Level, dt float64) {
	if f.Finished {
		return
	}
	f.age += dt
	if f.Impact {
		f.impactTick++
		if f.impactTick >= fireballImpactTicks {
			f.Finished = true
		}
		return
	}
	f.trail[f.trailHead] = trailPoint{f.X, f.Y, f.ArcLift()}
	f.trailHead = (f.trailHead + 1) % fireballTrailLen
	f.trailN = min(f.trailN+1, fireballTrailLen)

	step := f.Speed * dt
	if f.Homing {
		nx, ny, dirX, dirY, arrived := homeStep(f.X, f.Y, f.DestX, f.DestY, step)
		f.X, f.Y = nx, ny
		if arrived {
			f.Impact = true
			return
		}
		f.flown += step
		f.DirX, f.DirY = dirX, dirY
		f.Angle = math.Atan2(-dirY, dirX)
		f.dirIndex = angleToDir(f.Angle)
	} else {
		f.X += f.DirX * step
		f.Y += f.DirY * step
	}

	f.tick++
	if f.tick > 3 {
		f.tick = 0
		f.frame = (f.frame + 1) % len(FireballSprites[f.dirIndex])
	}
	if f.Homing {
		return
	}

	tx := int(math.Floor(f.X))
	ty := int(math.Floor(f.Y))
	if !level.IsWalkable(tx, ty) {
		f.Impact = true
		f.hitWall = true
		c := coords.TileCenter(tx, ty)
		f.X, f.Y = c.X, c.Y
	}
}

func (f *Fireball) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if f.Finished {
		return
	}
	if f.Impact {
		f.drawBurst(screen, tileSize, camX, camY, camScale, cx, cy)
		return
	}
	// f.X/f.Y is a world ground point; the fireball flies at body height.
	// at projects a world point at body height, lifted by the arc.
	at := func(wx, wy, lift float64) (float64, float64) {
		sx, sy := bodyIso(wx, wy, tileSize)
		return (sx-camX)*camScale + cx, (sy-lift+camY)*camScale + cy
	}
	lift := f.ArcLift()

	// Tail: where the fireball has just been, cooling from orange to red.
	for i := 0; i < f.trailN; i++ {
		p := f.trail[(f.trailHead-f.trailN+i+2*fireballTrailLen)%fireballTrailLen]
		k := float64(i+1) / float64(f.trailN) // 1 is the newest
		tx, ty := at(p.x, p.y, p.lift)
		DrawSoftDot(screen, tx, ty, (4+9*k)*camScale, lerpColor(fireRed, fireOrange, k), 0.55*k)
	}

	// Embers shed behind it, drifting up as they die.
	for i := 0; i < fireballEmbers; i++ {
		ph := f.age*1.8 + hash01(i, f.seed)
		ph -= math.Floor(ph)
		back := 0.15 + 0.9*ph
		side := (hash01(i+7, f.seed) - 0.5) * 0.5
		ex, ey := at(f.X-f.DirX*back-f.DirY*side, f.Y-f.DirY*back+f.DirX*side, lift+10*ph)
		DrawSoftDot(screen, ex, ey, (3.2-2*ph)*camScale, fireYellow, 0.9*(1-ph))
	}

	hx, hy := at(f.X, f.Y, lift)
	DrawSoftDot(screen, hx, hy, (20+3*math.Sin(f.age*40))*camScale, fireOrange, 0.55)

	if img := FireballSprites[f.dirIndex][f.frame]; img != nil {
		op := &ebiten.DrawImageOptions{}
		// The sprite frame is centred on the point: a blit puts an image's
		// top-left corner, not its middle, where it is told to.
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
		op.GeoM.Scale(camScale, camScale)
		op.GeoM.Translate(hx, hy)
		screen.DrawImage(img, op)
	}
	DrawSoftDot(screen, hx, hy, 7*camScale, fireWhite, 0.8)
}

// drawBurst draws the fireball going off: a flash, a ring of fire running out
// over the floor, the burst itself and a spray of sparks.
func (f *Fireball) drawBurst(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	t := float64(f.impactTick) / fireballImpactTicks
	out := easeOut(t)
	fadeOut := (1 - t) * (1 - t)

	// On the floor: the reach of the blast.
	if !f.hitWall {
		r := f.BurstRadius * out
		fillGroundFan(screen, f.X, f.Y, r, 0, 2*math.Pi, tileSize, camX, camY, camScale, cx, cy, fireOrange, 0.45*fadeOut, 0)
		ring := fireOrange
		ring.A = alpha8(0.9 * (1 - t))
		strokeGroundRing(screen, f.X, f.Y, r, tileSize, camX, camY, camScale, cx, cy, float32((3.5-2.5*t)*camScale), ring)
		ring = fireYellow
		ring.A = alpha8(0.6 * (1 - t))
		strokeGroundRing(screen, f.X, f.Y, r*0.6, tileSize, camX, camY, camScale, cx, cy, float32(1.5*camScale), ring)
	}

	sx, sy := bodyIso(f.X, f.Y, tileSize)
	sx = (sx-camX)*camScale + cx
	sy = (sy+camY)*camScale + cy
	DrawSoftDot(screen, sx, sy, (28+34*out)*camScale, fireOrange, 0.9*fadeOut)

	if f.ImpactImg != nil {
		op := &ebiten.DrawImageOptions{}
		w, h := f.ImpactImg.Bounds().Dx(), f.ImpactImg.Bounds().Dy()
		k := (0.8 + 0.5*out) * camScale
		op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(sx, sy)
		op.ColorScale.ScaleAlpha(float32(clamp01(2 - 2*t))) // holds, then fades over its second half
		screen.DrawImage(f.ImpactImg, op)
	}
	DrawSoftDot(screen, sx, sy, (10+8*out)*camScale, fireWhite, fadeOut)

	// Sparks thrown out, falling as they go.
	for i := 0; i < fireballSparks; i++ {
		a := 2 * math.Pi * hash01(i, f.seed)
		d := (8 + 34*hash01(i+31, f.seed)) * out * camScale
		l := 7 * (1 - t) * camScale
		drop := 16 * t * t * camScale
		ca, sa := math.Cos(a), math.Sin(a)*0.6
		col := fireYellow
		col.A = alpha8(1 - t)
		vector.StrokeLine(screen, float32(sx+ca*d), float32(sy+sa*d+drop), float32(sx+ca*(d+l)), float32(sy+sa*(d+l)+drop), float32(1.5*camScale), col, true)
	}
}

// DebugDraw visualizes the angle and animation row
func (f *Fireball) DebugDraw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	sx, sy := bodyIso(f.X, f.Y, tileSize)
	sx = (sx-camX)*camScale + cx
	sy = (sy+camY)*camScale + cy
	msg := fmt.Sprintf("%.1f° row %d", f.Angle*180/math.Pi, f.dirIndex)
	ebitenutil.DebugPrintAt(screen, msg, int(sx), int(sy)-10)
}

func (f *Fireball) IsFinished() bool { return f.Finished }
