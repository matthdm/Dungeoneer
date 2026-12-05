package entities

import (
	"dungeoneer/coords"
	"dungeoneer/levels"
	"math"
	"testing"
)

// stubBehavior counts how often it is asked to act and never moves.
type stubBehavior struct{ calls int }

func (s *stubBehavior) Update(m *Monster, p *Player, level *levels.Level) { s.calls++ }

// forceEngaged puts the monster straight into the engaged state on the
// player's trail, skipping the reaction delay.
func forceEngaged(m *Monster, p *Player, l *levels.Level) {
	m.updateAwareness(p, l)
	m.Awareness.alert(p.TileX, p.TileY)
}

// meleeBeside returns an engaged monster of the given role on (6,5) with a
// stub behaviour, and a player on (5,5).
func meleeBeside(role string) (*Monster, *Player, *levels.Level, *stubBehavior) {
	l := openLevel(14, 11)
	p := testPlayer(5, 5)
	stub := &stubBehavior{}
	m := testMonster(role, 6, 5, stub)
	m.ensureAttack()
	forceEngaged(m, p, l)
	return m, p, l, stub
}

func TestAttackDefForRole(t *testing.T) {
	cases := []struct {
		role string
		rate int
		want AttackDef
	}{
		{"melee", 45, AttackDef{Kind: AttackMelee, WindupTicks: 30, RecoverTicks: 15, StartRange: 1.5, HitRange: 1.5}},
		{"", 45, AttackDef{Kind: AttackMelee, WindupTicks: 30, RecoverTicks: 15, StartRange: 1.5, HitRange: 1.5}},
		{"nonsense", 45, AttackDef{Kind: AttackMelee, WindupTicks: 30, RecoverTicks: 15, StartRange: 1.5, HitRange: 1.5}},
		{"melee", 20, AttackDef{Kind: AttackMelee, WindupTicks: 30, RecoverTicks: 12, StartRange: 1.5, HitRange: 1.5}},
		{"elite", 55, AttackDef{Kind: AttackMelee, WindupTicks: 45, RecoverTicks: 15, StartRange: 1.5, HitRange: 2.0}},
		{"elite", 80, AttackDef{Kind: AttackMelee, WindupTicks: 45, RecoverTicks: 35, StartRange: 1.5, HitRange: 2.0}},
		{"swarm", 30, AttackDef{Kind: AttackMelee, WindupTicks: 15, RecoverTicks: 15, StartRange: 1.5, HitRange: 1.5}},
		{"swarm", 20, AttackDef{Kind: AttackMelee, WindupTicks: 15, RecoverTicks: 10, StartRange: 1.5, HitRange: 1.5}},
		{"ambush", 40, AttackDef{Kind: AttackMelee, WindupTicks: 20, RecoverTicks: 20, StartRange: 1.5, HitRange: 1.5}},
		{"ranged", 60, AttackDef{Kind: AttackProjectile, WindupTicks: 20, RecoverTicks: 40, StartRange: 6}},
		{"caster", 70, AttackDef{Kind: AttackSpell, WindupTicks: 40, RecoverTicks: 50, StartRange: 7, LockAim: true, SpellName: "fireball"}},
	}
	for _, tc := range cases {
		if got := AttackDefForRole(tc.role, tc.rate); got != tc.want {
			t.Errorf("AttackDefForRole(%q, %d) = %+v, want %+v", tc.role, tc.rate, got, tc.want)
		}
	}
}

func TestMelee_NoDamageBeforeWindupEnds(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	hp := p.HP
	m.Update(p, l) // wind-up begins
	if m.AttackState.Phase != AttackWindup {
		t.Fatalf("phase %v after the first engaged tick beside the player, want wind-up", m.AttackState.Phase)
	}
	runUpdates(m, p, l, m.Attack.WindupTicks-1)
	if p.HP != hp {
		t.Fatalf("player lost %d HP before the wind-up ended", hp-p.HP)
	}
	m.Update(p, l)
	if p.HP != hp-10 {
		t.Fatalf("player HP %d after the wind-up, want %d", p.HP, hp-10)
	}
	if m.AttackState.Phase != AttackRecover {
		t.Errorf("phase %v after the strike, want recover", m.AttackState.Phase)
	}
}

