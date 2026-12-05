package entities

import (
	"dungeoneer/coords"
	"dungeoneer/levels"
)

// AttackKind is what happens when a wind-up ends.
type AttackKind uint8

const (
	AttackMelee      AttackKind = iota // hits the player if still in reach
	AttackProjectile                   // fires a MonsterProjectile at the player
	AttackSpell                        // queues a PendingSpellCast at the aim point
)

// AttackDef describes one telegraphed attack. A full cycle is WindupTicks +
// RecoverTicks; the monster stands still for all of it.
type AttackDef struct {
	Kind         AttackKind
	WindupTicks  int
	RecoverTicks int
	StartRange   float64 // begin the wind-up when the player is this close (tiles, body to body)
	HitRange     float64 // melee: the strike lands if the player is still this close
	LockAim      bool    // spell: aim at where the player stood when the wind-up began
	SpellName    string
	Damage       int // 0 = the monster's Damage
}

// AttackPhase is where a monster is in its attack cycle.
type AttackPhase uint8

const (
	AttackReady AttackPhase = iota
	AttackWindup
	AttackRecover
)

func (p AttackPhase) String() string {
	switch p {
	case AttackReady:
		return "ready"
	case AttackWindup:
		return "wind-up"
	case AttackRecover:
		return "recover"
	}
	return "unknown"
}

// AttackState is the progress of the attack in flight.
type AttackState struct {
	Phase      AttackPhase
	Ticks      int     // ticks spent in Phase
	AimX, AimY float64 // world point: the player's body when the wind-up began

	def   AttackDef // the attack in flight; may differ from Monster.Attack while taunted
	fresh bool      // the wind-up began this tick, so it has not run for a tick yet
}

// Def returns the attack currently winding up or recovering. It is only
// meaningful while the monster is Committed.
func (s *AttackState) Def() AttackDef { return s.def }

// AttackDefForRole returns the default attack for an enemy role. Melee roles
// fit their whole cycle into attackRate ticks, subject to a minimum recovery.
// An empty or unknown role gets the melee attack.
func AttackDefForRole(role string, attackRate int) AttackDef {
	melee := func(windup, minRecover int, hitRange float64) AttackDef {
		recover := attackRate - windup
		if recover < minRecover {
			recover = minRecover
		}
		return AttackDef{Kind: AttackMelee, WindupTicks: windup, RecoverTicks: recover, StartRange: coords.MeleeRange, HitRange: hitRange}
	}
	switch role {
	case "elite":
		return melee(45, 15, 2.0)
	case "swarm":
		return melee(15, 10, coords.MeleeRange)
	case "ambush":
		return melee(20, 12, coords.MeleeRange)
	case "ranged":
		return AttackDef{Kind: AttackProjectile, WindupTicks: 20, RecoverTicks: 40, StartRange: 6}
	case "caster":
		return AttackDef{Kind: AttackSpell, WindupTicks: 40, RecoverTicks: 50, StartRange: 7, LockAim: true, SpellName: "fireball"}
	}
	return melee(30, 12, coords.MeleeRange)
}

// Committed reports whether the monster is winding up or recovering. A
// committed monster does not move or pick a new action.
func (m *Monster) Committed() bool { return m.AttackState.Phase != AttackReady }

// WindupProgress is how far through its wind-up the monster is, from 0 up to
// (not including) 1. It is 0 in any other phase.
func (m *Monster) WindupProgress() float64 {
	st := &m.AttackState
	if st.Phase != AttackWindup || st.def.WindupTicks <= 0 {
		return 0
	}
	return float64(st.Ticks) / float64(st.def.WindupTicks)
}

// ensureAttack fills in the role's default attack the first time it is needed.
func (m *Monster) ensureAttack() {
	if m.Attack.WindupTicks == 0 {
		m.Attack = AttackDefForRole(m.Role, m.AttackRate)
	}
}

// BeginAttack starts the wind-up of the monster's own attack if it can: it
// must be engaged, ready, standing still and alive, with the player alive, in
// StartRange and in a clear line. It reports whether the wind-up began.
func (m *Monster) BeginAttack(p *Player, level *levels.Level) bool {
	m.ensureAttack()
	return m.beginAttackWith(m.Attack, p, level)
}

