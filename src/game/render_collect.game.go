package game

import (
	"dungeoneer/coords"
	"dungeoneer/entities"
	"dungeoneer/tiles"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

var itemSparkle *ebiten.Image

func init() {
	itemSparkle = ebiten.NewImage(5, 5)
	white := color.NRGBA{255, 255, 255, 255}
	itemSparkle.Set(2, 0, white)
	itemSparkle.Set(2, 1, white)
	itemSparkle.Set(2, 2, white)
	itemSparkle.Set(2, 3, white)
	itemSparkle.Set(2, 4, white)
	itemSparkle.Set(0, 2, white)
	itemSparkle.Set(1, 2, white)
	itemSparkle.Set(3, 2, white)
	itemSparkle.Set(4, 2, white)
}

// collectRenderables gathers renderables for the current frame.
func (g *Game) collectRenderables(scale, cx, cy float64) []Renderable {
	var r []Renderable
	r = append(r, g.collectTileRenderables(scale, cx, cy)...)
	r = append(r, g.collectChestRenderables(scale, cx, cy)...)
	r = append(r, g.collectItemDropRenderables(scale, cx, cy)...)
	r = append(r, g.collectExitEntityRenderables(scale, cx, cy)...)

	r = append(r, g.collectMonsterRenderables(scale, cx, cy)...)
	r = append(r, g.collectNPCRenderables(scale, cx, cy)...)
	if g.player != nil {
		r = append(r, g.collectPlayerRenderables(scale, cx, cy)...)
	}
	sortRenderables(r)
	return r
}

func (g *Game) collectTileRenderables(scale, cx, cy float64) []Renderable {
	var out []Renderable
	padding := float64(g.currentLevel.TileSize) * scale
	screenLeft := -padding
	screenTop := -padding
	screenRight := float64(g.w)
	screenBottom := float64(g.h)
	depth := g.depthOn() && g.depthLevel == g.currentLevel
	hasBody := g.player != nil && !g.player.IsDead
	var bodyX, bodyY float64
	if hasBody {
		bodyX, bodyY = g.player.BodyX(), g.player.BodyY()
	}
	for y := 0; y < g.currentLevel.H; y++ {
		for x := 0; x < g.currentLevel.W; x++ {
			tile := g.currentLevel.Tiles[y][x]
			if tile == nil {
				continue
			}
			xi, yi := g.cartesianToIso(float64(x), float64(y))
			drawX := ((xi - g.camX) * scale) + cx
			drawY := ((yi + g.camY) * scale) + cy
			if drawX < screenLeft || drawY < screenTop || drawX > screenRight || drawY > screenBottom {
				continue
			}
			inFOV := g.isTileVisible(x, y)
			wasSeen := g.SeenTiles[y][x]
			if !inFOV && !wasSeen {
				continue
			}
			lr, lg, lb := g.tileLight(x, y)
			// Depth pass: a wall in front of the player is faded, and a wall
			// with only rock behind it gets a second cell on top.
			var mask uint8
			if depth {
				mask = g.depthMask[y*g.currentLevel.W+x]
			}
			fade := mask&maskWall != 0 && hasBody && wallHidesBody(x, y, bodyX, bodyY)
			for _, s := range tile.Sprites {
				if isFloorSprite(strings.ToLower(s.ID)) {
					// A light that lies on the floor (a portal) still glows.
					if depth && inFOV && isLightProp(s.ID) {
						out = append(out, g.glowRenderable(x, y, s.ID, scale, cx, cy))
					}
					continue
				}
				op := g.getDrawOp(xi, yi, scale, cx, cy)
				if fade {
					op.ColorScale.ScaleAlpha(nearWallAlpha)
				}
				if !inFOV && wasSeen {
					op.ColorScale.Scale(0.2, 0.2, 0.2, 1.0)
				} else {
					if !isLightProp(s.ID) { // a flame is not dimmed by the dark around it
						op.ColorScale.Scale(lr, lg, lb, 1.0)
					}
					if tile.HasTag(tiles.TagVarnArena) {
						// Placeholder chain-wall tint: cold blue. Replace when chain wall art ships.
						op.ColorScale.Scale(0.72, 0.85, 1.15, 1.0)
					}
				}
				weight := depthWeightForSprite(s.ID)
				out = append(out, Renderable{
					Image:       s.Image,
					Options:     op,
					TileX:       float64(x),
					TileY:       float64(y),
					DepthWeight: weight,
				})
				if mask&maskTall != 0 && strings.Contains(strings.ToLower(s.ID), "wall") {
					// The upper cell: the same sprite one cell-height up, a
					// little darker so the wall fades into the dark above.
					up := g.getDrawOp(xi, yi-float64(g.currentLevel.TileSize/2), scale, cx, cy)
					up.ColorScale = op.ColorScale
					up.ColorScale.Scale(0.72, 0.72, 0.78, 1)
					out = append(out, Renderable{
						Image: s.Image, Options: up,
						TileX: float64(x), TileY: float64(y), DepthWeight: weight + 0.01,
					})
				}
				if depth && inFOV && isLightProp(s.ID) {
					out = append(out, g.glowRenderable(x, y, s.ID, scale, cx, cy))
				}
			}
		}
	}
	return out
}

func (g *Game) collectItemDropRenderables(scale, cx, cy float64) []Renderable {
	var out []Renderable
	for _, d := range g.ItemDrops {
		if d.Item.Icon == nil {
			continue
		}
		if d.TileX < 0 || d.TileY < 0 || d.TileX >= g.currentLevel.W || d.TileY >= g.currentLevel.H {
			continue
		}
		inFOV := g.isTileVisible(d.TileX, d.TileY)
		wasSeen := g.SeenTiles[d.TileY][d.TileX]
		if !inFOV && !wasSeen {
			continue
		}
		xi, yi := g.cartesianToIso(float64(d.TileX), float64(d.TileY))
		b := d.Item.Icon.Bounds()
		w := float64(b.Dx())
		h := float64(b.Dy())
		ts := float64(g.currentLevel.TileSize)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(0.5, 0.5)
		op.GeoM.Translate(-w/4+ts/2, ts/4-h/4)
		lift := 0.0
		if d.BornTick > 0 && g.depthOn() {
			lift = lootLiftPx(g.gameTick - d.BornTick)
		}
		op.GeoM.Translate(xi, yi-lift)
		op.GeoM.Translate(-g.camX, g.camY)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(cx, cy)
		phase := 0.8 + 0.2*math.Sin(float64(time.Now().UnixNano()%1e9)/1e9*2*math.Pi)
		if inFOV {
			p := float32(phase)
			lr, lg, lb := g.tileLight(d.TileX, d.TileY)
			op.ColorScale.Scale(p*lr, p*lg, p*lb, 1)
		} else if wasSeen {
			op.ColorScale.Scale(0.2, 0.2, 0.2, 1)
		}
		out = append(out, Renderable{
			Image:       d.Item.Icon,
			Options:     op,
			TileX:       float64(d.TileX),
			TileY:       float64(d.TileY),
			DepthWeight: 0.3,
		})
		if inFOV {
			spark := &ebiten.DrawImageOptions{}
			spark.GeoM.Translate(-2+ts/2, ts/4-h/4-4)
			spark.GeoM.Translate(xi, yi)
			spark.GeoM.Translate(-g.camX, g.camY)
			spark.GeoM.Scale(scale, scale)
			spark.GeoM.Translate(cx, cy)
			spark.ColorScale.Scale(1, 1, 1, float32(0.6+0.4*phase))
			out = append(out, Renderable{
				Image:       itemSparkle,
				Options:     spark,
				TileX:       float64(d.TileX),
				TileY:       float64(d.TileY),
				DepthWeight: 0.31,
			})
		}
	}
	return out
}

func (g *Game) collectExitEntityRenderables(scale, cx, cy float64) []Renderable {
	if g.ExitEntity == nil || g.ExitEntity.Sprite == nil {
		return nil
	}
	e := g.ExitEntity
	if e.TileX < 0 || e.TileY < 0 || e.TileX >= g.currentLevel.W || e.TileY >= g.currentLevel.H {
		return nil
	}
	inFOV := g.isTileVisible(e.TileX, e.TileY)
	wasSeen := g.SeenTiles[e.TileY][e.TileX]
	if !inFOV && !wasSeen {
		return nil
	}
	xi, yi := g.cartesianToIso(float64(e.TileX), float64(e.TileY))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, e.BobOffset)
	op.GeoM.Translate(xi, yi)
	op.GeoM.Translate(-g.camX, g.camY)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(cx, cy)
	if inFOV {
		p := e.PulseAlpha()
		op.ColorScale.Scale(p, p, p, 1)
	} else {
		op.ColorScale.Scale(0.2, 0.2, 0.2, 1)
	}
	return []Renderable{
		{
			Image:       e.Sprite,
			Options:     op,
			TileX:       float64(e.TileX),
			TileY:       float64(e.TileY),
			DepthWeight: 0.3,
		},
	}
}

