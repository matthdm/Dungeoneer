package spells

import (
	"dungeoneer/levels"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Branch is one limb of the canopy's tree. The tree stands upright on a
// ground point, so a branch is not in world space: U runs across the screen
// and V is height above the floor, both in units of canopyUnit tiles.
type Branch struct {
	U1, V1 float64
	U2, V2 float64
	Age    float64 // seconds since it sprouted
	Depth  int
	Leaf   bool // a limb of the last generation: it carries a leaf at its tip
}

const (
	canopyMaxDepth    = 7    // generations drawn, whatever depth is asked for (255 limbs)
	canopyGrowEvery   = 0.55 // seconds between generations
	canopyBranchGrow  = 0.5  // seconds a limb takes to reach its length
	canopyTrunk       = 1.15 // trunk length, in units
	canopyLengthDecay = 0.76
	canopySpread      = 0.5 // radians between a limb and its parent
	canopyUnit        = 0.5 // one unit, as a share of the tile size in pixels
	canopyRoots       = 6
	canopyRootSegs    = 6
	canopyMotes       = 14
)

var (
	canopyBark  = color.NRGBA{R: 50, G: 150, B: 95, A: 255}
	canopyGreen = color.NRGBA{R: 110, G: 255, B: 140, A: 255}
	canopyPale  = color.NRGBA{R: 200, G: 255, B: 210, A: 255}
	canopyGold  = color.NRGBA{R: 255, G: 225, B: 130, A: 255}
)

// FractalCanopyVisual is the tree: a trunk that forks, generation by
// generation, into a crown.
type FractalCanopyVisual struct {
	Branches []Branch
	MaxDepth int
	lastGrow float64
	depth    int
	seed     float64
}

// NewFractalCanopyVisual plants a tree on the world ground point (x, y).
// maxDepth is the number of generations, capped at canopyMaxDepth.
func NewFractalCanopyVisual(x, y float64, maxDepth int) *FractalCanopyVisual {
	maxDepth = max(1, min(maxDepth, canopyMaxDepth))
	fv := &FractalCanopyVisual{
		Branches: make([]Branch, 1, 1<<(maxDepth+1)),
		MaxDepth: maxDepth,
		seed:     x*3.1 + y*7.7,
	}
	fv.Branches[0] = Branch{V2: canopyTrunk}
	return fv
}

func (fv *FractalCanopyVisual) Update(dt float64) {
	fv.lastGrow += dt
	for i := range fv.Branches {
		fv.Branches[i].Age += dt
	}
	if fv.depth >= fv.MaxDepth {
		return
	}
	if fv.lastGrow >= canopyGrowEvery {
		fv.lastGrow = 0
		fv.depth++
		fv.Grow()
	}
}

// Grow forks every limb of the newest generation in two. No two forks are
// quite alike: each child's angle and length is nudged by a steady amount.
func (fv *FractalCanopyVisual) Grow() {
	n := len(fv.Branches)
	for i := 0; i < n; i++ {
		p := fv.Branches[i]
		if p.Depth != fv.depth-1 {
			continue
		}
		base := math.Atan2(p.V2-p.V1, p.U2-p.U1)
		for side := 0; side < 2; side++ {
			k := len(fv.Branches)
			angle := canopySpread * (0.75 + 0.5*hash01(k, fv.seed))
			if side == 1 {
				angle = -angle
			}
			length := canopyTrunk * math.Pow(canopyLengthDecay, float64(fv.depth)) * (0.85 + 0.3*hash01(k+500, fv.seed))
			fv.Branches = append(fv.Branches, Branch{
				U1: p.U2, V1: p.V2,
				U2:    p.U2 + math.Cos(base+angle)*length,
				V2:    p.V2 + math.Sin(base+angle)*length,
				Depth: fv.depth,
				Leaf:  fv.depth == fv.MaxDepth,
			})
		}
	}
}

func lerpColor(a, b color.NRGBA, t float64) color.NRGBA {
	if t > 1 {
		t = 1
	}
	return color.NRGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: uint8(float64(a.A)*(1-t) + float64(b.A)*t),
	}
}

// FractalCanopy is a healing-over-time spell: a tree grows on the spot and
// its ground widens. The caster is healed while standing within Radius of it.
type FractalCanopy struct {
	Age         float64
	MaxGrowTime float64
	MaxDuration float64
	MaxRadius   float64

	HealingMin float64
	HealingMax float64

	X, Y   float64
	Radius float64

	Visual *FractalCanopyVisual

	Finished bool

	HealingTickTimer float64
}

func (fc *FractalCanopy) Update(level *levels.Level, dt float64) {
	if fc.Finished {
		return
	}

	fc.Age += dt

	if fc.Visual != nil {
		fc.Visual.Update(dt)
	}

	if fc.Age < fc.MaxGrowTime {
		growFrac := fc.Age / fc.MaxGrowTime
		fc.Radius = fc.MaxRadius * growFrac
	} else {
		fc.Radius = fc.MaxRadius
	}

	if fc.Age >= fc.MaxGrowTime+fc.MaxDuration {
		fc.Finished = true
	}
}

// presence is how much of the canopy is there: 1 through its life, falling to
// 0 over its last second.
func (fc *FractalCanopy) presence() float64 {
	return clamp01(fc.MaxGrowTime + fc.MaxDuration - fc.Age)
}

// Draw renders the healing ground, then the tree standing on it.
func (fc *FractalCanopy) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if fc.Finished {
		return
	}
	here := fc.presence()
	fc.drawGround(screen, tileSize, camX, camY, camScale, cx, cy, here)
	if fc.Visual != nil {
		fc.drawTree(screen, tileSize, camX, camY, camScale, cx, cy, here)
	}
}

