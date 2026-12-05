package game

import (
	"dungeoneer/coords"
	"dungeoneer/levels"
	"dungeoneer/spells"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// The depth pass: drawing-only cues that make the floor read as a lit,
// three-dimensional place. Nothing here changes a rule of play.
//
//   - Contact shadows: a soft dark band on the floor along the foot of every
//     wall, and a blob under every standing prop.
//   - Body shadows: a blob under the player, monsters, NPCs, chests, loot and
//     projectiles, pushed away from the nearest light.
//   - Torch glow: an additive halo over each light prop.
//   - Tall walls: a wall with only rock behind it is drawn two cells high.
//     A wall that stands between the camera and the player is faded so it
//     cannot hide them.
//   - The void: a far floor and drifting fog below the level, moving slower
//     than the camera, in place of flat black.
//   - Height in motion: a struck monster hops, a dying one is thrown up, loot
//     pops out and lands. The shadow stays on the floor.
//
// Every point is projected through coords.GroundToIso (groundToScreen here);
// height is applied in screen space, as the coordinate invariant requires.
// The pass is off in the hub and in the dev full-bright mode.

const (
	contactShadowAlpha = 0.62 // darkest edge of the band at a wall's foot
	contactShadowDepth = 0.5 // how far the band reaches into the tile, in tiles

	bodyShadowAlpha = 0.8
	shadowPushTiles = 0.30 // farthest a shadow is pushed away from a light

	glowRadiusTiles = 1.1
	glowAlpha       = 0.22

	nearWallAlpha = 0.35 // opacity of a wall standing in front of the player

	hitHopPx   = 5.0  // how high a struck monster hops
	deathHopPx = 12.0 // how high a dying monster is thrown
	lootPopPx  = 18.0 // how high new loot pops
	lootPopLen = 26   // ticks a loot pop lasts
)

// Bits of Game.depthMask, one byte per tile.
const (
	maskWallNE uint8 = 1 << iota // wall at (x, y-1): up-right on screen
	maskWallNW                   // wall at (x-1, y): up-left
	maskWallSE                   // wall at (x+1, y)
	maskWallSW                   // wall at (x, y+1)
	maskProp                     // a standing prop is on this tile
	maskTall                     // this wall is drawn two cells high
	maskWall                     // this tile is a wall
)

var (
	depthBlob  *ebiten.Image // soft ellipse, one tile across
	depthGlow  *ebiten.Image // soft disc for additive light
	depthWhite *ebiten.Image // 1×1, for vertex-coloured triangles
	voidFloor  *ebiten.Image // far floor lattice, tileable
	voidFog    *ebiten.Image // fog, tileable
)

const voidTexSize = 256

func init() {
	depthWhite = ebiten.NewImage(1, 1)
	depthWhite.Fill(color.White)

	depthBlob = softDisc(64, 32, 3)
	depthGlow = softDisc(128, 128, 0.5)

	noise := tileableNoise(voidTexSize, 4, 0x5eed)
	fogPix := make([]byte, voidTexSize*voidTexSize*4)
	floorPix := make([]byte, voidTexSize*voidTexSize*4)
	for y := 0; y < voidTexSize; y++ {
		for x := 0; x < voidTexSize; x++ {
			i := (y*voidTexSize + x) * 4
			n := noise[y*voidTexSize+x]

			// Fog: cold and very dark, thicker where the noise is high.
			f := n * n
			fogPix[i], fogPix[i+1], fogPix[i+2], fogPix[i+3] = byte(15*f), byte(18*f), byte(34*f), 255

			// Far floor: the lines of an isometric tile lattice (64×32, the
			// same shape as the real floor), visible only in patches.
			u := float64(x)/64 + float64(y)/32
			v := float64(x)/64 - float64(y)/32
			du := math.Abs(u - math.Round(u))
			dv := math.Abs(v - math.Round(v))
			line := math.Max(0, 1-math.Min(du, dv)/0.05)
			patch := noise[((y+97)%voidTexSize)*voidTexSize+(x+53)%voidTexSize]
			patch = math.Max(0, patch-0.35) / 0.65
			l := line*patch*0.9 + patch*0.25
			floorPix[i], floorPix[i+1], floorPix[i+2], floorPix[i+3] = byte(26*l), byte(30*l), byte(46*l), 255
		}
	}
	voidFog = ebiten.NewImage(voidTexSize, voidTexSize)
	voidFog.WritePixels(fogPix)
	voidFloor = ebiten.NewImage(voidTexSize, voidTexSize)
	voidFloor.WritePixels(floorPix)
}

// softDisc returns a white w×h ellipse whose alpha falls from 1 at the centre
// to 0 at the rim. A higher power keeps the centre fuller.
func softDisc(w, h int, power float64) *ebiten.Image {
	pix := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) + 0.5 - float64(w)/2) / (float64(w) / 2)
			dy := (float64(y) + 0.5 - float64(h)/2) / (float64(h) / 2)
			a := 1 - math.Sqrt(dx*dx+dy*dy)
			if a <= 0 {
				continue
			}
			v := byte(255 * math.Pow(a, 1/power))
			i := (y*w + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, v, v // premultiplied
		}
	}
	img := ebiten.NewImage(w, h)
	img.WritePixels(pix)
	return img
}

