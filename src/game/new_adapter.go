package game

import (
	gaudio "dungeoneer/audio"
	"dungeoneer/combat"
	"dungeoneer/coords"
	"dungeoneer/entities"
	"dungeoneer/items"
	"dungeoneer/pathing"
	"dungeoneer/spells"
	"math"
)

// NewCombatAdapter routes to the src/combat engine.
type NewCombatAdapter struct {
	engine *combat.DefaultCombatEngine
	// combatState persists across ticks so timers and streak carry forward.
	combatState    combat.CombatState
	pendingActions []combat.Action // skill activations queued by HandleSkillActivation

	// slotTrans maps spell-bar index (0-5) → EquippedArtifacts index for the
	// current tick, so keypresses land on the right engine slot when the
	// loadout order differs from the spell bar order.
	slotTrans [6]int

	burnParticleTimer float64 // seconds until next burn particle burst on target
	approachCooldown  int     // ticks until the walk-to-target path may be re-planned

	markTarget *entities.Monster // the monster the engine's synergy mark is on
}

// BarCooldown returns the engine cooldown remaining for a spell-bar slot, and
// whether that bar slot maps to an engine slot at all. Used by the HUD, since
// the engine owns cooldowns on the new path (the legacy Caster is never
// populated).
func (a *NewCombatAdapter) BarCooldown(barIdx int) (float64, bool) {
	if barIdx < 0 || barIdx >= len(a.slotTrans) {
		return 0, false
	}
	tr := a.slotTrans[barIdx]
	if tr < 0 || tr >= len(a.combatState.ArtifactCooldowns) {
		return 0, false
	}
	return a.combatState.ArtifactCooldowns[tr], true
}

// getEngine returns the combat engine, initialising it lazily so that
// &NewCombatAdapter{} (zero-value) is safe to use without a constructor.
func (a *NewCombatAdapter) getEngine() *combat.DefaultCombatEngine {
	if a.engine == nil {
		a.engine = combat.NewDefaultCombatEngine(0)
	}
	return a.engine
}

func (a *NewCombatAdapter) HandleTargetSelect(g *Game, worldX, worldY float64) {
	// Find the monster closest to (worldX, worldY) within a click radius.
	// worldX/worldY is the cursor's body-height aim point (Game.cursorAim), in
	// the same world space as BodyX/BodyY: clicking the middle of a monster's
	// sprite gives exactly its BodyCenter(). The 1.3-tile radius is leniency
	// for clicking heads and feet; nearest-within wins, so adjacent monsters
	// still resolve correctly.
	const clickRadiusSq = 1.3 * 1.3
	var best *entities.Monster
	bestDist := clickRadiusSq
	for _, m := range g.Monsters {
		if m == nil || m.IsDead || m.Doomed() {
			continue
		}
		dx := m.BodyX() - worldX
		dy := m.BodyY() - worldY
		dist := dx*dx + dy*dy
		if dist < bestDist {
			bestDist = dist
			best = m
		}
	}
	g.TargetedMonster = best
	if best != nil {
		g.IsAutoAttacking = true
	}
}

func (a *NewCombatAdapter) HandleTargetNearest(g *Game) {
	// Select the nearest non-dead monster by cartesian distance from player.
	// Player origin is MoveController.InterpX/InterpY.
	if g.player == nil {
		return
	}
	px := g.player.MoveController.InterpX
	py := g.player.MoveController.InterpY

	var best *entities.Monster
	bestDistSq := -1.0
	for _, m := range g.Monsters {
		if m == nil || m.IsDead || m.Doomed() {
			continue
		}
		// Only what is on screen and in view: the old nearest-by-distance pick
		// locked onto monsters behind walls and sent the player walking across
		// the map toward something they had never seen.
		if !g.isTileVisible(m.TileX, m.TileY) {
			continue
		}
		dx := m.InterpX - px
		dy := m.InterpY - py
		distSq := dx*dx + dy*dy
		if bestDistSq < 0 || distSq < bestDistSq {
			bestDistSq = distSq
			best = m
		}
	}
	g.TargetedMonster = best
}

func (a *NewCombatAdapter) HandleMoveToAttack(g *Game) {
	// If no target, fall back to interact (E key behaviour).
	if g.TargetedMonster == nil || g.TargetedMonster.IsDead {
		// No live target — no-op; caller can wire interact logic here in next phase.
		return
	}
	// Target is set: begin auto-attacking.
	g.IsAutoAttacking = true
}

