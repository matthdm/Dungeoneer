package entities

import (
	"dungeoneer/collision"
	"dungeoneer/constants"
	"dungeoneer/coords"
	"dungeoneer/images"
	"dungeoneer/inventory"
	"dungeoneer/items"
	"dungeoneer/levels"
	"dungeoneer/movement"
	"dungeoneer/pathing"
	"dungeoneer/progression"
	"dungeoneer/spells"
	"dungeoneer/sprites"
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// SetBonusQuestState holds cross-run state needed for set bonus activation.
// Set by the game layer at run start (e.g. after loading MetaSave).
var SetBonusQuestState struct {
	VarnDefeated bool
}

// PlayerClass determines starting equipment and primary attack style.
type PlayerClass string

const (
	ClassKnight PlayerClass = "knight"
	ClassMage   PlayerClass = "mage"
)

// BaseStats are the fundamental RPG attributes.
type BaseStats struct {
	Strength     int `json:"strength"`
	Dexterity    int `json:"dexterity"`
	Vitality     int `json:"vitality"`
	Intelligence int `json:"intelligence"`
	Luck         int `json:"luck"`
}

// StatModifiers represent temporary or equipment-derived stat bonuses.
type StatModifiers struct {
	StrengthMod     int `json:"strength_mod"`
	DexterityMod    int `json:"dexterity_mod"`
	VitalityMod     int `json:"vitality_mod"`
	IntelligenceMod int `json:"intelligence_mod"`
	LuckMod         int `json:"luck_mod"`
}

type Player struct {
	TileX, TileY int

	Sprite     *ebiten.Image
	LeftFacing bool

	PathPreview []pathing.PathNode
	TickCount   int
	BobOffset   float64
	Anim        Anim // drawing-only motion; see anim.go

	HP, MaxHP  int
	Damage     int
	AttackRate int
	AttackTick int
	IsDead     bool

	MoveController *movement.MovementController

	CollisionBox collision.Box

	DashCharges   int
	DashCooldowns [constants.MaxDashCharges]float64
	IsDashing     bool
	DashTimer     float64

	Grapple Grapple

	Caster *spells.Caster

	Inventory     *inventory.Inventory
	Stats         BaseStats
	TempModifiers StatModifiers
	Equipment     map[string]*items.Item

	Level         int
	EXP           int
	UnspentPoints int

	Mana, MaxMana int
	Gold          int
	manaRegenAcc  float64

	Name  string
	Class PlayerClass

	LastMoveDirX float64
	LastMoveDirY float64

	Effects EffectHolder // active buffs/debuffs

	// Ability gating: abilities come from equipped items, not innate.
	// SpellSlots holds the ordered ability IDs for keys 1-6.
	// Abilities tracks all granted abilities (spells + dash + grapple).
	SpellSlots []string
	Abilities  map[string]bool

	// Ability locking: used by the Varn chain_seal attack.
	// LockedAbilities maps ability ID → remaining lock duration (seconds).
	LockedAbilities    map[string]float64
	AbilitiesLockTimer float64 // >0 = all abilities locked (seconds remaining)

	// Melee combo state.
	ComboHit   int     // current combo hit (0, 1, 2)
	ComboTimer float64 // time remaining in combo window (resets on hit)

	// Combat engine defensive state — set each frame by NewCombatAdapter before
	// monster attacks execute. Read in TakeDamage to enforce engine protections.
	IsInvulnerable    bool // shadow invulnerability (shroud_cloak); TakeDamage no-ops
	DamageReductionPct int  // 0–100; % incoming DR from taunt (wardens_medallion)
	IncomingDamageCap  int  // 0 = no cap; >0 = max dmg per hit (stone_skin_idol)
}

// Pos returns the player's current world position as a WorldPos.
// This is the single source of truth — TileX/TileY and BodyX/BodyY derive from it.
func (p *Player) Pos() coords.WorldPos {
	return coords.WorldPos{X: p.MoveController.InterpX, Y: p.MoveController.InterpY}
}

// BodyX returns the cartesian X of the player's visual/combat body center.
func (p *Player) BodyX() float64 { return p.Pos().BodyCenter().X }

// BodyY returns the cartesian Y of the player's visual/combat body center.
func (p *Player) BodyY() float64 { return p.Pos().BodyCenter().Y }


// EquipmentSlotOrder is the canonical list of the player's 7 equipment slots,
// in the order RefreshAbilities visits them. Exported so callers that equip
// items directly by slot (e.g. the CR1 artifact loadout, dev-menu build
// loading) use the same 7 slots the equipment UI already renders, instead of
// inventing slot keys the UI has no rectangle for.
var EquipmentSlotOrder = []string{
	"Head", "Chest", "Weapon", "Offhand", "Feet", "Ring1", "Ring2",
}

// NewEquipmentSlots returns a fresh equipment map with all canonical slots.
func NewEquipmentSlots() map[string]*items.Item {
	slots := make(map[string]*items.Item, len(EquipmentSlotOrder))
	for _, slot := range EquipmentSlotOrder {
		slots[slot] = nil
	}
	return slots
}

// GetEquippedItemIDs returns the item IDs of all currently equipped (non-nil) items.
func (p *Player) GetEquippedItemIDs() []string {
	ids := make([]string, 0, len(p.Equipment))
	for _, it := range p.Equipment {
		if it != nil {
			ids = append(ids, it.ID)
		}
	}
	return ids
}

func NewPlayer(ss *sprites.SpriteSheet) *Player {
	mc := movement.NewMovementController(5) // Speed = 3 tiles/sec
	mc.InterpX = 3
	mc.InterpY = 3
	blackMage, _ := images.LoadEmbeddedImage(images.Black_Mage_Full_png)
	p := &Player{
		TileX:          3,
		TileY:          3,
		LeftFacing:     true,
		Sprite:         blackMage, //ss.GreyKnight,
		HP:             100,
		MaxHP:          100,
		Damage:         8,
		AttackRate:     60,
		IsDead:         false,
		MoveController: mc,
		CollisionBox:   collision.Box{X: 3, Y: 3, Width: 0.55, Height: 0.8},
		DashCharges:    constants.MaxDashCharges,
		Grapple: Grapple{
			MaxDistance: constants.GrappleMaxDistance,
			Speed:       constants.GrappleSpeed,
			Delay:       constants.GrappleDelay,
		},
		Caster:    spells.NewCaster(),
		Inventory: inventory.New(inventory.Width, inventory.Height),
		Stats: BaseStats{
			Strength:     1,
			Dexterity:    1,
			Vitality:     1,
			Intelligence: 1,
			Luck:         1,
		},
		TempModifiers: StatModifiers{},
		Equipment:     NewEquipmentSlots(),
		Level:         1,
		EXP:           0,
		UnspentPoints: 0,
		Mana:          20,
		MaxMana:       20,
		Gold:          0,
		Name:          "Hero",
		Class:         ClassMage,
		LastMoveDirX:  -1,
		LastMoveDirY:  0,
	}

	// Whenever InterpX/InterpY crosses into a new tile, update TileX/TileY
	mc.OnStep = func(x, y int) {
		p.TileX = x
		p.TileY = y
	}

	p.SpellSlots = nil
	p.Abilities = map[string]bool{}

	p.RecalculateStats()
	p.EquipStarter()
	return p
}

func (p *Player) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if p.IsDead {
		return
	}

	// 1) Compute screen coords from continuous (InterpX/InterpY)
	sx, sy := isoToScreenFloat(p.MoveController.InterpX, p.MoveController.InterpY, tileSize)

	// 2) Vertically bob up/down
	const verticalOffset = 1.0
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, -verticalOffset+p.BobOffset)
	if p.IsDashing {
		op.ColorScale.Scale(1.3, 1.3, 1.3, 1)
	}
	// Shadow invulnerability: blue-tinted, semi-transparent to signal invuln window.
	if p.IsInvulnerable {
		op.ColorScale.SetR(0.4)
		op.ColorScale.SetG(0.5)
		op.ColorScale.SetB(1.3)
		op.ColorScale.ScaleAlpha(0.65)
	}

	// 3) Flip if facing right
	b := p.Sprite.Bounds()
	if !p.LeftFacing {
		w := float64(b.Dx())
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(w, 0)
	}

	// 4) Position at feet, then apply camera
	op.GeoM.Translate(sx, sy)
	op.GeoM.Translate(-camX, camY)
	op.GeoM.Scale(camScale, camScale)
	op.GeoM.Translate(cx, cy)

	screen.DrawImage(p.Sprite, op)

	// Draw health bar above sprite
	p.drawHealthBar(screen, sx, sy, camX, camY, camScale, cx, cy)
}

