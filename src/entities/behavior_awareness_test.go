package entities

import (
	"dungeoneer/levels"
	"testing"
)

// behaviourCases lists the six regular behaviours with the role each is
// normally spawned under.
func behaviourCases() []struct {
	name string
	role string
	make func() MonsterBehavior
} {
	return []struct {
		name string
		role string
		make func() MonsterBehavior
	}{
		{"roaming", "melee", func() MonsterBehavior { return NewRoamingWanderBehavior(5) }},
		{"patrol", "elite", func() MonsterBehavior { return NewPatrolBehavior(5) }},
		{"ambush", "ambush", func() MonsterBehavior { return NewAmbushBehavior(4) }},
		{"swarm", "swarm", func() MonsterBehavior { return NewSwarmBehavior(4) }},
		{"ranged", "ranged", func() MonsterBehavior { return NewRangedBehavior(6) }},
		{"caster", "caster", func() MonsterBehavior { return NewCasterBehavior(7) }},
	}
}

func runUpdates(m *Monster, p *Player, l *levels.Level, n int) {
	for i := 0; i < n; i++ {
		m.Update(p, l)
	}
}

// untilStateU is untilState driven through the full Monster.Update.
func untilStateU(t *testing.T, m *Monster, p *Player, l *levels.Level, want AlertState, limit int) {
	t.Helper()
	for i := 0; i < limit; i++ {
		m.Update(p, l)
		if m.Awareness.State == want {
			return
		}
	}
	t.Fatalf("state %v not reached in %d ticks (now %v, at %d,%d)", want, limit, m.Awareness.State, m.TileX, m.TileY)
}

func TestStepToward_OneStepPerMovementDuration(t *testing.T) {
	l := openLevel(14, 11)
	m := testMonster("ambush", 1, 5, nil)
	var arrivals []int
	last := m.TileX
	for i := 1; i <= 200; i++ {
		m.UpdateMovement()
		m.stepToward(10, 5, true, l)
		if m.TileX != last {
			arrivals = append(arrivals, i)
			last = m.TileX
		}
	}
	if len(arrivals) < 5 {
		t.Fatalf("barely moved: arrivals %v", arrivals)
	}
	for _, gap := range intervals(arrivals) {
		if gap != m.MovementDuration {
			t.Fatalf("step gaps %v, want all %d", intervals(arrivals), m.MovementDuration)
		}
	}
}

func TestStepToward_DoesNotTouchAttackTick(t *testing.T) {
	l := openLevel(14, 11)
	m := testMonster("melee", 1, 5, nil)
	for i := 0; i < 100; i++ {
		m.UpdateMovement()
		m.stepToward(10, 5, true, l)
	}
	if m.AttackTick != 0 {
		t.Errorf("AttackTick %d after walking, want 0", m.AttackTick)
	}
}

func TestStepToward_Arrival(t *testing.T) {
	l := openLevel(14, 11)

	m := testMonster("melee", 1, 5, nil)
	arrived := false
	for i := 0; i < 400 && !arrived; i++ {
		m.UpdateMovement()
		arrived = m.stepToward(5, 5, false, l)
	}
	if !arrived || m.TileX != 5 || m.TileY != 5 {
		t.Errorf("exact: arrived=%v at (%d,%d), want (5,5)", arrived, m.TileX, m.TileY)
	}

	m = testMonster("melee", 1, 5, nil)
	arrived = false
	for i := 0; i < 400 && !arrived; i++ {
		m.UpdateMovement()
		arrived = m.stepToward(5, 5, true, l)
	}
	if !arrived || absi(m.TileX-5)+absi(m.TileY-5) != 1 {
		t.Errorf("adjacent: arrived=%v at (%d,%d), want a tile beside (5,5)", arrived, m.TileX, m.TileY)
	}
}

// A destination that cannot be reached counts as reached, so a searching or
// returning monster moves on instead of standing there for ever.
func TestStepToward_UnreachableExactCountsAsArrived(t *testing.T) {
	l := openLevel(14, 11)
	wall(l, [2]int{9, 5}, [2]int{11, 5}, [2]int{10, 4}, [2]int{10, 6}, [2]int{9, 4}, [2]int{11, 4}, [2]int{9, 6}, [2]int{11, 6})
	m := testMonster("melee", 1, 5, nil)
	if !m.stepToward(10, 5, false, l) {
		t.Error("walled-in tile not treated as arrived")
	}
	m = testMonster("melee", 1, 5, nil)
	wall(l, [2]int{10, 5})
	if !m.stepToward(10, 5, false, l) {
		t.Error("unwalkable tile not treated as arrived")
	}
	if m.Moving {
		t.Error("started moving toward an unreachable tile")
	}
}

