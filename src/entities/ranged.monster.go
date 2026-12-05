package entities

import (
	"dungeoneer/levels"
)

// RangedBehavior keeps distance from the player and fires projectiles.
type RangedBehavior struct {
	AttackRange   int // max tiles to shoot from
	FleeRange     int // retreat if player closer than this
	ProjectileDmg int // overridden by monster Damage if 0
}

// NewRangedBehavior creates a RangedBehavior with sensible defaults. The
// radius is no longer used: when the monster engages is decided by its
// Awareness senses.
func NewRangedBehavior(triggerRadius int) *RangedBehavior {
	return &RangedBehavior{
		AttackRange: 8, // the player's own reach: a ranged enemy answers fire
		FleeRange:   2,
	}
}

func (r *RangedBehavior) Update(m *Monster, p *Player, level *levels.Level) {
	if m.IsDead || m.alertRoutine(level) {
		return
	}
	if m.Awareness.State != AlertEngaged || m.Moving {
		return
	}
	if m.Attack.Kind != AttackProjectile {
		m.Attack = AttackDefForRole("ranged", m.AttackRate)
	}
	m.Attack.StartRange = float64(r.AttackRange)
	m.Attack.Damage = r.ProjectileDmg

	// Chasing a memory, or close enough to hear the player but with a wall in
	// the way: close in until there is a line to fire along.
	if !m.Awareness.sensed || !m.hasLineTo(p, level) {
		m.chaseLastKnown(level)
		return
	}

	// Use continuous world-space distance so behaviour matches the visual
	// positions on screen, not lagging integer tile coords.
	dist := m.Pos().DistTo(p.Pos())

	// Too close — retreat.
	if dist < float64(r.FleeRange) {
		r.retreat(m, p, level)
		return
	}

	// In range — wind up a shot.
	if dist <= float64(r.AttackRange) {
		m.BeginAttack(p, level)
		return
	}

	// Out of range — chase to get in range.
	m.chaseLastKnown(level)
}

// retreat tries to move the monster away from the player.
func (r *RangedBehavior) retreat(m *Monster, p *Player, level *levels.Level) {
	bestDist := -1.0
	bestX, bestY := m.TileX, m.TileY
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := m.TileX+d[0], m.TileY+d[1]
		if !level.IsWalkable(nx, ny) {
			continue
		}
		ddx := float64(nx) - p.MoveController.InterpX
		ddy := float64(ny) - p.MoveController.InterpY
		dd := ddx*ddx + ddy*ddy
		if dd > bestDist {
			bestDist = dd
			bestX = nx
			bestY = ny
		}
	}
	if bestX != m.TileX || bestY != m.TileY {
		m.MoveTo(bestX, bestY)
	}
}
