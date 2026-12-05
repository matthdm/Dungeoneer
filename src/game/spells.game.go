package game

import (
	"dungeoneer/combat"
	"dungeoneer/coords"
	"math"

	"dungeoneer/audio"
	"dungeoneer/controls"
	"dungeoneer/entities"
	"dungeoneer/fov"
	"dungeoneer/hud"
	"dungeoneer/items"
	"dungeoneer/spells"

	"github.com/hajimehoshi/ebiten/v2"
)

// syncHUDSpellSlots updates the HUD skill bar from the player's current SpellSlots.
func (g *Game) syncHUDSpellSlots() {
	if g.HUD == nil || g.player == nil {
		return
	}
	for i := range g.HUD.SkillSlots {
		if i < len(g.player.SpellSlots) {
			abilityID := g.player.SpellSlots[i]
			cost := g.spellManaCost(abilityID)
			g.HUD.SkillSlots[i].Active = true
			g.HUD.SkillSlots[i].ManaCost = cost
			g.HUD.SkillSlots[i].Enabled = g.player.Mana >= cost
			g.HUD.SkillSlots[i].Name = abilityID
			g.HUD.SkillSlots[i].Icon = g.abilityIcon(abilityID)
			g.HUD.SkillSlots[i].Locked = g.player.IsAbilityLocked(abilityID)
			// Sync cooldown from caster (legacy) or the combat engine (new path).
			if na, ok := g.CombatAdapt.(*NewCombatAdapter); ok {
				if cd, mapped := na.BarCooldown(i); mapped {
					g.HUD.SkillSlots[i].Cooldown = cd
				}
			} else if g.player.Caster != nil {
				g.HUD.SkillSlots[i].Cooldown = g.player.Caster.Cooldowns[abilitySpellName(abilityID)]
			}
		} else {
			g.HUD.SkillSlots[i] = hud.SkillSlot{}
		}
	}
}

// abilityIcon returns the icon image for an ability.
// It checks three sources in order:
//  1. Items whose GrantsAbility matches the ability ID (normal equipment path).
//  2. Items whose ID matches directly (dev builds write artifact IDs to SpellSlots).
//  3. Named tome fallbacks for legacy spells.
func (g *Game) abilityIcon(abilityID string) *ebiten.Image {
	for _, tmpl := range items.Registry {
		if tmpl.GrantsAbility == abilityID && tmpl.Icon != nil {
			return tmpl.Icon
		}
	}
	// Artifact ID direct lookup (dev/benchmarker builds use artifact IDs in SpellSlots).
	for _, tmpl := range items.Registry {
		if tmpl.ID == abilityID && tmpl.Icon != nil {
			return tmpl.Icon
		}
	}
	// Fallback: use existing tome icons by ability name.
	fallback := map[string]string{
		"fireball":        "Red Tome",
		"chaos_ray":       "Teal Tome",
		"lightning":       "Blue Tome",
		"lightning_storm": "Verdant Tome",
		"fractal_bloom":   "Crypt Tome",
		"fractal_canopy":  "Verdant Tome",
	}
	if name, ok := fallback[abilityID]; ok {
		for _, tmpl := range items.Registry {
			if tmpl.Name == name && tmpl.Icon != nil {
				return tmpl.Icon
			}
		}
	}
	return nil
}

// abilitySpellName maps an ability ID to the spell Name used in Caster.Cooldowns.
func abilitySpellName(abilityID string) string {
	switch abilityID {
	case "fireball":
		return "fireball"
	case "chaos_ray":
		return "chaosray"
	case "lightning":
		return "lightning"
	case "lightning_storm":
		return "lightningstorm"
	case "fractal_bloom":
		return "fractalbloom"
	case "fractal_canopy":
		return "fractalcanopy"
	case "arcane_spray":
		return "arcane_spray"
	case "arcane_bolt":
		return "arcane_bolt"
	default:
		return abilityID
	}
}