func (p *Player) drawHealthBar(screen *ebiten.Image, sx, sy, camX, camY, camScale, cx, cy float64) {
	if p.MaxHP <= 0 {
		return
	}
	frac := float64(p.HP) / float64(p.MaxHP)
	barW := 32.0
	barH := 4.0
	filled := int(barW * frac)
	if filled < 1 {
		filled = 1
	}

	full := ebiten.NewImage(int(barW), int(barH))
	full.Fill(color.RGBA{255, 0, 0, 255})
	part := ebiten.NewImage(filled, int(barH))
	part.Fill(color.RGBA{0, 255, 0, 255})

	barOp := &ebiten.DrawImageOptions{}
	barOp.GeoM.Translate(sx-barW/2+30, sy)
	barOp.GeoM.Translate(-camX, camY)
	barOp.GeoM.Scale(camScale, camScale)
	barOp.GeoM.Translate(cx, cy)

	screen.DrawImage(full, barOp)
	screen.DrawImage(part, barOp)
}

func (p *Player) CanMoveTo(x, y int, level *levels.Level) bool {
	return x >= 0 && y >= 0 && x < level.W && y < level.H
}

func (p *Player) Update(level *levels.Level, dt float64) {
	// Bobbing
	const bobFreq = 0.3
	const bobAmp = 1.5
	p.TickCount++
	p.AttackTick++
	p.BobOffset = math.Sin(float64(p.TickCount)*bobFreq) * bobAmp

	// Tick status effects.
	p.Effects.UpdateEffects(dt, func(dmg int) {
		p.TakeDamage(dmg)
	})

	// Tick item-effect cooldowns (passive on_low_hp, etc.).
	items.TickEquippedEffectCooldowns(p.Equipment, dt)

	// Tick periodic regen_hp effects from equipped items.
	if healAmt := items.TickRegenEffects(p.Equipment, dt); healAmt > 0 {
		p.Heal(healAmt)
	}

	// Tick ability lock timers.
	if p.AbilitiesLockTimer > 0 {
		p.AbilitiesLockTimer -= dt
		if p.AbilitiesLockTimer < 0 {
			p.AbilitiesLockTimer = 0
		}
	}
	for id, remaining := range p.LockedAbilities {
		remaining -= dt
		if remaining <= 0 {
			delete(p.LockedAbilities, id)
		} else {
			p.LockedAbilities[id] = remaining
		}
	}

	// Tick melee combo window.
	if p.ComboTimer > 0 {
		p.ComboTimer -= dt
		if p.ComboTimer <= 0 {
			p.ComboTimer = 0
			p.ComboHit = 0
		}
	}

	p.updateGrapple(level, dt)
	if p.Caster != nil {
		p.Caster.Update(dt)
	}

	// Passive mana regeneration
	regen := 1 + (p.Stats.Intelligence / 5)
	p.manaRegenAcc += float64(regen) * dt
	if p.manaRegenAcc >= 1 {
		ticks := int(p.manaRegenAcc)
		p.Mana += ticks
		p.manaRegenAcc -= float64(ticks)
	}
	if p.Mana > p.MaxMana {
		p.Mana = p.MaxMana
		p.manaRegenAcc = 0
	}

	// Track last movement direction
	if p.MoveController.Mode == movement.VelocityMode {
		if p.MoveController.VelocityX != 0 || p.MoveController.VelocityY != 0 {
			mag := math.Hypot(p.MoveController.VelocityX, p.MoveController.VelocityY)
			if mag != 0 {
				p.LastMoveDirX = p.MoveController.VelocityX / mag
				p.LastMoveDirY = p.MoveController.VelocityY / mag
			}
		}
	} else if p.MoveController.Mode == movement.PathingMode && p.MoveController.Moving {
		dx := p.MoveController.TargetX - p.MoveController.InterpX
		dy := p.MoveController.TargetY - p.MoveController.InterpY
		mag := math.Hypot(dx, dy)
		if mag != 0 {
			p.LastMoveDirX = dx / mag
			p.LastMoveDirY = dy / mag
		}
	}

	// Recharge dash charges
	for i := range p.DashCooldowns {
		if p.DashCooldowns[i] > 0 {
			p.DashCooldowns[i] -= dt
			if p.DashCooldowns[i] <= 0 {
				p.DashCooldowns[i] = 0
				if p.DashCharges < constants.MaxDashCharges {
					p.DashCharges++
				}
			}
		}
	}

	// Handle active dash timer
	if p.IsDashing {
		p.DashTimer -= dt
		if p.DashTimer <= 0 {
			p.IsDashing = false
			p.MoveController.Stop()
		}
	}

	// For pathing, let the controller interpolate positions
	if p.MoveController.Mode == movement.PathingMode {
		p.MoveController.Update(dt)
	}

	// If PathingMode, check validity of next node and flip sprite direction
	if p.MoveController.Mode == movement.PathingMode && len(p.MoveController.Path) > 0 && !p.MoveController.Moving {
		next := p.MoveController.Path[0]
		if !p.CanMoveTo(next.X, next.Y, level) {
			p.MoveController.Path = nil
			return
		}
		p.LeftFacing = (next.X - p.TileX) - (next.Y - p.TileY) < 0
	}
	// If pure VelocityMode we will update tile coords after resolving movement

	// Update collision box so its center is at “feet” (InterpX,InterpY – half Height)
	p.CollisionBox.X = p.MoveController.InterpX
	p.CollisionBox.Y = p.MoveController.InterpY - (p.CollisionBox.Height / 2)

	// If moving by velocity, resolve collisions each frame
	if p.MoveController.Mode == movement.VelocityMode {
		vx := p.MoveController.VelocityX * dt
		vy := p.MoveController.VelocityY * dt

		// Clamp displacement to avoid tunneling
		maxStep := 0.25
		if math.Abs(vx) > maxStep {
			vx = math.Copysign(maxStep, vx)
		}
		if math.Abs(vy) > maxStep {
			vy = math.Copysign(maxStep, vy)
		}

		// Sweep box and clip movement against the tile map
		finalBox, hitX, hitY := collision.PredictAndClip(level, p.CollisionBox, vx, vy)

		// Stop velocity on the axes we collided with to prevent wall clipping
		if hitX {
			p.MoveController.VelocityX = 0
		}
		if hitY {
			p.MoveController.VelocityY = 0
		}

		// Apply resolved position back to movement controller
		p.MoveController.InterpX = finalBox.X
		p.MoveController.InterpY = finalBox.Y + (p.CollisionBox.Height / 2)

		// Sync collision box with new position
		p.CollisionBox = finalBox

		// Update tile coordinates from final position
		p.TileX = int(p.MoveController.InterpX)
		p.TileY = int(p.MoveController.InterpY)
	}
}

