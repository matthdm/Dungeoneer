package entities

import "testing"

// An engaged melee monster far from the player sprints: one tile per half
// MovementDuration. Within chargeMinTiles it is back to its normal pace.
func TestCharge_SprintsFarWalksNear(t *testing.T) {
	l := openLevel(30, 11)
	p := testPlayer(13, 5) // beyond sight (7), reached before the trail goes cold
	m := testMonster("melee", 2, 5, NewRoamingWanderBehavior(5))
	m.Update(p, l) // readies awareness
	m.Awareness.alert(p.TileX, p.TileY)

	var ticks, dists []int
	last := m.TileX
	for i := 1; i <= 600 && m.TileX < 12; i++ {
		m.Update(p, l)
		if m.TileX != last {
			ticks = append(ticks, i)
			dists = append(dists, p.TileX-last) // distance when the step began
			last = m.TileX
		}
	}
	if len(ticks) < 10 {
		t.Fatalf("monster did not reach the player: arrivals %v", ticks)
	}
	gaps := intervals(ticks)
	for i, gap := range gaps {
		want := m.MovementDuration
		if dists[i+1] > chargeMinTiles {
			want = m.MovementDuration / 2
		}
		if gap != want {
			t.Fatalf("step begun %d tiles away took %d ticks, want %d (gaps %v)", dists[i+1], gap, want, gaps)
		}
	}
}

// Ranged monsters keep their pace: closing fast is the melee roles' job.
func TestCharge_RangedDoesNotSprint(t *testing.T) {
	m := testMonster("ranged", 2, 5, NewRangedBehavior(6))
	m.Attack = AttackDefForRole("ranged", m.AttackRate)
	m.Awareness.State = AlertEngaged
	if m.charging(10) {
		t.Error("ranged monster charges")
	}
}

func TestChargeTicks_HasAFloor(t *testing.T) {
	m := &Monster{MovementDuration: 10}
	if got := m.chargeTicks(); got != chargeMinTicks {
		t.Errorf("chargeTicks = %d, want floor %d", got, chargeMinTicks)
	}
}

// Hitting one monster from beyond its sight brings the others that can see it.
func TestSpreadAlerts_HitMonsterAlertsThoseInSight(t *testing.T) {
	l := openLevel(40, 11)
	p := testPlayer(35, 5) // beyond everyone's sight
	hit := testMonster("melee", 10, 5, NewRoamingWanderBehavior(5))
	near := testMonster("melee", 12, 7, NewAmbushBehavior(4))
	far := testMonster("melee", 22, 5, NewAmbushBehavior(4)) // 12 tiles from hit
	all := []*Monster{hit, near, far}
	for _, m := range all {
		m.Update(p, l)
	}
	SpreadAlerts(all, l)
	for _, m := range all {
		if m.Awareness.State != AlertIdle {
			t.Fatalf("monster engaged before anything happened: %v", m.Awareness.State)
		}
	}

	var markers []HitMarker
	var nums []DamageNumber
	hit.TakeDamage(1, &markers, &nums)
	for _, m := range all {
		m.Update(p, l)
	}
	SpreadAlerts(all, l)

	if hit.Awareness.State != AlertEngaged {
		t.Fatalf("hit monster is %v, want engaged", hit.Awareness.State)
	}
	if near.Awareness.State != AlertEngaged {
		t.Errorf("monster in sight of the hit one is %v, want engaged", near.Awareness.State)
	}
	if near.Awareness.LastKnownX != p.TileX || near.Awareness.LastKnownY != p.TileY {
		t.Errorf("alerted monster heads for (%d,%d), want the player at (%d,%d)",
			near.Awareness.LastKnownX, near.Awareness.LastKnownY, p.TileX, p.TileY)
	}
	if far.Awareness.State != AlertIdle {
		t.Errorf("monster beyond packAlertRange is %v, want idle", far.Awareness.State)
	}
	// An alerted monster does not call out in turn.
	if near.Awareness.callOut {
		t.Error("alerted monster would chain the alert")
	}
}

func TestSpreadAlerts_WallBlocksTheCall(t *testing.T) {
	l := openLevel(40, 11)
	for y := 0; y < 11; y++ {
		l.Tile(12, y).IsWalkable = false
	}
	p := testPlayer(35, 5)
	hit := testMonster("melee", 10, 5, NewRoamingWanderBehavior(5))
	other := testMonster("melee", 14, 5, NewAmbushBehavior(4))
	all := []*Monster{hit, other}
	for _, m := range all {
		m.Update(p, l)
	}
	var markers []HitMarker
	var nums []DamageNumber
	hit.TakeDamage(1, &markers, &nums)
	for _, m := range all {
		m.Update(p, l)
	}
	SpreadAlerts(all, l)
	if other.Awareness.State != AlertIdle {
		t.Errorf("monster behind a wall is %v, want idle", other.Awareness.State)
	}
}

// A ranged monster fires from the player's own reach.
func TestRanged_ShootsFromEightTiles(t *testing.T) {
	l := openLevel(30, 11)
	p := testPlayer(18, 5)
	m := testMonster("ranged", 10, 5, NewRangedBehavior(6))
	fired := false
	for i := 0; i < 300 && !fired; i++ {
		m.Update(p, l)
		fired = len(m.PendingProjectiles) > 0
	}
	if !fired {
		t.Fatalf("no shot from 8 tiles (state %v, at %d,%d)", m.Awareness.State, m.TileX, m.TileY)
	}
	if m.TileX != 10 {
		t.Errorf("monster walked to %d before firing; it should fire from where it stood", m.TileX)
	}
}
