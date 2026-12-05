package spells

import (
	"image/color"
	"math"
	"math/rand"

	"dungeoneer/levels"

	"github.com/hajimehoshi/ebiten/v2"
)

// LightningStorm spawns repeated lightning strikes within a radius.
type LightningStorm struct {
	Info             SpellInfo
	CenterX, CenterY float64
	Radius           int
	TickRate         float64
	Duration         float64
	Elapsed          float64
	NextStrikeTime   float64
	Caster           *Caster
	ImpactImg        *ebiten.Image
	spawned          []*LightningStrike
	Finished         bool
	VisualOnly       bool // engine owns damage; spawned strikes are marked pre-applied
	validStrikeTiles []struct{ X, Y int }

	// The next strike's tile is chosen one strike ahead, so it can be
	// telegraphed on the floor before it lands.
	nextTile   int
	prevStrike float64 // Elapsed time of the strike before it
}

// NewLightningStorm creates a new storm centered on the given tile.
func NewLightningStorm(info SpellInfo, cx, cy float64, radius int, tickRate, duration float64, caster *Caster, impact *ebiten.Image, level *levels.Level) *LightningStorm {
	storm := &LightningStorm{
		Info:           info,
		CenterX:        cx,
		CenterY:        cy,
		Radius:         radius,
		TickRate:       tickRate,
		Duration:       duration,
		Caster:         caster,
		ImpactImg:      impact,
		NextStrikeTime: 0,
	}

	centerX := int(math.Floor(cx))
	centerY := int(math.Floor(cy))

	for dx := -radius; dx <= radius; dx++ {
		for dy := -radius; dy <= radius; dy++ {
			if abs(dx)+abs(dy) <= radius {
				tx := centerX + dx
				ty := centerY + dy
				if level.IsWalkable(tx, ty) {
					storm.validStrikeTiles = append(storm.validStrikeTiles, struct{ X, Y int }{tx, ty})
				}
			}
		}
	}
	if n := len(storm.validStrikeTiles); n > 0 {
		storm.nextTile = rand.Intn(n)
	}

	return storm
}

func (ls *LightningStorm) Update(level *levels.Level, dt float64) {
	if ls.Finished {
		return
	}

	ls.Elapsed += dt
	if ls.Elapsed >= ls.Duration {
		ls.Finished = true
		return
	}

	if ls.Elapsed >= ls.NextStrikeTime {
		if len(ls.validStrikeTiles) == 0 {
			return
		}

		// Strike the tile that was telegraphed, then pick the one after.
		tile := ls.validStrikeTiles[ls.nextTile]
		ls.nextTile = rand.Intn(len(ls.validStrikeTiles))

		// Ensure the tile is walkable or visually allowed
		if level.IsWalkable(tile.X, tile.Y) {
			// Impact burst (visual)
			if ls.ImpactImg != nil {
				strike := NewLightningStrike(
					SpellInfo{
						Name:     "lightning",
						Level:    1,
						Cooldown: 0.01,
						Damage:   ls.Info.Damage,
					},
					float64(tile.X)+0.5, float64(tile.Y)+0.5, ls.ImpactImg,
				)
				ls.spawned = append(ls.spawned, strike)
			}
		}

		// Uneven gaps, the same number of strikes on average.
		ls.prevStrike = ls.NextStrikeTime
		ls.NextStrikeTime += ls.TickRate * (0.5 + rand.Float64())
	}
}

// presence is how fully the storm is there: it gathers over its first
// quarter second and clears over its last half.
func (ls *LightningStorm) presence() float64 {
	return clamp01(math.Min(ls.Elapsed/0.25, (ls.Duration-ls.Elapsed)/0.5))
}

func (ls *LightningStorm) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if ls.Finished {
		return
	}
	p := ls.presence()

	// The storm darkens the floor it covers (walls are left alone), with a
	// slow swell so the area reads as weather, not as a painted marker.
	swell := 0.85 + 0.15*math.Sin(ls.Elapsed*5)
	dark := color.NRGBA{R: 14, G: 22, B: 60, A: alpha8(0.5 * p * swell)}
	for _, t := range ls.validStrikeTiles {
		drawAOETile(screen, t.X, t.Y, tileSize, camX, camY, camScale, cx, cy, dark)
	}

	// Telegraph: a ring closes on the tile the next strike will hit.
	if len(ls.validStrikeTiles) > 0 && ls.NextStrikeTime > ls.prevStrike {
		k := clamp01((ls.Elapsed - ls.prevStrike) / (ls.NextStrikeTime - ls.prevStrike))
		t := ls.validStrikeTiles[ls.nextTile]
		ring := color.NRGBA{R: 170, G: 215, B: 255, A: alpha8(p * (0.25 + 0.6*k))}
		strokeGroundRing(screen, float64(t.X)+0.5, float64(t.Y)+0.5, 0.7-0.5*k, tileSize, camX, camY, camScale, cx, cy, float32(1.5*camScale), ring)
	}
}

// AppendGlows gives the storm's area a dim cold light; each strike adds its
// own flash.
func (ls *LightningStorm) AppendGlows(dst []Glow) []Glow {
	if ls.Finished {
		return dst
	}
	return append(dst, Glow{X: ls.CenterX, Y: ls.CenterY, Radius: float64(ls.Radius) + 2, R: 0.35, G: 0.5, B: 1.0, Strength: float32(0.3 * ls.presence())})
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (ls *LightningStorm) IsFinished() bool { return ls.Finished }

// TakeSpawns returns any LightningStrikes created since the last call.
func (ls *LightningStorm) TakeSpawns() []*LightningStrike {
	out := ls.spawned
	ls.spawned = nil
	return out
}
// drawAOETile fills the floor diamond of tile (x, y). The four vertices are
// the projected world-space corners of the tile, so the highlight always
// coincides with the tile art at any zoom.
func drawAOETile(screen *ebiten.Image, x, y int, tileSize int, camX, camY, camScale, cx, cy float64, col color.NRGBA) {
	if camScale < 0.3 {
		return // avoid blobs at far zooms
	}
	corners := [4][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	var vertices [4]ebiten.Vertex
	for i, c := range corners {
		sx, sy := screenCoordsFromWorldTile(float64(x)+c[0], float64(y)+c[1], tileSize, camX, camY, camScale, cx, cy)
		vertices[i] = ebiten.Vertex{
			DstX: float32(sx), DstY: float32(sy),
			ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255,
		}
	}
	indices := []uint16{0, 1, 2, 0, 2, 3}
	screen.DrawTriangles(vertices[:], indices, aoePixel(), nil)
}

var aoePixelImg *ebiten.Image

// aoePixel returns a shared 1×1 white image (allocated once, not per tile per frame).
func aoePixel() *ebiten.Image {
	if aoePixelImg == nil {
		aoePixelImg = ebiten.NewImage(1, 1)
		aoePixelImg.Fill(color.White)
	}
	return aoePixelImg
}