// One hit per AttackRate ticks: the old code counted the timer twice and hit
// every 23 ticks at AttackRate 45.
func TestMelee_CycleEqualsAttackRate(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	wantEvery(t, "melee hits", hitTicks(m, p, l, 600), 1+30, 45, 13)
}

func TestMelee_RealBehavioursKeepTheCadence(t *testing.T) {
	for _, tc := range behaviourCases() {
		if tc.name == "ranged" || tc.name == "caster" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			l := openLevel(14, 11)
			p := testPlayer(5, 5)
			m := testMonster(tc.role, 6, 5, tc.make())
			m.Siblings = []*Monster{m}
			forceEngaged(m, p, l)
			def := AttackDefForRole(tc.role, m.AttackRate)
			cycle := def.WindupTicks + def.RecoverTicks
			got := hitTicks(m, p, l, 600)
			wantEvery(t, tc.name+" hits", got, 1+def.WindupTicks, cycle, (600-1-def.WindupTicks)/cycle+1)
			if m.TileX != 6 || m.TileY != 5 {
				t.Errorf("left its tile for (%d,%d) while beside the player", m.TileX, m.TileY)
			}
		})
	}
}

func TestMelee_StepOutDodges(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	hp := p.HP
	runUpdates(m, p, l, 10)
	placePlayer(p, 3, 5) // 3 tiles away, beyond HitRange
	runUpdates(m, p, l, m.Attack.WindupTicks)
	if p.HP != hp {
		t.Errorf("player lost %d HP after stepping out of reach", hp-p.HP)
	}
	if m.AttackState.Phase != AttackRecover {
		t.Errorf("phase %v after a miss, want recover", m.AttackState.Phase)
	}
}

func TestElite_ReachesFurtherThanItStarts(t *testing.T) {
	m, p, l, _ := meleeBeside("elite")
	hp := p.HP
	runUpdates(m, p, l, 10)
	// 1.8 tiles away: outside the 1.5 start range, inside the 2.0 hit range.
	p.MoveController.InterpX = 4.2
	runUpdates(m, p, l, m.Attack.WindupTicks)
	if p.HP == hp {
		t.Error("an elite's swing missed a player 1.8 tiles away")
	}
}

func TestMelee_NeedsEngaged(t *testing.T) {
	l := openLevel(14, 11)
	p := testPlayer(5, 5)
	m := testMonster("melee", 6, 5, &stubBehavior{})
	hp := p.HP
	sawNoticing := false
	for i := 0; i < 200 && m.Awareness.State != AlertEngaged; i++ {
		m.Update(p, l)
		if m.Awareness.State != AlertEngaged {
			sawNoticing = sawNoticing || m.Awareness.State == AlertNoticing
			if m.AttackState.Phase != AttackReady {
				t.Fatalf("began a wind-up while %v", m.Awareness.State)
			}
		}
	}
	if !sawNoticing || m.Awareness.State != AlertEngaged {
		t.Fatalf("did not go through noticing to engaged (now %v)", m.Awareness.State)
	}
	if p.HP != hp {
		t.Error("player was hit before the monster engaged")
	}
}

func TestMelee_NotWhileMoving(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	m.MovementDuration = 1000
	m.MoveTo(6, 6)
	runUpdates(m, p, l, 50)
	if m.AttackState.Phase != AttackReady {
		t.Errorf("phase %v while mid-step, want ready", m.AttackState.Phase)
	}
}

func TestCommitted_BlocksBehaviour(t *testing.T) {
	m, p, l, stub := meleeBeside("melee")
	runUpdates(m, p, l, 300)
	// The behaviour acts on the first tick only; from then on the monster is
	// always winding up or recovering, and a fresh wind-up starts the moment
	// recovery ends.
	if stub.calls != 1 {
		t.Errorf("behaviour ran %d times in 300 ticks of back-to-back attacks, want 1", stub.calls)
	}
	if !m.Committed() {
		t.Error("Committed() is false mid-cycle")
	}
	placePlayer(p, 1, 1)
	runUpdates(m, p, l, 100)
	if m.Committed() {
		t.Error("still committed long after the player left")
	}
	if stub.calls < 40 {
		t.Errorf("behaviour ran only %d times after the player left", stub.calls)
	}
}

