package game

import (
	"dungeoneer/entities"
	"dungeoneer/levels"
	"dungeoneer/spells"
	"math"
	"strings"
	"time"
)

// Dynamic lighting. Every tile the player can see is drawn at
//
//	ambient + the player's own light + the light props that reach it
//
// as a colour multiplier on its sprites and on whatever stands on it. Light
// props (sprite IDs starting "prop_light_") are found by scanning the level,
// so any level that has them is lit: a generated floor, a side layer, a
// hand-built map. Which tiles a prop reaches is worked out once per level
// (walls and standing props cast shadows); each frame only its flicker is
// applied, so the per-frame cost is one pass over a few dozen short lists and
// no allocation.
//
// Tiles that are remembered but not in view keep their flat fog-of-war dimming.
// The dev full-bright mode is unlit. The hub is lit although all of it is in
// view (it sets FullBright so nothing is hidden by fog of war).

const (
	torchRadius       = 5.5 // tiles a light prop reaches
	playerLightRadius = 7.0 // tiles the player's own light reaches
	playerLightPower  = 0.6
	lightMax          = 1.25 // brightest colour multiplier, a little over full
)

// ambient is the light in a visible place no source reaches: dim and cold.
var ambientLight = [3]float32{0.30, 0.32, 0.42}

// hubAmbientLight is the same for the hub.
var hubAmbientLight = [3]float32{0.30, 0.31, 0.40}

type litTile struct {
	idx int32   // tile index (y*W + x)
	w   float32 // strength at that tile, 0..1
}

type floorLight struct {
	x, y    int // tile the light stands on
	r, g, b float32
	phase   float64
	flick   float32 // this frame's flicker, about 0.7..1
	lit     []litTile
}

// lightColor returns the colour of a light prop.
func lightColor(id string) (float32, float32, float32) {
	switch {
	case id == propLightPrefix+"glyph":
		return 0.40, 0.85, 1.0 // cold rune light
	case strings.EqualFold(id, "portal"):
		return 0.62, 0.42, 1.0 // the hub portal: violet
	}
	return 0.95, 0.58, 0.24 // fire
}

// lightingOn reports whether the current view is lit dynamically.
func (g *Game) lightingOn() bool {
	return (g.IsInHub || !g.FullBright) && g.currentLevel != nil
}

// ambient returns the light in a visible place no source reaches. The hub has
// its own value so it can be tuned apart from the floors.
func (g *Game) ambient() [3]float32 {
	if g.IsInHub {
		return hubAmbientLight
	}
	return ambientLight
}

// rebuildLights finds the light props on the current level and works out
// which tiles each one reaches.
func (g *Game) rebuildLights() {
	lvl := g.currentLevel
	g.lightLevel = lvl
	g.lights = g.lights[:0]
	g.rebuildDepthMask() // props and walls are settled whenever lights are rebuilt
	if lvl == nil {
		return
	}
	if need := lvl.W * lvl.H * 3; len(g.lightBuf) != need {
		g.lightBuf = make([]float32, need)
	}
	reach := int(math.Ceil(torchRadius))
	for ly := 0; ly < lvl.H; ly++ {
		for lx := 0; lx < lvl.W; lx++ {
			t := lvl.Tiles[ly][lx]
			if t == nil {
				continue
			}
			for _, s := range t.Sprites {
				if !isLightProp(s.ID) {
					continue
				}
				l := floorLight{x: lx, y: ly, flick: 1, phase: float64(lx*7+ly*13) * 0.61}
				l.r, l.g, l.b = lightColor(s.ID)
				l.lit = litTilesFrom(lvl, lx, ly, reach)
				g.lights = append(g.lights, l)
				break
			}
		}
	}
	// A lore object glows until it has been read.
	for _, n := range g.NPCs {
		id := loreObjectEntry(n)
		if id == "" || (g.Meta != nil && IsLoreUnlocked(g.Meta, id)) {
			continue
		}
		l := floorLight{x: n.TileX, y: n.TileY, flick: 1, phase: float64(n.TileX*7+n.TileY*13) * 0.61}
		l.r, l.g, l.b = loreObjectLight[0], loreObjectLight[1], loreObjectLight[2]
		l.lit = litTilesFrom(lvl, n.TileX, n.TileY, reach)
		g.lights = append(g.lights, l)
	}
}

// litTilesFrom returns the tiles within reach of a light on (lx, ly) that it
// has a clear line to, with the strength of the light on each.
func litTilesFrom(lvl *levels.Level, lx, ly, reach int) []litTile {
	var out []litTile
	for y := ly - reach; y <= ly+reach; y++ {
		for x := lx - reach; x <= lx+reach; x++ {
			if x < 0 || y < 0 || x >= lvl.W || y >= lvl.H {
				continue
			}
			dx, dy := float64(x-lx), float64(y-ly)
			k := 1 - (dx*dx+dy*dy)/(torchRadius*torchRadius)
			if k <= 0 || !entities.LineClear(lvl, lx, ly, x, y) {
				continue
			}
			out = append(out, litTile{idx: int32(y*lvl.W + x), w: float32(k * k)})
		}
	}
	return out
}