// tileableNoise returns size×size values in 0..1 of smooth noise that wraps
// at the edges, summed over the given number of octaves.
func tileableNoise(size, octaves int, seed uint32) []float64 {
	out := make([]float64, size*size)
	hash := func(x, y, period int, s uint32) float64 {
		x, y = ((x%period)+period)%period, ((y%period)+period)%period
		h := uint32(x)*374761393 + uint32(y)*668265263 + s*2246822519
		h = (h ^ (h >> 13)) * 1274126177
		return float64((h^(h>>16))&0xffff) / 65535
	}
	amp, total := 1.0, 0.0
	for o := 0; o < octaves; o++ {
		period := 4 << o // lattice cells across the texture
		cell := float64(size) / float64(period)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				fx, fy := float64(x)/cell, float64(y)/cell
				x0, y0 := int(fx), int(fy)
				tx, ty := fx-float64(x0), fy-float64(y0)
				tx, ty = tx*tx*(3-2*tx), ty*ty*(3-2*ty)
				s := seed + uint32(o)
				a := hash(x0, y0, period, s)*(1-tx) + hash(x0+1, y0, period, s)*tx
				b := hash(x0, y0+1, period, s)*(1-tx) + hash(x0+1, y0+1, period, s)*tx
				out[y*size+x] += (a*(1-ty) + b*ty) * amp
			}
		}
		total += amp
		amp /= 2
	}
	for i := range out {
		out[i] /= total
	}
	return out
}

// depthOn reports whether the depth pass is drawn.
func (g *Game) depthOn() bool {
	return (g.IsInHub || !g.FullBright) && g.currentLevel != nil
}

// isWallTile reports whether the tile is a standing wall: closed, and drawn
// with a wall sprite. Doors and props are not walls.
func isWallTile(lvl *levels.Level, x, y int) bool {
	t := lvl.Tile(x, y)
	if t == nil || t.IsWalkable {
		return false
	}
	for _, s := range t.Sprites {
		if strings.Contains(strings.ToLower(s.ID), "wall") {
			return true
		}
	}
	return false
}

// rebuildDepthMask works out, once per level, where walls meet floor, which
// tiles hold a standing prop and which walls may be drawn tall.
func (g *Game) rebuildDepthMask() {
	lvl := g.currentLevel
	g.depthLevel = lvl
	if lvl == nil {
		return
	}
	if need := lvl.W * lvl.H; len(g.depthMask) != need {
		g.depthMask = make([]uint8, need)
	} else {
		clear(g.depthMask)
	}
	for y := 0; y < lvl.H; y++ {
		for x := 0; x < lvl.W; x++ {
			t := lvl.Tiles[y][x]
			if t == nil {
				continue
			}
			var m uint8
			if isWallTile(lvl, x, y) {
				m = maskWall
				if wallMayBeTall(lvl, x, y) {
					m |= maskTall
				}
			} else {
				if isWallTile(lvl, x, y-1) {
					m |= maskWallNE
				}
				if isWallTile(lvl, x-1, y) {
					m |= maskWallNW
				}
				if isWallTile(lvl, x+1, y) {
					m |= maskWallSE
				}
				if isWallTile(lvl, x, y+1) {
					m |= maskWallSW
				}
				for _, s := range t.Sprites {
					if strings.HasPrefix(s.ID, propStatuePrefix) {
						m |= maskProp
					}
				}
			}
			g.depthMask[y*lvl.W+x] = m
		}
	}
}

