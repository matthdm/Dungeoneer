package game

import (
	"testing"

	"dungeoneer/entities"
	"dungeoneer/levels"
)

// fakeHomer is a projectile the test lands by hand.
type fakeHomer struct {
	landed       bool
	destX, destY float64
}

func (f *fakeHomer) Update(*levels.Level, float64) {}
func (f *fakeHomer) IsFinished() bool               { return false }
func (f *fakeHomer) IsHoming() bool                 { return true }
func (f *fakeHomer) SetDest(x, y float64)           { f.destX, f.destY = x, y }
func (f *fakeHomer) Landed() bool                   { return f.landed }

// An echo dies without XP, gold or loot, so a bare Game can kill it.
func testMonster(hp int) *entities.Monster {
	return &entities.Monster{Name: "Hero Echo", IsEcho: true, HP: hp, MaxHP: hp, TileX: 4, TileY: 4, InterpX: 4, InterpY: 4}
}

func TestPendingHitLandsWithItsProjectileExactlyOnce(t *testing.T) {
	m := testMonster(20)
	g := &Game{Monsters: []*entities.Monster{m}}
	proj := &fakeHomer{}
	g.queueProjectileHit(m, 7, "", proj)

	for i := 0; i < 10; i++ {
		g.steerPendingHits()
		g.resolvePendingHits(false)
	}
	if m.HP != 20 {
		t.Fatalf("HP %d before the projectile landed, want 20", m.HP)
	}
	if m.PendingDamage != 7 {
		t.Fatalf("PendingDamage %d while in flight, want 7", m.PendingDamage)
	}
	if proj.destX != m.BodyX() || proj.destY != m.BodyY() {
		t.Errorf("projectile steered to (%g,%g), want the monster's body (%g,%g)", proj.destX, proj.destY, m.BodyX(), m.BodyY())
	}

	proj.landed = true
	for i := 0; i < 10; i++ {
		g.resolvePendingHits(false)
	}
	if m.HP != 13 {
		t.Errorf("HP %d after landing, want 13 (hit applied once)", m.HP)
	}
	if m.PendingDamage != 0 {
		t.Errorf("PendingDamage %d after landing, want 0", m.PendingDamage)
	}
	if len(g.pendingHits) != 0 {
		t.Errorf("%d hits still pending", len(g.pendingHits))
	}
}

func TestLethalPendingHitDropsTheTarget(t *testing.T) {
	m := testMonster(10)
	other := testMonster(10)
	other.TileX, other.InterpX = 5, 5
	g := &Game{Monsters: []*entities.Monster{m, other}}
	proj := &fakeHomer{}

	g.queueProjectileHit(m, 4, "", &fakeHomer{})
	if m.Doomed() {
		t.Fatal("doomed by a hit that does not kill")
	}
	g.queueProjectileHit(m, 6, "", proj)
	if !m.Doomed() {
		t.Fatal("not doomed with pending damage equal to HP")
	}
	if m.IsDead {
		t.Fatal("dead before the projectile landed")
	}

	// A doomed monster cannot be picked as a target; its neighbour can.
	a := &NewCombatAdapter{}
	a.HandleTargetSelect(g, m.BodyX(), m.BodyY())
	if g.TargetedMonster != other {
		t.Errorf("clicking a doomed monster targeted %v, want its neighbour", g.TargetedMonster)
	}

	proj.landed = true
	g.resolvePendingHits(false)
	if m.IsDead {
		t.Fatal("died from the second hit alone")
	}
	g.resolvePendingHits(true) // flush the first
	if !m.IsDead {
		t.Error("alive after both hits landed")
	}
	if m.PendingDamage != 0 {
		t.Errorf("PendingDamage %d after both hits, want 0", m.PendingDamage)
	}
}

func TestPendingHitResolvesWhenItsProjectileIsLost(t *testing.T) {
	m := testMonster(20)
	g := &Game{Monsters: []*entities.Monster{m}}
	g.queueProjectileHit(m, 5, "", &fakeHomer{}) // never lands

	for i := 0; i < pendingHitMaxTicks-1; i++ {
		g.resolvePendingHits(false)
	}
	if m.HP != 20 {
		t.Fatalf("HP %d before the fallback, want 20", m.HP)
	}
	g.resolvePendingHits(false)
	g.resolvePendingHits(false)
	if m.HP != 15 || m.PendingDamage != 0 {
		t.Errorf("after the fallback HP %d pending %d, want 15 and 0", m.HP, m.PendingDamage)
	}
}

// Leaving the level lands everything in flight at once, so no hit resolves on
// another level and no monster is left waiting for one.
func TestSwapVaultSideFlushesPendingHits(t *testing.T) {
	m := testMonster(20)
	g := &Game{Monsters: []*entities.Monster{m}, Vault: &Vault{}}
	g.queueProjectileHit(m, 5, "", &fakeHomer{})
	g.swapVaultSide()
	if m.HP != 15 || m.PendingDamage != 0 || len(g.pendingHits) != 0 {
		t.Errorf("after the swap HP %d pending %d queued %d, want 15, 0, 0", m.HP, m.PendingDamage, len(g.pendingHits))
	}
}

// A hit on a monster that died some other way while the projectile flew does
// nothing to it and still clears.
func TestPendingHitOnADeadMonsterIsDropped(t *testing.T) {
	m := testMonster(3)
	g := &Game{Monsters: []*entities.Monster{m}}
	proj := &fakeHomer{}
	g.queueProjectileHit(m, 5, "", proj)
	m.TakeDamage(3, &g.HitMarkers, &g.DamageNumbers)
	hp := m.HP
	proj.landed = true
	g.resolvePendingHits(false)
	if m.HP != hp || m.PendingDamage != 0 || len(g.pendingHits) != 0 {
		t.Errorf("HP %d (was %d) pending %d queued %d", m.HP, hp, m.PendingDamage, len(g.pendingHits))
	}
}
