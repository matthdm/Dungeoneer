package entities

import (
	"dungeoneer/levels"
	"dungeoneer/movement"
)

// openLevel returns a w×h level in which every tile is walkable.
func openLevel(w, h int) *levels.Level {
	l := levels.NewEmptyLevel(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			l.Tiles[y][x].IsWalkable = true
		}
	}
	return l
}

// wall makes the given tiles unwalkable.
func wall(l *levels.Level, pts ...[2]int) {
	for _, p := range pts {
		l.Tiles[p[1]][p[0]].IsWalkable = false
	}
}

// testPlayer returns a stationary player with plenty of HP standing on (x, y).
func testPlayer(x, y int) *Player {
	p := &Player{HP: 100000, MaxHP: 100000, MoveController: movement.NewMovementController(5)}
	placePlayer(p, x, y)
	return p
}

// placePlayer teleports the player to (x, y).
func placePlayer(p *Player, x, y int) {
	p.TileX, p.TileY = x, y
	p.MoveController.InterpX, p.MoveController.InterpY = float64(x), float64(y)
}

// testMonster returns a live monster of the given role standing on (x, y).
func testMonster(role string, x, y int, b MonsterBehavior) *Monster {
	return &Monster{
		TileX: x, TileY: y, InterpX: float64(x), InterpY: float64(y),
		HP: 1000, MaxHP: 1000, Damage: 10,
		MovementDuration: 30, AttackRate: 45,
		HitRadius: DefaultMonsterHitRadius,
		Role:      role, Behavior: b,
	}
}

// hitTicks runs the monster for n ticks and returns the ticks (1-based) on
// which the player lost HP.
func hitTicks(m *Monster, p *Player, l *levels.Level, n int) []int {
	var out []int
	for i := 1; i <= n; i++ {
		before := p.HP
		m.Update(p, l)
		if p.HP < before {
			out = append(out, i)
		}
	}
	return out
}

// intervals returns the gaps between consecutive entries.
func intervals(ticks []int) []int {
	var out []int
	for i := 1; i < len(ticks); i++ {
		out = append(out, ticks[i]-ticks[i-1])
	}
	return out
}