func (g *Game) collectChestRenderables(scale, cx, cy float64) []Renderable {
	var out []Renderable
	for _, c := range g.Chests {
		if c.Sprite == nil {
			continue
		}
		if c.TileX < 0 || c.TileY < 0 || c.TileX >= g.currentLevel.W || c.TileY >= g.currentLevel.H {
			continue
		}
		inFOV := g.isTileVisible(c.TileX, c.TileY)
		wasSeen := g.SeenTiles[c.TileY][c.TileX]
		if !inFOV && !wasSeen {
			continue
		}
		xi, yi := g.cartesianToIso(float64(c.TileX), float64(c.TileY))
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(xi, yi)
		op.GeoM.Translate(-g.camX, g.camY)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(cx, cy)

		// Tint by variant when in FOV; dim when only seen.
		if inFOV {
			r, gv, b := chestTint(c.Variant, c.Opened)
			lr, lg, lb := g.tileLight(c.TileX, c.TileY)
			op.ColorScale.Scale(r*lr, gv*lg, b*lb, 1)
		} else {
			op.ColorScale.Scale(0.2, 0.2, 0.2, 1)
		}
		out = append(out, Renderable{
			Image:       c.Sprite,
			Options:     op,
			TileX:       float64(c.TileX),
			TileY:       float64(c.TileY),
			DepthWeight: 0.3,
		})
	}
	return out
}