func (g *Game) updateSpells() {
	if g.VoidboundAura != nil {
		g.VoidboundAura.Update(g.DeltaTime)
	}
	g.steerPendingHits()
	var remaining []spells.Spell
	for _, sp := range g.ActiveSpells {
		prevX, prevY := 0.0, 0.0
		isArcaneBolt := false
		boltWasFlying := false
		if ab, ok := sp.(*spells.ArcaneBolt); ok && ab != nil {
			isArcaneBolt = true
			prevX, prevY = ab.X, ab.Y
			boltWasFlying = !ab.Impact
		}

		sp.Update(g.currentLevel, g.DeltaTime)
		g.collectGroundMark(sp)
		if fb, ok := sp.(*spells.Fireball); ok {
			// A homing fireball lands only on its own target (Fireball.Update).
			if !fb.Impact && !fb.Homing {
				if fb.MonsterCast {
					// Monster-cast fireball: check player collision.
					if g.player != nil && !g.player.IsDead {
						dx := g.player.BodyX() - fb.X
						dy := g.player.BodyY() - fb.Y
						if dx*dx+dy*dy <= fb.Radius*fb.Radius {
							fb.Impact = true
							g.player.TakeDamage(fb.Info.Damage)
						}
					}
				} else {
					// Player-cast fireball: check monster collision.
					for _, m := range g.Monsters {
						if m.IsDead {
							continue
						}

						dx := m.BodyX() - fb.X
						dy := m.BodyY() - fb.Y
						distSq := dx*dx + dy*dy

						if distSq <= fb.Radius*fb.Radius {
							fb.Impact = true
							// VisualOnly: the combat engine already dealt the damage;
							// the projectile just detonates for show.
							if !fb.VisualOnly {
								tx := int(math.Floor(fb.X))
								ty := int(math.Floor(fb.Y))
								g.applyFireballDamage(fb, tx, ty)
							}
							break
						}
					}
				}
			}
		}
		if ls, ok := sp.(*spells.LightningStrike); ok {
			if !ls.DamageApplied {
				g.applyLightningDamage(ls, int(math.Floor(ls.X)), int(math.Floor(ls.Y)))
				ls.DamageApplied = true
			}
		}
		if storm, ok := sp.(*spells.LightningStorm); ok {
			for _, ns := range storm.TakeSpawns() {
				if storm.VisualOnly {
					ns.DamageApplied = true // engine owns damage
				}
				remaining = append(remaining, ns)
			}
		}
		if bloom, ok := sp.(*spells.FractalBloom); ok {
			for _, n := range bloom.TakeSpawns() {
				if bloom.VisualOnly {
					n.DamageApplied = true // engine owns damage
				}
				remaining = append(remaining, n)
			}
		}
		if fc, ok := sp.(*spells.FractalCanopy); ok {
			g.applyFractalCanopyHealing(fc)
		}
		if node, ok := sp.(*spells.FractalNode); ok {
			if !node.DamageApplied {
				g.applyFractalDamage(node, int(math.Floor(node.X)), int(math.Floor(node.Y)))
				node.DamageApplied = true
			}
		}
		if ab, ok := sp.(*spells.ArcaneBolt); ok {
			if !ab.Homing {
				g.checkArcaneBoltHits(ab, prevX, prevY, isArcaneBolt)
			} else if boltWasFlying && ab.Impact && spells.OnSpellImpact != nil {
				spells.OnSpellImpact(ab.X, ab.Y, "arcane_bolt")
			}
		}
		if !sp.IsFinished() {
			remaining = append(remaining, sp)
		}
	}
	g.ActiveSpells = remaining
	g.resolvePendingHits(false)
	g.updateGroundMarks(g.DeltaTime)
	g.updateChanneledSpray()
}

