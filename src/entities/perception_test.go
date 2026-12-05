package entities

import (
	"dungeoneer/levels"
	"dungeoneer/tiles"
	"testing"
)

func TestLineClear_OpenGround(t *testing.T) {
	l := openLevel(11, 11)
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		if !LineClear(l, 5, 5, 5+4*d[0], 5+4*d[1]) {
			t.Errorf("open ground blocked in direction %v", d)
		}
	}
	if !LineClear(l, 1, 2, 9, 5) {
		t.Error("open ground blocked on a shallow line")
	}
}

func TestLineClear_WallBetween(t *testing.T) {
	l := openLevel(11, 11)
	wall(l, [2]int{5, 5})
	if LineClear(l, 2, 5, 8, 5) {
		t.Error("saw through a wall on a row")
	}
	if LineClear(l, 5, 2, 5, 8) {
		t.Error("saw through a wall on a column")
	}
	if LineClear(l, 2, 2, 8, 8) {
		t.Error("saw through a wall on a diagonal")
	}
	if !LineClear(l, 2, 6, 8, 6) {
		t.Error("a wall beside the line blocked it")
	}
}

func TestLineClear_EndpointsIgnored(t *testing.T) {
	l := openLevel(11, 11)
	wall(l, [2]int{2, 5})
	if !LineClear(l, 2, 5, 8, 5) {
		t.Error("an unwalkable start tile blocked the line")
	}
	if !LineClear(l, 8, 5, 2, 5) {
		t.Error("an unwalkable end tile blocked the line")
	}
}

func TestLineClear_SameAndAdjacentTile(t *testing.T) {
	l := openLevel(5, 5)
	if !LineClear(l, 2, 2, 2, 2) {
		t.Error("same tile not clear")
	}
	if !LineClear(l, 2, 2, 3, 2) || !LineClear(l, 2, 2, 3, 3) {
		t.Error("adjacent tile not clear")
	}
}

func TestLineClear_NoPeekThroughCorner(t *testing.T) {
	l := openLevel(5, 5)
	wall(l, [2]int{3, 2}, [2]int{2, 3})
	if LineClear(l, 2, 2, 3, 3) {
		t.Error("saw diagonally between two walls")
	}
	l = openLevel(5, 5)
	wall(l, [2]int{3, 2})
	if !LineClear(l, 2, 2, 3, 3) {
		t.Error("one wall beside a diagonal step blocked it")
	}
}

func TestLineClear_OutOfBounds(t *testing.T) {
	l := openLevel(5, 5)
	if LineClear(l, 2, 2, 9, 2) || LineClear(l, -3, 2, 2, 2) {
		t.Error("a line with an endpoint off the map is clear")
	}
}

func TestLineClear_ClosedDoorBlocks(t *testing.T) {
	l := openLevel(11, 11)
	door := l.Tiles[5][5]
	door.SetTag(tiles.TagDoor)
	door.DoorState = 2
	if LineClear(l, 2, 5, 8, 5) {
		t.Error("saw through a closed door")
	}
	door.DoorState = 1
	if !LineClear(l, 2, 5, 8, 5) {
		t.Error("an open door blocked sight")
	}
}

func TestLineClear_ZeroAllocs(t *testing.T) {
	l := openLevel(20, 20)
	if n := testing.AllocsPerRun(100, func() { LineClear(l, 1, 2, 18, 11) }); n != 0 {
		t.Errorf("LineClear allocates %v times per call", n)
	}
}

// --- awareness ---

func tickAwareness(m *Monster, p *Player, l *levels.Level, n int) {
	for i := 0; i < n; i++ {
		m.updateAwareness(p, l)
	}
}

// untilState ticks until the monster reaches want, failing after limit ticks.
// It returns the number of ticks taken.
func untilState(t *testing.T, m *Monster, p *Player, l *levels.Level, want AlertState, limit int) int {
	t.Helper()
	for i := 1; i <= limit; i++ {
		m.updateAwareness(p, l)
		if m.Awareness.State == want {
			return i
		}
	}
	t.Fatalf("state %v not reached in %d ticks (now %v)", want, limit, m.Awareness.State)
	return 0
}

// engaged returns a melee monster on (2,5) that has seen and engaged a player
// standing on (6,5) of l.
func engaged(t *testing.T, l *levels.Level) (*Monster, *Player) {
	t.Helper()
	p := testPlayer(6, 5)
	m := testMonster("melee", 2, 5, nil)
	untilState(t, m, p, l, AlertEngaged, 200)
	return m, p
}