// wallMayBeTall reports whether a second cell stacked on the wall at (x, y)
// would hide nothing: every tile its upper cell is drawn over must be solid.
// A cell is half a tile-width high on screen, which is one tile back along
// each axis, so the upper cell covers the tiles one and two steps behind.
func wallMayBeTall(lvl *levels.Level, x, y int) bool {
	for _, d := range [6][2]int{{-1, 0}, {0, -1}, {-1, -1}, {-2, -1}, {-1, -2}, {-2, -2}} {
		if lvl.IsPassable(x+d[0], y+d[1]) {
			return false
		}
	}
	return true
}

// wallHidesBody reports whether a wall cell on tile (wx, wy) is drawn over a
// body standing at the world point (bx, by). Along the view axis (x+y) a
// body is about three tiles tall on screen; across it (x-y) a wall cell and
// a body overlap within about a tile and a half.
func wallHidesBody(wx, wy int, bx, by float64) bool {
	cx, cy := float64(wx)+0.5, float64(wy)+0.5
	ahead := (cx + cy) - (bx + by)
	across := math.Abs((cx - cy) - (bx - by))
	return ahead > 0 && ahead <= 3 && across < 1.4
}

// drawVoid fills the view with the far floor and the fog below the level.
func (g *Game) drawVoid(target *ebiten.Image) {
	t := float64(time.Now().UnixNano()%int64(time.Hour)) / 1e9
	g.drawVoidLayer(target, voidFloor, 0.30, 0, 0, false)
	g.drawVoidLayer(target, voidFog, 0.55, t*5, t*2, true)
}

func (g *Game) drawVoidLayer(target *ebiten.Image, tex *ebiten.Image, parallax, driftX, driftY float64, additive bool) {
	const s = voidTexSize
	ox := math.Mod(-g.camX*parallax-driftX, s)
	oy := math.Mod(g.camY*parallax-driftY, s)
	if ox > 0 {
		ox -= s
	}
	if oy > 0 {
		oy -= s
	}
	var op ebiten.DrawImageOptions
	if additive {
		op.Blend = ebiten.BlendLighter
	}
	for y := oy; y < float64(g.h); y += s {
		for x := ox; x < float64(g.w); x += s {
			op.GeoM.Reset()
			op.GeoM.Translate(x, y)
			target.DrawImage(tex, &op)
		}
	}
}

// drawContactShadows darkens the floor along the foot of each wall.
func (g *Game) drawContactShadows(target *ebiten.Image, scale, cx, cy float64) {
	lvl := g.currentLevel
	if g.depthLevel != lvl {
		g.rebuildDepthMask()
	}
	g.shadowVerts = g.shadowVerts[:0]
	g.shadowIdx = g.shadowIdx[:0]
	pad := float64(lvl.TileSize) * scale
	for y := 0; y < lvl.H; y++ {
		for x := 0; x < lvl.W; x++ {
			m := g.depthMask[y*lvl.W+x] & (maskWallNE | maskWallNW | maskWallSE | maskWallSW)
			if m == 0 || !g.isTileVisible(x, y) {
				continue
			}
			sx, sy := g.groundToScreen(float64(x)+0.5, float64(y)+0.5, scale, cx, cy)
			if sx < -pad || sy < -pad || sx > float64(g.w)+pad || sy > float64(g.h)+pad {
				continue
			}
			fx, fy := float64(x), float64(y)
			const d = contactShadowDepth
			if m&maskWallNE != 0 {
				g.shadowQuad(fx, fy, fx+1, fy, fx+1, fy+d, fx, fy+d, scale, cx, cy)
			}
			if m&maskWallNW != 0 {
				g.shadowQuad(fx, fy+1, fx, fy, fx+d, fy, fx+d, fy+1, scale, cx, cy)
			}
			if m&maskWallSE != 0 {
				g.shadowQuad(fx+1, fy, fx+1, fy+1, fx+1-d, fy+1, fx+1-d, fy, scale, cx, cy)
			}
			if m&maskWallSW != 0 {
				g.shadowQuad(fx+1, fy+1, fx, fy+1, fx, fy+1-d, fx+1, fy+1-d, scale, cx, cy)
			}
			if len(g.shadowIdx) > 60000 {
				g.flushShadowQuads(target)
			}
		}
	}
	g.flushShadowQuads(target)
}

