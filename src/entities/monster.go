package entities

import (
	"dungeoneer/coords"
	"dungeoneer/levels"
	"dungeoneer/pathing"
	"dungeoneer/spells"
	"dungeoneer/sprites"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type MonsterBehavior interface {
	Update(m *Monster, player *Player, level *levels.Level)
}

//AggressiveBehavior
//AmbushBehavior
//PatrolBehavior
//BossBehavior

type Monster struct {
	Name       string
	Sprite     *ebiten.Image
	LeftFacing bool
	BobOffset  float64
	Anim       Anim // drawing-only motion; see anim.go

	// Grid position
	TileX, TileY int

	// Interpolation
	InterpX, InterpY float64
	StartX, StartY   float64
	TargetX, TargetY float64
	InterpTicks      int
	Moving           bool
	stepTicks        int // length of the step in progress; 0 = MovementDuration

	// Movement logic
	Path             []pathing.PathNode
	TickCount        int
	MovementDuration int // ticks per tile
	RecalcCooldown   int
	PathTargetX      int // player position when path was computed
	PathTargetY      int

	// Combat
	Behavior       MonsterBehavior
	HP             int
	MaxHP          int
	// PendingDamage is damage already dealt by the combat engine whose
	// projectile is still in the air. It comes off HP when the projectile lands.
	PendingDamage  int
	Damage         int
	HitRadius      float64 // combat hit radius in tile units (feet-anchored)
	AttackRate     int
	AttackTick     int
	IsDead         bool
	DyingTicks     int // counts down from 30 after death for fade-out rendering
	FlashTick      int
	FlashTicksLeft int // total ticks remaining for the flash effect

	Level int

	Caster *spells.Caster

	// Phase 7A: echo entities
	IsEcho       bool    // true for echo entities; skips loot tables and XP on death
	EchoLifetime float64 // for HeroEcho: remaining seconds (0 = permanent)

	// DiedFromEffect is set when a damage-over-time effect lands the killing
	// blow inside Update. The game loop sees it, runs the normal death
	// handling (XP, gold, loot, kill count) and clears it.
	DiedFromEffect bool

	IntroFired bool // true after the first-encounter flavor line has fired for this monster's role+biome
	IsRooted   bool // set by new combat engine (ashbound_chain); blocks movement this frame
	// TauntTicks > 0 means the monster has been taunted (wardens_medallion): it
	// drops its own behaviour — kiting, casting from range, patrolling, waiting
	// in ambush — and closes on the player to attack in melee until it runs out.
	TauntTicks int

	// Phase 2 additions
	Role               string               // "melee", "ranged", "elite", "swarm", "caster", "ambush"
	Siblings           []*Monster           // for swarm coordination
	PendingProjectiles []*MonsterProjectile // ranged attacks to be processed by game loop
	PendingSpells      []PendingSpellCast   // spell casts to be processed by game loop
	Effects            EffectHolder         // active buffs/debuffs
	OnHitEffect        *StatusEffect        // if non-nil, applied to player on melee hit

	// Awareness is the alert state machine (see perception.go). Bosses and
	// echoes do not use it.
	Awareness Awareness
	// Attack is the monster's telegraphed attack and AttackState its progress
	// (see attack.go). A zero Attack is filled in from Role on first use.
	Attack      AttackDef
	AttackState AttackState
}

const (
	DefaultMonsterHitRadius = 0.42
)

// Pos returns the monster's current world position as a WorldPos.
// This is the single source of truth — TileX/TileY and BodyX/BodyY derive from it.
func (m *Monster) Pos() coords.WorldPos {
	return coords.WorldPos{X: m.InterpX, Y: m.InterpY}
}

// BodyX returns the cartesian X of the monster's visual/combat body center.
// Doomed reports whether the projectiles already flying at a living monster
// will kill it. A doomed monster keeps acting until they land, but is not
// worth targeting.
func (m *Monster) Doomed() bool {
	return !m.IsDead && m.PendingDamage > 0 && m.HP-m.PendingDamage <= 0
}

func (m *Monster) BodyX() float64 { return m.Pos().BodyCenter().X }

// BodyY returns the cartesian Y of the monster's visual/combat body center.
func (m *Monster) BodyY() float64 { return m.Pos().BodyCenter().Y }

func NewMonster(ss *sprites.SpriteSheet) []*Monster {
	return []*Monster{
		{
			Name:             "Statue",
			TileX:            5,
			TileY:            7,
			InterpX:          5,
			InterpY:          7,
			Sprite:           ss.Statue, // swap in any sprite
			MovementDuration: 45,
			LeftFacing:       true,
			HP:               10,
			MaxHP:            10,
			Damage:           1,
			HitRadius:        DefaultMonsterHitRadius,
			AttackRate:       30,
			IsDead:           false,
			Caster:           spells.NewCaster(),
			Level:            1,
		},
	}
}

func (m *Monster) Update(player *Player, level *levels.Level) {
	if m.HitRadius <= 0 {
		m.HitRadius = DefaultMonsterHitRadius
	}
	//m.TickCount++
	// Smooth interpolation update
	m.UpdateMovement()
	if m.Caster != nil {
		m.Caster.Update(1.0 / 60.0)
	}
	// Tick status effects.
	m.Effects.UpdateEffects(1.0/60.0, func(dmg int) {
		m.HP -= dmg
		if m.HP <= 0 && !m.IsDead {
			m.IsDead = true
			m.DyingTicks = 30
			m.DiedFromEffect = true
		}
	})
	if m.IsDead {
		return
	}
	if m.telegraphs() {
		m.updateAwareness(player, level)
		if m.TauntTicks > 0 {
			// Taunted: drop everything, close on the player and fight in melee.
			m.TauntTicks--
			if !m.Committed() {
				if !m.beginAttackWith(AttackDefForRole("melee", m.AttackRate), player, level) && !m.IsRooted {
					m.chaseLastKnown(level)
				}
			}
		} else if m.Behavior != nil && !m.IsRooted && !m.Committed() {
			m.Behavior.Update(m, player, level)
		}
		m.UpdateFlashStatus()
		m.updateAttack(player, level)
		return
	}
	// Bosses and echoes: the older untelegraphed path.
	if m.TauntTicks > 0 {
		m.TauntTicks--
		if !m.IsRooted {
			m.BasicChaseLogic(player, level)
		}
	} else if m.Behavior != nil && !m.IsRooted {
		m.Behavior.Update(m, player, level)
	}
	m.UpdateFlashStatus()
	m.CombatCheck(player)
}

func (m *Monster) UpdateMovement() {
	if m.Moving {
		m.InterpTicks++
		dur := m.stepTicks
		if dur <= 0 {
			dur = m.MovementDuration
		}
		t := float64(m.InterpTicks) / float64(dur)
		if t > 1 {
			t = 1
		}
		m.InterpX = m.StartX + (m.TargetX-m.StartX)*t
		m.InterpY = m.StartY + (m.TargetY-m.StartY)*t

		if t >= 1 {
			m.Moving = false
			m.TileX = int(m.TargetX)
			m.TileY = int(m.TargetY)
			m.InterpX = m.TargetX
			m.InterpY = m.TargetY
		}
	}
}

func (m *Monster) BasicChaseLogic(p *Player, level *levels.Level) {
	const bobAmplitude = 1.5
	const bobFrequency = 0.15

	m.TickCount++
	m.AttackTick++
	m.BobOffset = math.Sin(float64(m.TickCount)*bobFrequency) * bobAmplitude

	// Smooth interpolation update
	if m.Moving {
		m.InterpTicks++
		t := float64(m.InterpTicks) / float64(m.MovementDuration)
		if t > 1 {
			t = 1
		}
		m.InterpX = m.StartX + (m.TargetX-m.StartX)*t
		m.InterpY = m.StartY + (m.TargetY-m.StartY)*t

		if t >= 1 {
			m.Moving = false
			m.TileX = int(m.TargetX)
			m.TileY = int(m.TargetY)
			m.InterpX = m.TargetX
			m.InterpY = m.TargetY
		}
		return
	}

	if m.RecalcCooldown > 0 {
		m.RecalcCooldown--
	}

	// Recalculate when: path exhausted, next step blocked, or player moved
	// significantly from where the path was targeting.
	playerMoved := false
	dx := m.PathTargetX - p.TileX
	dy := m.PathTargetY - p.TileY
	if dx*dx+dy*dy > 4 { // player moved >2 tiles from original target
		playerMoved = true
	}

	needRecalc := len(m.Path) == 0 ||
		!level.IsWalkable(m.Path[0].X, m.Path[0].Y) ||
		(playerMoved && m.RecalcCooldown <= 0)

	if needRecalc {
		// Find a walkable adjacent tile near the player.
		adjTargets := []struct{ X, Y int }{
			{p.TileX + 1, p.TileY},
			{p.TileX - 1, p.TileY},
			{p.TileX, p.TileY + 1},
			{p.TileX, p.TileY - 1},
		}

		found := false
		for _, target := range adjTargets {
			if level.IsWalkable(target.X, target.Y) {
				m.Path = pathing.AStar(level, m.TileX, m.TileY, target.X, target.Y)
				found = true
				break
			}
		}

		if !found {
			m.Path = nil
		}
		m.PathTargetX = p.TileX
		m.PathTargetY = p.TileY
		m.RecalcCooldown = 15
		if len(m.Path) > 0 && m.Path[0].X == m.TileX && m.Path[0].Y == m.TileY {
			m.Path = m.Path[1:]
		}
	}
	// Move to next tile
	if len(m.Path) > 0 {
		next := m.Path[0]
		if level.IsWalkable(next.X, next.Y) {
			m.MoveTo(next.X, next.Y)
			m.Path = m.Path[1:]
		} else {
			m.Path = nil
		}
	}
}

// stepToward walks the monster one step along a path to (tx, ty), or to a free
// tile beside it when adjacent is true (the way to approach something standing
// on that tile). It reports whether the monster has arrived. An exact
// destination that cannot be reached counts as arrived, so callers waiting on
// arrival always move on. Unlike BasicChaseLogic it leaves the interpolation
// to UpdateMovement and never touches the attack timer.
func (m *Monster) stepToward(tx, ty int, adjacent bool, level *levels.Level) bool {
	m.TickCount++
	m.BobOffset = math.Sin(float64(m.TickCount)*0.15) * 1.5
	if m.Moving {
		return false
	}
	if m.RecalcCooldown > 0 {
		m.RecalcCooldown--
	}

	dist := absi(m.TileX-tx) + absi(m.TileY-ty)
	if dist == 0 || (adjacent && dist == 1) {
		m.Path = nil
		return true
	}

	// An exact destination is re-pathed whenever it changes; a chase target
	// only once it has moved more than two tiles, as BasicChaseLogic does.
	ddx, ddy := m.PathTargetX-tx, m.PathTargetY-ty
	retarget := ddx != 0 || ddy != 0
	if adjacent {
		retarget = ddx*ddx+ddy*ddy > 4
	}
	blocked := len(m.Path) > 0 && !level.IsWalkable(m.Path[0].X, m.Path[0].Y)
	if blocked || ((len(m.Path) == 0 || retarget) && m.RecalcCooldown <= 0) {
		gx, gy, ok := tx, ty, true
		if adjacent {
			gx, gy, ok = m.nearestFreeBeside(tx, ty, level)
		}
		m.Path = nil
		if ok {
			m.Path = pathing.AStar(level, m.TileX, m.TileY, gx, gy)
			if len(m.Path) > 0 && m.Path[0].X == m.TileX && m.Path[0].Y == m.TileY {
				m.Path = m.Path[1:]
			}
		}
		m.PathTargetX, m.PathTargetY = tx, ty
		m.RecalcCooldown = 15
		if len(m.Path) == 0 {
			return !adjacent
		}
	}
	if len(m.Path) == 0 {
		return false
	}
	next := m.Path[0]
	m.MoveTo(next.X, next.Y)
	if adjacent && m.charging(dist) {
		m.stepTicks = m.chargeTicks()
	}
	m.Path = m.Path[1:]
	return false
}

// Charging: a melee monster that knows where the player is sprints until it
// is nearly on them, then drops to its normal pace so the wind-up that follows
// can still be side-stepped. Without it a player who out-ranges and out-walks
// every enemy is never under pressure.
const (
	chargeMinTiles = 3 // sprint while farther than this (Manhattan tiles) from the quarry
	chargeMinTicks = 8 // fastest sprint step, ticks per tile
)

// charging reports whether a step toward a quarry dist tiles away is a sprint.
func (m *Monster) charging(dist int) bool {
	return dist > chargeMinTiles && m.Attack.Kind == AttackMelee &&
		m.Awareness.State == AlertEngaged && m.telegraphs()
}

// chargeTicks is the length of one sprint step: half the normal step.
func (m *Monster) chargeTicks() int {
	if d := m.MovementDuration / 2; d > chargeMinTicks {
		return d
	}
	return chargeMinTicks
}

// nearestFreeBeside returns the walkable tile orthogonally next to (tx, ty)
// that is closest to the monster.
func (m *Monster) nearestFreeBeside(tx, ty int, level *levels.Level) (int, int, bool) {
	bx, by, best := 0, 0, -1
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		x, y := tx+d[0], ty+d[1]
		if !level.IsWalkable(x, y) {
			continue
		}
		if dist := absi(m.TileX-x) + absi(m.TileY-y); best < 0 || dist < best {
			bx, by, best = x, y, dist
		}
	}
	return bx, by, best >= 0
}