func (m *Monster) beginAttackWith(def AttackDef, p *Player, level *levels.Level) bool {
	if m.IsDead || p.IsDead || m.Moving || m.Committed() || m.Awareness.State != AlertEngaged {
		return false
	}
	target := p.Pos().BodyCenter()
	if m.Pos().BodyCenter().DistTo(target) > def.StartRange || !m.hasLineTo(p, level) {
		return false
	}
	m.AttackState = AttackState{Phase: AttackWindup, AimX: target.X, AimY: target.Y, def: def, fresh: true}
	m.faceTile(target.TileX(), target.TileY())
	return true
}

// updateAttack advances the attack cycle by one tick. Melee attacks begin by
// themselves when the player is in reach; ranged and spell attacks begin when
// the behaviour calls BeginAttack.
func (m *Monster) updateAttack(p *Player, level *levels.Level) {
	if m.IsDead {
		return
	}
	m.ensureAttack()
	st := &m.AttackState
	// A wind-up lasts WindupTicks full ticks after the one it began on,
	// whether it began earlier this tick (from a behaviour) or below.
	fresh := st.fresh
	st.fresh = false
	switch st.Phase {
	case AttackWindup:
		if fresh {
			return
		}
		st.Ticks++
		if st.Ticks >= st.def.WindupTicks {
			m.strike(p)
			st.Phase, st.Ticks = AttackRecover, 0
		}
		return
	case AttackRecover:
		st.Ticks++
		if st.Ticks < st.def.RecoverTicks {
			return
		}
		st.Phase, st.Ticks = AttackReady, 0
		// Fall through: a monster still in reach swings again at once, so the
		// cycle is exactly wind-up plus recovery.
	}
	if m.Attack.Kind == AttackMelee && m.BeginAttack(p, level) {
		st.fresh = false
	}
}

// monsterProjectileSpeed is in tiles per tick (12 tiles a second): a shot
// from full range gives a moving player two thirds of a second to step aside.
const monsterProjectileSpeed = 0.2

// strike resolves the attack whose wind-up has just ended.
func (m *Monster) strike(p *Player) {
	st := &m.AttackState
	dmg := st.def.Damage
	if dmg == 0 {
		dmg = m.Damage
	}
	from, to := m.Pos().BodyCenter(), p.Pos().BodyCenter()
	switch st.def.Kind {
	case AttackMelee:
		if p.IsDead || from.DistTo(to) > st.def.HitRange {
			return // the player got clear
		}
		p.TakeDamage(int(float64(dmg) * m.Effects.DamageModifier()))
		if m.OnHitEffect != nil {
			clone := *m.OnHitEffect
			p.Effects.AddEffect(&clone)
		}
	case AttackProjectile:
		// Body to body, in world space: the same points HitsPlayer tests
		// against and the same points the projectile is drawn between.
		m.PendingProjectiles = append(m.PendingProjectiles, NewMonsterProjectile(from.X, from.Y, to.X, to.Y, monsterProjectileSpeed, dmg))
	case AttackSpell:
		if st.def.LockAim {
			to.X, to.Y = st.AimX, st.AimY
		}
		m.PendingSpells = append(m.PendingSpells, PendingSpellCast{
			SpellName: st.def.SpellName,
			OriginX:   from.X,
			OriginY:   from.Y,
			TargetX:   to.X,
			TargetY:   to.Y,
			Damage:    dmg,
		})
	}
}

// Stagger knocks a monster out of an attack it is winding up: the attack is
// lost and the monster spends its recovery before it can start another. It
// reports whether an attack was interrupted. Elites, bosses and echoes are
// not staggered.
func (m *Monster) Stagger() bool {
	if m.IsDead || !m.telegraphs() || m.Role == "elite" || m.AttackState.Phase != AttackWindup {
		return false
	}
	m.AttackState.Phase, m.AttackState.Ticks, m.AttackState.fresh = AttackRecover, 0, false
	return true
}
