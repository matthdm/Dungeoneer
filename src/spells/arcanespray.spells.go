package spells

import (
	"image/color"
	"math"
	"math/rand/v2"

	"dungeoneer/levels"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ArcaneSpray is a channeled short-range cone attack.
// While active, it continuously emits particles, drains mana, and damages
// enemies in the cone each tick.
type ArcaneSpray struct {
	Info SpellInfo

	OriginX, OriginY float64
	DirAngle         float64 // current direction toward cursor (cartesian radians)
	ConeAngle        float64 // half-angle of the cone in radians
	Range            float64 // max range in tiles

	Particles []sprayParticle

	// Channeling state.
	Channeling bool    // true while the player holds the key
	ManaDrain  float64 // mana consumed per second
	DmgTimer   float64 // time accumulator for damage ticks

	age      float64
	power    float64 // 0..1: the cone's light swells as the channel starts and dies when it stops
	Finished bool
}

const (
	sprayPowerUpSec   = 0.12 // seconds for the cone to reach full brightness
	sprayPowerDownSec = 0.25
	sprayArcs         = 3 // crackling arcs drawn through the cone each frame
	sprayArcSegments  = 5
	sprayMaxParticles = 160
)

var (
	sprayViolet = color.NRGBA{R: 150, G: 110, B: 255, A: 255}
	sprayCyan   = color.NRGBA{R: 120, G: 220, B: 255, A: 255}
	sprayWhite  = color.NRGBA{R: 235, G: 225, B: 255, A: 255}
)

type sprayParticle struct {
	X, Y       float64
	DirX, DirY float64
	Speed      float64
	Life       float64
	MaxLife    float64
}

// NewArcaneSpray creates a channeled cone spray. Call UpdateChannel() each
// frame to feed it the current player/cursor positions and keep it alive.
func NewArcaneSpray(info SpellInfo, originX, originY, targetX, targetY float64) *ArcaneSpray {
	dirAngle := math.Atan2(targetY-originY, targetX-originX)
	coneHalf := 45.0 * math.Pi / 180 // 90° total cone

	return &ArcaneSpray{
		Info:       info,
		OriginX:    originX,
		OriginY:    originY,
		DirAngle:   dirAngle,
		ConeAngle:  coneHalf,
		Range:      5.0,
		Channeling: true,
		ManaDrain:  5, // mana per second
	}
}

// UpdateChannel is called each frame while the spray is active.
// It updates origin/direction and spawns new particles.
func (as *ArcaneSpray) UpdateChannel(originX, originY, targetX, targetY float64) {
	as.OriginX = originX
	as.OriginY = originY
	as.DirAngle = math.Atan2(targetY-originY, targetX-originX)
}

// StopChannel ends the spray. Existing particles will fade out.
func (as *ArcaneSpray) StopChannel() {
	as.Channeling = false
}

// IsInCone checks if a point (tile coords) is within the spray's cone.
func (as *ArcaneSpray) IsInCone(tx, ty float64) bool {
	dx := tx - as.OriginX
	dy := ty - as.OriginY
	dist := math.Hypot(dx, dy)
	if dist > as.Range {
		return false
	}
	angle := math.Atan2(dy, dx)
	diff := normalizeAngle(angle - as.DirAngle)
	return math.Abs(diff) <= as.ConeAngle
}

func (as *ArcaneSpray) Update(level *levels.Level, dt float64) {
	if as.Finished {
		return
	}
	as.age += dt
	if as.Channeling {
		as.power = math.Min(1, as.power+dt/sprayPowerUpSec)
	} else {
		as.power = math.Max(0, as.power-dt/sprayPowerDownSec)
	}

	// Spawn new particles while channeling.
	if as.Channeling {
		// Spawn 2-3 particles per frame.
		for range 2 + rand.IntN(2) {
			angle := as.DirAngle + (rand.Float64()*2-1)*as.ConeAngle
			speed := 6 + rand.Float64()*4
			as.Particles = append(as.Particles, sprayParticle{
				X:       as.OriginX,
				Y:       as.OriginY,
				DirX:    math.Cos(angle),
				DirY:    math.Sin(angle),
				Speed:   speed,
				MaxLife: 0.45 + rand.Float64()*0.2,
			})
		}
	}

	// Update existing particles.
	allDead := true
	for i := range as.Particles {
		p := &as.Particles[i]
		if p.Life >= p.MaxLife {
			continue
		}
		allDead = false
		p.Life += dt
		step := p.Speed * dt
		p.X += p.DirX * step
		p.Y += p.DirY * step

		// Stop at walls.
		tx := int(math.Floor(p.X))
		ty := int(math.Floor(p.Y))
		if !level.IsWalkable(tx, ty) {
			p.Life = p.MaxLife
		}
	}

	// Prune dead particles periodically to avoid unbounded growth.
	if len(as.Particles) > sprayMaxParticles {
		alive := as.Particles[:0]
		for _, p := range as.Particles {
			if p.Life < p.MaxLife {
				alive = append(alive, p)
			}
		}
		as.Particles = alive
	}

	// Finish when not channeling and all particles are dead.
	if !as.Channeling && allDead && as.power <= 0 {
		as.Finished = true
	}
}

func (as *ArcaneSpray) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if as.Finished {
		return
	}
	// at projects a world point at body height: the spray leaves the caster's
	// hands and crosses the bodies in front of them.
	at := func(wx, wy float64) (float64, float64) {
		sx, sy := bodyIso(wx, wy, tileSize)
		return (sx-camX)*camScale + cx, (sy+camY)*camScale + cy
	}
	flick := 0.85 + 0.15*math.Sin(as.age*37)

	// On the floor: the cone that is tested (IsInCone), lit from the caster
	// outward, with its far edge traced so the reach can be read.
	if as.power > 0 {
		from, to := as.DirAngle-as.ConeAngle, as.DirAngle+as.ConeAngle
		fillGroundFan(screen, as.OriginX, as.OriginY, as.Range, from, to, tileSize, camX, camY, camScale, cx, cy, sprayViolet, 0.6*as.power*flick, 0.22*as.power)
		fillGroundFan(screen, as.OriginX, as.OriginY, as.Range*0.45, from, to, tileSize, camX, camY, camScale, cx, cy, sprayCyan, 0.45*as.power*flick, 0)
		rim := sprayViolet
		rim.A = alpha8(0.45 * as.power * flick)
		const rimSegments = 8
		px, py := screenCoordsFromWorldTile(as.OriginX+as.Range*math.Cos(from), as.OriginY+as.Range*math.Sin(from), tileSize, camX, camY, camScale, cx, cy)
		for i := 1; i <= rimSegments; i++ {
			a := from + (to-from)*float64(i)/rimSegments
			qx, qy := screenCoordsFromWorldTile(as.OriginX+as.Range*math.Cos(a), as.OriginY+as.Range*math.Sin(a), tileSize, camX, camY, camScale, cx, cy)
			vector.StrokeLine(screen, float32(px), float32(py), float32(qx), float32(qy), float32(1.5*camScale), rim, true)
			px, py = qx, qy
		}
	}

	// The spray itself: streaks flying out along their own paths, violet at
	// the hands and cooling to cyan, each with a bright head.
	for i := range as.Particles {
		p := &as.Particles[i]
		if p.Life >= p.MaxLife {
			continue
		}
		life := p.Life / p.MaxLife
		left := 1 - life
		tail := math.Min(0.07*p.Speed, p.Speed*p.Life) // tiles; never reaches back past the caster
		hx, hy := at(p.X, p.Y)
		tx, ty := at(p.X-p.DirX*tail, p.Y-p.DirY*tail)
		col := lerpColor(sprayViolet, sprayCyan, life)
		halo := col
		halo.A = alpha8(0.3 * left)
		vector.StrokeLine(screen, float32(tx), float32(ty), float32(hx), float32(hy), float32(4*camScale), halo, true)
		col.A = alpha8(0.95 * left)
		vector.StrokeLine(screen, float32(tx), float32(ty), float32(hx), float32(hy), float32(1.4*camScale), col, true)
		if i%3 == 0 {
			DrawSoftDot(screen, hx, hy, (2.5+3*left)*camScale, sprayWhite, 0.8*left)
		}
	}

	if !as.Channeling {
		return
	}

	// Arcs crackle through the cone, re-rolled every frame.
	ox, oy := at(as.OriginX, as.OriginY)
	for i := 0; i < sprayArcs; i++ {
		a := as.DirAngle + (rand.Float64()*2-1)*as.ConeAngle*0.9
		reach := as.Range * (0.45 + 0.5*rand.Float64())
		px, py := ox, oy
		for k := 1; k <= sprayArcSegments; k++ {
			d := reach * float64(k) / sprayArcSegments
			jitter := (rand.Float64() - 0.5) * 0.5
			qx, qy := at(as.OriginX+math.Cos(a)*d-math.Sin(a)*jitter, as.OriginY+math.Sin(a)*d+math.Cos(a)*jitter)
			strokeGlow(screen, float32(px), float32(py), float32(qx), float32(qy), float32(1.3*camScale), sprayViolet, 0.75*(1-0.6*float64(k)/sprayArcSegments))
			px, py = qx, qy
		}
		DrawSoftDot(screen, px, py, 6*camScale, sprayCyan, 0.6)
	}

	// The source, at the caster's hands.
	DrawSoftDot(screen, ox, oy, (16+3*math.Sin(as.age*29))*camScale, sprayViolet, 0.7*as.power)
	DrawSoftDot(screen, ox, oy, 6*camScale, sprayWhite, 0.9*as.power)
}

func (as *ArcaneSpray) IsFinished() bool { return as.Finished }