// updateChanneledSpray handles the per-frame update for the active arcane spray:
// tracks cursor, drains mana, applies damage ticks, stops when mana runs out.
func (g *Game) updateChanneledSpray() {
	spray := g.ActiveSpray
	if spray == nil || !spray.Channeling {
		g.sprayManaDrainAcc = 0
		g.ActiveSpray = nil
		return
	}
	if g.player == nil {
		spray.StopChannel()
		g.sprayManaDrainAcc = 0
		g.ActiveSpray = nil
		return
	}

	// Update origin and direction to follow the player/cursor: from the
	// player's body toward the cursor, both in world space — the same frame
	// IsInCone tests monsters in and the particles are drawn in.
	aim := g.cursorAim()
	spray.UpdateChannel(g.player.BodyX(), g.player.BodyY(), aim.X, aim.Y)

	// Stop spray when the player releases the spell key.
	sprayHeld := false
	spellActions := []controls.ActionID{
		controls.ActionSpell1, controls.ActionSpell2, controls.ActionSpell3,
		controls.ActionSpell4, controls.ActionSpell5, controls.ActionSpell6,
	}
	for i, action := range spellActions {
		if i < len(g.player.SpellSlots) && g.player.SpellSlots[i] == "arcane_spray" {
			if g.isActionPressed(action) {
				sprayHeld = true
				break
			}
		}
	}
	if !sprayHeld {
		spray.StopChannel()
		g.sprayManaDrainAcc = 0
		g.ActiveSpray = nil
		return
	}

	// Drain mana using an accumulator so per-second drain is stable across frames.
	if !g.InfMana {
		g.sprayManaDrainAcc += spray.ManaDrain * g.DeltaTime
		if g.sprayManaDrainAcc >= 1 {
			spent := int(g.sprayManaDrainAcc)
			g.player.Mana -= spent
			g.sprayManaDrainAcc -= float64(spent)
		}
	}
	if g.player.Mana <= 0 && !g.InfMana {
		g.player.Mana = 0
		spray.StopChannel()
		g.sprayManaDrainAcc = 0
		g.ActiveSpray = nil
		return
	}

	// Damage tick.
	spray.DmgTimer += g.DeltaTime
	if spray.DmgTimer >= sprayTickSec {
		spray.DmgTimer -= sprayTickSec
		for _, m := range g.Monsters {
			if m.IsDead {
				continue
			}
			if spray.IsInCone(m.BodyX(), m.BodyY()) {
				// The spray runs outside the combat engine; tell it the target
				// was hit so the spray detonates and leaves marks like any
				// other arcane skill.
				if m == g.TargetedMonster {
					g.noteExternalHit("arcane_spray", spray.Info.Damage)
				}
				if m.TakeDamage(spray.Info.Damage, &g.HitMarkers, &g.DamageNumbers) {
					g.handleMonsterDeath(m)
				}
			}
		}
	}
}

func (g *Game) applyFireballDamage(fb *spells.Fireball, cx, cy int) {
	level := fb.Info.Level
	var radius int
	mult := 1.0
	switch level {
	case 1:
		radius = 1
		fb.ImpactImg = g.spriteSheet.FireBurst
		mult = 1.0
	case 2:
		radius = 2
		fb.ImpactImg = g.spriteSheet.FireBurst2
		mult = 2.0
	case 3:
		radius = 3
		fb.ImpactImg = g.spriteSheet.FireBurst3
		mult = 4.0
	}
	fb.BurstRadius = float64(radius) + 0.5 // the blast square's half-width

	dmg := int(float64(fb.Info.Damage) * mult)
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		dx := int(math.Abs(float64(m.TileX - cx)))
		dy := int(math.Abs(float64(m.TileY - cy)))
		if dx <= radius && dy <= radius {
			if g.hasLineOfSight(cx, cy, m.TileX, m.TileY) {
				if m.TakeDamage(dmg, &g.HitMarkers, &g.DamageNumbers) {
					g.handleMonsterDeath(m)
				}
				if spells.OnSpellImpact != nil {
					spells.OnSpellImpact(m.BodyX(), m.BodyY(), "fireball")
				}
			}
		}
	}
	// Also emit at the impact center even if no monsters were hit.
	if spells.OnSpellImpact != nil {
		spells.OnSpellImpact(float64(cx)+0.5, float64(cy)+0.5, "fireball")
	}
}

func (g *Game) hasLineOfSight(x1, y1, x2, y2 int) bool {
	pts := fov.TraceLineToTiles(float64(x1)+0.5, float64(y1)+0.5, float64(x2)+0.5, float64(y2)+0.5)
	for _, p := range pts {
		if p.X == x1 && p.Y == y1 {
			continue
		}
		if p.X == x2 && p.Y == y2 {
			return true
		}
		if !g.currentLevel.IsWalkable(p.X, p.Y) {
			return false
		}
	}
	return true
}