func TestAttack_DeathCancelsStrike(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	hp := p.HP
	runUpdates(m, p, l, 10)
	m.IsDead = true
	runUpdates(m, p, l, 100)
	if p.HP != hp {
		t.Error("a monster that died mid-wind-up still struck")
	}
}

func TestMelee_OnHitEffectOnlyOnHit(t *testing.T) {
	tmpl := &StatusEffect{Type: EffectPoison, Duration: 5, TickRate: 1, Value: 2, Source: "test"}

	m, p, l, _ := meleeBeside("melee")
	m.OnHitEffect = tmpl
	runUpdates(m, p, l, 10)
	placePlayer(p, 2, 5)
	runUpdates(m, p, l, 40)
	if len(p.Effects.Effects) != 0 {
		t.Fatal("a missed swing applied its on-hit effect")
	}

	m, p, l, _ = meleeBeside("melee")
	m.OnHitEffect = tmpl
	runUpdates(m, p, l, 1+m.Attack.WindupTicks)
	if len(p.Effects.Effects) != 1 {
		t.Fatalf("%d effects on the player after a landed swing, want 1", len(p.Effects.Effects))
	}
	if p.Effects.Effects[0] == tmpl {
		t.Error("the template itself was attached to the player, not a copy")
	}
}

func TestMelee_DamageModifierApplies(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	m.Effects.AddEffect(&StatusEffect{Type: EffectWeaken, Duration: 100, Value: 50, Source: "test"})
	want := int(float64(m.Damage) * m.Effects.DamageModifier())
	if want == m.Damage {
		t.Skip("weaken does not change DamageModifier in this build")
	}
	hp := p.HP
	runUpdates(m, p, l, 1+m.Attack.WindupTicks)
	if hp-p.HP != want {
		t.Errorf("dealt %d, want %d", hp-p.HP, want)
	}
}

func TestMelee_RootedStillAttacks(t *testing.T) {
	m, p, l, stub := meleeBeside("melee")
	m.IsRooted = true
	hp := p.HP
	runUpdates(m, p, l, 1+m.Attack.WindupTicks)
	if p.HP == hp {
		t.Error("a rooted monster did not attack")
	}
	if stub.calls != 0 {
		t.Error("a rooted monster's behaviour ran")
	}
}

func TestMelee_InvulnerablePlayerTakesNothing(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	p.IsInvulnerable = true
	hp := p.HP
	runUpdates(m, p, l, 200)
	if p.HP != hp {
		t.Error("an invulnerable player lost HP")
	}
}

func TestMelee_NoSwingThroughWallCorner(t *testing.T) {
	l := openLevel(14, 11)
	wall(l, [2]int{5, 5}, [2]int{6, 6})
	p := testPlayer(5, 6)
	m := testMonster("melee", 6, 5, &stubBehavior{})
	forceEngaged(m, p, l)
	hp := p.HP
	runUpdates(m, p, l, 200)
	if p.HP != hp {
		t.Error("hit the player diagonally through a wall corner")
	}
}

// rangedAt returns an engaged ranged or caster monster on (9,5) with its real
// behaviour, facing a player on (5,5).
func rangedAt(role string) (*Monster, *Player, *levels.Level) {
	l := openLevel(20, 11)
	p := testPlayer(5, 5)
	var b MonsterBehavior = NewRangedBehavior(6)
	if role == "caster" {
		b = NewCasterBehavior(7)
	}
	m := testMonster(role, 9, 5, b)
	forceEngaged(m, p, l)
	return m, p, l
}

