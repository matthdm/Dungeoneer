package spells

import (
	"image/color"
	"math"

	"dungeoneer/levels"

	"github.com/hajimehoshi/ebiten/v2"
)

// SlashHit defines the properties for each combo hit.
type SlashHit struct {
	ArcDegrees float64 // arc width in degrees
	Radius     float64 // range in tiles
	DamageMult float64 // multiplier applied to base damage
	SweepTime  float64 // how long the arc animates (seconds)
	FadeTime   float64 // how long the trail lingers (seconds)
	LineWidth  float32 // stroke width of the arc
}

// Combo hit definitions. The first three are the combo, in order. The fourth
// is the dash strike: a long narrow thrust thrown out of a dash.
var SlashComboHits = [4]SlashHit{
	{ArcDegrees: 120, Radius: 1.8, DamageMult: 1.0, SweepTime: 0.12, FadeTime: 0.18, LineWidth: 3},
	{ArcDegrees: 80, Radius: 1.8, DamageMult: 1.2, SweepTime: 0.10, FadeTime: 0.15, LineWidth: 3.5},
	{ArcDegrees: 360, Radius: 1.2, DamageMult: 1.8, SweepTime: 0.15, FadeTime: 0.25, LineWidth: 4},
	{ArcDegrees: 30, Radius: 2.8, DamageMult: 1.6, SweepTime: 0.08, FadeTime: 0.22, LineWidth: 4},
}

// Indices into SlashComboHits.
const (
	SlashFinisher = 2 // the slam that ends the combo
	SlashThrust   = 3 // the dash strike
)

// SlashArc is a melee sweep spell drawn as a procedural arc.
// It checks hits in cartesian space but renders in isometric.
type SlashArc struct {
	Info SpellInfo

	// Origin in tile/cartesian space.
	OriginX, OriginY float64

	// Direction the slash faces (radians, cartesian space).
	DirAngle float64

	// Combo hit index (0, 1, 2).
	ComboHit int

	// Derived from SlashComboHits.
	ArcRadians float64
	Radius     float64
	SweepTime  float64
	FadeTime   float64
	LineWidth  float32

	// Arc points pre-computed in cartesian space for drawing.
	ArcPoints []Point

	// HitTargets are the world points of the bodies this swing struck. The
	// game fills it in when it applies the damage; a cut is drawn on each.
	HitTargets []Point

	age      float64
	marked   bool // the slam's ground mark has been handed out
	Finished bool
}

// slashColors is the palette of one combo hit: the blade's bright edge and
// the trail it leaves.
type slashColors struct {
	edge, trail color.NRGBA
}

var slashPalette = [4]slashColors{
	{color.NRGBA{240, 245, 255, 255}, color.NRGBA{120, 170, 230, 255}}, // hit 1: white over steel blue
	{color.NRGBA{255, 255, 225, 255}, color.NRGBA{170, 205, 255, 255}}, // hit 2: warm white over bright blue
	{color.NRGBA{255, 225, 140, 255}, color.NRGBA{255, 120, 40, 255}},  // hit 3: gold over orange (the slam)
	{color.NRGBA{235, 250, 255, 255}, color.NRGBA{90, 200, 255, 255}},  // dash strike: white over cyan
}

const (
	slashBladeDepth = 0.42 // how deep the crescent is at its middle, as a share of the radius
	slamCracks      = 9
)

// AppendGlows flashes the floor as the blade passes; the slam flashes harder.
func (s *SlashArc) AppendGlows(dst []Glow) []Glow {
	if s.Finished {
		return dst
	}
	c := slashPalette[s.ComboHit].trail
	strength, x, y := 0.35, s.OriginX+math.Cos(s.DirAngle)*s.Radius*0.6, s.OriginY+math.Sin(s.DirAngle)*s.Radius*0.6
	if s.ComboHit == SlashFinisher {
		strength, x, y = 0.9, s.OriginX, s.OriginY
	}
	return append(dst, Glow{X: x, Y: y, Radius: s.Radius + 1.5, R: float32(c.R) / 255, G: float32(c.G) / 255, B: float32(c.B) / 255,
		Strength: float32(strength * fade(s.age, s.SweepTime+s.FadeTime))})
}