func (p *Player) StartGrapple(tx, ty float64) {
	// Stop any current movement so the rope begins at the player's
	// actual position rather than where they were headed.
	//p.MoveController.Stop()
	p.Grapple.Active = true
	p.Grapple.Hooking = true
	p.Grapple.Pulling = false
	p.Grapple.StartPos = Vec2{p.MoveController.InterpX, p.MoveController.InterpY}
	p.Grapple.HookPos = p.Grapple.StartPos
	p.Grapple.TargetTile = Vec2{tx, ty}
	p.Grapple.Delay = constants.GrappleDelay
	p.Grapple.Age = 0
	p.Grapple.LatchAge = 0
	p.Grapple.JustLatched = false
}

func (p *Player) CancelGrapple() {
	p.Grapple.Active = false
	p.Grapple.Hooking = false
	p.Grapple.Pulling = false
	p.MoveController.Stop()
}

func (p *Player) updateGrapple(level *levels.Level, dt float64) {
	g := &p.Grapple
	if !g.Active {
		return
	}
	g.Age += dt

	if g.Hooking {
		// Extend the hook toward the highlighted tile but do not stop there.
		dx := g.TargetTile.X - g.StartPos.X
		dy := g.TargetTile.Y - g.StartPos.Y
		dist := math.Hypot(dx, dy)
		if dist == 0 {
			g.Active = false
			return
		}
		dx /= dist
		dy /= dist
		step := g.Speed * dt
		g.HookPos.X += dx * step
		g.HookPos.Y += dy * step
		traveled := math.Hypot(g.HookPos.X-g.StartPos.X, g.HookPos.Y-g.StartPos.Y)
		if traveled >= g.MaxDistance {
			// Reached max range without hitting a surface
			g.Active = false
			g.Hooking = false
			return
		}
		tx := int(math.Floor(g.HookPos.X))
		ty := int(math.Floor(g.HookPos.Y))
		if !level.IsWalkable(tx, ty) {
			g.Hooking = false
			g.Pulling = true
			g.JustLatched = true
			g.HookPos = Vec2{float64(tx), float64(ty)}
		}
	} else if g.Pulling {
		g.LatchAge += dt
		if g.Delay > 0 {
			g.Delay -= dt
		}
		dx := g.HookPos.X - p.MoveController.InterpX
		dy := g.HookPos.Y - p.MoveController.InterpY
		dist := math.Hypot(dx, dy)

		// Auto-cancel if we've reached the wall or, after pulling has
		// begun, we've essentially stopped moving
		closeEnough := 1.5 > dist
		//stalled := false
		//if g.Delay <= 0 {
		//	stalled = math.Abs(p.MoveController.VelocityX)+math.Abs(p.MoveController.VelocityY) < 0.01
		//}
		if closeEnough { //| stalled {
			//p.MoveController.Stop()
			g.Active = false
			g.Pulling = false
			return
		}

		if g.Delay <= 0 {
			dx /= dist
			dy /= dist
			p.MoveController.Mode = movement.VelocityMode
			p.MoveController.VelocityX = dx * g.Speed
			p.MoveController.VelocityY = dy * g.Speed
		}
	}
}
func (p *Player) StartDash(dirX, dirY float64) {
	if p.DashCharges <= 0 || p.IsDashing {
		return
	}

	mag := math.Hypot(dirX, dirY)
	if mag == 0 {
		if p.LeftFacing {
			dirX = -1
			dirY = 0
		} else {
			dirX = 1
			dirY = 0
		}
		mag = 1
	}

	dirX /= mag
	dirY /= mag

	p.LastMoveDirX = dirX
	p.LastMoveDirY = dirY

	p.IsDashing = true
	p.DashTimer = constants.DashDuration
	dashSpeed := p.MoveController.Speed * constants.DashSpeedMultiplier
	p.MoveController.Mode = movement.VelocityMode
	p.MoveController.VelocityX = dirX * dashSpeed
	p.MoveController.VelocityY = dirY * dashSpeed

	p.DashCharges--
	for i := range p.DashCooldowns {
		if p.DashCooldowns[i] == 0 {
			p.DashCooldowns[i] = constants.DashRecharge
			break
		}
	}
}

