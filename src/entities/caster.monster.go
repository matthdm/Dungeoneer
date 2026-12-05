package entities

import (
	"dungeoneer/levels"
)

// PendingSpellCast is queued by caster monsters for the game loop to process
// into actual spell instances (fireballs, etc.).
type PendingSpellCast struct {
	SpellName        string
	OriginX, OriginY float64
	TargetX, TargetY float64
	Damage           int
}

// CasterBehavior keeps distance and casts spells (fireballs) at the player.
type CasterBehavior struct {
	AttackRange int
	FleeRange   int
	SpellName   string // "fireball" etc.
}

// NewCasterBehavior creates a CasterBehavior with sensible defaults. The
// radius is no longer used: when the monster engages is decided by its
// Awareness senses.
func NewCasterBehavior(triggerRadius int) *CasterBehavior {
	return &CasterBehavior{
		AttackRange: 8,
		FleeRange:   3,
		SpellName:   "fireball",
	}
}

func (c *CasterBehavior) Update(m *Monster, p *Player, level *levels.Level) {
	if m.IsDead || m.alertRoutine(level) {
		return
	}
	if m.Awareness.State != AlertEngaged || m.Moving {
		return
	}
	if m.Attack.Kind != AttackSpell {
		m.Attack = AttackDefForRole("caster", m.AttackRate)
	}
	m.Attack.StartRange = float64(c.AttackRange)
	m.Attack.SpellName = c.SpellName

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
	if dist < float64(c.FleeRange) {
		c.retreat(m, p, level)
		return
	}

	// In range — wind up a spell.
	if dist <= float64(c.AttackRange) {
		m.BeginAttack(p, level)
		return
	}

	// Out of range — chase to get in range.
	m.chaseLastKnown(level)
}

// retreat tries to move the caster away from the player.
func (c *CasterBehavior) retreat(m *Monster, p *Player, level *levels.Level) {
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
