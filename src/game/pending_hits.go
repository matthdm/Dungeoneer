package game

import (
	"math"
	"sort"

	"dungeoneer/combat"
	"dungeoneer/entities"
	"dungeoneer/spells"
)

// Pending hits: damage from a projectile skill lands when the projectile
// does, not when the skill is cast.
//
// The combat engine deals damage the tick a skill fires. For a projectile
// (fireball, arcane_bolt) the game layer holds that damage here until the
// homing projectile spawned for it reports that it landed. Meanwhile the
// amount sits in Monster.PendingDamage, and the engine is fed HP minus
// pending, so it knows a doomed target is as good as dead.

// pendingHitMaxTicks resolves a hit whose projectile never landed.
const pendingHitMaxTicks = 90

type pendingHit struct {
	m     *entities.Monster
	value int
	tag   string // artifact ID for AoE/chain splash; "" for an auto-attack
	proj  spells.Homer
	ticks int
	// det is a detonation this hit sets off (synergy.game.go). Its cue and
	// its splash wait for the projectile like the damage does.
	det *combat.Event
}

// queueProjectileHit holds value damage against m until proj lands.
func (g *Game) queueProjectileHit(m *entities.Monster, value int, tag string, proj spells.Homer) {
	m.PendingDamage += value
	g.pendingHits = append(g.pendingHits, pendingHit{m: m, value: value, tag: tag, proj: proj})
}

// steerPendingHits points each projectile in flight at its target's body. A
// dead target is left alone: the projectile lands where it last stood.
func (g *Game) steerPendingHits() {
	for i := range g.pendingHits {
		h := &g.pendingHits[i]
		if h.proj != nil && !h.m.IsDead {
			h.proj.SetDest(h.m.BodyX(), h.m.BodyY())
		}
	}
}

// resolvePendingHits applies every hit whose projectile has landed or been
// in the air too long; with all set, every hit.
func (g *Game) resolvePendingHits(all bool) {
	if len(g.pendingHits) == 0 {
		return
	}
	// Resolving a hit can kill a monster, and nothing a death does queues a
	// new hit, so filtering in place is safe.
	hits := g.pendingHits
	g.pendingHits = g.pendingHits[:0]
	for _, h := range hits {
		h.ticks++
		if !all && h.ticks < pendingHitMaxTicks && (h.proj == nil || !h.proj.Landed()) {
			g.pendingHits = append(g.pendingHits, h)
			continue
		}
		h.m.PendingDamage -= h.value
		if h.m.PendingDamage < 0 {
			h.m.PendingDamage = 0
		}
		if !h.m.IsDead && h.m.TakeDamage(h.value, &g.HitMarkers, &g.DamageNumbers) {
			g.handleMonsterDeath(h.m)
		}
		g.applyEngineSplash(h.m, h.value, h.tag, h.m.BodyX(), h.m.BodyY())
		if h.det != nil {
			h.det.X, h.det.Y = h.m.BodyX(), h.m.BodyY()
			g.onDetonation(*h.det, h.m)
		}
	}
}

// dropPendingHits forgets every hit in flight without applying it. For when
// the monsters themselves are being thrown away (a new floor, the hub).
func (g *Game) dropPendingHits() {
	for _, h := range g.pendingHits {
		h.m.PendingDamage = 0
	}
	g.pendingHits = nil
}

// applyEngineSplash applies a skill's area and chain damage around a primary
// hit on m centred at the world point (cx, cy).
func (g *Game) applyEngineSplash(m *entities.Monster, value int, tag string, cx, cy float64) {
	if tag == "" || value <= 0 || m == nil {
		return
	}
	eff, ok := combat.ArtifactEffects[tag]
	if !ok {
		return
	}
	// Area-of-effect: all monsters within radius.
	aoeRadius := eff.AOERadius
	if aoeRadius == 0 && eff.IsAOEField {
		aoeRadius = 2.5
	}
	if aoeRadius > 0 {
		for _, other := range g.Monsters {
			if other == nil || other.IsDead || other == m {
				continue
			}
			dx := other.BodyX() - cx
			dy := other.BodyY() - cy
			if math.Sqrt(dx*dx+dy*dy) <= aoeRadius {
				if other.TakeDamage(value, &g.HitMarkers, &g.DamageNumbers) {
					g.handleMonsterDeath(other)
				}
			}
		}
	}
	// Chain lightning: jump to nearest N monsters within chain range.
	if eff.IsChain && eff.ChainCount > 0 {
		type distMon struct {
			dist float64
			mon  *entities.Monster
		}
		var candidates []distMon
		for _, other := range g.Monsters {
			if other == nil || other.IsDead || other == m {
				continue
			}
			dx := other.BodyX() - cx
			dy := other.BodyY() - cy
			d := math.Sqrt(dx*dx + dy*dy)
			if d <= 4.0 {
				candidates = append(candidates, distMon{d, other})
			}
		}
		sort.Slice(candidates, func(i, j int) bool {
			return candidates[i].dist < candidates[j].dist
		})
		n := eff.ChainCount
		if n > len(candidates) {
			n = len(candidates)
		}
		for i := 0; i < n; i++ {
			if candidates[i].mon.TakeDamage(value, &g.HitMarkers, &g.DamageNumbers) {
				g.handleMonsterDeath(candidates[i].mon)
			}
		}
	}
}

// lastHomer returns the homing projectile appended to ActiveSpells since it
// held n spells, or nil.
func (g *Game) lastHomer(n int) spells.Homer {
	if len(g.ActiveSpells) <= n {
		return nil
	}
	if h, ok := g.ActiveSpells[len(g.ActiveSpells)-1].(spells.Homer); ok && h.IsHoming() {
		return h
	}
	return nil
}
