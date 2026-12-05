package spells

import (
	"image/color"
	"math"
	"math/rand/v2"

	"dungeoneer/levels"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Point struct {
	X, Y float64
}

// ChaosRay is an instant lightning-like beam.
type ChaosRay struct {
	Info     SpellInfo
	Path     []Point
	Duration float64
	Age      float64
	Finished bool
	marked   bool // the ground mark has been handed out
}

func NewChaosRay(info SpellInfo, startX, startY, endX, endY float64) *ChaosRay {
	cr := &ChaosRay{Info: info, Duration: 0.5}
	cr.Path = generateJaggedLightningPath(startX, startY, endX, endY)
	return cr
}

func generateJaggedLightningPath(x1, y1, x2, y2 float64) []Point {
	length := math.Hypot(x2-x1, y2-y1)
	segments := int(length * 2) // 2 segments per unit of distance
	if segments < 4 {
		segments = 4
	}
	if segments > 40 {
		segments = 40 // cap to avoid performance hits
	}

	points := make([]Point, segments+1)
	points[0] = Point{x1, y1}
	points[segments] = Point{x2, y2}

	dx := x2 - x1
	dy := y2 - y1
	lineLength := math.Hypot(dx, dy)
	nx := -dy / lineLength
	ny := dx / lineLength

	for i := 1; i < segments; i++ {
		t := float64(i) / float64(segments)
		// Apply jitter to t (non-uniform spacing)
		t += (rand.Float64()*2 - 1) * 0.05
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		px := x1 + dx*t
		py := y1 + dy*t

		// Random offset perpendicular to direction
		magnitude := 0.2 + 0.3*rand.Float64()
		offset := (rand.Float64()*2 - 1) * magnitude

		px += nx * offset
		py += ny * offset

		points[i] = Point{px, py}
	}

	return points
}

func (c *ChaosRay) Update(level *levels.Level, dt float64) {
	c.Age += dt
	if c.Age >= c.Duration {
		c.Finished = true
	}
}

func (c *ChaosRay) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if c.Finished {
		return
	}
	life := c.Age / c.Duration
	alpha := 1 - life*life
	n := len(c.Path) - 1
	// The beam lances out from the caster over its first few frames, then
	// holds, throbbing, and fades.
	reach := int(math.Ceil(float64(n) * clamp01(c.Age/chaosRayExtendTime)))
	width := float32((3 + 1.5*math.Sin(c.Age*45)) * (1 - 0.5*life) * camScale)

	// c.Path runs from the caster's own BodyCenter() (chest) to the target —
	// drawn as-is, same reasoning as Fireball.Draw(): a draw-time nudge would
	// drag the caster end down toward the feet. Interior points shimmer by a
	// couple of pixels each frame; the two ends stay put.
	project := func(i int) (float32, float32) {
		sx, sy := bodyIso(c.Path[i].X, c.Path[i].Y, tileSize)
		sx = (sx-camX)*camScale + cx
		sy = (sy+camY)*camScale + cy
		if i > 0 && i < n {
			sx += (rand.Float64() - 0.5) * 5 * camScale
			sy += (rand.Float64() - 0.5) * 5 * camScale
		}
		return float32(sx), float32(sy)
	}
	px, py := project(0)
	for i := 1; i <= reach; i++ {
		qx, qy := project(i)
		strokeGlow(screen, px, py, qx, qy, width, chaosColor(float64(i)*0.45-c.Age*14), alpha)
		px, py = qx, qy
	}

	// Flare and sparks where the beam ends, once it has arrived.
	if reach == n {
		flare := chaosColor(c.Age * 20)
		flare.A = alpha8(0.35 * alpha)
		r := float32((7 + 9*easeOut(life)) * camScale)
		vector.DrawFilledCircle(screen, px, py, r, flare, true)
		vector.DrawFilledCircle(screen, px, py, r*0.35, color.NRGBA{R: 255, G: 255, B: 255, A: alpha8(0.8 * alpha)}, true)
		for i := 0; i < chaosRaySparks; i++ {
			a := rand.Float64() * 2 * math.Pi
			d := (6 + 22*rand.Float64()*easeOut(life*2)) * camScale
			spark := chaosColor(float64(i))
			spark.A = alpha8(0.8 * alpha)
			vector.StrokeLine(screen, px, py, px+float32(d*math.Cos(a)), py+float32(d*math.Sin(a)), float32(camScale), spark, true)
		}
	}
}

const (
	chaosRayExtendTime = 0.07 // seconds the beam takes to reach its end
	chaosRaySparks     = 6
)

// chaosColor cycles magenta, violet and cyan with phase: the ray's colour
// runs along its length and never settles.
func chaosColor(phase float64) color.NRGBA {
	s := 0.5 + 0.5*math.Sin(phase)
	t := 0.5 + 0.5*math.Sin(phase*0.6+1.3)
	return color.NRGBA{
		R: uint8(120 + 135*s*(1-0.6*t)),
		G: uint8(60 + 150*t*(1-s)),
		B: 255,
		A: 255,
	}
}

func (c *ChaosRay) IsFinished() bool { return c.Finished }

// AppendGlows lights the floor violet along the beam: at the caster, the
// middle and the end.
func (c *ChaosRay) AppendGlows(dst []Glow) []Glow {
	if c.Finished || len(c.Path) == 0 {
		return dst
	}
	life := c.Age / c.Duration
	s := float32(0.8 * (1 - life*life))
	for _, i := range [3]int{0, len(c.Path) / 2, len(c.Path) - 1} {
		dst = append(dst, Glow{X: c.Path[i].X, Y: c.Path[i].Y, Radius: 3.5, R: 0.75, G: 0.3, B: 1.0, Strength: s})
	}
	return dst
}

// TakeGroundMark hands out a scorch under the beam's end, once.
func (c *ChaosRay) TakeGroundMark() (x, y, radius float64, ok bool) {
	if c.marked || len(c.Path) == 0 {
		return 0, 0, 0, false
	}
	c.marked = true
	end := c.Path[len(c.Path)-1]
	return end.X, end.Y, 0.35, true
}