// drawGround draws the circle that heals: fc.Radius around the centre, the
// same circle the healing is tested against.
func (fc *FractalCanopy) drawGround(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy, here float64) {
	if fc.Radius <= 0 {
		return
	}
	breath := 0.8 + 0.2*math.Sin(fc.Age*2.2)
	fillGroundFan(screen, fc.X, fc.Y, fc.Radius, 0, 2*math.Pi, tileSize, camX, camY, camScale, cx, cy, canopyGreen, 0.34*here*breath, 0.16*here)

	// Roots creep out along the floor with the ground, wandering as they go.
	seed := fc.X*3.1 + fc.Y*7.7
	for r := 0; r < canopyRoots; r++ {
		a := 2*math.Pi*float64(r)/canopyRoots + (hash01(r, seed)-0.5)*0.6
		px, py := screenCoordsFromWorldTile(fc.X, fc.Y, tileSize, camX, camY, camScale, cx, cy)
		for k := 1; k <= canopyRootSegs; k++ {
			t := float64(k) / canopyRootSegs
			a += (hash01(r*16+k, seed) - 0.5) * 0.7
			d := fc.Radius * 0.92 * t
			qx, qy := screenCoordsFromWorldTile(fc.X+math.Cos(a)*d, fc.Y+math.Sin(a)*d, tileSize, camX, camY, camScale, cx, cy)
			col := lerpColor(canopyBark, canopyGreen, t)
			col.A = alpha8(0.75 * here * (1 - 0.6*t))
			vector.StrokeLine(screen, float32(px), float32(py), float32(qx), float32(qy), float32((2.6-1.8*t)*camScale), col, true)
			px, py = qx, qy
		}
	}

	// The edge of the healing ground, and a ripple running out to it.
	ring := canopyGreen
	ring.A = alpha8(0.65 * here * breath)
	strokeGroundRing(screen, fc.X, fc.Y, fc.Radius, tileSize, camX, camY, camScale, cx, cy, float32(2*camScale), ring)
	ripple := fc.Age / 1.6
	ripple -= math.Floor(ripple)
	ring = canopyPale
	ring.A = alpha8(0.4 * here * (1 - ripple))
	strokeGroundRing(screen, fc.X, fc.Y, fc.Radius*ripple, tileSize, camX, camY, camScale, cx, cy, float32(1.2*camScale), ring)

	// Motes of light lift off the ground and fade.
	for i := 0; i < canopyMotes; i++ {
		ph := fc.Age*0.45 + hash01(i, seed)
		lap := math.Floor(ph)
		ph -= lap
		a := 2 * math.Pi * hash01(i+40, seed+lap)
		d := fc.Radius * math.Sqrt(hash01(i+80, seed+lap))
		sx, sy := screenCoordsFromWorldTile(fc.X+math.Cos(a)*d, fc.Y+math.Sin(a)*d, tileSize, camX, camY, camScale, cx, cy)
		sy -= 38 * ph * camScale
		col := canopyGreen
		if i%3 == 0 {
			col = canopyGold
		}
		DrawSoftDot(screen, sx, sy, (2.5+2*math.Sin(math.Pi*ph))*camScale, col, 0.9*here*math.Sin(math.Pi*ph))
	}
}

// drawTree draws the tree standing on the centre of the ground.
func (fc *FractalCanopy) drawTree(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy, here float64) {
	fv := fc.Visual
	bx, by := screenCoordsFromWorldTile(fc.X, fc.Y, tileSize, camX, camY, camScale, cx, cy)
	unit := canopyUnit * float64(tileSize) * camScale
	// at places a point of the tree on screen. The crown sways: the higher a
	// point, the further it leans.
	at := func(u, v float64) (float32, float32) {
		u += 0.035 * v * v * math.Sin(fc.Age*1.3+v*0.7)
		return float32(bx + u*unit), float32(by - v*unit)
	}

	DrawSoftDot(screen, bx, by-canopyTrunk*unit*2.4, 3.2*unit, canopyGreen, 0.22*here*clamp01(fc.Age/2))

	for i := range fv.Branches {
		b := &fv.Branches[i]
		grown := easeOut(b.Age / canopyBranchGrow)
		x1, y1 := at(b.U1, b.V1)
		x2, y2 := at(b.U1+(b.U2-b.U1)*grown, b.V1+(b.V2-b.V1)*grown)
		rise := float64(b.Depth) / float64(fv.MaxDepth)
		col := lerpColor(canopyBark, canopyGreen, rise)
		width := float32((0.9 + 0.6*float64(fv.MaxDepth-b.Depth)) * camScale)
		if b.Depth <= 2 {
			strokeGlow(screen, x1, y1, x2, y2, width, col, 0.9*here)
		} else {
			col.A = alpha8(0.9 * here)
			vector.StrokeLine(screen, x1, y1, x2, y2, width, col, true)
		}
		if b.Leaf && grown > 0.5 {
			leaf := canopyPale
			if i%5 == 0 {
				leaf = canopyGold
			}
			twinkle := 0.6 + 0.4*math.Sin(fc.Age*3+float64(i)*1.7)
			DrawSoftDot(screen, float64(x2), float64(y2), 4.5*camScale, leaf, 0.75*here*twinkle*(grown-0.5)*2)
		}
	}
}

// IsFinished returns true when the spell duration has ended.
func (fc *FractalCanopy) IsFinished() bool { return fc.Finished }
