package spells

import (
	"image/color"
	"math"
	"math/rand"

	"dungeoneer/levels"

	"github.com/hajimehoshi/ebiten/v2"
)

// LightningStrike is a bolt that strikes a floor point from above: a jagged
// bolt that flickers for a few frames, then a burst and a shockwave ring on
// the ground. It lights the floor around it and leaves a scorch mark.
type LightningStrike struct {
	Info          SpellInfo
	X, Y          float64
	age           float64
	Duration      float64
	DamageApplied bool
	ImpactImg     *ebiten.Image
	Finished      bool

	lean   float64 // sideways lean of the bolt's top, in unscaled pixels
	marked bool    // the scorch mark has been handed out
}

const (
	strikeBoltTime   = 0.14  // seconds the bolt itself is visible
	strikeHeightPx   = 230.0 // height the bolt falls from, unscaled pixels
	strikeJitterPx   = 9.0
	strikeBoltPoints = 9
	strikeRingTiles  = 1.4 // the shockwave's final radius; damage reaches 1 tile around
)

var strikeColor = color.NRGBA{R: 150, G: 200, B: 255, A: 255}

// NewLightningStrike creates a lightning strike landing on the given world
// ground point.
func NewLightningStrike(info SpellInfo, targetX, targetY float64, impact *ebiten.Image) *LightningStrike {
	return &LightningStrike{
		Info:      info,
		X:         targetX,
		Y:         targetY,
		Duration:  .45,
		ImpactImg: impact,
		lean:      (rand.Float64() - 0.5) * 70,
	}
}

func (l *LightningStrike) Update(level *levels.Level, dt float64) {
	if l.Finished {
		return
	}
	l.age += dt
	if l.age >= l.Duration {
		l.Finished = true
	}
}

// drawBolt draws one jagged strand from the strike point up to its top. The
// strand is re-rolled on every call, which is what makes the bolt flicker.
func (l *LightningStrike) drawBolt(screen *ebiten.Image, baseX, baseY, scale float64, width float32, alpha float64) {
	px, py := baseX, baseY
	for i := 1; i < strikeBoltPoints; i++ {
		t := float64(i) / (strikeBoltPoints - 1)
		qx := baseX + l.lean*t*scale + (rand.Float64()-0.5)*2*strikeJitterPx*scale
		qy := baseY - t*strikeHeightPx*scale
		strokeGlow(screen, float32(px), float32(py), float32(qx), float32(qy), width, strikeColor, alpha)
		px, py = qx, qy
	}
}

func (l *LightningStrike) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if l.Finished {
		return
	}
	baseX, baseY := screenCoordsFromWorldTile(l.X, l.Y, tileSize, camX, camY, camScale, cx, cy)
	life := l.age / l.Duration

	// Shockwave ring on the floor, from the first frame.
	ring := color.NRGBA{R: 190, G: 225, B: 255, A: alpha8(0.8 * (1 - life))}
	strokeGroundRing(screen, l.X, l.Y, strikeRingTiles*easeOut(life), tileSize, camX, camY, camScale, cx, cy, float32(2.5*camScale), ring)

	if l.age <= strikeBoltTime {
		// The bolt: a main strand and a thinner second one, both re-rolled
		// every frame, fading as the bolt dies.
		a := 1 - 0.5*l.age/strikeBoltTime
		l.drawBolt(screen, baseX, baseY, camScale, float32(3*camScale), a)
		l.drawBolt(screen, baseX, baseY, camScale, float32(1.5*camScale), a*0.6)
	}

	// Impact burst: swells quickly and fades over the rest of the strike.
	if l.ImpactImg != nil {
		sx, sy := groundIso(l.X, l.Y, tileSize)
		op := &ebiten.DrawImageOptions{}
		// Center the sprite frame on (sx, sy) — see Fireball.Draw for why an
		// uncentered image blit reads as landing off-target.
		w, h := l.ImpactImg.Bounds().Dx(), l.ImpactImg.Bounds().Dy()
		k := 0.6 + 0.6*easeOut(life*2.5)
		op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(sx, sy)
		op.GeoM.Translate(-camX, camY)
		op.GeoM.Scale(camScale, camScale)
		op.GeoM.Translate(cx, cy)
		op.ColorScale.Scale(0.75, 0.9, 1.0, 1)
		op.ColorScale.ScaleAlpha(float32(1 - life*life))
		op.Blend = ebiten.BlendLighter
		screen.DrawImage(l.ImpactImg, op)
	}
}

func (l *LightningStrike) IsFinished() bool { return l.Finished }

// AppendGlows lights the floor: a hard flash while the bolt is out, then a
// quick fade.
func (l *LightningStrike) AppendGlows(dst []Glow) []Glow {
	if l.Finished {
		return dst
	}
	s := 1.3
	if l.age > strikeBoltTime {
		s = 0.9 * (1 - (l.age-strikeBoltTime)/(l.Duration-strikeBoltTime))
	}
	return append(dst, Glow{X: l.X, Y: l.Y, Radius: 5, R: 0.6, G: 0.8, B: 1.0, Strength: float32(math.Max(0, s))})
}

// TakeGroundMark hands out the strike's scorch mark, once.
func (l *LightningStrike) TakeGroundMark() (x, y, radius float64, ok bool) {
	if l.marked {
		return 0, 0, 0, false
	}
	l.marked = true
	return l.X, l.Y, 0.45, true
}

// screenCoordsFromWorldTile returns the final screen position (camera applied)
// of a world ground point.
func screenCoordsFromWorldTile(worldX, worldY float64, tileSize int, camX, camY, camScale, cx, cy float64) (float64, float64) {
	ix, iy := groundIso(worldX, worldY, tileSize)
	return (ix-camX)*camScale + cx, (iy+camY)*camScale + cy
}