func (g *Game) getSpellDamage(baseDmg int) int {
	if g.player == nil {
		return baseDmg
	}
	intBonus := g.player.EffectiveStats().Intelligence / 2
	return baseDmg + intBonus
}

func (g *Game) getSpellCooldown(baseCD float64) float64 {
	if g.player == nil {
		return baseCD
	}
	itemCDR := items.EvalPassiveCooldownReduction(g.player.Equipment)
	dexCDR := float64(g.player.EffectiveStats().Dexterity) * 0.01
	if dexCDR > 0.30 {
		dexCDR = 0.30
	}
	cdr := itemCDR + dexCDR
	if cdr > 0.80 {
		cdr = 0.80
	}
	return baseCD * (1.0 - cdr)
}

// spellManaCost returns the mana cost for a spell ability ID, scaling down with item effects.
func (g *Game) spellManaCost(abilityID string) int {
	// Costs live in the combat registry, the same table the engine charges
	// from, so the HUD, the legacy spells and the benchmarker agree.
	baseCost := combat.ArtifactEffects[abilityID].ManaCost
	if g.player == nil {
		return baseCost
	}
	reduction := items.EvalPassiveManaCostReduction(g.player.Equipment)
	cost := int(float64(baseCost) * (1.0 - reduction))
	if cost < 0 {
		cost = 0
	}
	return cost
}

// castSpellSlot dispatches a spell cast for the given spell bar index (0-5).
// The slot maps to player.SpellSlots[index], which is populated by equipped items.
func (g *Game) castSpellSlot(index int) {
	if g.player == nil || index < 0 || index >= len(g.player.SpellSlots) {
		return
	}
	abilityID := g.player.SpellSlots[index]
	if g.player.IsAbilityLocked(abilityID) {
		return
	}
	cost := g.spellManaCost(abilityID)
	// Channeled spray startup cost check is done inside tryCastArcaneSpray.
	if abilityID != "arcane_spray" && g.player.Mana < cost {
		return
	}

	// Everything is a world ground point. Body-height spells (projectiles,
	// beams, the spray) go from the player's body toward the cursor's
	// body-height aim point, so they pass through the cursor. Ground spells
	// land on the floor exactly under the cursor.
	gx := g.player.BodyX()
	gy := g.player.BodyY()
	aim := g.cursorAim()
	ground := g.cursorGround()
	c := g.player.Caster

	cast := false
	switch abilityID {
	case "fireball":
		cast = g.tryCastFireball(gx, gy, aim.X, aim.Y, c)
	case "chaos_ray":
		cast = g.tryCastChaosRay(gx, gy, aim.X, aim.Y, c)
	case "lightning":
		cast = g.tryCastLightningStrike(ground.X, ground.Y, c)
	case "lightning_storm":
		cast = g.tryCastLightningStorm(ground.X, ground.Y, c)
	case "fractal_bloom":
		cast = g.tryCastFractalBloom(ground.X, ground.Y, c)
	case "fractal_canopy":
		cast = g.tryCastFractalCanopy(ground.X, ground.Y, c)
	case "arcane_spray":
		cast = g.tryCastArcaneSpray(gx, gy, aim.X, aim.Y, c)
	}

	if cast {
		g.player.Anim.Casting()
		g.player.Mana -= cost
		if g.BehaviorTracker != nil {
			g.BehaviorTracker.RecordSpellCast(abilityID)
		}
		if g.Audio != nil {
			switch abilityID {
			case "fireball":
				g.Audio.PlaySFX(audio.SFXSpellFireball)
			case "lightning", "lightning_storm":
				g.Audio.PlaySFX(audio.SFXSpellLightning)
			case "chaos_ray":
				g.Audio.PlaySFX(audio.SFXSpellChaos)
			default:
				g.Audio.PlaySFX(audio.SFXSpellGeneric)
			}
		}
	}
}