func (p *Player) SetPath(path []pathing.PathNode) {
	p.MoveController.SetPath(path)
}

func (p *Player) CanAttack() bool {
	return p.AttackTick >= p.AttackRate
}

// Heal restores hp, capped at MaxHP.
func (p *Player) Heal(hp int) {
	if hp <= 0 {
		return
	}
	p.HP += hp
	if p.HP > p.MaxHP {
		p.HP = p.MaxHP
	}
}

// TakeDamage applies incoming damage, accounting for:
//   - Item passive damage_reduction and all_resistance effects
//   - Vitality-derived passive armor (0.5% per point, cap 40%)
//   - Active shields from the EffectHolder
//   - on_low_hp item triggers (grants a temporary shield)
func (p *Player) TakeDamage(dmg int) {
	if dmg <= 0 {
		return
	}

	// Combat engine guards (new engine only; zero-values are safe no-ops).
	if p.IsInvulnerable {
		return
	}
	if p.IncomingDamageCap > 0 && dmg > p.IncomingDamageCap {
		dmg = p.IncomingDamageCap
	}
	if p.DamageReductionPct > 0 {
		dmg = int(float64(dmg) * (1.0 - float64(p.DamageReductionPct)/100.0))
		if dmg < 1 {
			dmg = 1
		}
	}

	// 1) Item passive reductions.
	drPct := items.EvalPassiveDamageReduction(p.Equipment)
	arPct := items.EvalPassiveAllResistance(p.Equipment)

	// 2) Vitality armor: +0.5% flat reduction per point, cap 40%.
	vitArmor := float64(p.EffectiveStats().Vitality) * 0.005
	if vitArmor > 0.40 {
		vitArmor = 0.40
	}

	totalReduction := drPct + arPct + vitArmor
	if totalReduction > 0.90 {
		totalReduction = 0.90
	}
	dmg = int(float64(dmg) * (1.0 - totalReduction))
	if dmg < 1 {
		dmg = 1 // always take at least 1 damage
	}

	// 3) Consume active shield effects first.
	dmg = p.Effects.AbsorbDamage(dmg)

	// 4) Apply remaining damage to HP.
	p.HP -= dmg
	if p.HP <= 0 {
		p.HP = 0
		p.IsDead = true
	}

	// 5) Check on_low_hp triggers: grant a temporary shield if the item fires.
	hpPct := 0.0
	if p.MaxHP > 0 {
		hpPct = float64(p.HP) / float64(p.MaxHP)
	}
	for _, eff := range items.EvalOnLowHP(p.Equipment, hpPct) {
		// Grant a shield whose value equals the item's MagnitudeFlat (or 10% MaxHP).
		shieldHP := eff.MagnitudeFlat
		if shieldHP <= 0 {
			shieldHP = int(float64(p.MaxHP) * 0.10)
		}
		duration := eff.DurationSec
		if duration <= 0 {
			duration = 5.0
		}
		p.Effects.AddEffect(&StatusEffect{
			Type:     EffectShield,
			Duration: duration,
			Value:    shieldHP,
			Source:   "on_low_hp_item",
		})
		eff.PutOnCooldown()
	}
}

