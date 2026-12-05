package game

import (
	"image/color"
	"math"

	"dungeoneer/coords"
	"dungeoneer/spells"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The grappling hook, drawn: a braided rope that whips out slack, snaps taut
// when the hook bites, and a steel hook at its end. Drawing only; the hook's
// flight and the pull are in entities.Player.

const (
	grappleRopeSegments = 16
	grappleSagPx        = 10.0 // how far a slack rope hangs at its middle, unscaled pixels
	grappleWhipPx       = 6.0  // how far the rope snakes sideways as it flies
	grappleTwangPx      = 5.0  // how far it quivers when it snaps taut
	grappleLatchFlash   = 0.3  // seconds the bite's sparks and light last
	grappleSparks       = 8
	grappleLatchShake   = 2.0
)

var (
	ropeDark  = color.NRGBA{R: 28, G: 20, B: 14, A: 255}
	ropeTan   = color.NRGBA{R: 176, G: 140, B: 92, A: 255}
	ropeLight = color.NRGBA{R: 216, G: 184, B: 126, A: 255}
	hookSteel = color.NRGBA{R: 205, G: 210, B: 222, A: 255}
	hookSpark = color.NRGBA{R: 255, G: 225, B: 160, A: 255}
)

// grappleRopeOffset is how far the rope is off the straight line between the
// player and the hook, at the share t (0 at the player, 1 at the hook) of its
// length: sideways (across the rope) and down the screen, in unscaled pixels.
// Both are zero at the two ends, so the rope always starts in the player's
// hands and ends on the hook. A flying rope hangs slack and snakes; a latched
// one quivers and pulls straight within a fraction of a second.
func grappleRopeOffset(t float64, flying bool, age, latchAge float64) (side, down float64) {
	belly := math.Sin(math.Pi * t)
	if flying {
		return belly * grappleWhipPx * math.Sin(t*9-age*28), belly * grappleSagPx
	}
	return belly * grappleTwangPx * math.Exp(-latchAge*7) * math.Sin(latchAge*55), belly * grappleSagPx * math.Exp(-latchAge*12)
}

// grappleHookPoint is the hook's world ground point. HookPos is tracked like
// an entity position (the origin corner of its cell).
func (g *Game) grappleHookPoint() coords.WorldPos {
	h := g.player.Grapple.HookPos
	return coords.WorldPos{X: h.X, Y: h.Y}.BodyCenter()
}

// noteGrappleLatch reacts, once, to the hook biting into a wall: a jolt and a
// puff of sparks.
func (g *Game) noteGrappleLatch() {
	gr := &g.player.Grapple
	if !gr.JustLatched {
		return
	}
	gr.JustLatched = false
	g.TriggerShake(grappleLatchShake)
	if g.Particles != nil && g.currentLevel != nil {
		hook := g.grappleHookPoint()
		sx, sy := g.bodyToWindow(hook.X, hook.Y)
		g.Particles.Emit(sx, sy, 6, 1.0, 0.85, 0.6)
	}
}

// appendGrappleGlow lights the floor for a moment where the hook bit.
func (g *Game) appendGrappleGlow(dst []spells.Glow) []spells.Glow {
	if g.player == nil {
		return dst
	}
	gr := &g.player.Grapple
	if !gr.Active || !gr.Pulling || gr.LatchAge >= grappleLatchFlash {
		return dst
	}
	hook := g.grappleHookPoint()
	return append(dst, spells.Glow{X: hook.X, Y: hook.Y, Radius: 3, R: 1.0, G: 0.85, B: 0.6, Strength: float32(0.8 * (1 - gr.LatchAge/grappleLatchFlash))})
}

func (g *Game) drawGrapple(target *ebiten.Image, scale, cx, cy float64) {
	if g.player == nil || !g.player.Grapple.Active {
		return
	}
	gr := &g.player.Grapple
	hook := g.grappleHookPoint()
	x0, y0 := g.bodyToScreen(g.player.BodyX(), g.player.BodyY(), scale, cx, cy)
	x1, y1 := g.bodyToScreen(hook.X, hook.Y, scale, cx, cy)
	dx, dy := x1-x0, y1-y0
	length := math.Hypot(dx, dy)
	if length < 1 {
		return
	}
	nx, ny := -dy/length, dx/length // across the rope

	var pts [grappleRopeSegments + 1][2]float32
	for i := range pts {
		t := float64(i) / grappleRopeSegments
		side, down := grappleRopeOffset(t, gr.Hooking, gr.Age, gr.LatchAge)
		pts[i][0] = float32(x0 + dx*t + nx*side*scale)
		pts[i][1] = float32(y0 + dy*t + ny*side*scale + down*scale)
	}

	// Rope: a dark outline, then the strands, alternating like a braid.
	for i := 0; i < grappleRopeSegments; i++ {
		vector.StrokeLine(target, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], float32(4.5*scale), ropeDark, true)
	}
	for i := 0; i < grappleRopeSegments; i++ {
		col := ropeTan
		if i%2 == 1 {
			col = ropeLight
		}
		vector.StrokeLine(target, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], float32(2.2*scale), col, true)
	}

	// A pulse runs down the taut rope from the hook to the player.
	if gr.Pulling {
		t := 1 - math.Mod(gr.LatchAge*2.5, 1)
		i := min(int(t*grappleRopeSegments), grappleRopeSegments)
		spells.DrawSoftDot(target, float64(pts[i][0]), float64(pts[i][1]), 6*scale, ropeLight, 0.7)
	}

	// The hook: a shank along the rope's last stretch and two barbs swept back.
	hx, hy := float64(pts[grappleRopeSegments][0]), float64(pts[grappleRopeSegments][1])
	ux := hx - float64(pts[grappleRopeSegments-1][0])
	uy := hy - float64(pts[grappleRopeSegments-1][1])
	if ul := math.Hypot(ux, uy); ul > 0 {
		ux, uy = ux/ul, uy/ul
	} else {
		ux, uy = dx/length, dy/length
	}
	tipX, tipY := hx+ux*3*scale, hy+uy*3*scale
	for pass := 0; pass < 2; pass++ {
		col, grow := ropeDark, float32(2*scale)
		if pass == 1 {
			col, grow = hookSteel, 0
		}
		vector.StrokeLine(target, float32(hx-ux*7*scale), float32(hy-uy*7*scale), float32(tipX), float32(tipY), float32(2.6*scale)+grow, col, true)
		for _, turn := range [2]float64{2.35, -2.35} {
			c, s := math.Cos(turn), math.Sin(turn)
			bx, by := ux*c-uy*s, ux*s+uy*c
			vector.StrokeLine(target, float32(tipX), float32(tipY), float32(tipX+bx*8*scale), float32(tipY+by*8*scale), float32(2*scale)+grow, col, true)
		}
	}
	spells.DrawSoftDot(target, tipX, tipY, 5*scale, hookSteel, 0.5)

	// The bite: a flash and sparks off the wall.
	if gr.Pulling && gr.LatchAge < grappleLatchFlash {
		k := gr.LatchAge / grappleLatchFlash
		spells.DrawSoftDot(target, tipX, tipY, (10+22*k)*scale, hookSpark, (1-k)*(1-k))
		for i := 0; i < grappleSparks; i++ {
			a := 2*math.Pi*float64(i)/grappleSparks + float64(i*i)*0.7
			d := (4 + 18*k) * scale
			l := 6 * (1 - k) * scale
			ca, sa := math.Cos(a), math.Sin(a)
			col := hookSpark
			col.A = uint8(255 * (1 - k))
			vector.StrokeLine(target, float32(tipX+ca*d), float32(tipY+sa*d), float32(tipX+ca*(d+l)), float32(tipY+sa*(d+l)), float32(1.4*scale), col, true)
		}
	}
}