func (a *NewCombatAdapter) HandleSkillActivation(g *Game, slotIdx int) {
	if g.player == nil {
		return
	}
	settings := LoadDevSettings()
	if settings.UseLegacyCombat {
		// Legacy path: spell visuals + damage handled entirely by castSpellSlot.
		g.castSpellSlot(slotIdx)
		return
	}
	// arcane_spray is a held channel (hold key → cone drains mana and ticks
	// damage every frame via updateChanneledSpray, which runs unconditionally
	// regardless of combat adapter). That doesn't fit the engine's discrete
	// one-press activation model, so it stays on the legacy channel path on
	// both combat paths rather than firing as a single burst.
	if slotIdx >= 0 && slotIdx < len(g.player.SpellSlots) && g.player.SpellSlots[slotIdx] == "arcane_spray" {
		g.castSpellSlot(slotIdx)
		return
	}
	// Pure passives (Cooldown 0, IsPassive true — e.g. stone_skin_idol,
	// soul_harvest) occupy a bar slot for tooltip/UI purposes but have no
	// active effect to trigger. Pressing the key should be a no-op, not a
	// wasted particle burst.
	if slotIdx >= 0 && slotIdx < len(g.player.SpellSlots) {
		itemID := artifactIDForAbility(g.player.SpellSlots[slotIdx])
		if eff, ok := combat.ArtifactEffects[itemID]; ok && eff.IsPassive && eff.Cooldown == 0 {
			return
		}
	}
	// Casting with no target auto-acquires the monster nearest the cursor so
	// spells thrown into a pack still connect (within a generous 4-tile radius).
	if g.TargetedMonster == nil || g.TargetedMonster.IsDead || g.TargetedMonster.Doomed() {
		const acquireRadiusSq = 4.0 * 4.0
		aim := g.cursorAim()
		cx, cy := aim.X, aim.Y
		var best *entities.Monster
		bestDist := acquireRadiusSq
		for _, m := range g.Monsters {
			if m == nil || m.IsDead || m.Doomed() {
				continue
			}
			dx := m.BodyX() - cx
			dy := m.BodyY() - cy
			d := dx*dx + dy*dy
			if d < bestDist {
				bestDist = d
				best = m
			}
		}
		if best != nil {
			g.TargetedMonster = best
		}
	}
	// New engine path: queue the action; ProcessTick will pass it to the engine.
	// Visuals are triggered in ProcessTick via EventSkillFired events. The cursor
	// position rides along so targetless casts (fireball at the ground) still
	// have a visual destination.
	a.pendingActions = append(a.pendingActions, combat.Action{
		Type:    combat.ActionActivateSkill,
		SlotIdx: slotIdx,
		TargetX: g.cursorGround().X,
		TargetY: g.cursorGround().Y,
	})
}

// buildEquipped fills the engine's artifact state from what the player is
// actually running with:
//
//   - Active slots 0-5 mirror the spell bar (SpellSlots), which the game keeps
//     current across loadout application, mid-run pickups, and equips. Ability
//     IDs ("ironbreaker_slam") resolve to the item IDs ("ironbreaker_gauntlets")
//     the engine registry is keyed by, so slotTrans is the identity for
//     populated bar slots. There is no separate elite bar slot — an elite
//     artifact is just another equipped item competing for one of these 6,
//     same as everything else.
//   - PassiveArtifacts carries worn equipment with passive engine effects
//     (ember_mantle burn, quicksilver attack speed, stone_skin cap, …) that
//     never occupy a bar slot.
func (a *NewCombatAdapter) buildEquipped(g *Game) {
	for i := range a.combatState.EquippedArtifacts {
		a.combatState.EquippedArtifacts[i] = ""
	}
	for i := range a.slotTrans {
		a.slotTrans[i] = -1
	}

	for si, ability := range g.player.SpellSlots {
		if si >= 6 {
			break
		}
		a.combatState.EquippedArtifacts[si] = artifactIDForAbility(ability)
		a.slotTrans[si] = si
	}

	a.combatState.PassiveArtifacts = a.combatState.PassiveArtifacts[:0]
	for _, it := range g.player.Equipment {
		if it == nil || it.ItemTemplate == nil {
			continue
		}
		id := canonicalArtifactID(it.ID)
		if _, ok := combat.ArtifactEffects[id]; !ok {
			continue
		}
		already := false
		for _, eq := range a.combatState.EquippedArtifacts {
			if eq == id {
				already = true
				break
			}
		}
		if !already {
			a.combatState.PassiveArtifacts = append(a.combatState.PassiveArtifacts, id)
		}
	}
}

