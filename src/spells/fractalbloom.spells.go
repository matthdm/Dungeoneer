package spells

import (
	"image/color"
	"math"
	"math/rand"

	"dungeoneer/levels"

	"github.com/hajimehoshi/ebiten/v2"
)

// FractalNode is a single explosion node within a FractalBloom
// spell. Each node is added to ActiveSpells and handles its own
// lifetime and damage application.
type FractalNode struct {
	Info          SpellInfo
	X, Y          float64
	Radius        int
	Damage        int
	ImpactImg     *ebiten.Image
	Duration      float64
	age           float64
	DamageApplied bool
	Finished      bool
	SpawnTime     float64 // relative time until this node spawns

	// The node this one grew from; a tendril is drawn between them.
	ParentX, ParentY float64
	HasParent        bool
	marked           bool // the ground mark has been handed out
}

var bloomColor = color.NRGBA{R: 110, G: 255, B: 140, A: 255}

// size is how big the node is drawn, in tiles: the root is the largest and
// each generation is smaller.
func (fn *FractalNode) size() float64 {
	return 0.55 + 0.22*float64(max(fn.Radius, 0))
}

// AppendGlows lights the floor green while the node blooms.
func (fn *FractalNode) AppendGlows(dst []Glow) []Glow {
	if fn.Finished {
		return dst
	}
	life := fn.age / fn.Duration
	return append(dst, Glow{X: fn.X, Y: fn.Y, Radius: 2.5 + fn.size(), R: 0.3, G: 1.0, B: 0.45, Strength: float32(0.75 * (1 - life))})
}

// TakeGroundMark hands out the node's ground mark, once.
func (fn *FractalNode) TakeGroundMark() (x, y, radius float64, ok bool) {
	if fn.marked {
		return 0, 0, 0, false
	}
	fn.marked = true
	return fn.X, fn.Y, 0.25 + 0.15*fn.size(), true
}

// Update advances the explosion animation.
func (fn *FractalNode) Update(level *levels.Level, dt float64) {
	if fn.Finished {
		return
	}
	fn.age += dt
	if fn.age >= fn.Duration {
		fn.Finished = true
	}
}

// Draw renders the explosion at its tile location.
func (fn *FractalNode) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if fn.Finished {
		return
	}
	life := fn.age / fn.Duration
	open := easeOut(life * 3) // the bloom opens in the first third of its life
	fade := 1 - life*life

	// Tendril: grows along the floor from the parent node to this one.
	if fn.HasParent {
		grow := easeOut(fn.age / 0.15)
		x1, y1 := screenCoordsFromWorldTile(fn.ParentX, fn.ParentY, tileSize, camX, camY, camScale, cx, cy)
		x2, y2 := screenCoordsFromWorldTile(fn.ParentX+(fn.X-fn.ParentX)*grow, fn.ParentY+(fn.Y-fn.ParentY)*grow, tileSize, camX, camY, camScale, cx, cy)
		strokeGlow(screen, float32(x1), float32(y1), float32(x2), float32(y2), float32(2*camScale), bloomColor, 0.8*fade)
	}

	// A ring spreads on the floor under the bloom.
	ring := bloomColor
	ring.A = alpha8(0.7 * (1 - life))
	strokeGroundRing(screen, fn.X, fn.Y, fn.size()*easeOut(life), tileSize, camX, camY, camScale, cx, cy, float32(2*camScale), ring)

	if fn.ImpactImg == nil {
		return
	}
	// fn.X/fn.Y is a world ground point (the centre of the node's tile). The
	// burst swells from a bud and rises a little off the floor as it opens.
	sx, sy := groundIso(fn.X, fn.Y, tileSize)
	sy -= 6 * open
	op := &ebiten.DrawImageOptions{}
	// Center the sprite frame on (sx, sy) — see Fireball.Draw for why an
	// uncentered image blit reads as landing off-target.
	w, h := fn.ImpactImg.Bounds().Dx(), fn.ImpactImg.Bounds().Dy()
	k := fn.size() * (0.3 + 0.7*open)
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(sx, sy)
	op.GeoM.Translate(-camX, camY)
	op.GeoM.Scale(camScale, camScale)
	op.GeoM.Translate(cx, cy)
	op.ColorScale.Scale(0.6, 1.0, 0.25, 1) // the burst sprite is blue; pull it to green
	op.ColorScale.ScaleAlpha(float32(fade))
	op.Blend = ebiten.BlendLighter
	screen.DrawImage(fn.ImpactImg, op)
}