// walledLevel is 16×11 open floor with a wall along x=8 from y=0 to y=9,
// leaving a gap at y=10.
func walledLevel() *levels.Level {
	l := openLevel(16, 11)
	for y := 0; y <= 9; y++ {
		wall(l, [2]int{8, y})
	}
	return l
}

func TestAwareness_DefaultsFromRole(t *testing.T) {
	l := openLevel(30, 30)
	p := testPlayer(25, 25)
	for _, role := range []string{"melee", "ranged", "caster", "elite", "swarm", "ambush"} {
		m := testMonster(role, 3, 4, nil)
		m.updateAwareness(p, l)
		if m.Awareness.Senses != SensesForRole(role) {
			t.Errorf("%s: senses %+v, want %+v", role, m.Awareness.Senses, SensesForRole(role))
		}
		if m.Awareness.HomeX != 3 || m.Awareness.HomeY != 4 {
			t.Errorf("%s: home (%d,%d), want (3,4)", role, m.Awareness.HomeX, m.Awareness.HomeY)
		}
	}
	if SensesForRole("") != SensesForRole("melee") || SensesForRole("nonsense") != SensesForRole("melee") {
		t.Error("an empty or unknown role does not get the melee senses")
	}
	for _, role := range []string{"melee", "ranged", "caster", "elite", "swarm", "ambush"} {
		s := SensesForRole(role)
		if s.SightRange <= 0 || s.HearRange <= 0 || s.ReactionTicks <= 0 || s.LoseTicks <= 0 || s.SearchTicks <= 0 {
			t.Errorf("%s: a sense value is not positive: %+v", role, s)
		}
	}
}

func TestAwareness_KeepsSensesSetBySpawner(t *testing.T) {
	l := openLevel(30, 30)
	m := testMonster("melee", 3, 4, nil)
	custom := Senses{SightRange: 2, HearRange: 1, ReactionTicks: 5, LoseTicks: 5, SearchTicks: 5}
	m.Awareness.Senses = custom
	m.updateAwareness(testPlayer(25, 25), l)
	if m.Awareness.Senses != custom {
		t.Errorf("senses overwritten: %+v", m.Awareness.Senses)
	}
}

func TestAwareness_OutOfSightRangeStaysIdle(t *testing.T) {
	l := openLevel(30, 11)
	m := testMonster("melee", 2, 5, nil)
	p := testPlayer(2+int(SensesForRole("melee").SightRange)+2, 5)
	tickAwareness(m, p, l, 120)
	if m.Awareness.State != AlertIdle {
		t.Errorf("state %v, want idle", m.Awareness.State)
	}
}

func TestAwareness_SeesInRange(t *testing.T) {
	l := openLevel(30, 11)
	m := testMonster("melee", 2, 5, nil)
	p := testPlayer(6, 5)
	untilState(t, m, p, l, AlertNoticing, senseInterval)
	if m.Awareness.LastKnownX != 6 || m.Awareness.LastKnownY != 5 {
		t.Errorf("last known (%d,%d), want (6,5)", m.Awareness.LastKnownX, m.Awareness.LastKnownY)
	}
}

// The old trigger was a bare distance check, so this woke the monster.
func TestAwareness_WallBlocksSight(t *testing.T) {
	l := walledLevel()
	m := testMonster("melee", 6, 5, nil)
	p := testPlayer(10, 5)
	tickAwareness(m, p, l, 120)
	if m.Awareness.State != AlertIdle {
		t.Errorf("state %v, want idle: saw the player through a wall", m.Awareness.State)
	}
}

func TestAwareness_HearsThroughWall(t *testing.T) {
	l := walledLevel()
	m := testMonster("melee", 7, 5, nil)
	p := testPlayer(9, 5)
	untilState(t, m, p, l, AlertNoticing, senseInterval)
}

func TestAwareness_ReactionDelay(t *testing.T) {
	l := openLevel(30, 11)
	m := testMonster("melee", 2, 5, nil)
	p := testPlayer(6, 5)
	untilState(t, m, p, l, AlertNoticing, senseInterval)
	react := m.Awareness.Senses.ReactionTicks
	tickAwareness(m, p, l, react-1)
	if m.Awareness.State != AlertNoticing {
		t.Fatalf("state %v after %d ticks, want still noticing", m.Awareness.State, react-1)
	}
	m.updateAwareness(p, l)
	if m.Awareness.State != AlertEngaged {
		t.Fatalf("state %v after %d ticks, want engaged", m.Awareness.State, react)
	}
}