// hasArtifactEquipped reports whether the given canonical artifact ID is
// currently active on the player — either occupying a spell-bar slot
// (EquippedArtifacts, which is how dev-menu scenario loads place even
// passive items — see devLoadBuild in combat_debug.go) or worn as
// passive-only equipment (PassiveArtifacts). Used by persistent visual
// effects that aren't tied to a single triggered EventSkillFired, such as
// the Voidbound Aura.
func (g *Game) hasArtifactEquipped(id string) bool {
	na, ok := g.CombatAdapt.(*NewCombatAdapter)
	if !ok {
		return false
	}
	for _, eq := range na.combatState.EquippedArtifacts {
		if eq == id {
			return true
		}
	}
	for _, eq := range na.combatState.PassiveArtifacts {
		if eq == id {
			return true
		}
	}
	return false
}

func (a *NewCombatAdapter) ProcessTick(g *Game, dt float64) {
	if g.player == nil {
		return
	}

	// Sync last tick's engine conditions to the player BEFORE monster.Update /
	// updateMonsterProjectiles run later in this frame. This enforces shadow
	// invulnerability, taunt DR, and the stone_skin_idol damage cap on all
	// incoming monster attacks for the current frame.
	{
		cs := &a.combatState
		g.player.IsInvulnerable = cs.InShadow
		g.player.DamageReductionPct = cs.DamageReductionPct
		damageCap := 0
		applyCap := func(id string) {
			if eff, ok := combat.ArtifactEffects[id]; ok && eff.IsPassive && eff.DamageCapPct > 0 {
				capAmt := int(float64(g.player.MaxHP) * float64(eff.DamageCapPct) / 100.0)
				if damageCap == 0 || capAmt < damageCap {
					damageCap = capAmt
				}
			}
		}
		for _, id := range cs.EquippedArtifacts {
			applyCap(id)
		}
		for _, id := range cs.PassiveArtifacts {
			applyCap(id)
		}
		g.player.IncomingDamageCap = damageCap
	}

	// 1. Target bookkeeping. The engine ticks every frame — with or without a
	// target — so cooldowns, shadow/root/burn timers, and queued skill presses
	// keep working between fights (they used to freeze out of combat).
	if g.TargetedMonster == nil || g.TargetedMonster.IsDead || g.TargetedMonster.Doomed() {
		g.TargetedMonster = nil
		g.IsAutoAttacking = false
		// Clear root on all monsters when there is no target.
		for _, mon := range g.Monsters {
			if mon != nil {
				mon.IsRooted = false
			}
		}
	}
	m := g.TargetedMonster
	// A synergy mark belongs to one monster: it does not follow the player to
	// a new target.
	if m != a.markTarget {
		combat.ClearMark(&a.combatState)
		a.markTarget = m
	}

	// 2. Determine attack range and interval for this class.
	attackRange := 1.5 // knight default (tile units)
	attackInterval := 0.8
	if g.player.Class == entities.ClassMage {
		attackRange = 8.0
		attackInterval = 1.0
	}

	// 3. Compute distance from player to monster in tile units. Both ends are
	// BodyCenter() world points — the engine's PlayerX/Y and TargetX/Y, the
	// range check and every visual spawned from these share one frame.
	px := g.player.BodyX()
	py := g.player.BodyY()
	inRange := false
	mx, my := 0.0, 0.0
	targetDist := 0.0
	targetLOSBlocked := false
	if m != nil {
		mx = m.BodyX()
		my = m.BodyY()
		dist := math.Sqrt((mx-px)*(mx-px) + (my-py)*(my-py))
		targetDist = dist
		targetLOSBlocked = !g.hasLineOfSight(g.player.TileX, g.player.TileY, m.TileX, m.TileY)
		// Distance alone isn't enough: without a line-of-sight check, a monster
		// within attackRange but behind a wall was still "in range" — the
		// engine would auto-attack and deal damage every tick with no
		// projectile ever able to reach the target, since the visual (Fireball,
		// ArcaneBolt, ...) independently stops itself at the first blocked
		// tile. hasLineOfSight (spells.game.go) is the same tile-tracing check
		// already used for AOE/splash LOS gating elsewhere in this package.
		inRange = dist <= attackRange && !targetLOSBlocked
	}

	// 4. Move toward target if out of range and auto-attacking.
	movingIntoRange := false
	if a.approachCooldown > 0 {
		a.approachCooldown--
	}
	if m != nil && g.IsAutoAttacking && !inRange {
		movingIntoRange = true
	}
	// Re-plan the approach a few times a second, not every tick: when the
	// target cannot be reached (behind a shut door) each failed search walks
	// the whole floor, and sixty of those a second was a visible stutter.
	if movingIntoRange && a.approachCooldown <= 0 {
		a.approachCooldown = 10
		path := pathing.AStar(g.currentLevel, g.player.TileX, g.player.TileY, m.TileX, m.TileY)
		if len(path) > 0 {
			stopIdx := len(path) - 1
			if g.player.Class == entities.ClassKnight && len(path) > 1 {
				// Melee: stop one tile short to avoid standing on the monster.
				stopIdx = len(path) - 2
			} else if g.player.Class != entities.ClassKnight {
				// Ranged: walk to the first path node within attack range.
				// Pass the full sub-path (not just destination) so the movement
				// controller walks tile-by-tile instead of jumping across multiple
				// tiles in one interpolation step (the zip bug).
				for i, node := range path {
					dx := float64(node.X) - float64(m.TileX)
					dy := float64(node.Y) - float64(m.TileY)
					if math.Sqrt(dx*dx+dy*dy) <= attackRange-0.5 {
						stopIdx = i
						break
					}
				}
			}
			g.player.MoveController.SetPath(path[:stopIdx+1])
		}
	}

	// 5. Build the CombatState for this tick and pass to the engine.
	// Capture status that was active at the START of this tick (before the engine runs)
	// so we can retroactively block enemy hits that slipped through CombatCheck.
	// (CombatCheck runs before ProcessTick in the game loop, so a 1-tick lag is unavoidable
	// unless we snapshot here and restore below.)
	wasInShadow := a.combatState.InShadow
	wasTargetRooted := a.combatState.TargetRooted
	preTickHP := g.player.HP // HP after CombatCheck, before engine-computed costs

	eff := g.player.EffectiveStats()
	a.combatState.PlayerHP = g.player.HP
	a.combatState.PlayerMaxHP = g.player.MaxHP
	a.combatState.PlayerMana = g.player.Mana
	a.combatState.PlayerMaxMana = g.player.MaxMana
	a.combatState.PlayerDamage = g.player.Damage
	a.combatState.PlayerIntelligence = eff.Intelligence
	a.combatState.PlayerStrength = eff.Strength
	a.combatState.PlayerAttackInterval = attackInterval
	a.combatState.PlayerAttackRange = attackRange
	a.combatState.PlayerClass = string(g.player.Class)
	a.combatState.PlayerX = px
	a.combatState.PlayerY = py
	a.combatState.KillStreak = g.KillStreak
	a.combatState.DeltaTime = dt
	if m != nil {
		a.combatState.HasTarget = true
		a.combatState.TargetHP = m.HP - m.PendingDamage // projectiles in flight count
		a.combatState.TargetMaxHP = m.MaxHP
		a.combatState.TargetX = mx
		a.combatState.TargetY = my
		a.combatState.TargetInRange = inRange
		// Distance and line of sight gate every skill with its own cast range,
		// so spells cannot reach a locked target across the map or through walls.
		a.combatState.TargetDist = targetDist
		a.combatState.TargetLOSBlocked = targetLOSBlocked
		a.combatState.TargetIsDead = false
		a.combatState.IsAutoAttacking = g.IsAutoAttacking && !movingIntoRange
	} else {
		a.combatState.HasTarget = false
		a.combatState.TargetInRange = false
		a.combatState.TargetIsDead = false
		a.combatState.IsAutoAttacking = false
	}

	// Populate equipped artifacts (canonical item IDs) and the spell-bar →
	// engine-slot translation.
	a.buildEquipped(g)

	// Re-aggregate passive effects from equipped artifacts each tick so CDR,
	// attack speed, and skill duration always reflect the current loadout.
	a.combatState.CooldownReductionPct = 0
	a.combatState.AttackSpeedPct = 0
	a.combatState.SkillDurationPct = 0
	aggregatePassive := func(id string) {
		if eff, ok := combat.ArtifactEffects[id]; ok && eff.IsPassive {
			a.combatState.CooldownReductionPct += eff.CooldownReductionPct
			a.combatState.AttackSpeedPct += eff.AttackSpeedPct
			a.combatState.SkillDurationPct += eff.SkillDurationPct
		}
	}
	for _, id := range a.combatState.EquippedArtifacts {
		aggregatePassive(id)
	}
	for _, id := range a.combatState.PassiveArtifacts {
		aggregatePassive(id)
	}
	// Mana cost reduction comes from equipment passives; the dev InfMana flag
	// makes all casts free without touching the engine's checks.
	a.combatState.ManaCostReductionPct = int(items.EvalPassiveManaCostReduction(g.player.Equipment) * 100)
	if g.InfMana {
		a.combatState.ManaCostReductionPct = 100
	}

	// Drain the pending skill actions queued by HandleSkillActivation,
	// translating spell-bar indices to engine slots.
	actions := a.pendingActions
	a.pendingActions = a.pendingActions[:0]
	for i := range actions {
		if actions[i].Type == combat.ActionActivateSkill {
			si := actions[i].SlotIdx
			if si >= 0 && si < len(a.slotTrans) && a.slotTrans[si] >= 0 {
				actions[i].SlotIdx = a.slotTrans[si]
			}
		}
	}

	newState, events := a.getEngine().Tick(a.combatState, actions)
	a.combatState = newState

	// Root: propagate engine root state to the targeted monster so its movement
	// controller is frozen for the remainder of this frame and subsequent frames.
	if m != nil && !m.IsDead {
		m.IsRooted = a.combatState.TargetRooted
	}

	// Burn DoT particles: emit orange flame on the target while BurnActive so the
	// player gets continuous visual feedback that the DoT is ticking (casino signal).
	if a.combatState.BurnActive && !a.combatState.TargetIsDead && m != nil && !m.IsDead {
		a.burnParticleTimer -= dt
		if a.burnParticleTimer <= 0 {
			a.burnParticleTimer = 0.18
			if g.Particles != nil {
				sx, sy := g.bodyToWindow(mx, my)
				g.Particles.Emit(sx, sy, 5, 1.0, 0.38, 0.04) // orange-red flame
			}
		}
	} else {
		a.burnParticleTimer = 0
	}

	// mx/my (target body position) were captured above for distance computation;
	// they're reused here for AoE/chain radius checks in the event loop and remain
	// valid even if the target dies mid-loop.

	// 6. Consume events — drive game-layer effects.
	totalHPSpent := 0 // sum of EventHPSpent values this tick (blood_price, etc.)
	// lastProj is the homing projectile spawned by the latest EventSkillFired
	// or EventAutoAttack; the engine emits its EventDamageDealt right after.
	var lastProj spells.Homer
	for _, ev := range events {
		switch ev.Type {
		case combat.EventDamageDealt:
			// A projectile's damage waits for the projectile (pending_hits.go).
			// Everything else lands now.
			queued := false
			if m != nil && !m.IsDead && lastProj != nil && isProjectileDamage(ev.Tag) {
				g.queueProjectileHit(m, ev.Value, ev.Tag, lastProj)
				lastProj = nil
				queued = true
			}
			killed := !queued && m != nil && !m.IsDead && m.TakeDamage(ev.Value, &g.HitMarkers, &g.DamageNumbers)
			// A doomed target is dead as far as the engine is concerned: it has
			// already recorded the kill, so settle the kill's effects on the
			// player now and stop attacking. The monster's own death waits for
			// the projectile.
			if killed || (m != nil && m.Doomed()) {
				// Heal-on-kill: engine tracks it internally but game-layer HP is authoritative.
				// Apply any heal the engine computed before we clear the target.
				if a.combatState.PlayerHP > g.player.HP {
					healAmt := a.combatState.PlayerHP - g.player.HP
					if healAmt > 0 {
						g.player.Heal(healAmt)
					}
				}
				if killed {
					g.handleMonsterDeath(m)
				}
				g.TargetedMonster = nil
				g.IsAutoAttacking = false
				a.combatState.HasTarget = false
				a.combatState.IsAutoAttacking = false
				a.combatState.TargetIsDead = true
			}
			// AoE + chain splash: the same damage value to nearby monsters. A
			// queued hit splashes when it lands.
			if !queued {
				g.applyEngineSplash(m, ev.Value, ev.Tag, mx, my)
			}

		case combat.EventAutoAttack:
			// The engine's per-tick auto-attack (state.AutoAttackTimer, engine.go)
			// emits this alongside EventDamageDealt for every repeat swing/shot
			// after the initial cast — but until now nothing here handled it, so
			// only the FIRST arcane_bolt (spawned via EventSkillFired on the
			// initial click) ever got a projectile; every automatic follow-up
			// shot dealt damage silently. Melee doesn't need this case: its
			// swing visual is spawned directly by handlePrimaryAttack on click,
			// not through this event.
			if g.player.HasAbility("arcane_bolt") {
				// ev.X/ev.Y is the target's BodyCenter() — where the damage landed.
				hit := coords.WorldPos{X: ev.X, Y: ev.Y}
				n := len(g.ActiveSpells)
				g.spawnSkillVisual("arcane_bolt", hit, hit, true, false)
				lastProj = g.lastHomer(n)
				g.player.Anim.Casting()
				g.faceToward(ev.X-g.player.BodyX(), ev.Y-g.player.BodyY())
			} else if g.player.HasAbility("slash_combo") {
				g.autoSwing(ev.X, ev.Y)
			}
		case combat.EventSkillFired:
			n := len(g.ActiveSpells)
			a.handleSkillFired(g, ev, m, mx, my)
			lastProj = g.lastHomer(n)
			g.player.Anim.Casting()
			if m != nil {
				g.faceToward(mx-g.player.BodyX(), my-g.player.BodyY())
			}
		case combat.EventSkillFailed:
			// Nothing was spent; tell the player why the key did nothing.
			if msg := skillFailMessage(ev.Reason); msg != "" {
				g.ShowHint(msg)
			}
		case combat.EventTaunt:
			a.applyTaunt(g, ev.Radius, ev.Duration)
		case combat.EventDetonation:
			// A projectile's detonation shows when the projectile lands.
			if n := len(g.pendingHits); n > 0 && isProjectileDamage(ev.Source) && g.pendingHits[n-1].m == m && g.pendingHits[n-1].tag == ev.Source && g.pendingHits[n-1].ticks == 0 {
				det := ev
				g.pendingHits[n-1].det = &det
			} else {
				g.onDetonation(ev, m)
			}
		case combat.EventStreakChange:
			g.KillStreak = ev.Value
			a.combatState.KillStreak = ev.Value
		case combat.EventManaChanged:
			// Engine deducted mana; game-layer mana is authoritative, so mirror
			// the spend here.
			if ev.Value > 0 && !g.InfMana {
				g.player.Mana -= ev.Value
				if g.player.Mana < 0 {
					g.player.Mana = 0
				}
			}
		case combat.EventHPSpent:
			// blood_price and hollow_sigil route HP costs to the game-layer player.
			// Don't use player.TakeDamage — that applies item DR which is wrong for
			// an explicit HP cost (not incoming damage).
			if ev.Value > 0 {
				g.player.HP -= ev.Value
				if g.player.HP < 1 {
					g.player.HP = 1
				}
				totalHPSpent += ev.Value
			}
		}
	}

	// Shadow/root invulnerability: CombatCheck runs before ProcessTick in the game
	// loop, so targeted-enemy attacks that fired while shadow or root was already
	// active this frame need to be reversed. Engine-computed HP costs (blood_price)
	// are deducted via totalHPSpent and excluded from the reversal.
	if wasInShadow || wasTargetRooted {
		expectedHP := preTickHP - totalHPSpent
		if g.player.HP < expectedHP {
			g.player.HP = expectedHP
		}
	}
}