// TakeGroundMark hands out the cracked floor under the slam, once. The two
// sweeps pass over the floor and leave nothing.
func (s *SlashArc) TakeGroundMark() (x, y, radius float64, ok bool) {
	if s.marked || s.ComboHit != SlashFinisher {
		return 0, 0, 0, false
	}
	s.marked = true
	return s.OriginX, s.OriginY, 0.45 * s.Radius, true
}

// NewSlashArc creates a melee slash targeting a direction.
// originX/Y: the attacker's BodyCenter() (world ground point).
// dirAngle: angle toward the cursor in cartesian radians.
// comboHit: 0, 1, or 2.
func NewSlashArc(info SpellInfo, originX, originY, dirAngle float64, comboHit int) *SlashArc {
	if comboHit < 0 || comboHit >= len(SlashComboHits) {
		comboHit = 0
	}
	hit := SlashComboHits[comboHit]
	arcRad := hit.ArcDegrees * math.Pi / 180

	// Pre-compute arc points in cartesian space (used for drawing).
	// Hit 1 sweeps left-to-right; hit 2 sweeps right-to-left for combo feel.
	segments := 12
	if comboHit == SlashFinisher {
		segments = 24 // a full turn needs more pieces to read as round
	}
	points := make([]Point, segments+1)
	startAngle := dirAngle - arcRad/2
	step := arcRad
	if comboHit == 1 {
		// Reverse sweep: start from the right edge and move left.
		startAngle = dirAngle + arcRad/2
		step = -arcRad
	}
	for i := 0; i <= segments; i++ {
		t := float64(i) / float64(segments)
		angle := startAngle + t*step
		points[i] = Point{
			X: originX + math.Cos(angle)*hit.Radius,
			Y: originY + math.Sin(angle)*hit.Radius,
		}
	}

	return &SlashArc{
		Info:       info,
		OriginX:    originX,
		OriginY:    originY,
		DirAngle:   dirAngle,
		ComboHit:   comboHit,
		ArcRadians: arcRad,
		Radius:     hit.Radius,
		SweepTime:  hit.SweepTime,
		FadeTime:   hit.FadeTime,
		LineWidth:  hit.LineWidth,
		ArcPoints:  points,
	}
}

// IsInArc checks whether a point (cartesian tile coords) falls within this slash's arc.
func (s *SlashArc) IsInArc(tx, ty float64) bool {
	dx := tx - s.OriginX
	dy := ty - s.OriginY
	dist := math.Hypot(dx, dy)
	if dist > s.Radius {
		return false
	}
	// For the heavy slam (hit 3), it's a full circle — skip angle check.
	if s.ComboHit == SlashFinisher {
		return true
	}
	angle := math.Atan2(dy, dx)
	diff := normalizeAngle(angle - s.DirAngle)
	return math.Abs(diff) <= s.ArcRadians/2
}