// handlePrimaryAttack dispatches left-click based on the player's primary ability.
// tx, ty is the cursor's body-height aim point in world space (Game.cursorAim).
// cx, cy is the tile under the cursor (for fallback melee).
func (g *Game) handlePrimaryAttack(tx, ty float64, cx, cy int) {
	if g.player == nil {
		return
	}

	switch {
	case g.player.HasAbility("slash_combo"):
		if g.player.IsAbilityLocked("slash_combo") {
			return
		}
		g.handleSlashCombo(tx, ty)
	case g.player.HasAbility("arcane_bolt"):
		if g.player.IsAbilityLocked("arcane_bolt") {
			return
		}
		g.handleArcaneBolt(tx, ty)
	default:
		// Fallback: basic click-on-enemy melee (no ability needed).
		g.handleBasicMelee(cx, cy)
	}
}

func (g *Game) handleSlashCombo(tx, ty float64) {
	// Origin, aim point, the arc that is drawn and the monsters tested
	// against it are all world points: the arc on screen is the hit area.
	bx := g.player.BodyX()
	by := g.player.BodyY()
	dirAngle := math.Atan2(ty-by, tx-bx)

	hit := g.nextSlashHit()

	info := spells.SpellInfo{
		Name: "slash_combo", Level: 1,
		Cooldown: spells.SlashComboHits[hit].SweepTime + spells.SlashComboHits[hit].FadeTime,
		Damage:   int(float64(g.player.Damage) * g.passiveDamageMult()),
	}
	c := g.player.Caster
	if !c.Ready(info) {
		return
	}
	c.PutOnCooldown(info)

	slash := spells.NewSlashArc(info, bx, by, dirAngle, hit)
	g.ActiveSpells = append(g.ActiveSpells, slash)
	struck, kills := g.applySlashDamage(slash)
	g.swingFeel(slash, struck, kills)

	// Advance the combo. A dash strike opens one: the next swing is the
	// second hit.
	if hit == spells.SlashThrust {
		g.dashStrikeT, g.dashStrikeUsed = 0, true
		g.player.ComboHit = 1
	} else {
		g.player.ComboHit = (hit + 1) % 3
	}
	g.player.ComboTimer = 0.5
	g.player.AttackTick = 0
}

// applySlashDamage deals a swing's damage to every monster in its arc. It
// returns the monsters it hit and how many of them it killed.
func (g *Game) applySlashDamage(slash *spells.SlashArc) (struck []*entities.Monster, kills int) {
	dmg := int(float64(slash.Info.Damage) * spells.SlashComboHits[slash.ComboHit].DamageMult)
	critMult, isCrit := items.EvalOnHitCrit(g.player.Equipment)
	if isCrit {
		dmg = int(float64(dmg) * critMult)
	}
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		if slash.IsInArc(m.BodyX(), m.BodyY()) {
			slash.HitTargets = append(slash.HitTargets, spells.Point{X: m.BodyX(), Y: m.BodyY()})
			struck = append(struck, m)
			if m.TakeDamage(dmg, &g.HitMarkers, &g.DamageNumbers) {
				kills++
				g.handleMonsterDeath(m)
			} else if m == g.TargetedMonster {
				g.notePrimaryHit()
			}
			if spells.OnSpellImpact != nil {
				spells.OnSpellImpact(m.BodyX(), m.BodyY(), "iron")
			}
		}
	}
	return struck, kills
}

func (g *Game) handleArcaneBolt(tx, ty float64) {
	reduction := items.EvalPassiveManaCostReduction(g.player.Equipment)
	cost := int(float64(2) * (1.0 - reduction))
	if cost < 0 {
		cost = 0
	}
	// The bolt's numbers live in the combat registry, where the benchmarker
	// reads them too.
	bolt := combat.ArtifactEffects["arcane_bolt"]
	cost = int(float64(bolt.ManaCost) * (1.0 - reduction))
	stats := g.player.EffectiveStats()
	info := spells.SpellInfo{Name: "arcane_bolt", Level: 1, Cooldown: g.getSpellCooldown(bolt.Cooldown),
		Damage: int(float64(combat.PrimaryDamage(bolt, g.player.Damage, stats.Strength, stats.Intelligence)) * g.passiveDamageMult()), Cost: cost}
	c := g.player.Caster
	if !c.Ready(info) {
		return
	}
	if g.player.Mana < info.Cost {
		return
	}
	c.PutOnCooldown(info)
	g.player.Mana -= info.Cost

	// Body to aim point, in world space.
	bx := g.player.BodyX()
	by := g.player.BodyY()
	shot := spells.NewArcaneBolt(info, bx, by, tx, ty)
	g.ActiveSpells = append(g.ActiveSpells, shot)
	g.player.Anim.Casting()
	g.faceToward(tx-bx, ty-by)
}