// shadowQuad queues one band: dark along the edge a–b (at the wall), clear
// along c–d (out on the floor). The four points are world ground points.
func (g *Game) shadowQuad(ax, ay, bx, by, cx2, cy2, dx, dy, scale, cx, cy float64) {
	base := uint16(len(g.shadowVerts))
	pts := [4][2]float64{{ax, ay}, {bx, by}, {cx2, cy2}, {dx, dy}}
	for i, p := range pts {
		sx, sy := g.groundToScreen(p[0], p[1], scale, cx, cy)
		a := float32(contactShadowAlpha)
		if i >= 2 {
			a = 0
		}
		g.shadowVerts = append(g.shadowVerts, ebiten.Vertex{
			DstX: float32(sx), DstY: float32(sy), SrcX: 0.5, SrcY: 0.5,
			ColorR: 0, ColorG: 0, ColorB: 0, ColorA: a,
		})
	}
	g.shadowIdx = append(g.shadowIdx, base, base+1, base+2, base, base+2, base+3)
}

func (g *Game) flushShadowQuads(target *ebiten.Image) {
	if len(g.shadowIdx) > 0 {
		target.DrawTriangles(g.shadowVerts, g.shadowIdx, depthWhite, nil)
	}
	g.shadowVerts = g.shadowVerts[:0]
	g.shadowIdx = g.shadowIdx[:0]
}

// shadowPush returns how far, in tiles, the shadow of something standing at
// (wx, wy) is pushed, and how strongly the nearest light throws it (0..1).
// With no light in reach the shadow sits directly underneath.
func (g *Game) shadowPush(wx, wy float64) (dx, dy, strength float64) {
	best := torchRadius * torchRadius
	for i := range g.lights {
		l := &g.lights[i]
		ex, ey := wx-(float64(l.x)+0.5), wy-(float64(l.y)+0.5)
		if d2 := ex*ex + ey*ey; d2 < best && d2 > 0.01 {
			best = d2
			d := math.Sqrt(d2)
			strength = 1 - d/torchRadius
			dx, dy = ex/d*shadowPushTiles*strength, ey/d*shadowPushTiles*strength
		}
	}
	return dx, dy, strength
}

// drawBlob draws a ground shadow of the given radius (tiles) under the world
// ground point (wx, wy).
func (g *Game) drawBlob(target *ebiten.Image, wx, wy, radius, alpha, scale, cx, cy float64) {
	px, py, strength := g.shadowPush(wx, wy)
	sx, sy := g.groundToScreen(wx+px, wy+py, scale, cx, cy)
	k := radius / 0.5 * float64(g.currentLevel.TileSize) / 64 * scale
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-32, -16)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.Scale(0, 0, 0, float32(math.Min(1, alpha*(1+0.5*strength))))
	target.DrawImage(depthBlob, &op)
}

// drawScorch draws a dark mark of the given radius (tiles) on the floor at
// the world ground point (wx, wy). Unlike a shadow it does not lean away from
// lights: it is burnt into the floor.
func (g *Game) drawScorch(target *ebiten.Image, wx, wy, radius, alpha, scale, cx, cy float64) {
	sx, sy := g.groundToScreen(wx, wy, scale, cx, cy)
	k := radius / 0.5 * float64(g.currentLevel.TileSize) / 64 * scale
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-32, -16)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.Scale(0, 0, 0, float32(math.Min(1, alpha)))
	target.DrawImage(depthBlob, &op)
}