// updateLighting refreshes the light props' contribution for this frame.
func (g *Game) updateLighting() {
	if !g.lightingOn() {
		return
	}
	if g.lightLevel != g.currentLevel {
		g.rebuildLights()
	}
	clear(g.lightBuf)
	t := float64(time.Now().UnixNano()%int64(time.Hour)) / 1e9
	for i := range g.lights {
		l := &g.lights[i]
		f := float32(0.86 + 0.09*math.Sin(t*7.3+l.phase) + 0.05*math.Sin(t*17.1+l.phase*2.7))
		l.flick = f
		for _, lt := range l.lit {
			j, w := int(lt.idx)*3, lt.w*f
			g.lightBuf[j] += w * l.r
			g.lightBuf[j+1] += w * l.g
			g.lightBuf[j+2] += w * l.b
		}
	}
	g.addSpellGlows()
}

// addSpellGlows adds the light of every live spell that throws any
// (spells.Glower) to this frame's light buffer. Unlike a torch, a spell
// moves, so the tiles it reaches are worked out each frame; its reach is a
// few tiles, so that is cheap.
func (g *Game) addSpellGlows() {
	g.glowBuf = g.glowBuf[:0]
	for _, sp := range g.ActiveSpells {
		if gl, ok := sp.(spells.Glower); ok {
			g.glowBuf = gl.AppendGlows(g.glowBuf)
		}
	}
	g.glowBuf = g.appendGrappleGlow(g.glowBuf)
	lvl := g.currentLevel
	for _, gl := range g.glowBuf {
		if gl.Strength <= 0 || gl.Radius <= 0 {
			continue
		}
		ox, oy := int(math.Floor(gl.X)), int(math.Floor(gl.Y))
		// A spell that ends inside a wall (a fireball's burst) still lights
		// what is around it; one in the open is blocked by walls like a torch.
		open := lvl.IsWalkable(ox, oy)
		reach := int(math.Ceil(gl.Radius))
		for y := oy - reach; y <= oy+reach; y++ {
			for x := ox - reach; x <= ox+reach; x++ {
				if x < 0 || y < 0 || x >= lvl.W || y >= lvl.H {
					continue
				}
				dx, dy := float64(x)+0.5-gl.X, float64(y)+0.5-gl.Y
				k := 1 - (dx*dx+dy*dy)/(gl.Radius*gl.Radius)
				if k <= 0 || (open && !entities.LineClear(lvl, ox, oy, x, y)) {
					continue
				}
				j, w := (y*lvl.W+x)*3, float32(k*k)*gl.Strength
				g.lightBuf[j] += w * gl.R
				g.lightBuf[j+1] += w * gl.G
				g.lightBuf[j+2] += w * gl.B
			}
		}
	}
}

// A groundMark is a scorch a spell left on the floor. It fades over its life.
type groundMark struct {
	x, y, radius float64
	age          float64
}

const (
	groundMarkLife  = 4.0 // seconds
	groundMarkAlpha = 0.6
	groundMarkMax   = 48
)

// collectGroundMark records the mark of a spell that has just struck, and
// shakes the view a little for the ones that land hard: a lightning strike,
// the player's fireball, the slam that ends the slash combo.
func (g *Game) collectGroundMark(sp spells.Spell) {
	mk, ok := sp.(spells.GroundMarker)
	if !ok {
		return
	}
	x, y, r, ok := mk.TakeGroundMark()
	if !ok {
		return
	}
	switch s := sp.(type) {
	case *spells.LightningStrike:
		g.TriggerShake(2)
	case *spells.Fireball:
		if !s.MonsterCast {
			g.TriggerShake(2)
		}
	case *spells.SlashArc:
		g.TriggerShake(2.5)
	}
	if len(g.groundMarks) >= groundMarkMax {
		copy(g.groundMarks, g.groundMarks[1:])
		g.groundMarks = g.groundMarks[:len(g.groundMarks)-1]
	}
	g.groundMarks = append(g.groundMarks, groundMark{x: x, y: y, radius: r})
}

// updateGroundMarks ages the marks and drops the ones that have faded.
func (g *Game) updateGroundMarks(dt float64) {
	kept := g.groundMarks[:0]
	for _, m := range g.groundMarks {
		if m.age += dt; m.age < groundMarkLife {
			kept = append(kept, m)
		}
	}
	g.groundMarks = kept
}

// lightAt returns the colour multiplier for something standing at the world
// point (wx, wy). It is 1, 1, 1 wherever lighting is off.
func (g *Game) lightAt(wx, wy float64) (float32, float32, float32) {
	if !g.lightingOn() || g.lightLevel != g.currentLevel {
		return 1, 1, 1
	}
	amb := g.ambient()
	r, gr, b := amb[0], amb[1], amb[2]
	if g.player != nil {
		c := g.player.Pos().BodyCenter()
		dx, dy := wx-c.X, wy-c.Y
		if k := 1 - (dx*dx+dy*dy)/(playerLightRadius*playerLightRadius); k > 0 {
			p := float32(k * playerLightPower)
			r, gr, b = r+p, gr+p*0.96, b+p*0.88
		}
	}
	tx, ty := int(math.Floor(wx)), int(math.Floor(wy))
	if tx >= 0 && ty >= 0 && tx < g.currentLevel.W && ty < g.currentLevel.H {
		j := (ty*g.currentLevel.W + tx) * 3
		r, gr, b = r+g.lightBuf[j], gr+g.lightBuf[j+1], b+g.lightBuf[j+2]
	}
	return min(r, lightMax), min(gr, lightMax), min(b, lightMax)
}

// tileLight is lightAt for the middle of a tile.
func (g *Game) tileLight(x, y int) (float32, float32, float32) {
	return g.lightAt(float64(x)+0.5, float64(y)+0.5)
}
