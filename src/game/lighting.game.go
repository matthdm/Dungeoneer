package game

import (
	"dungeoneer/entities"
	"dungeoneer/levels"
	"math"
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
// The hub and the dev full-bright mode are unlit.

const (
	torchRadius       = 5.5 // tiles a light prop reaches
	playerLightRadius = 7.0 // tiles the player's own light reaches
	playerLightPower  = 0.6
	lightMax          = 1.25 // brightest colour multiplier, a little over full
)

// ambient is the light in a visible place no source reaches: dim and cold.
var ambientLight = [3]float32{0.30, 0.32, 0.42}

type litTile struct {
	idx int32   // tile index (y*W + x)
	w   float32 // strength at that tile, 0..1
}

type floorLight struct {
	r, g, b float32
	phase   float64
	lit     []litTile
}

// lightColor returns the colour of a light prop.
func lightColor(id string) (float32, float32, float32) {
	if id == propLightPrefix+"glyph" {
		return 0.40, 0.85, 1.0 // cold rune light
	}
	return 0.95, 0.58, 0.24 // fire
}

// lightingOn reports whether the current view is lit dynamically.
func (g *Game) lightingOn() bool {
	return !g.FullBright && !g.IsInHub && g.currentLevel != nil
}

// rebuildLights finds the light props on the current level and works out
// which tiles each one reaches.
func (g *Game) rebuildLights() {
	lvl := g.currentLevel
	g.lightLevel = lvl
	g.lights = g.lights[:0]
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
				l := floorLight{phase: float64(lx*7+ly*13) * 0.61}
				l.r, l.g, l.b = lightColor(s.ID)
				l.lit = litTilesFrom(lvl, lx, ly, reach)
				g.lights = append(g.lights, l)
				break
			}
		}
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
		for _, lt := range l.lit {
			j, w := int(lt.idx)*3, lt.w*f
			g.lightBuf[j] += w * l.r
			g.lightBuf[j+1] += w * l.g
			g.lightBuf[j+2] += w * l.b
		}
	}
}

// lightAt returns the colour multiplier for something standing at the world
// point (wx, wy). It is 1, 1, 1 wherever lighting is off.
func (g *Game) lightAt(wx, wy float64) (float32, float32, float32) {
	if !g.lightingOn() || g.lightLevel != g.currentLevel {
		return 1, 1, 1
	}
	r, gr, b := ambientLight[0], ambientLight[1], ambientLight[2]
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