// chestTint returns RGB multipliers for a chest variant. Opened chests are dimmed.
func chestTint(variant string, opened bool) (float32, float32, float32) {
	if opened {
		return 0.45, 0.35, 0.25
	}
	switch variant {
	case entities.ChestGold:
		return 1.0, 0.85, 0.3
	case entities.ChestIron:
		return 0.75, 0.85, 1.0
	case entities.ChestLocked:
		return 0.9, 0.4, 0.9
	default: // wooden
		return 1.0, 0.75, 0.5
	}
}

func (g *Game) collectPlayerRenderables(scale, cx, cy float64) []Renderable {
	if g.player == nil || g.player.IsDead {
		return nil
	}
	ts := g.currentLevel.TileSize
	out := g.collectGhostRenderables(scale, cx, cy)
	sx, sy := g.player.Pos().RenderIso(ts, 0)
	op := &ebiten.DrawImageOptions{}
	if g.player.IsDashing {
		op.ColorScale.Scale(1.3, 1.3, 1.3, 1)
	}
	pose := g.player.Anim.Pose()
	if g.player.IsDashing {
		// Stretched along the dash, low to the ground.
		pose.ScaleX += 0.18
		pose.ScaleY -= 0.10
		pose.Lean += 0.3 * (g.player.LastMoveDirX - g.player.LastMoveDirY) / math.Sqrt2
	}
	dx, dy := applyPose(op, g.player.Sprite, pose, ts)
	op.GeoM.Translate(sx+dx, sy+dy)
	op.GeoM.Translate(-g.camX, g.camY)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(cx, cy)
	return append(out, []Renderable{
		{
			Image:       g.player.Sprite,
			Options:     op,
			TileX:       g.player.MoveController.InterpX,
			TileY:       g.player.MoveController.InterpY,
			DepthWeight: 0.5,
		},
	}...)
}

// collectGhostRenderables draws the player's afterimages: the sprite as it
// was posed, tinted and fading, sorted into the scene like the player.
func (g *Game) collectGhostRenderables(scale, cx, cy float64) []Renderable {
	if len(g.ghosts) == 0 {
		return nil
	}
	ts := g.currentLevel.TileSize
	out := make([]Renderable, 0, len(g.ghosts)+1)
	for i := range g.ghosts {
		gh := &g.ghosts[i]
		k := float32(1 - gh.age/gh.life)
		sx, sy := coords.WorldPos{X: gh.x, Y: gh.y}.RenderIso(ts, 0)
		op := &ebiten.DrawImageOptions{}
		dx, dy := applyPose(op, g.player.Sprite, gh.pose, ts)
		op.GeoM.Translate(sx+dx, sy+dy)
		op.GeoM.Translate(-g.camX, g.camY)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(cx, cy)
		a := 0.55 * k
		op.ColorScale.Scale(gh.r*a, gh.g*a, gh.b*a, a)
		op.Blend = ebiten.BlendLighter
		out = append(out, Renderable{Image: g.player.Sprite, Options: op, TileX: gh.x, TileY: gh.y, DepthWeight: 0.45})
	}
	return out
}