// IsAbilityLocked returns true if the ability is currently sealed by a
// chain_seal or similar boss effect.
func (p *Player) IsAbilityLocked(id string) bool {
	if p.AbilitiesLockTimer > 0 {
		return true
	}
	if p.LockedAbilities == nil {
		return false
	}
	_, locked := p.LockedAbilities[id]
	return locked
}

// LockAbility seals a single ability for the given duration (seconds).
func (p *Player) LockAbility(id string, duration float64) {
	if p.LockedAbilities == nil {
		p.LockedAbilities = make(map[string]float64)
	}
	existing := p.LockedAbilities[id]
	if duration > existing {
		p.LockedAbilities[id] = duration
	}
}

// LockAllAbilitiesFor seals all abilities (dash, spells, grapple) for duration
// seconds. Used by the Varn chain_seal boss attack.
func (p *Player) LockAllAbilitiesFor(duration float64) {
	if duration > p.AbilitiesLockTimer {
		p.AbilitiesLockTimer = duration
	}
}

// getEquipmentStatModifiers sums stat bonuses from equipped items.
func (p *Player) getEquipmentStatModifiers() StatModifiers {
	mod := StatModifiers{}
	for _, it := range p.Equipment {
		if it == nil {
			continue
		}
		if v, ok := it.Stats["Strength"]; ok {
			mod.StrengthMod += v
		}
		if v, ok := it.Stats["Dexterity"]; ok {
			mod.DexterityMod += v
		}
		if v, ok := it.Stats["Vitality"]; ok {
			mod.VitalityMod += v
		}
		if v, ok := it.Stats["Intelligence"]; ok {
			mod.IntelligenceMod += v
		}
		// MaxMana is expressed as an Intelligence bonus rather than a direct
		// pool add, so it flows through the same derived-stat formula as
		// everything else (MaxMana = 20 + Intelligence*5, RecalculateStats) —
		// every CR1 artifact carries this in its Stats map, but nothing read
		// it before, so the "+N Max Mana" on every artifact tooltip was
		// cosmetic only.
		if v, ok := it.Stats["MaxMana"]; ok {
			mod.IntelligenceMod += v
		}
		if v, ok := it.Stats["Luck"]; ok {
			mod.LuckMod += v
		}
	}
	return mod
}