// normalizeAngle wraps an angle to [-pi, pi].
func normalizeAngle(a float64) float64 {
	for a > math.Pi {
		a -= 2 * math.Pi
	}
	for a < -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func (s *SlashArc) Update(level *levels.Level, dt float64) {
	s.age += dt
	if s.age >= s.SweepTime+s.FadeTime {
		s.Finished = true
	}
}

// slashStrip holds the crescent's vertices: an inner and an outer one for
// each arc point. Reused every frame.
var (
	slashVerts   [64]ebiten.Vertex
	slashIndices [186]uint16
)

func (s *SlashArc) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if s.Finished {
		return
	}
	segments := len(s.ArcPoints) - 1
	if segments < 1 || segments > len(slashVerts)/2-1 {
		return
	}
	colors := slashPalette[s.ComboHit]

	// The whole effect fades once the sweep is over.
	globalAlpha := 1.0
	if s.age > s.SweepTime {
		globalAlpha = clamp01(1 - (s.age-s.SweepTime)/s.FadeTime)
	}
	// swept runs 0..1 over the sweep: how far round the arc the blade is.
	swept := easeOut(s.age / s.SweepTime)

	// at projects a world point at body height, where a blade is swung.
	at := func(wx, wy float64) (float64, float64) {
		sx, sy := bodyIso(wx, wy, tileSize)
		return (sx-camX)*camScale + cx, (sy+camY)*camScale + cy
	}

	if s.ComboHit == SlashFinisher {
		s.drawSlam(screen, tileSize, camX, camY, camScale, cx, cy, globalAlpha, swept, colors)
	}
	if s.ComboHit == SlashThrust {
		// A thrust is a line, not a sweep: a lance of light out to the reach
		// of the strike, thick at the hand and drawn to a point.
		ox, oy := at(s.OriginX, s.OriginY)
		px, py := ox, oy
		const pieces = 6
		for i := 1; i <= pieces; i++ {
			k := float64(i) / pieces
			d := s.Radius * swept * k
			qx, qy := at(s.OriginX+math.Cos(s.DirAngle)*d, s.OriginY+math.Sin(s.DirAngle)*d)
			strokeGlow(screen, float32(px), float32(py), float32(qx), float32(qy), float32((5.5-4*k)*camScale), colors.trail, globalAlpha)
			px, py = qx, qy
		}
		DrawSoftDot(screen, px, py, 12*camScale, colors.edge, globalAlpha)
		DrawSoftDot(screen, ox, oy, 16*camScale, colors.trail, 0.6*globalAlpha)
		s.drawCuts(screen, at, camScale, colors)
		return
	}

	// The blade's wake: a crescent whose outer edge is the arc that is tested
	// (ArcPoints, at Radius) and whose inner edge thins to nothing at both
	// ends. It is brightest just behind the blade and dies away behind that.
	lead := swept * float64(segments) // arc position of the blade, in segments
	last := int(math.Ceil(lead))
	if last > segments {
		last = segments
	}
	for i := 0; i <= last; i++ {
		u := math.Min(float64(i), lead)
		// Position along the arc; the last pair sits exactly on the blade.
		p := s.ArcPoints[i]
		if float64(i) > lead && i > 0 {
			q := s.ArcPoints[i-1]
			f := lead - float64(i-1)
			p = Point{X: q.X + (p.X-q.X)*f, Y: q.Y + (p.Y-q.Y)*f}
		}
		whole := u / float64(segments)
		depth := slashBladeDepth * math.Pow(math.Sin(math.Pi*whole), 0.7)
		if s.ComboHit == SlashFinisher {
			depth = slashBladeDepth * 0.8 // a full turn has no ends to thin toward
		}
		behind := 0.0
		if lead > 0 {
			behind = u / lead // 1 at the blade, 0 where the swing began
		}
		a := globalAlpha * (0.12 + 0.88*behind*behind)
		ox, oy := at(p.X, p.Y)
		ix, iy := at(s.OriginX+(p.X-s.OriginX)*(1-depth), s.OriginY+(p.Y-s.OriginY)*(1-depth))
		setVertex(&slashVerts[i*2], ox, oy, lerpColor(colors.trail, colors.edge, behind), a)
		setVertex(&slashVerts[i*2+1], ix, iy, colors.trail, 0)
	}
	n := 0
	for i := 0; i < last; i++ {
		o0, i0, o1, i1 := uint16(i*2), uint16(i*2+1), uint16(i*2+2), uint16(i*2+3)
		slashIndices[n], slashIndices[n+1], slashIndices[n+2] = o0, i0, o1
		slashIndices[n+3], slashIndices[n+4], slashIndices[n+5] = i0, i1, o1
		n += 6
	}
	if n > 0 {
		screen.DrawTriangles(slashVerts[:(last+1)*2], slashIndices[:n], aoePixel(), &fanOpts)
	}

	// The cutting edge: a hard bright line along the outer arc, behind the blade.
	for i := 0; i < last; i++ {
		behind := (float64(i) + 1) / math.Max(lead, 1)
		if behind < 0.35 {
			continue
		}
		x1, y1 := float64(slashVerts[i*2].DstX), float64(slashVerts[i*2].DstY)
		x2, y2 := float64(slashVerts[i*2+2].DstX), float64(slashVerts[i*2+2].DstY)
		strokeGlow(screen, float32(x1), float32(y1), float32(x2), float32(y2), float32(float64(s.LineWidth)*0.7*camScale), colors.edge, globalAlpha*clamp01(behind))
	}

	// The blade itself, while it is still moving, and a glint at its tip.
	if s.age < s.SweepTime+s.FadeTime*0.4 && last > 0 {
		tx, ty := float64(slashVerts[last*2].DstX), float64(slashVerts[last*2].DstY)
		wx := s.OriginX + (s.ArcPoints[last].X-s.OriginX)*0.3
		wy := s.OriginY + (s.ArcPoints[last].Y-s.OriginY)*0.3
		hx, hy := at(wx, wy)
		strokeGlow(screen, float32(hx), float32(hy), float32(tx), float32(ty), float32(2*camScale), colors.edge, 0.8*globalAlpha)
		DrawSoftDot(screen, tx, ty, 9*camScale, colors.edge, 0.9*globalAlpha)
	}

	s.drawCuts(screen, at, camScale, colors)
}