func (g *Game) handleBasicMelee(cx, cy int) {
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		if m.TileX == cx && m.TileY == cy &&
			entities.IsAdjacentRanged(g.player.TileX, g.player.TileY, m.TileX, m.TileY, 2) &&
			g.player.CanAttack() {
			dmg := g.player.Damage
			critMult, isCrit := items.EvalOnHitCrit(g.player.Equipment)
			if isCrit {
				dmg = int(float64(dmg) * critMult)
			}
			died := m.TakeDamage(dmg, &g.HitMarkers, &g.DamageNumbers)
			g.player.AttackTick = 0
			if died {
				g.handleMonsterDeath(m)
			}
		}
	}
}

// sprayTickSec is how often the channelled spray lands damage.
const sprayTickSec = 0.25

func (g *Game) tryCastArcaneSpray(casterX, casterY, targetX, targetY float64, c *spells.Caster) bool {
	// The registry describes one second of the channel; a damage tick lands
	// every sprayTickSec.
	eff := combat.ArtifactEffects["arcane_spray"]
	stats := g.player.EffectiveStats()
	perSec := combat.PrimaryDamage(eff, 0, stats.Strength, stats.Intelligence)
	info := spells.SpellInfo{Name: "arcane_spray", Level: 1, Cooldown: g.getSpellCooldown(0.15),
		Damage: max(int(float64(perSec)*sprayTickSec), 1), Cost: g.spellManaCost("arcane_spray")}

	// Already channeling — key is held, updateChanneledSpray handles it.
	if g.ActiveSpray != nil && g.ActiveSpray.Channeling {
		return false
	}
	if !c.Ready(info) {
		return false
	}
	if !g.InfMana && g.player.Mana < info.Cost {
		return false
	}
	c.PutOnCooldown(info)
	spray := spells.NewArcaneSpray(info, casterX, casterY, targetX, targetY)
	spray.ManaDrain = float64(info.Cost)
	g.sprayManaDrainAcc = 0
	g.ActiveSpray = spray
	g.ActiveSpells = append(g.ActiveSpells, spray)
	return true // upfront slot cost + ongoing per-second channel drain
}

// Arcane bolt collision — checked each frame in updateSpells.
func (g *Game) checkArcaneBoltHits(ab *spells.ArcaneBolt, prevX, prevY float64, hasPrev bool) {
	if ab.IsFinished() {
		return
	}
	// If already in post-impact animation and the bolt did not advance this frame,
	// do not re-apply collision.
	if ab.Impact && (!hasPrev || (math.Abs(ab.X-prevX) < 1e-6 && math.Abs(ab.Y-prevY) < 1e-6)) {
		return
	}

	segStartX, segStartY := ab.X, ab.Y
	if hasPrev {
		segStartX, segStartY = prevX, prevY
	}
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		hitX := m.BodyX()
		hitY := m.BodyY()
		r := ab.Radius + m.HitRadius
		if pointSegmentDistance(hitX, hitY, segStartX, segStartY, ab.X, ab.Y) <= r {
			ab.Impact = true
			ab.X = hitX
			ab.Y = hitY
			// VisualOnly: the combat engine already dealt the damage.
			if !ab.VisualOnly {
				if m.TakeDamage(ab.Info.Damage, &g.HitMarkers, &g.DamageNumbers) {
					g.handleMonsterDeath(m)
				}
			}
			if spells.OnSpellImpact != nil {
				spells.OnSpellImpact(m.BodyX(), m.BodyY(), "arcane_bolt")
			}
			return
		}
	}
}

// handleBlink teleports the player toward a world ground point, stopping at
// walls.
// handleBlink blinks the player toward a world point. It reports whether the
// player moved; a blink that has nowhere to go costs nothing.
func (g *Game) handleBlink(toward coords.WorldPos) bool {
	if g.player == nil || g.currentLevel == nil {
		return false
	}
	from := g.player.Pos().BodyCenter()
	dest, ok := g.blinkDestination(from, toward)
	if !ok {
		return false
	}
	g.blinkGhosts(from, dest)
	g.teleportPlayerBodyTo(dest)
	g.player.Anim.Casting()
	g.ActiveSpells = append(g.ActiveSpells, spells.NewBlinkEffect(from.X, from.Y, dest.X, dest.Y))
	return true
}