// IsFinished implements the Spell interface.
func (fn *FractalNode) IsFinished() bool { return fn.Finished }

// FractalBloom orchestrates a recursive series of explosion nodes.
type FractalBloom struct {
	Info       SpellInfo
	Caster     *Caster
	ImpactImg  *ebiten.Image
	spawnQueue []*FractalNode
	spawned    []*FractalNode
	elapsed    float64
	Finished   bool
	VisualOnly bool // engine owns damage; spawned nodes are marked pre-applied
}

// NewFractalBloom builds all explosion nodes upfront. The root
// explosion starts at (cx,cy) and recursively creates child nodes up to
// maxDepth. Damage and radius drop off by dropoff each depth.
func NewFractalBloom(info SpellInfo, cx, cy float64, caster *Caster, impact *ebiten.Image, level *levels.Level, maxDepth int, dropoff float64, delay float64) *FractalBloom {
	fb := &FractalBloom{
		Info:      info,
		Caster:    caster,
		ImpactImg: impact,
	}
	fb.buildNodes(cx, cy, info.Damage, 2, 0, maxDepth, dropoff, 0, delay, level, nil)
	// sort by spawn time to ensure deterministic ordering
	for i := 0; i < len(fb.spawnQueue)-1; i++ {
		for j := i + 1; j < len(fb.spawnQueue); j++ {
			if fb.spawnQueue[j].SpawnTime < fb.spawnQueue[i].SpawnTime {
				fb.spawnQueue[i], fb.spawnQueue[j] = fb.spawnQueue[j], fb.spawnQueue[i]
			}
		}
	}
	return fb
}

func (fb *FractalBloom) buildNodes(x, y float64, dmg int, radius int, depth int, maxDepth int, dropoff float64, t float64, delay float64, level *levels.Level, parent *FractalNode) {
	node := &FractalNode{
		Info:      fb.Info,
		X:         x,
		Y:         y,
		Radius:    radius,
		Damage:    dmg,
		Duration:  0.6,
		ImpactImg: fb.ImpactImg,
		SpawnTime: t,
	}
	if parent != nil {
		node.ParentX, node.ParentY, node.HasParent = parent.X, parent.Y, true
	}
	fb.spawnQueue = append(fb.spawnQueue, node)
	if depth >= maxDepth {
		return
	}
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	childRadius := radius - 1
	childDamage := int(float64(dmg) * dropoff)
	for _, d := range dirs {
		if rand.Float64() > 0.7 {
			continue
		}
		tx := int(math.Floor(x)) + d[0]
		ty := int(math.Floor(y)) + d[1]
		if !level.IsWalkable(tx, ty) {
			continue
		}
		fb.buildNodes(float64(tx)+0.5, float64(ty)+0.5, childDamage, childRadius, depth+1, maxDepth, dropoff, t+delay, delay, level, node)
	}
}

// Update spawns nodes from the queue based on elapsed time.
func (fb *FractalBloom) Update(level *levels.Level, dt float64) {
	if fb.Finished {
		return
	}
	fb.elapsed += dt
	for len(fb.spawnQueue) > 0 {
		n := fb.spawnQueue[0]
		if fb.elapsed < n.SpawnTime {
			break
		}
		fb.spawnQueue = fb.spawnQueue[1:]
		fb.spawned = append(fb.spawned, n)
	}
	if len(fb.spawnQueue) == 0 {
		fb.Finished = true
	}
}

func (fb *FractalBloom) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
}

func (fb *FractalBloom) IsFinished() bool { return fb.Finished }

// TakeSpawns returns any FractalNodes spawned since last call.
func (fb *FractalBloom) TakeSpawns() []*FractalNode {
	out := fb.spawned
	fb.spawned = nil
	return out
}