func TestBehaviour_IdleUntilEngaged(t *testing.T) {
	for _, tc := range behaviourCases() {
		t.Run(tc.name, func(t *testing.T) {
			l := walledLevel()
			m := testMonster(tc.role, 5, 5, tc.make())
			m.Siblings = []*Monster{m}
			p := testPlayer(11, 5) // behind the wall, out of hearing
			hp := p.HP
			for i := 0; i < 400; i++ {
				m.Update(p, l)
				if m.Awareness.State != AlertIdle {
					t.Fatalf("tick %d: state %v, want idle", i, m.Awareness.State)
				}
			}
			if p.HP != hp || len(m.PendingProjectiles) != 0 || len(m.PendingSpells) != 0 {
				t.Error("attacked a player it never sensed")
			}
			switch tc.name {
			case "ambush", "ranged", "caster", "patrol":
				if m.TileX != 5 || m.TileY != 5 {
					t.Errorf("moved to (%d,%d) while idle", m.TileX, m.TileY)
				}
			}
		})
	}
}

func TestBehaviour_NoticingStandsStill(t *testing.T) {
	for _, tc := range behaviourCases() {
		t.Run(tc.name, func(t *testing.T) {
			l := openLevel(20, 11)
			m := testMonster(tc.role, 5, 5, tc.make())
			m.Siblings = []*Monster{m}
			m.Awareness.Senses = Senses{SightRange: 9, HearRange: 2.5, ReactionTicks: 40, LoseTicks: 90, SearchTicks: 180}
			p := testPlayer(9, 5)
			m.Update(p, l)
			if m.Awareness.State != AlertNoticing {
				t.Fatalf("state %v after the first update, want noticing", m.Awareness.State)
			}
			runUpdates(m, p, l, 38)
			if m.Awareness.State != AlertNoticing {
				t.Fatalf("state %v, want still noticing", m.Awareness.State)
			}
			if m.TileX != 5 || m.TileY != 5 || m.Moving {
				t.Errorf("moved to (%d,%d) moving=%v while noticing", m.TileX, m.TileY, m.Moving)
			}
			if m.LeftFacing {
				t.Error("not facing the player (who is to the screen right)")
			}
			if len(m.PendingProjectiles) != 0 || len(m.PendingSpells) != 0 {
				t.Error("attacked while still noticing")
			}
		})
	}
}

// When the player slips out of sight the monster goes to where it last saw
// them, not to where they really are.
func TestBehaviour_EngagedGoesToLastKnown(t *testing.T) {
	for _, tc := range behaviourCases() {
		if tc.name == "ranged" || tc.name == "caster" {
			continue // these hold their distance; covered below
		}
		t.Run(tc.name, func(t *testing.T) {
			l := walledLevel()
			m := testMonster(tc.role, 2, 5, tc.make())
			m.Siblings = []*Monster{m}
			m.Awareness.Senses = SensesForRole("melee")
			p := testPlayer(6, 5)
			untilStateU(t, m, p, l, AlertEngaged, 200)
			placePlayer(p, 12, 5) // behind the wall
			untilStateU(t, m, p, l, AlertSearching, 400)
			for i := 0; i < 400 && !m.Awareness.arrived; i++ {
				m.Update(p, l)
				if m.TileX >= 8 {
					t.Fatalf("crossed the wall line to (%d,%d): it is tracking the real player", m.TileX, m.TileY)
				}
			}
			if !m.Awareness.arrived || m.TileX != 6 || m.TileY != 5 {
				t.Errorf("searching ended at (%d,%d) arrived=%v, want (6,5)", m.TileX, m.TileY, m.Awareness.arrived)
			}
		})
	}
}

func TestBehaviour_GivesUpAndGoesHome(t *testing.T) {
	for _, tc := range behaviourCases() {
		t.Run(tc.name, func(t *testing.T) {
			l := walledLevel()
			m := testMonster(tc.role, 2, 5, tc.make())
			m.Siblings = []*Monster{m}
			m.Awareness.Senses = Senses{SightRange: 7, HearRange: 2.5, ReactionTicks: 10, LoseTicks: 20, SearchTicks: 30}
			p := testPlayer(6, 5)
			untilStateU(t, m, p, l, AlertEngaged, 200)
			placePlayer(p, 12, 1)
			untilStateU(t, m, p, l, AlertReturning, 1500)
			untilStateU(t, m, p, l, AlertIdle, 1500)
			if m.TileX != 2 || m.TileY != 5 {
				t.Errorf("idle at (%d,%d), want home (2,5)", m.TileX, m.TileY)
			}
		})
	}
}

func TestPatrol_ResumesRouteAfterReturning(t *testing.T) {
	l := walledLevel()
	pb := NewPatrolBehavior(5)
	pb.Waypoints = []PatrolWaypoint{{X: 2, Y: 2}, {X: 2, Y: 8}}
	m := testMonster("melee", 2, 5, pb)
	m.Awareness.Senses = Senses{SightRange: 7, HearRange: 2.5, ReactionTicks: 10, LoseTicks: 20, SearchTicks: 30}
	p := testPlayer(6, 5)
	untilStateU(t, m, p, l, AlertEngaged, 200)
	placePlayer(p, 12, 1)
	untilStateU(t, m, p, l, AlertIdle, 3000)
	seen := map[[2]int]bool{}
	for i := 0; i < 1500; i++ {
		m.Update(p, l)
		seen[[2]int{m.TileX, m.TileY}] = true
	}
	if !seen[[2]int{2, 2}] || !seen[[2]int{2, 8}] {
		t.Error("did not walk its waypoints again after returning")
	}
}

