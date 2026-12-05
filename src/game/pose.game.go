package game

import (
	"math"

	"dungeoneer/coords"
	"dungeoneer/entities"

	"github.com/hajimehoshi/ebiten/v2"
)

// Characters in motion. Every sprite is one still image; entities.Anim gives
// it a walk, a breath, a turn, a wind-up, a lunge and a recoil, and this file
// drives that from what happens in the game and applies it when the sprite is
// drawn. Drawing only: nothing here moves anyone or changes a hit test.

const (
	// A sprite's feet are at this share of its width and height: the middle
	// of the floor diamond of the cell it is blitted into.
	spriteFeetX = 0.5
	spriteFeetY = 0.75

	monsterLungeTiles = 0.32
	monsterLungeSec   = 0.24
	dyingTipRadians   = 1.15 // how far a dying monster tips over as it fades
)

// applyPose sets up op to draw img in the given pose, feet on the blit
// origin's cell, before the caller's translation to the cell and the camera
// transform. It returns the pose's offset on screen, in unscaled pixels, which
// the caller adds to the cell's position.
func applyPose(op *ebiten.DrawImageOptions, img *ebiten.Image, p entities.Pose, tileSize int) (dx, dy float64) {
	b := img.Bounds()
	px, py := float64(b.Dx())*spriteFeetX, float64(b.Dy())*spriteFeetY
	op.GeoM.Translate(-px, -py)
	op.GeoM.Scale(p.Flip*p.ScaleX, p.ScaleY)
	if p.Lean != 0 {
		op.GeoM.Skew(-p.Lean, 0) // y is negative above the feet
	}
	if p.Rock != 0 {
		op.GeoM.Rotate(p.Rock)
	}
	op.GeoM.Translate(px, py)
	if p.Bright != 1 {
		k := float32(p.Bright)
		op.ColorScale.Scale(k, k, k, 1)
	}
	// The floor offset, projected like any other world offset.
	ts := float64(tileSize)
	return (p.WX - p.WY) * ts / 2, (p.WX+p.WY)*ts/4 - p.Lift
}

// npcIsAlive reports whether an NPC is a person, to be animated, and not a
// thing that merely uses the NPC type (a lore stone, a pedestal).
func npcIsAlive(n *entities.NPC) bool {
	return loreObjectEntry(n) == "" && (n.Behavior != nil || n.DialogueID != "" || n.DialogueLines != nil)
}

// updateAnims advances every character's animation and starts the motions
// that follow from what just happened to it.
func (g *Game) updateAnims(dt float64) {
	p := g.player
	if p == nil || g.currentLevel == nil {
		return
	}
	px, py := p.BodyX(), p.BodyY()

	a := &p.Anim
	a.Tick(px, py, p.LeftFacing, dt)
	if p.HP < a.PrevHP && !p.IsDead {
		a.Hit()
		if m := g.nearestLiveMonster(px, py, 3); m != nil {
			a.Recoil(px-m.BodyX(), py-m.BodyY())
		}
	}
	a.PrevHP = p.HP

	for _, m := range g.Monsters {
		if m.IsDead && m.DyingTicks <= 0 {
			continue
		}
		a := &m.Anim
		mx, my := m.BodyX(), m.BodyY()
		a.Tick(mx, my, m.LeftFacing, dt)
		if d := math.Hypot(px-mx, py-my); d > 0 {
			a.AimX, a.AimY = (px-mx)/d, (py-my)/d
		}
		// Struck: FlashTicksLeft is set afresh by every hit.
		if m.FlashTicksLeft > a.PrevFlashTicks || (m.IsDead && a.PrevFlashTicks >= 0) {
			a.Hit()
			a.Recoil(-a.AimX, -a.AimY)
		}
		a.PrevFlashTicks = m.FlashTicksLeft
		if m.IsDead {
			a.PrevFlashTicks = -1 // the death blow has been shown
		}
		// The wind-up ran out: the strike. (One that was interrupted early
		// just lets go.)
		w := m.WindupProgress()
		if w == 0 && a.PrevWindup > 0.8 && !m.IsDead {
			a.Lunge(a.AimX, a.AimY, monsterLungeTiles, monsterLungeSec)
		}
		a.PrevWindup = w
		a.Windup = w
	}

	for _, n := range g.NPCs {
		if npcIsAlive(n) {
			c := n.Pos().BodyCenter()
			n.Anim.Tick(c.X, c.Y, n.LeftFacing, dt)
		}
	}
	g.updateGhosts(dt)
}

// nearestLiveMonster returns the closest living monster within reach tiles of
// a world point, or nil.
func (g *Game) nearestLiveMonster(wx, wy, reach float64) *entities.Monster {
	var best *entities.Monster
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		if d := math.Hypot(m.BodyX()-wx, m.BodyY()-wy); d <= reach {
			best, reach = m, d
		}
	}
	return best
}

// ── Afterimages ─────────────────────────────────────────────────────────────

// A ghost is an afterimage of the player's sprite, left behind by a dash or a
// blink: the sprite as it was posed there, tinted, fading.
type ghost struct {
	x, y      float64 // world position of the sprite's cell (entity position)
	pose      entities.Pose
	r, g, b   float32
	age, life float64
}

const ghostMax = 24

// addGhost leaves an afterimage of the player where they stand now.
func (g *Game) addGhost(r, gr, b float32, life float64) {
	if g.player == nil {
		return
	}
	pos := g.player.Pos()
	g.addGhostAt(pos.X, pos.Y, r, gr, b, life)
}

// addGhostAt leaves an afterimage of the player, as they are posed now, at
// an entity position.
func (g *Game) addGhostAt(x, y float64, r, gr, b float32, life float64) {
	if g.player == nil || len(g.ghosts) >= ghostMax {
		return
	}
	g.ghosts = append(g.ghosts, ghost{x: x, y: y, pose: g.player.Anim.Pose(), r: r, g: gr, b: b, life: life})
}

// blinkGhosts leaves the player's image where a blink began and, fainter and
// shorter-lived, along the way to where it ends.
func (g *Game) blinkGhosts(from, dest coords.WorldPos) {
	a, b := from.EntityPos(), dest.EntityPos()
	g.addGhostAt(a.X, a.Y, 0.75, 0.55, 1.3, 0.4)
	for _, k := range [2]float64{0.4, 0.75} {
		g.addGhostAt(a.X+(b.X-a.X)*k, a.Y+(b.Y-a.Y)*k, 0.6, 0.45, 1.1, 0.25)
	}
}

func (g *Game) updateGhosts(dt float64) {
	kept := g.ghosts[:0]
	for _, gh := range g.ghosts {
		if gh.age += dt; gh.age < gh.life {
			kept = append(kept, gh)
		}
	}
	g.ghosts = kept

	// A dashing player sheds one every few updates.
	if p := g.player; p != nil && p.IsDashing && !p.IsDead {
		if g.dashGhostTick++; g.dashGhostTick%2 == 0 {
			g.addGhost(0.55, 0.8, 1.3, 0.22)
		}
	}
}

// easeOutQuad runs 0..1, fast at first and settling.
func easeOutQuad(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return 1 - (1-t)*(1-t)
}