func (g *Game) tryCastFireball(casterX, casterY, targetX, targetY float64, c *spells.Caster) bool {
	info := spells.SpellInfo{Name: "fireball", Level: 1, Cooldown: g.getSpellCooldown(1.0), Damage: g.getSpellDamage(5), Cost: g.spellManaCost("fireball")}
	if !c.Ready(info) {
		return false
	}
	c.PutOnCooldown(info)
	fb := spells.NewFireball(info, casterX, casterY, targetX, targetY, g.fireballSprites, g.spriteSheet.FireBurst)
	g.ActiveSpells = append(g.ActiveSpells, fb)
	return true
}

func (g *Game) tryCastChaosRay(casterX, casterY, targetX, targetY float64, c *spells.Caster) bool {
	info := spells.SpellInfo{Name: "chaosray", Level: 1, Cooldown: g.getSpellCooldown(1.0), Damage: g.getSpellDamage(8), Cost: g.spellManaCost("chaos_ray")}
	if !c.Ready(info) {
		return false
	}
	c.PutOnCooldown(info)
	// Treated as a (very fast) projectile — same convention as fireball.
	cr := spells.NewChaosRay(info, casterX, casterY, targetX, targetY)
	g.applyChaosRayDamage(cr)
	g.ActiveSpells = append(g.ActiveSpells, cr)
	return true
}

func (g *Game) tryCastLightningStrike(targetX, targetY float64, c *spells.Caster) bool {
	info := spells.SpellInfo{Name: "lightning", Level: 1, Cooldown: g.getSpellCooldown(0.01), Damage: g.getSpellDamage(8), Cost: g.spellManaCost("lightning")}
	if !c.Ready(info) {
		return false
	}
	c.PutOnCooldown(info)
	ls := spells.NewLightningStrike(info, targetX, targetY, g.spriteSheet.ArcaneBurst)
	g.ActiveSpells = append(g.ActiveSpells, ls)
	return true
}

func (g *Game) tryCastLightningStorm(centerX, centerY float64, c *spells.Caster) bool {
	info := spells.SpellInfo{Name: "lightningstorm", Level: 1, Cooldown: g.getSpellCooldown(3.0), Damage: g.getSpellDamage(8), Cost: g.spellManaCost("lightning_storm")}
	if !c.Ready(info) {
		return false
	}
	c.PutOnCooldown(info)
	storm := spells.NewLightningStorm(info, centerX, centerY, 3, 0.2, 3.0, c, g.spriteSheet.ArcaneBurst, g.currentLevel)
	g.ActiveSpells = append(g.ActiveSpells, storm)
	return true
}

func (g *Game) tryCastFractalBloom(centerX, centerY float64, c *spells.Caster) bool {
	info := spells.SpellInfo{Name: "fractalbloom", Level: 1, Cooldown: g.getSpellCooldown(4.0), Damage: g.getSpellDamage(6), Cost: g.spellManaCost("fractal_bloom")}
	if !c.Ready(info) {
		return false
	}
	c.PutOnCooldown(info)
	bloom := spells.NewFractalBloom(info, centerX, centerY, c, g.spriteSheet.ArcaneBurst, g.currentLevel, 3, 0.7, 0.2)
	g.ActiveSpells = append(g.ActiveSpells, bloom)
	return true
}

func (g *Game) tryCastFractalCanopy(centerX, centerY float64, c *spells.Caster) bool {
	info := spells.SpellInfo{Name: "fractalcanopy", Level: 1, Cooldown: g.getSpellCooldown(5.0), Damage: 0, Cost: g.spellManaCost("fractal_canopy")}
	if !c.Ready(info) {
		return false
	}
	c.PutOnCooldown(info)
	fc := &spells.FractalCanopy{
		MaxGrowTime: 5,
		MaxDuration: 10,
		MaxRadius:   5,
		HealingMin:  3,
		HealingMax:  15,
		X:           centerX,
		Y:           centerY,
		Visual:      spells.NewFractalCanopyVisual(centerX, centerY, 10),
	}
	g.ActiveSpells = append(g.ActiveSpells, fc)
	return true
}