// isProjectileDamage reports whether an EventDamageDealt with this tag is
// carried by a projectile: a projectile skill, or the untagged auto-attack
// (whose bolt, if the class has one, was spawned just before it).
func isProjectileDamage(tag string) bool {
	if tag == "" {
		return true
	}
	eff, ok := combat.ArtifactEffects[tag]
	return ok && eff.IsProjectile
}

// skillFailMessage turns an engine refusal into a short on-screen hint.
func skillFailMessage(reason string) string {
	switch reason {
	case combat.FailNoTarget:
		return "No target"
	case combat.FailOutOfRange:
		return "Out of range"
	case combat.FailNoLineOfSight:
		return "No line of sight"
	case combat.FailTargetNotLow:
		return "Target is not weak enough"
	case combat.FailNothingOnCooldown:
		return "Nothing on cooldown to surge"
	}
	return ""
}

// applyTaunt is the game-layer half of a taunt: every hostile monster whose
// body is within radius tiles of the player's, with line of sight, is forced
// to close on the player and attack for the taunt's duration. (The engine
// half is the damage reduction.)
func (a *NewCombatAdapter) applyTaunt(g *Game, radius, seconds float64) {
	if g.player == nil || radius <= 0 || seconds <= 0 {
		return
	}
	px, py := g.player.BodyX(), g.player.BodyY()
	ticks := int(seconds * 60)
	for _, mon := range g.Monsters {
		if mon == nil || mon.IsDead {
			continue
		}
		dx, dy := mon.BodyX()-px, mon.BodyY()-py
		if dx*dx+dy*dy > radius*radius {
			continue
		}
		if !g.hasLineOfSight(g.player.TileX, g.player.TileY, mon.TileX, mon.TileY) {
			continue
		}
		mon.Taunt(ticks)
	}
}

