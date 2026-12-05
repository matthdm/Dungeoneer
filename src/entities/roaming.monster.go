package entities

import (
	"dungeoneer/levels"
	"dungeoneer/sprites"
	"math/rand"
)

// RoamingWanderBehavior wanders at random until the monster's senses pick the
// player up, then chases.
type RoamingWanderBehavior struct {
	MoveCooldown int
	Counter      int
}

// NewRoamingWanderBehavior creates a RoamingWanderBehavior. The radius is no
// longer used: when the monster engages is decided by its Awareness senses.
func NewRoamingWanderBehavior(radius int) *RoamingWanderBehavior {
	return &RoamingWanderBehavior{
		MoveCooldown: 10,
		Counter:      0,
	}
}

func NewRoamingMonster(ss *sprites.SpriteSheet) []*Monster {
	return []*Monster{
		{
			Name:             "Blue Man Monster",
			TileX:            10,
			TileY:            10,
			InterpX:          10,
			InterpY:          10,
			Sprite:           ss.BlueMan,
			MovementDuration: 30,
			LeftFacing:       true,
			HP:               8,
			MaxHP:            8,
			Damage:           2,
			HitRadius:        DefaultMonsterHitRadius,
			AttackRate:       45,
			Behavior:         NewRoamingWanderBehavior(4),
			Level:            1,
		},
	}
}

func (r *RoamingWanderBehavior) Update(m *Monster, p *Player, level *levels.Level) {
	if m.IsDead || m.alertRoutine(level) {
		return
	}
	if m.Awareness.State == AlertEngaged {
		m.chaseLastKnown(level)
		return
	}
	if m.Moving {
		return
	}

	// Roaming logic
	r.Counter++
	if r.Counter < r.MoveCooldown {
		return
	}
	r.Counter = 0

	directions := []struct{ X, Y int }{
		{0, -1}, {0, 1}, {-1, 0}, {1, 0},
	}
	rand.Shuffle(len(directions), func(i, j int) {
		directions[i], directions[j] = directions[j], directions[i]
	})
	for _, d := range directions {
		newX := m.TileX + d.X
		newY := m.TileY + d.Y
		if level.IsWalkable(newX, newY) {
			m.MoveTo(newX, newY)
			break
		}
	}
}