// faceTile turns the monster toward a tile, using the same screen-space rule
// as MoveTo.
func (m *Monster) faceTile(x, y int) {
	deltaIsoX := (x - m.TileX) - (y - m.TileY)
	if deltaIsoX < 0 {
		m.LeftFacing = true
	} else if deltaIsoX > 0 {
		m.LeftFacing = false
	}
}

func (m *Monster) MoveTo(x, y int) {
	m.StartX = m.InterpX
	m.StartY = m.InterpY
	m.TargetX = float64(x)
	m.TargetY = float64(y)
	m.InterpTicks = 0
	m.stepTicks = m.MovementDuration
	m.Moving = true

	// Update facing direction
	deltaIsoX := (x - m.TileX) - (y - m.TileY)
	if deltaIsoX < 0 {
		m.LeftFacing = true
	} else if deltaIsoX > 0 {
		m.LeftFacing = false
	}
}

func (m *Monster) CombatCheck(player *Player) {
	// Use continuous BodyCenter distance so the check matches what the player
	// sees on screen, regardless of which "official" tile either entity occupies.
	if !m.IsDead && !player.IsDead &&
		!m.Moving &&
		m.Pos().BodyCenter().DistTo(player.Pos().BodyCenter()) <= coords.MeleeRange {
		m.AttackTick++
		if m.AttackTick >= m.AttackRate {
			dmg := int(float64(m.Damage) * m.Effects.DamageModifier())
			player.TakeDamage(dmg)
			// Apply on-hit status effect to the player if defined.
			if m.OnHitEffect != nil {
				clone := *m.OnHitEffect
				player.Effects.AddEffect(&clone)
			}
			m.AttackTick = 0
		}
	}
}