func (g *Game) collectMonsterRenderables(scale, cx, cy float64) []Renderable {
	var out []Renderable
	for _, m := range g.Monsters {
		if m.TileX < 0 || m.TileY < 0 || m.TileX >= g.currentLevel.W || m.TileY >= g.currentLevel.H {
			continue
		}
		// Skip fully dead monsters (DyingTicks exhausted); allow dying ones through for fade.
		if m.IsDead && m.DyingTicks <= 0 {
			continue
		}
		if !g.isTileVisible(m.TileX, m.TileY) {
			continue // monsters only render when actively in FOV, not fog-of-war
		}
		x, y := m.Pos().RenderIso(g.currentLevel.TileSize, 0)
		op := &ebiten.DrawImageOptions{}
		pose := m.Anim.Pose()
		if m.IsDead {
			// Knocked off its feet: it tips over, away from the blow, as it fades.
			side := 1.0
			if m.Anim.AimX-m.Anim.AimY > 0 {
				side = -1
			}
			pose.Rock += side * dyingTipRadians * easeOutQuad(1-float64(m.DyingTicks)/30)
		}
		dx, dy := applyPose(op, m.Sprite, pose, g.currentLevel.TileSize)
		if g.depthOn() && !m.IsEcho {
			y -= monsterLiftPx(m.IsDead, m.DyingTicks, m.FlashTicksLeft)
		}
		op.GeoM.Translate(x+dx, y+dy)
		op.GeoM.Translate(-g.camX, g.camY)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(cx, cy)
		if !m.IsEcho {
			lr, lg, lb := g.lightAt(m.BodyX(), m.BodyY())
			op.ColorScale.Scale(lr, lg, lb, 1)
		}
		// Winding up an attack: redden as the strike approaches.
		if w := float32(m.WindupProgress()); w > 0 {
			op.ColorScale.Scale(1, 1-0.55*w, 1-0.55*w, 1)
		}
		if m.IsEcho {
			// Ghost tint: blue-purple, alpha ~0.6 with 2 Hz flicker.
			flicker := float32(0.1 * math.Sin(float64(time.Now().UnixNano())/1e9*2*math.Pi*2.0))
			alpha := float32(0.6) + flicker
			op.ColorScale.Scale(0.4, 0.5, 1.0, alpha)
		}
		// Dying: fade alpha from 1 → 0 over 30 ticks.
		if m.IsDead && m.DyingTicks > 0 {
			alpha := float32(m.DyingTicks) / 30.0
			op.ColorScale.ScaleAlpha(alpha)
		}
		out = append(out, Renderable{
			Image:       m.Sprite,
			Options:     op,
			TileX:       m.InterpX,
			TileY:       m.InterpY,
			DepthWeight: 0.5,
		})
	}
	return out
}

func (g *Game) collectNPCRenderables(scale, cx, cy float64) []Renderable {
	var out []Renderable
	for _, n := range g.NPCs {
		if n.Sprite == nil {
			continue
		}
		if n.TileX < 0 || n.TileY < 0 || n.TileX >= g.currentLevel.W || n.TileY >= g.currentLevel.H {
			continue
		}
		if !g.isTileVisible(n.TileX, n.TileY) {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		var x, y float64
		if npcIsAlive(n) {
			x, y = n.Pos().RenderIso(g.currentLevel.TileSize, 0)
			dx, dy := applyPose(op, n.Sprite, n.Anim.Pose(), g.currentLevel.TileSize)
			x, y = x+dx, y+dy
		} else {
			x, y = n.Pos().RenderIso(g.currentLevel.TileSize, n.BobOffset)
			if !n.LeftFacing {
				op.GeoM.Scale(-1, 1)
				w := float64(n.Sprite.Bounds().Dx())
				op.GeoM.Translate(w, 0)
			}
		}
		op.GeoM.Translate(x, y)
		op.GeoM.Translate(-g.camX, g.camY)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(cx, cy)
		lr, lg, lb := g.lightAt(n.Pos().BodyCenter().X, n.Pos().BodyCenter().Y)
		op.ColorScale.Scale(lr, lg, lb, 1)
		out = append(out, Renderable{
			Image:       n.Sprite,
			Options:     op,
			TileX:       n.InterpX,
			TileY:       n.InterpY,
			DepthWeight: 0.5,
		})
	}
	return out
}