func TestAmbush_DormantAgainAfterReturning(t *testing.T) {
	l := walledLevel()
	m := testMonster("ambush", 2, 5, NewAmbushBehavior(4))
	m.Awareness.Senses = Senses{SightRange: 7, HearRange: 2.5, ReactionTicks: 10, LoseTicks: 20, SearchTicks: 30}
	p := testPlayer(6, 5)
	untilStateU(t, m, p, l, AlertEngaged, 200)
	placePlayer(p, 12, 1)
	untilStateU(t, m, p, l, AlertIdle, 3000)
	runUpdates(m, p, l, 200)
	if m.TileX != 2 || m.TileY != 5 || m.Moving {
		t.Errorf("at (%d,%d) moving=%v, want dormant at home", m.TileX, m.TileY, m.Moving)
	}
}

func TestSwarm_SiblingContactSpreads(t *testing.T) {
	l := walledLevel()
	a := testMonster("swarm", 4, 5, NewSwarmBehavior(4))
	b := testMonster("swarm", 13, 5, NewSwarmBehavior(4)) // behind the wall
	dead := testMonster("swarm", 13, 7, NewSwarmBehavior(4))
	group := []*Monster{a, b, dead}
	a.Siblings, b.Siblings, dead.Siblings = group, group, group
	p := testPlayer(6, 5)

	// A dead sibling that "has contact" spreads nothing.
	dead.Awareness.State, dead.Awareness.sensed, dead.IsDead = AlertEngaged, true, true
	runUpdates(b, p, l, 5)
	if b.Awareness.State != AlertIdle {
		t.Fatalf("b is %v after only a dead sibling had contact, want idle", b.Awareness.State)
	}

	for i := 0; i < 200 && a.Awareness.State != AlertEngaged; i++ {
		a.Update(p, l)
		b.Update(p, l)
	}
	if a.Awareness.State != AlertEngaged {
		t.Fatalf("a never engaged (%v)", a.Awareness.State)
	}
	b.Update(p, l)
	if b.Awareness.State != AlertEngaged {
		t.Fatalf("b is %v after its sibling engaged, want engaged", b.Awareness.State)
	}
	if b.Awareness.LastKnownX != a.Awareness.LastKnownX || b.Awareness.LastKnownY != a.Awareness.LastKnownY {
		t.Errorf("b last known (%d,%d), want a's (%d,%d)", b.Awareness.LastKnownX, b.Awareness.LastKnownY, a.Awareness.LastKnownX, a.Awareness.LastKnownY)
	}
	// While a keeps contact, b does not give up.
	for i := 0; i < 400; i++ {
		a.Update(p, l)
		b.Update(p, l)
	}
	if b.Awareness.State != AlertEngaged {
		t.Errorf("b is %v while its sibling still has contact, want engaged", b.Awareness.State)
	}
}

// Before this, a swarm monster next to the player kept stepping (often onto
// the player's own tile) and so never stood still long enough to attack.
func TestSwarm_StopsBesideTarget(t *testing.T) {
	l := openLevel(14, 11)
	m := testMonster("swarm", 7, 5, NewSwarmBehavior(4))
	m.Siblings = []*Monster{m}
	p := testPlayer(6, 5)
	untilStateU(t, m, p, l, AlertEngaged, 200)
	runUpdates(m, p, l, 200)
	if m.TileX != 7 || m.TileY != 5 {
		t.Errorf("moved to (%d,%d) though already beside the player", m.TileX, m.TileY)
	}
}

func TestRanged_BacksOffOnceEngaged(t *testing.T) {
	for _, tc := range behaviourCases() {
		if tc.name != "ranged" && tc.name != "caster" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			l := openLevel(20, 11)
			m := testMonster(tc.role, 8, 5, tc.make())
			p := testPlayer(7, 5)
			untilStateU(t, m, p, l, AlertEngaged, 200)
			if m.TileX != 8 {
				t.Fatalf("moved to x=%d before engaging", m.TileX)
			}
			runUpdates(m, p, l, 120)
			if m.TileX <= 8 {
				t.Errorf("still at x=%d with the player adjacent, want it to back off", m.TileX)
			}
		})
	}
}

// Engaged by sound alone, with a wall in the way: it has to move to find a
// line, not stand there unable to fire.
func TestRanged_MovesWhenNoLine(t *testing.T) {
	for _, tc := range behaviourCases() {
		if tc.name != "ranged" && tc.name != "caster" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			l := walledLevel()
			m := testMonster(tc.role, 7, 5, tc.make())
			p := testPlayer(9, 5)
			untilStateU(t, m, p, l, AlertEngaged, 200)
			runUpdates(m, p, l, 90)
			if m.TileX == 7 && m.TileY == 5 {
				t.Error("stood still with no line to the player")
			}
			if len(m.PendingProjectiles) != 0 || len(m.PendingSpells) != 0 {
				t.Error("fired through a wall")
			}
		})
	}
}
