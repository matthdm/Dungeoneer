package entities

import (
	"dungeoneer/levels"
	"math"
	"math/rand/v2"
)

// SwarmBehavior makes monsters cluster together and attack as a group. What
// one member of the pack senses, the whole pack knows.
type SwarmBehavior struct {
	WanderCounter int
}

// NewSwarmBehavior creates a SwarmBehavior. The radius is no longer used:
// when the monster engages is decided by its Awareness senses.
func NewSwarmBehavior(triggerRadius int) *SwarmBehavior {
	return &SwarmBehavior{}
}

func (s *SwarmBehavior) Update(m *Monster, p *Player, level *levels.Level) {
	if m.IsDead {
		return
	}

	// A sibling in contact with the player puts this one on the same trail.
	for _, sib := range m.Siblings {
		if sib != m && sib.hasContact() {
			m.Awareness.alert(sib.Awareness.LastKnownX, sib.Awareness.LastKnownY)
			break
		}
	}

	if m.alertRoutine(level) || m.Moving {
		return
	}

	m.TickCount++
	m.BobOffset = math.Sin(float64(m.TickCount)*0.15) * 1.5

	if m.Awareness.State != AlertEngaged {
		// Wander slowly near group centroid.
		s.WanderCounter++
		if s.WanderCounter < 15 {
			return
		}
		s.WanderCounter = 0
		s.wanderNearGroup(m, level)
		return
	}

	// Engaged: close on the last known tile, biased toward siblings.
	s.chaseWithGroupBias(m, m.Awareness.LastKnownX, m.Awareness.LastKnownY, level)
}

// wanderNearGroup moves randomly but stays close to living siblings.
func (s *SwarmBehavior) wanderNearGroup(m *Monster, level *levels.Level) {
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	rand.Shuffle(len(dirs), func(i, j int) { dirs[i], dirs[j] = dirs[j], dirs[i] })
	for _, d := range dirs {
		nx, ny := m.TileX+d[0], m.TileY+d[1]
		if level.IsWalkable(nx, ny) {
			m.MoveTo(nx, ny)
			return
		}
	}
}

// chaseWithGroupBias picks the adjacent tile that minimises distance to
// (tx, ty) while keeping the monster within a few tiles of siblings. A monster
// already beside the target stays put, so it stands still long enough to
// attack.
func (s *SwarmBehavior) chaseWithGroupBias(m *Monster, tx, ty int, level *levels.Level) {
	dist := absi(m.TileX-tx) + absi(m.TileY-ty)
	if dist <= 1 {
		return
	}
	// Compute centroid of living siblings.
	cx, cy := float64(m.TileX), float64(m.TileY)
	count := 1.0
	for _, sib := range m.Siblings {
		if sib.IsDead || sib == m {
			continue
		}
		cx += float64(sib.TileX)
		cy += float64(sib.TileY)
		count++
	}
	cx /= count
	cy /= count

	best := math.MaxFloat64
	bestX, bestY := m.TileX, m.TileY
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := m.TileX+d[0], m.TileY+d[1]
		if !level.IsWalkable(nx, ny) {
			continue
		}
		// Weighted score: mostly player distance, slight bias toward centroid.
		pDist := math.Abs(float64(nx-tx)) + math.Abs(float64(ny-ty))
		gDist := math.Abs(float64(nx)-cx) + math.Abs(float64(ny)-cy)
		score := pDist + gDist*0.3
		if score < best {
			best = score
			bestX = nx
			bestY = ny
		}
	}
	if bestX != m.TileX || bestY != m.TileY {
		m.MoveTo(bestX, bestY)
		if m.charging(dist) {
			m.stepTicks = m.chargeTicks()
		}
	}
}