func TestAwareness_NoticingLosesContact(t *testing.T) {
	l := walledLevel()
	m := testMonster("melee", 2, 5, nil)
	p := testPlayer(6, 5)
	untilState(t, m, p, l, AlertNoticing, senseInterval)
	placePlayer(p, 12, 5) // behind the wall, out of hearing
	untilState(t, m, p, l, AlertSearching, senseInterval)
	if m.Awareness.LastKnownX != 6 || m.Awareness.LastKnownY != 5 {
		t.Errorf("last known (%d,%d), want the tile the player was seen on (6,5)", m.Awareness.LastKnownX, m.Awareness.LastKnownY)
	}
}

func TestAwareness_EngagedLosesContact(t *testing.T) {
	l := walledLevel()
	m, p := engaged(t, l)
	placePlayer(p, 12, 5)
	lose := m.Awareness.Senses.LoseTicks
	tickAwareness(m, p, l, lose-1)
	if m.Awareness.State != AlertEngaged {
		t.Fatalf("state %v after %d ticks out of contact, want still engaged", m.Awareness.State, lose-1)
	}
	untilState(t, m, p, l, AlertSearching, senseInterval+1)
	if m.Awareness.LastKnownX != 6 || m.Awareness.LastKnownY != 5 {
		t.Errorf("last known (%d,%d), want (6,5)", m.Awareness.LastKnownX, m.Awareness.LastKnownY)
	}
}

func TestAwareness_EngagedTracksPlayer(t *testing.T) {
	l := openLevel(30, 11)
	m, p := engaged(t, l)
	placePlayer(p, 7, 6)
	tickAwareness(m, p, l, senseInterval)
	if m.Awareness.LastKnownX != 7 || m.Awareness.LastKnownY != 6 {
		t.Errorf("last known (%d,%d), want (7,6)", m.Awareness.LastKnownX, m.Awareness.LastKnownY)
	}
	tickAwareness(m, p, l, 400)
	if m.Awareness.State != AlertEngaged {
		t.Errorf("state %v, want engaged while the player stays in sight", m.Awareness.State)
	}
}

func TestAwareness_SearchingResightsImmediately(t *testing.T) {
	l := walledLevel()
	m, p := engaged(t, l)
	placePlayer(p, 12, 5)
	untilState(t, m, p, l, AlertSearching, 400)
	placePlayer(p, 6, 5)
	untilState(t, m, p, l, AlertEngaged, senseInterval)
}

func TestAwareness_SearchThenReturnThenIdle(t *testing.T) {
	l := walledLevel()
	m, p := engaged(t, l)
	placePlayer(p, 12, 5)
	untilState(t, m, p, l, AlertSearching, 400)

	// Not yet at the last known tile: it keeps searching however long it takes.
	tickAwareness(m, p, l, m.Awareness.Senses.SearchTicks*2)
	if m.Awareness.State != AlertSearching {
		t.Fatalf("state %v before arriving, want searching", m.Awareness.State)
	}

	m.Awareness.arrived = true
	search := m.Awareness.Senses.SearchTicks
	tickAwareness(m, p, l, search-1)
	if m.Awareness.State != AlertSearching {
		t.Fatalf("state %v after waiting %d ticks, want still searching", m.Awareness.State, search-1)
	}
	m.updateAwareness(p, l)
	if m.Awareness.State != AlertReturning {
		t.Fatalf("state %v after waiting %d ticks, want returning", m.Awareness.State, search)
	}
	if m.Awareness.arrived {
		t.Fatal("arrival flag carried over into returning")
	}

	tickAwareness(m, p, l, 300)
	if m.Awareness.State != AlertReturning {
		t.Fatalf("state %v before reaching home, want returning", m.Awareness.State)
	}
	m.Awareness.arrived = true
	m.updateAwareness(p, l)
	if m.Awareness.State != AlertIdle {
		t.Fatalf("state %v at home, want idle", m.Awareness.State)
	}
}

func TestAwareness_ReturningNoticesAgain(t *testing.T) {
	l := walledLevel()
	m, p := engaged(t, l)
	placePlayer(p, 12, 5)
	untilState(t, m, p, l, AlertSearching, 400)
	m.Awareness.arrived = true
	untilState(t, m, p, l, AlertReturning, 400)
	placePlayer(p, 6, 5)
	untilState(t, m, p, l, AlertNoticing, senseInterval)
}

