package entities

import (
	"dungeoneer/levels"
	"dungeoneer/sprites"
	"testing"
)

// These tests record how bosses and echoes behaved before the enemy senses and
// telegraph work (plans/AI1-enemy-senses-telegraphs.md). Both stay on the
// legacy attack path, so the numbers here must not move.

// tileArrivals runs the monster for n ticks and returns the ticks on which it
// arrived on a new tile.
func tileArrivals(m *Monster, p *Player, l *levels.Level, n int) []int {
	var out []int
	lastX, lastY := m.TileX, m.TileY
	for i := 1; i <= n; i++ {
		m.Update(p, l)
		if m.TileX != lastX || m.TileY != lastY {
			out = append(out, i)
			lastX, lastY = m.TileX, m.TileY
		}
	}
	return out
}

func wantEvery(t *testing.T, name string, got []int, first, gap, count int) {
	t.Helper()
	if len(got) != count {
		t.Fatalf("%s: got %d events %v, want %d", name, len(got), got, count)
	}
	for i, tick := range got {
		if want := first + i*gap; tick != want {
			t.Fatalf("%s: event %d on tick %d, want %d (all: %v)", name, i, tick, want, got)
		}
	}
}

// The Warden's AttackRate is 30, but the chase code and CombatCheck both
// advance the timer, so a boss standing next to the player lands a hit every
// 15 ticks.
func TestLegacy_BossMeleeHitTicks(t *testing.T) {
	l := openLevel(12, 12)
	p := testPlayer(5, 5)
	boss := NewDungeonGuardian(&sprites.SpriteSheet{}, 6, 5)
	boss.IsActive = true
	wantEvery(t, "boss hits", hitTicks(boss.Monster, p, l, 300), 15, 15, 20)
}

// A boss walks one tile per MovementDuration ticks.
func TestLegacy_BossStepDuration(t *testing.T) {
	l := openLevel(12, 12)
	p := testPlayer(10, 5)
	boss := NewDungeonGuardian(&sprites.SpriteSheet{}, 1, 5)
	boss.IsActive = true
	got := tileArrivals(boss.Monster, p, l, 100)
	for _, gap := range intervals(got) {
		if gap != boss.MovementDuration {
			t.Fatalf("boss step gaps %v, want all %d", intervals(got), boss.MovementDuration)
		}
	}
	if len(got) < 3 {
		t.Fatalf("boss barely moved: %v", got)
	}
}

// A Wicked Echo's AttackRate is 30, but its behaviour, the chase code and
// CombatCheck all advance the timer, so it lands a hit every 10 ticks.
func TestLegacy_EchoHitTicks(t *testing.T) {
	l := openLevel(12, 12)
	p := testPlayer(5, 5)
	echo := NewWickedEcho(&sprites.SpriteSheet{}, 6, 5, 1)
	wantEvery(t, "echo hits", hitTicks(echo, p, l, 300), 10, 10, 30)
}

// A taunted boss or echo is not a thing (Taunt refuses both), so neither can
// reach the telegraphed path that way.
func TestLegacy_BossAndEchoDoNotTelegraph(t *testing.T) {
	boss := NewDungeonGuardian(&sprites.SpriteSheet{}, 6, 5)
	if boss.Monster.telegraphs() {
		t.Error("boss uses the telegraphed path")
	}
	if NewWickedEcho(&sprites.SpriteSheet{}, 6, 5, 1).telegraphs() {
		t.Error("wicked echo uses the telegraphed path")
	}
	if NewHeroEcho(&sprites.SpriteSheet{}, 6, 5, 1, nil).telegraphs() {
		t.Error("hero echo uses the telegraphed path")
	}
	if !testMonster("melee", 1, 1, NewRoamingWanderBehavior(4)).telegraphs() {
		t.Error("regular melee monster does not use the telegraphed path")
	}
	if !testMonster("", 1, 1, NewRoamingWanderBehavior(4)).telegraphs() {
		t.Error("monster with no role does not use the telegraphed path")
	}
}