// drawCuts draws a cut on every body the swing struck: two crossing strokes
// and a flash.
func (s *SlashArc) drawCuts(screen *ebiten.Image, at func(wx, wy float64) (float64, float64), camScale float64, colors slashColors) {
	life := clamp01(s.age / (s.SweepTime + s.FadeTime))
	for i, h := range s.HitTargets {
		hx, hy := at(h.X, h.Y)
		ang := s.DirAngle*0.5 + 0.9 + float64(i)
		if s.ComboHit == 1 {
			ang = -ang
		}
		l := (9 + 9*easeOut(life*2)) * camScale
		ca, sa := math.Cos(ang)*l, math.Sin(ang)*l*0.6
		strokeGlow(screen, float32(hx-ca), float32(hy-sa), float32(hx+ca), float32(hy+sa), float32(2*camScale), colors.edge, 1-life)
		strokeGlow(screen, float32(hx+sa*0.5), float32(hy-ca*0.5), float32(hx-sa*0.5), float32(hy+ca*0.5), float32(1.2*camScale), colors.edge, 0.7*(1-life))
		DrawSoftDot(screen, hx, hy, (10+10*life)*camScale, colors.edge, 0.8*(1-life))
	}
}

// drawSlam draws what the third hit does to the floor: a flash over the
// struck circle, a shockwave running out to its edge, and cracks.
func (s *SlashArc) drawSlam(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64, globalAlpha, swept float64, colors slashColors) {
	r := s.Radius * swept
	fillGroundFan(screen, s.OriginX, s.OriginY, r, 0, 2*math.Pi, tileSize, camX, camY, camScale, cx, cy, colors.trail, 0.5*globalAlpha, 0.1*globalAlpha)

	ring := colors.edge
	ring.A = alpha8(0.9 * globalAlpha)
	strokeGroundRing(screen, s.OriginX, s.OriginY, r, tileSize, camX, camY, camScale, cx, cy, float32(float64(s.LineWidth)*camScale), ring)
	ring = colors.trail
	ring.A = alpha8(0.6 * globalAlpha)
	strokeGroundRing(screen, s.OriginX, s.OriginY, r*0.62, tileSize, camX, camY, camScale, cx, cy, float32(1.5*camScale), ring)

	// Cracks: each a bent line from near the centre to the shockwave.
	seed := s.OriginX*5.3 + s.OriginY*9.1
	for i := 0; i < slamCracks; i++ {
		a := 2*math.Pi*float64(i)/slamCracks + (hash01(i, seed)-0.5)*0.5
		bend := a + (hash01(i+20, seed)-0.5)*0.9
		reach := r * (0.7 + 0.3*hash01(i+40, seed))
		x0, y0 := screenCoordsFromWorldTile(s.OriginX+math.Cos(a)*reach*0.15, s.OriginY+math.Sin(a)*reach*0.15, tileSize, camX, camY, camScale, cx, cy)
		mx, my := s.OriginX+math.Cos(a)*reach*0.55, s.OriginY+math.Sin(a)*reach*0.55
		x1, y1 := screenCoordsFromWorldTile(mx, my, tileSize, camX, camY, camScale, cx, cy)
		x2, y2 := screenCoordsFromWorldTile(mx+math.Cos(bend)*reach*0.45, my+math.Sin(bend)*reach*0.45, tileSize, camX, camY, camScale, cx, cy)
		strokeGlow(screen, float32(x0), float32(y0), float32(x1), float32(y1), float32(1.8*camScale), colors.trail, 0.9*globalAlpha)
		strokeGlow(screen, float32(x1), float32(y1), float32(x2), float32(y2), float32(1.2*camScale), colors.trail, 0.7*globalAlpha)
	}
}

func (s *SlashArc) IsFinished() bool { return s.Finished }