// EffectiveStats returns the player's stats including equipment and temporary modifiers.
func (p *Player) EffectiveStats() BaseStats {
	equip := p.getEquipmentStatModifiers()
	return BaseStats{
		Strength:     p.Stats.Strength + p.TempModifiers.StrengthMod + equip.StrengthMod,
		Dexterity:    p.Stats.Dexterity + p.TempModifiers.DexterityMod + equip.DexterityMod,
		Vitality:     p.Stats.Vitality + p.TempModifiers.VitalityMod + equip.VitalityMod,
		Intelligence: p.Stats.Intelligence + p.TempModifiers.IntelligenceMod + equip.IntelligenceMod,
		Luck:         p.Stats.Luck + p.TempModifiers.LuckMod + equip.LuckMod,
	}
}

// RecalculateStats updates derived fields like MaxHP, Damage, and AttackRate.
func (p *Player) RecalculateStats() {
	equip := p.getEquipmentStatModifiers()

	// Apply active set bonus stats on top of equipment modifiers.
	setMod := p.getSetBonusStatModifiers()
	equip.StrengthMod += setMod.StrengthMod
	equip.DexterityMod += setMod.DexterityMod
	equip.VitalityMod += setMod.VitalityMod
	equip.IntelligenceMod += setMod.IntelligenceMod
	equip.LuckMod += setMod.LuckMod

	p.MaxHP = 100 + (p.Stats.Vitality+p.TempModifiers.VitalityMod+equip.VitalityMod)*5
	// Items list "+N Max HP" as a flat amount; it used to be shown and ignored.
	for _, it := range p.Equipment {
		if it != nil {
			p.MaxHP += it.Stats["MaxHP"]
		}
	}
	if p.MaxHP < 1 {
		p.MaxHP = 1
	}
	p.MaxMana = 20 + (p.Stats.Intelligence+p.TempModifiers.IntelligenceMod+equip.IntelligenceMod)*5
	p.Damage = 5 + (p.Stats.Strength+equip.StrengthMod)*2
	p.AttackRate = 60 - (p.Stats.Dexterity+equip.DexterityMod)*2
	if p.HP > p.MaxHP {
		p.HP = p.MaxHP
	}
	if p.Mana > p.MaxMana {
		p.Mana = p.MaxMana
	}
}