func TestProjectile_OneShotAimedAtRelease(t *testing.T) {
	m, p, l := rangedAt("ranged")
	m.Update(p, l)
	if m.AttackState.Phase != AttackWindup || m.Attack.Kind != AttackProjectile {
		t.Fatalf("phase %v kind %v, want a projectile wind-up", m.AttackState.Phase, m.Attack.Kind)
	}
	runUpdates(m, p, l, m.Attack.WindupTicks-1)
	if len(m.PendingProjectiles) != 0 {
		t.Fatal("fired before the wind-up ended")
	}
	placePlayer(p, 9, 1) // straight "up" the map from the monster
	m.Update(p, l)
	if len(m.PendingProjectiles) != 1 {
		t.Fatalf("%d projectiles after the wind-up, want 1", len(m.PendingProjectiles))
	}
	proj := m.PendingProjectiles[0]
	if math.Abs(proj.DirX) > 1e-9 || proj.DirY >= 0 {
		t.Errorf("projectile direction (%.2f,%.2f), want straight at where the player is now (0,-1)", proj.DirX, proj.DirY)
	}
	if proj.Damage != m.Damage {
		t.Errorf("projectile damage %d, want %d", proj.Damage, m.Damage)
	}
	runUpdates(m, p, l, m.Attack.RecoverTicks-1)
	if len(m.PendingProjectiles) != 1 {
		t.Error("fired again during recovery")
	}
}

func TestProjectile_DamageOverride(t *testing.T) {
	m, p, l := rangedAt("ranged")
	m.Behavior.(*RangedBehavior).ProjectileDmg = 3
	runUpdates(m, p, l, 1+20)
	if len(m.PendingProjectiles) != 1 || m.PendingProjectiles[0].Damage != 3 {
		t.Fatalf("projectiles %v, want one dealing 3", m.PendingProjectiles)
	}
}

func TestSpell_AimLockedAtWindupStart(t *testing.T) {
	m, p, l := rangedAt("caster")
	m.Update(p, l)
	if m.AttackState.Phase != AttackWindup || m.Attack.Kind != AttackSpell {
		t.Fatalf("phase %v kind %v, want a spell wind-up", m.AttackState.Phase, m.Attack.Kind)
	}
	want := coords.WorldPos{X: 5, Y: 5}.BodyCenter()
	if m.AttackState.AimX != want.X || m.AttackState.AimY != want.Y {
		t.Fatalf("aim (%.2f,%.2f), want the player's body (%.2f,%.2f)", m.AttackState.AimX, m.AttackState.AimY, want.X, want.Y)
	}
	placePlayer(p, 6, 8)
	runUpdates(m, p, l, m.Attack.WindupTicks)
	if len(m.PendingSpells) != 1 {
		t.Fatalf("%d spells after the wind-up, want 1", len(m.PendingSpells))
	}
	sc := m.PendingSpells[0]
	if sc.TargetX != want.X || sc.TargetY != want.Y {
		t.Errorf("spell target (%.2f,%.2f), want where the player stood when the wind-up began (%.2f,%.2f)", sc.TargetX, sc.TargetY, want.X, want.Y)
	}
	if sc.SpellName != "fireball" || sc.Damage != m.Damage {
		t.Errorf("spell %q dealing %d, want fireball dealing %d", sc.SpellName, sc.Damage, m.Damage)
	}
}