// handleSkillFired drives all game-layer feedback for a skill activation:
// HUD slot flash + cooldown, blink-strike teleport, the legacy spell visual
// (projectiles, arcs, fields — in visual-only mode since the engine owns
// damage), sound, and a domain-colored particle burst as the fallback for
// skills with no bespoke visual.
func (a *NewCombatAdapter) handleSkillFired(g *Game, ev combat.Event, m *entities.Monster, mx, my float64) {
	effect, hasEffect := combat.ArtifactEffects[ev.Tag]

	// Activation flash on the matching HUD slot. slotTrans maps bar → engine
	// slot, so invert it to find which bar slot fired.
	if g.HUD != nil {
		engineSlot := -1
		for i, id := range a.combatState.EquippedArtifacts {
			if id == ev.Tag {
				engineSlot = i
				break
			}
		}
		for barIdx, tr := range a.slotTrans {
			if tr == engineSlot && barIdx < len(g.HUD.SkillSlots) {
				g.HUD.SkillSlots[barIdx].FlashTimer = 0.35
				if hasEffect {
					// Same function the engine used, so the sweep matches.
					g.HUD.SkillSlots[barIdx].MaxCooldown = combat.EffectiveCooldown(effect.Cooldown, a.combatState.CooldownReductionPct)
				}
				break
			}
		}
	}

	// cursor is the world ground point under the mouse when the skill was
	// pressed. target is where the engine applied the skill: the locked
	// monster's BodyCenter(), which is also the centre the AoE/chain checks in
	// ProcessTick measure from. Visuals are spawned at the point the damage was
	// dealt, so what the player sees is what the engine did.
	cursor := coords.WorldPos{X: ev.X, Y: ev.Y}
	target := cursor
	hasTarget := m != nil
	if hasTarget {
		target = coords.WorldPos{X: mx, Y: my}
	}

	// Legacy spell visual in visual-only mode; artifact skills get their own
	// bespoke effect (shadowstep teleports as part of its own visual); fall
	// back to a particle burst for anything with no bespoke visual yet.
	spellID := ev.Tag
	if hasEffect {
		// Artifact item IDs (e.g. emblem items granting "fireball", or new
		// artifacts like "ironbreaker_gauntlets") resolve to the ability they
		// grant so the visual switch matches.
		if tmpl, ok := items.Registry[ev.Tag]; ok && tmpl.GrantsAbility != "" {
			spellID = tmpl.GrantsAbility
		}
	}
	if !g.spawnSkillVisual(spellID, cursor, target, hasTarget, a.combatState.TargetIsDead) {
		if g.Particles != nil && g.currentLevel != nil {
			sx, sy := g.bodyToWindow(target.X, target.Y)
			domain := ev.Tag
			if hasEffect {
				domain = effect.Domain
			}
			r, gf, b := SpellParticleColor(domain)
			// Activation burst: more particles than a regular auto-attack.
			g.Particles.Emit(sx, sy, 22, r, gf, b)
		}
	}

	if g.Audio != nil {
		switch spellID {
		case "fireball":
			g.Audio.PlaySFX(gaudio.SFXSpellFireball)
		case "lightning", "lightning_storm":
			g.Audio.PlaySFX(gaudio.SFXSpellLightning)
		case "chaos_ray":
			g.Audio.PlaySFX(gaudio.SFXSpellChaos)
		default:
			g.Audio.PlaySFX(gaudio.SFXSpellGeneric)
		}
	}
}