// getSetBonusStatModifiers sums stat bonuses from all currently active item sets.
func (p *Player) getSetBonusStatModifiers() StatModifiers {
	mod := StatModifiers{}
	activeSets := items.RecalculateSetBonuses(p.GetEquippedItemIDs(), SetBonusQuestState.VarnDefeated)
	for _, s := range activeSets {
		if s.Tier.PiecesRequired == 0 {
			continue // partial set, no tier met
		}
		for stat, v := range s.Tier.StatBonus {
			switch stat {
			case "Strength":
				mod.StrengthMod += v
			case "Dexterity":
				mod.DexterityMod += v
			case "Vitality":
				mod.VitalityMod += v
			case "Intelligence":
				mod.IntelligenceMod += v
			case "Luck":
				mod.LuckMod += v
			}
		}
	}
	return mod
}

// AddEXP grants experience and handles level ups.
func (p *Player) AddEXP(amount int) {
	p.EXP += amount
	for p.EXP >= progression.EXPToLevel(p.Level) {
		p.EXP -= progression.EXPToLevel(p.Level)
		p.Level++
		p.UnspentPoints += 3
	}
}

// HasAbility returns true if the player currently has the named ability
// (from an equipped item or permanent unlock).
func (p *Player) HasAbility(id string) bool {
	return p.Abilities[id]
}