func (m *Monster) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if m.Sprite == nil || m.IsDead {
		return
	}

	x, y := isoToScreenFloat(m.InterpX, m.InterpY, tileSize)

	op := &ebiten.DrawImageOptions{}
	bounds := m.Sprite.Bounds()
	spriteW := float64(bounds.Dx())

	// Then apply the bob
	const verticalOffset = 1.0 // tweak until it feels good
	op.GeoM.Translate(0, -verticalOffset+m.BobOffset)

	// Flip for facing direction
	if !m.LeftFacing {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(spriteW, 0)
	}

	// Move to screen space and apply camera
	op.GeoM.Translate(x, y)
	op.GeoM.Translate(-camX, camY)
	op.GeoM.Scale(camScale, camScale)
	op.GeoM.Translate(cx, cy)

	if m.FlashTicksLeft > 0 {
		op.ColorScale.Scale(1, 1, 1, 0.7) // Brighter flash
	}

	screen.DrawImage(m.Sprite, op)
	m.UpdateHealthBar(screen, x, y, camX, camY, camScale, cx, cy)

}

func (m *Monster) UpdateHealthBar(screen *ebiten.Image, x, y float64, camX, camY, camScale, cx, cy float64) {
	if !m.IsDead || m.MaxHP > 0 {
		hpPercent := float64(m.HP) / float64(m.MaxHP)
		barWidth := 32.0
		barHeight := 4.0

		hpBar := ebiten.NewImage(int(barWidth), int(barHeight))
		hpBar.Fill(color.RGBA{255, 0, 0, 255})
		hpBarFilled := ebiten.NewImage(int(barWidth*hpPercent), int(barHeight))
		hpBarFilled.Fill(color.RGBA{0, 255, 0, 255})

		// Position HP bar
		barOp := &ebiten.DrawImageOptions{}
		barOp.GeoM.Translate(x-barWidth/2+35, y-10)
		barOp.GeoM.Translate(-camX, camY)
		barOp.GeoM.Scale(camScale, camScale)
		barOp.GeoM.Translate(cx, cy)

		screen.DrawImage(hpBar, barOp)
		screen.DrawImage(hpBarFilled, barOp)
	}
}