func TestAwareness_DamageProvokes(t *testing.T) {
	l := walledLevel()
	m := testMonster("melee", 2, 5, nil)
	p := testPlayer(12, 5) // behind the wall
	tickAwareness(m, p, l, 30)
	if m.Awareness.State != AlertIdle {
		t.Fatalf("state %v, want idle before being hit", m.Awareness.State)
	}
	var marks []HitMarker
	var nums []DamageNumber
	m.TakeDamage(1, &marks, &nums)
	m.updateAwareness(p, l)
	if m.Awareness.State != AlertEngaged {
		t.Fatalf("state %v after being hit, want engaged", m.Awareness.State)
	}
	if m.Awareness.LastKnownX != 12 || m.Awareness.LastKnownY != 5 {
		t.Errorf("last known (%d,%d), want the player's tile (12,5)", m.Awareness.LastKnownX, m.Awareness.LastKnownY)
	}
	// Still out of sight, so it gives up in the normal way.
	untilState(t, m, p, l, AlertSearching, m.Awareness.Senses.LoseTicks+senseInterval)
}

func TestAwareness_TauntEngages(t *testing.T) {
	l := walledLevel()
	m := testMonster("melee", 2, 5, NewRoamingWanderBehavior(4))
	p := testPlayer(12, 5)
	m.Taunt(200)
	m.updateAwareness(p, l)
	if m.Awareness.State != AlertEngaged || m.Awareness.LastKnownX != 12 {
		t.Fatalf("state %v last known x %d, want engaged at 12", m.Awareness.State, m.Awareness.LastKnownX)
	}
	placePlayer(p, 13, 6)
	m.updateAwareness(p, l)
	if m.Awareness.LastKnownX != 13 || m.Awareness.LastKnownY != 6 {
		t.Errorf("a taunted monster lost track of the player: last known (%d,%d)", m.Awareness.LastKnownX, m.Awareness.LastKnownY)
	}
}

func TestAwareness_DeadMonsterDoesNothing(t *testing.T) {
	l := openLevel(30, 11)
	m := testMonster("melee", 2, 5, nil)
	m.IsDead = true
	tickAwareness(m, testPlayer(4, 5), l, 60)
	if m.Awareness.State != AlertIdle {
		t.Errorf("dead monster reached state %v", m.Awareness.State)
	}
}

func TestAwareness_IgnoresDeadPlayer(t *testing.T) {
	l := openLevel(30, 11)
	m := testMonster("melee", 2, 5, nil)
	p := testPlayer(4, 5)
	p.IsDead = true
	tickAwareness(m, p, l, 60)
	if m.Awareness.State != AlertIdle {
		t.Errorf("state %v, want idle with a dead player", m.Awareness.State)
	}
}

func TestAwareness_StateTicksRestartOnChange(t *testing.T) {
	l := openLevel(30, 11)
	m, p := engaged(t, l)
	if m.Awareness.StateTicks != 0 {
		t.Fatalf("StateTicks %d on the tick of the change, want 0", m.Awareness.StateTicks)
	}
	tickAwareness(m, p, l, 7)
	if m.Awareness.StateTicks != 7 {
		t.Errorf("StateTicks %d, want 7", m.Awareness.StateTicks)
	}
}

func TestAwareness_SenseCheckIsStaggered(t *testing.T) {
	l := openLevel(30, 30)
	a := testMonster("melee", 2, 5, nil)
	b := testMonster("melee", 3, 5, nil)
	p := testPlayer(28, 28) // sensed by neither
	a.updateAwareness(p, l)
	b.updateAwareness(p, l)
	if a.Awareness.senseOffset == b.Awareness.senseOffset {
		t.Fatalf("neighbouring monsters share sense offset %d", a.Awareness.senseOffset)
	}
	// Step the player next to a monster and count ticks until it notices: never
	// more than one interval.
	for _, m := range []*Monster{a, b} {
		placePlayer(p, m.TileX+1, m.TileY)
		if n := untilState(t, m, p, l, AlertNoticing, senseInterval); n > senseInterval {
			t.Errorf("took %d ticks to notice, want at most %d", n, senseInterval)
		}
	}
}

func TestAwareness_UpdateZeroAllocs(t *testing.T) {
	l := walledLevel()
	m, p := engaged(t, l)
	if n := testing.AllocsPerRun(200, func() { m.updateAwareness(p, l) }); n != 0 {
		t.Errorf("updateAwareness allocates %v times per call", n)
	}
}