func TestBeginAttack_Refusals(t *testing.T) {
	t.Run("no line of sight", func(t *testing.T) {
		l := walledLevel()
		p := testPlayer(10, 5)
		m := testMonster("ranged", 6, 5, nil)
		m.Attack = AttackDefForRole("ranged", 60)
		forceEngaged(m, p, l)
		if m.BeginAttack(p, l) {
			t.Error("began an attack through a wall")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		l := openLevel(30, 11)
		p := testPlayer(20, 5)
		m := testMonster("ranged", 6, 5, nil)
		m.Attack = AttackDefForRole("ranged", 60)
		forceEngaged(m, p, l)
		if m.BeginAttack(p, l) {
			t.Error("began an attack from 14 tiles away")
		}
	})
	t.Run("not engaged", func(t *testing.T) {
		l := openLevel(30, 11)
		p := testPlayer(9, 5)
		m := testMonster("ranged", 6, 5, nil)
		m.Attack = AttackDefForRole("ranged", 60)
		m.updateAwareness(p, l)
		if m.BeginAttack(p, l) {
			t.Errorf("began an attack while %v", m.Awareness.State)
		}
	})
	t.Run("already committed", func(t *testing.T) {
		l := openLevel(30, 11)
		p := testPlayer(9, 5)
		m := testMonster("ranged", 6, 5, nil)
		m.Attack = AttackDefForRole("ranged", 60)
		forceEngaged(m, p, l)
		if !m.BeginAttack(p, l) {
			t.Fatal("refused a legal attack")
		}
		if m.BeginAttack(p, l) {
			t.Error("began a second attack mid-wind-up")
		}
	})
	t.Run("dead player", func(t *testing.T) {
		l := openLevel(30, 11)
		p := testPlayer(9, 5)
		m := testMonster("ranged", 6, 5, nil)
		m.Attack = AttackDefForRole("ranged", 60)
		forceEngaged(m, p, l)
		p.IsDead = true
		if m.BeginAttack(p, l) {
			t.Error("began an attack on a dead player")
		}
	})
}

func TestWindupProgress(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	if m.WindupProgress() != 0 {
		t.Fatalf("progress %v when ready, want 0", m.WindupProgress())
	}
	last := -1.0
	for i := 0; i < m.AttackRate; i++ {
		m.Update(p, l)
		prog := m.WindupProgress()
		if m.AttackState.Phase == AttackWindup {
			if prog <= last || prog < 0 || prog >= 1 {
				t.Fatalf("tick %d: wind-up progress %v after %v, want rising within [0,1)", i, prog, last)
			}
			last = prog
		} else if prog != 0 {
			t.Fatalf("tick %d: progress %v in phase %v, want 0", i, prog, m.AttackState.Phase)
		}
	}
	if last < 0.9 {
		t.Errorf("wind-up progress peaked at %v, want close to 1", last)
	}
}

// A taunted monster drops its own behaviour and closes to fight in melee,
// whatever it normally does. The swing is still telegraphed.
func TestTaunt_RangedMonsterMeleesWithWindup(t *testing.T) {
	l := openLevel(20, 11)
	p := testPlayer(5, 5)
	m := testMonster("ranged", 6, 5, NewRangedBehavior(6))
	m.Taunt(100000)
	hp := p.HP
	m.Update(p, l)
	if m.AttackState.Phase != AttackWindup {
		t.Fatalf("phase %v, want a wind-up beside the player", m.AttackState.Phase)
	}
	runUpdates(m, p, l, 29)
	if p.HP != hp {
		t.Fatal("taunted monster hit without a full wind-up")
	}
	m.Update(p, l)
	if p.HP != hp-m.Damage {
		t.Errorf("player HP %d, want %d", p.HP, hp-m.Damage)
	}
	if len(m.PendingProjectiles) != 0 {
		t.Error("a taunted ranged monster fired")
	}
	if m.TileX != 6 || m.TileY != 5 {
		t.Errorf("moved to (%d,%d) instead of standing and fighting", m.TileX, m.TileY)
	}
}

func TestTaunt_MonsterWalksOnePaceAtATime(t *testing.T) {
	l := openLevel(20, 11)
	p := testPlayer(15, 5)
	m := testMonster("ranged", 2, 5, NewRangedBehavior(6))
	m.Taunt(100000)
	got := tileArrivals(m, p, l, 200)
	if len(got) < 4 {
		t.Fatalf("barely moved: %v", got)
	}
	for _, gap := range intervals(got) {
		if gap != m.MovementDuration {
			t.Fatalf("step gaps %v, want all %d", intervals(got), m.MovementDuration)
		}
	}
}

func TestUpdateAttack_ZeroAllocs(t *testing.T) {
	m, p, l, _ := meleeBeside("melee")
	p.IsInvulnerable = true // keep the player's own damage pipeline out of the measurement
	if n := testing.AllocsPerRun(600, func() { m.Update(p, l) }); n != 0 {
		t.Errorf("a melee attack cycle allocates %v times per tick", n)
	}
}