func (m *Monster) UpdateFlashStatus() {
	// Flash logic
	if m.FlashTicksLeft > 0 {
		m.FlashTicksLeft--
	}
}

func (m *Monster) TakeDamage(dmg int, markers *[]HitMarker, damageNumbers *[]DamageNumber) bool {
	m.HP -= dmg
	m.Awareness.provoked = true
	if m.HP <= 0 && !m.IsDead {
		m.IsDead = true
		m.DyingTicks = 30 // 0.5s fade-out at 60fps
	} else {
		m.FlashTicksLeft = 15 // e.g. 15 ticks = flicker for 0.25s at 60fps
	}

	// Add red X marker on hit
	body := m.Pos().BodyCenter()
	*markers = append(*markers, HitMarker{
		X:        body.X,
		Y:        body.Y,
		Ticks:    0,
		MaxTicks: 30, // 0.5 seconds at 60 TPS
	})

	// Add damage number at the monster's continuous world position so it
	// appears where the sprite is, not at the snapped tile center.
	*damageNumbers = append(*damageNumbers, DamageNumber{
		X:        body.X,
		Y:        body.Y,
		Value:    dmg,
		Ticks:    0,
		MaxTicks: 30,
	})
	return m.IsDead
}

// Taunt forces the monster onto the player for the given number of ticks.
// Bosses keep their scripted kit and echoes are not hostile minds to provoke,
// so both ignore it. Returns whether the taunt took hold.
func (m *Monster) Taunt(ticks int) bool {
	if m.IsDead || m.IsEcho || ticks <= 0 {
		return false
	}
	if _, isBoss := m.Behavior.(*BossBehavior); isBoss {
		return false
	}
	if ticks > m.TauntTicks {
		m.TauntTicks = ticks
	}
	return true
}