// drawGroundShadows draws the blob under every prop and body in view. They
// all lie on the floor, so they are drawn straight after it.
func (g *Game) drawGroundShadows(target *ebiten.Image, scale, cx, cy float64) {
	lvl := g.currentLevel
	// Scorches left by spells lie on the floor too, under everything else.
	for _, m := range g.groundMarks {
		if !g.isTileVisible(int(math.Floor(m.x)), int(math.Floor(m.y))) {
			continue
		}
		k := 1 - m.age/groundMarkLife
		g.drawScorch(target, m.x, m.y, m.radius, groundMarkAlpha*k*k, scale, cx, cy)
	}
	for y := 0; y < lvl.H; y++ {
		for x := 0; x < lvl.W; x++ {
			if g.depthMask[y*lvl.W+x]&maskProp != 0 && g.isTileVisible(x, y) {
				g.drawBlob(target, float64(x)+0.5, float64(y)+0.5, 0.5, bodyShadowAlpha, scale, cx, cy)
			}
		}
	}
	for _, c := range g.Chests {
		if g.isTileVisible(c.TileX, c.TileY) {
			g.drawBlob(target, float64(c.TileX)+0.5, float64(c.TileY)+0.5, 0.42, bodyShadowAlpha, scale, cx, cy)
		}
	}
	for _, d := range g.ItemDrops {
		if g.isTileVisible(d.TileX, d.TileY) {
			g.drawBlob(target, float64(d.TileX)+0.5, float64(d.TileY)+0.5, 0.2, bodyShadowAlpha*0.8, scale, cx, cy)
		}
	}
	for _, n := range g.NPCs {
		if n.Sprite != nil && g.isTileVisible(n.TileX, n.TileY) {
			c := n.Pos().BodyCenter()
			g.drawBlob(target, c.X, c.Y, 0.46, bodyShadowAlpha, scale, cx, cy)
		}
	}
	for _, m := range g.Monsters {
		if m.IsEcho || (m.IsDead && m.DyingTicks <= 0) || !g.isTileVisible(m.TileX, m.TileY) {
			continue
		}
		a := bodyShadowAlpha
		if m.IsDead {
			a *= float64(m.DyingTicks) / 30
		}
		mp := m.Anim.Pose()
		g.drawBlob(target, m.BodyX()+mp.WX, m.BodyY()+mp.WY, 0.46, a, scale, cx, cy)
	}
	if p := g.player; p != nil && !p.IsDead {
		pp := p.Anim.Pose()
		g.drawBlob(target, p.BodyX()+pp.WX, p.BodyY()+pp.WY, 0.46, bodyShadowAlpha, scale, cx, cy)
	}
	for _, mp := range g.MonsterProjectiles {
		if !mp.Finished {
			g.drawBlob(target, mp.X, mp.Y, 0.16, bodyShadowAlpha*0.7, scale, cx, cy)
		}
	}
	for _, sp := range g.ActiveSpells {
		switch s := sp.(type) {
		case *spells.Fireball:
			if !s.Finished && !s.Impact {
				g.drawBlob(target, s.X, s.Y, 0.2, bodyShadowAlpha*0.7, scale, cx, cy)
			}
		case *spells.ArcaneBolt:
			if !s.IsFinished() {
				g.drawBlob(target, s.X, s.Y, 0.14, bodyShadowAlpha*0.7, scale, cx, cy)
			}
		}
	}
}

// glowRenderable returns the additive halo of the light prop on tile (x, y),
// sorted just in front of the prop itself so nearer walls still cover it.
func (g *Game) glowRenderable(x, y int, id string, scale, cx, cy float64) Renderable {
	r, gr, b := lightColor(id)
	flick := float32(1)
	for i := range g.lights {
		if g.lights[i].x == x && g.lights[i].y == y {
			flick = g.lights[i].flick
			break
		}
	}
	ts := g.currentLevel.TileSize
	isoX, isoY := coords.GroundToIso(float64(x)+0.5, float64(y)+0.5, ts)
	isoY -= coords.BodyHeightPx(ts)
	k := glowRadiusTiles * float64(ts) / 2 / 64
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-64, -64)
	op.GeoM.Scale(k*2, k*2)
	op.GeoM.Translate(isoX, isoY)
	op.GeoM.Translate(-g.camX, g.camY)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(cx, cy)
	a := glowAlpha * flick
	op.ColorScale.Scale(r, gr, b, a)
	op.Blend = ebiten.BlendLighter
	return Renderable{Image: depthGlow, Options: op, TileX: float64(x), TileY: float64(y), DepthWeight: 0.6}
}

// hopCurve is the height of a hop that is frac (1 → 0) of the way through:
// zero at both ends, one at the top.
func hopCurve(frac float64) float64 {
	if frac <= 0 || frac >= 1 {
		return 0
	}
	return math.Sin(frac * math.Pi)
}

// monsterLiftPx is how far above the floor a monster is drawn this frame: a
// short hop when struck, a higher toss as it dies.
func monsterLiftPx(isDead bool, dyingTicks, flashTicks int) float64 {
	if isDead {
		return deathHopPx * hopCurve(float64(dyingTicks)/30)
	}
	if flashTicks > 15 {
		flashTicks = 15 // a boss flashes for longer; it still hops once
	}
	return hitHopPx * hopCurve(float64(flashTicks)/15)
}

// lootLiftPx is how far above the floor a drop is drawn, age ticks after it
// appeared: up and back down once, then at rest.
func lootLiftPx(age int) float64 {
	if age < 0 || age >= lootPopLen {
		return 0
	}
	return lootPopPx * hopCurve(1-float64(age)/lootPopLen)
}