// RefreshAbilities rebuilds SpellSlots and Abilities from currently equipped items.
// Call this whenever equipment changes.
func (p *Player) RefreshAbilities() {
	p.Abilities = map[string]bool{}
	p.SpellSlots = nil

	slots := make([]string, 0, len(EquipmentSlotOrder))
	seen := make(map[string]bool, len(EquipmentSlotOrder))
	for _, slot := range EquipmentSlotOrder {
		slots = append(slots, slot)
		seen[slot] = true
	}
	var extra []string
	for slot := range p.Equipment {
		if !seen[slot] {
			extra = append(extra, slot)
		}
	}
	sort.Strings(extra)
	slots = append(slots, extra...)

	for _, slot := range slots {
		it := p.Equipment[slot]
		if it == nil || it.GrantsAbility == "" {
			continue
		}
		p.Abilities[it.GrantsAbility] = true
		if it.AbilitySlot == items.AbilitySlotSpell {
			// Add to spell bar if not already present (prevent duplicates).
			found := false
			for _, s := range p.SpellSlots {
				if s == it.GrantsAbility {
					found = true
					break
				}
			}
			if !found && len(p.SpellSlots) < 6 {
				p.SpellSlots = append(p.SpellSlots, it.GrantsAbility)
			}
		}
	}

	// Grant abilities from active set bonuses.
	activeSets := items.RecalculateSetBonuses(p.GetEquippedItemIDs(), SetBonusQuestState.VarnDefeated)
	for _, s := range activeSets {
		if s.Tier.BonusAbility == "" {
			continue
		}
		p.Abilities[s.Tier.BonusAbility] = true
		// Set bonus abilities do not occupy spell bar slots — they are passive/triggered.
	}
}

// ClearAbilities removes all learned abilities and spell slots.
func (p *Player) ClearAbilities() {
	p.Abilities = map[string]bool{}
	p.SpellSlots = nil
}

// EquipStarter equips class-appropriate starting items and refreshes abilities.
// Call at the start of each run after equipment has been cleared.
func (p *Player) EquipStarter() {
	type starter struct {
		Slot   string
		ItemID string
	}
	var loadout []starter
	switch p.Class {
	case ClassKnight:
		loadout = []starter{
			{"Weapon", "item_0_1"}, // Iron Emblem → slash_combo
			{"Feet", "item_0_60"},  // Leather Boots → dash
		}
	case ClassMage:
		loadout = []starter{
			{"Head", "item_2_44"},  // Grey Wizard Hat → arcane_bolt
			{"Weapon", "item_0_2"}, // Arcane Emblem → arcane_spray
			{"Ring1", "item_0_9"},  // Sapphire Amulet → blink
		}
	}
	for _, s := range loadout {
		if _, ok := items.Registry[s.ItemID]; ok {
			p.Equipment[s.Slot] = items.NewItem(s.ItemID)
		}
	}
	p.RefreshAbilities()
	p.RecalculateStats()
}