func (g *Game) applyChaosRayDamage(cr *spells.ChaosRay) {
	radius := 0.6
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		px := m.BodyX()
		py := m.BodyY()
		for i := 0; i < len(cr.Path)-1; i++ {
			p1 := cr.Path[i]
			p2 := cr.Path[i+1]
			if pointSegmentDistance(px, py, p1.X, p1.Y, p2.X, p2.Y) <= radius {
				if m.TakeDamage(cr.Info.Damage, &g.HitMarkers, &g.DamageNumbers) {
					g.handleMonsterDeath(m)
				}
				if spells.OnSpellImpact != nil {
					spells.OnSpellImpact(m.BodyX(), m.BodyY(), "chaos_ray")
				}
				break
			}
		}
	}
}

func pointSegmentDistance(px, py, x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	if dx == 0 && dy == 0 {
		return math.Hypot(px-x1, py-y1)
	}
	t := ((px-x1)*dx + (py-y1)*dy) / (dx*dx + dy*dy)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	projX := x1 + t*dx
	projY := y1 + t*dy
	return math.Hypot(px-projX, py-projY)
}

func (g *Game) applyLightningDamage(l *spells.LightningStrike, cx, cy int) {
	radius := 1
	dmg := l.Info.Damage
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		dx := int(math.Abs(float64(m.TileX - cx)))
		dy := int(math.Abs(float64(m.TileY - cy)))
		if dx <= radius && dy <= radius {
			if g.hasLineOfSight(cx, cy, m.TileX, m.TileY) {
				if m.TakeDamage(dmg, &g.HitMarkers, &g.DamageNumbers) {
					g.handleMonsterDeath(m)
				}
			}
		}
	}
	if spells.OnSpellImpact != nil {
		spells.OnSpellImpact(float64(cx)+0.5, float64(cy)+0.5, "lightning")
	}
}

func (g *Game) applyFractalDamage(n *spells.FractalNode, cx, cy int) {
	radius := n.Radius
	dmg := n.Damage
	for _, m := range g.Monsters {
		if m.IsDead {
			continue
		}
		dx := int(math.Abs(float64(m.TileX - cx)))
		dy := int(math.Abs(float64(m.TileY - cy)))
		if dx <= radius && dy <= radius {
			if g.hasLineOfSight(cx, cy, m.TileX, m.TileY) {
				if m.TakeDamage(dmg, &g.HitMarkers, &g.DamageNumbers) {
					g.handleMonsterDeath(m)
				}
			}
		}
	}
	if spells.OnSpellImpact != nil {
		spells.OnSpellImpact(float64(cx)+0.5, float64(cy)+0.5, "nature")
	}
}

func (g *Game) applyFractalCanopyHealing(fc *spells.FractalCanopy) {
	if g.player == nil || g.player.IsDead {
		return
	}

	dx := g.player.BodyX() - fc.X
	dy := g.player.BodyY() - fc.Y
	dist := math.Hypot(dx, dy)
	if dist > fc.Radius {
		return
	}

	// Scale heal based on growth stage
	frac := fc.Age / fc.MaxGrowTime
	if frac > 1 {
		frac = 1
	}
	healPerSec := fc.HealingMin + (fc.HealingMax-fc.HealingMin)*frac

	// Heal every full second
	fc.HealingTickTimer += g.DeltaTime
	if fc.HealingTickTimer < 1.0 {
		return
	}
	fc.HealingTickTimer = 0

	healAmt := int(healPerSec)
	if healAmt <= 0 {
		return
	}

	g.player.HP += healAmt
	if g.player.HP > g.player.MaxHP {
		g.player.HP = g.player.MaxHP
	}

	g.HealNumbers = append(g.HealNumbers, entities.DamageNumber{
		X:        g.player.BodyX(),
		Y:        g.player.BodyY(),
		Value:    healAmt,
		Ticks:    0,
		MaxTicks: 40,
	})
}
