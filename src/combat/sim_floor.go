package combat

import (
	"math"
	"math/rand/v2"
	"strings"
)

// Run mode: the simulator plays a build through a run the way the game deals
// one out. The player starts floor 1 at level 1 with every stat at its
// starting value, fights each room's enemies (drawn from the game's encounter
// table and scaled as the game scales them), levels up from kills, rests
// between floors, and either clears the scenario's floor or dies on the way.
//
// What it does not model: the boss floor, loot and stat gear, potions, walls
// (every room is open ground), dodging unless asked for (DodgePct), and
// abilities the game runs outside the engine other than the canopy's heal.

const (
	// ModeStream is the original model: one endless stream of generic enemies.
	ModeStream = "stream"
	// ModeRun plays whole floors built from the game's own encounter data.
	ModeRun = "run"

	// LastSimFloor is the deepest floor run mode plays: the one before the boss.
	LastSimFloor = RunFloors - 1

	playerWalkSpeed  = 3.0  // tiles per second (movement.NewMovementController(5))
	roomWalkSec      = 8.0  // seconds between one room's fight and the next
	idleStepSec      = 0.25 // engine step while walking between rooms
	roomTimeoutSec   = 180  // a fight this long is a build that cannot finish it
	spawnDistMin     = 5.0  // enemies start this far from the player, at least
	spawnDistMax     = 9.0
	fieldSplashTiles = 3.0 // reach of an area field with no AOERadius of its own
	chainReachTiles  = 5.0 // a chain jumps to enemies this close to the target
	untargetedRooms  = 2   // rooms a floor keeps free of enemies (spawn room, sanctuary)
	enemyNoticeTiles = 9.0 // every enemy in a room this close joins the fight
)

const (
	// pressIntervalTicks is how often the player presses a skill: three times
	// a second, the playtest bot's rate and about what a person manages. Each
	// press goes to the next skill of the rotation that can actually be cast.
	pressIntervalTicks = 20
	// A projectile skill's damage lands when the projectile does. An enemy it
	// kills keeps moving and attacking until then (the game's "doomed" state).
	projectileSpeed = 15.0 // tiles per second (spells.Fireball; the bolt is 18)
)

// Enemy attack phases.
const (
	phaseIdle = iota
	phaseWindup
	phaseRecover
)

// simEnemy is one enemy in a room.
type simEnemy struct {
	role       string
	hp, maxHP  int
	dmg        int
	x, y       float64
	speed      float64 // tiles per second
	sprint     float64 // tiles per second while charging from range; 0 = never charges
	atk        EnemyAttack
	phase      int
	ticks      int
	rootTimer  float64
	regenAccum float64
	splashed   bool // scratch: already hit by the area being resolved
	doomTicks  int  // killed by a projectile still in flight: acts for this many more ticks
}

func (e *simEnemy) alive() bool { return e.hp > 0 }

// runSim is one iteration in run mode. It reuses simRun for the player's
// state, the per-skill totals and the trace.
type runSim struct {
	*simRun
	goal    int
	dodge   float64
	floor   int
	biome   string
	enemies []simEnemy
	target  int // index into enemies; -1 = none
	px, py  float64

	healAge, healLeft, healTick float64 // the canopy's healing field
	healEff                     ArtifactEffect

	primaryID  string                 // the class's left-click attack
	primary    ArtifactEffect         //
	primaryCD  float64                // seconds until it can be clicked again
	vit        int                    // Vitality, for the armor it gives
	pressWait  int                    // ticks until the next skill press
	inRotation [maxArtifactSlots]bool // slots the rotation presses

	floorsCleared int
	stalled       bool
}

// runGoal is the floor a run-mode scenario must clear.
func runGoal(s Scenario) int {
	return min(max(s.Floor, 1), LastSimFloor)
}

func newRunSim(s Scenario, engine CombatEngine, rng *rand.Rand, totals *simTotals, opts SimOptions, traceOn bool) *runSim {
	// A run starts where the game starts it: every stat at its starting value.
	start := s
	start.Stats = BaseStats{StartingStat, StartingStat, StartingStat, StartingStat, StartingStat}
	var trace = opts.Trace
	if !traceOn {
		trace = nil
	}
	base := &simRun{
		s:        s,
		engine:   engine,
		rng:      rng,
		state:    buildState(start, rng),
		priority: statPriorityOrDefault(s),
		totals:   totals,
		trace:    trace,
	}
	st := &base.state
	vit, mana := StartingStat, 0
	// The build wears its items from the first floor, and every class wears
	// the item of its left-click attack; add their stats.
	primaryID := ClassPrimary(st.PlayerClass)
	worn := append([]string{primaryID}, s.Artifacts...)
	for i, id := range worn {
		if i > 0 && id == primaryID {
			continue // already counted
		}
		is := ArtifactItemStats[id]
		is.Str = max(is.Str-ArtifactEffects[id].StrBonus, 0) // buildState applied StrBonus
		st.PlayerStrength += is.Str
		st.PlayerDamage += 2 * is.Str
		st.PlayerMaxHP += 5 * is.Vit
		st.PlayerHP += 5 * is.Vit
		st.PlayerIntelligence += is.Int
		vit += is.Vit
		mana += is.Mana
	}
	st.PlayerMaxMana = max(PlayerMaxMana(st.PlayerIntelligence)+mana, 1)
	st.PlayerMana = st.PlayerMaxMana
	st.HasTarget = false
	st.IsAutoAttacking = false
	st.TargetHP, st.TargetMaxHP = 0, 0
	base.minHP = st.PlayerHP
	base.stats.minHPPct = 1
	base.stats.level = st.PlayerLevel

	dodge := s.DodgePct
	if opts.DodgePct > 0 {
		dodge = opts.DodgePct
	}
	r := &runSim{simRun: base, goal: runGoal(s), dodge: float64(dodge) / 100, target: -1, vit: vit,
		primaryID: primaryID, primary: ArtifactEffects[primaryID]}
	for _, entry := range s.SkillRotation {
		if slot := parseSlotIdx(entry); slot >= 0 && slot < maxArtifactSlots {
			r.inRotation[slot] = true
		}
	}
	return r
}

// play runs the whole iteration.
func (r *runSim) play() {
	st := &r.state
	prevBiome := ""
	for r.floor = 1; r.floor <= r.goal; r.floor++ {
		// Biomes: random, never the same twice running (game.assignBiomes).
		for {
			r.biome = RunBiomes[r.rng.IntN(len(RunBiomes))]
			if r.biome != prevBiome {
				break
			}
		}
		prevBiome = r.biome
		st.TargetLevel = r.floor
		r.logf("FLOOR %d (%s), level %d, HP %d/%d", r.floor, r.biome, st.PlayerLevel, st.PlayerHP, st.PlayerMaxHP)

		for _, enc := range r.floorEncounters() {
			r.walk()
			r.spawn(enc)
			if !r.fight() {
				r.stats.died = true
				return
			}
		}
		r.floorsCleared++
		if r.floor < r.goal {
			r.heal(st.PlayerMaxHP * FloorRestHealPct / 100)
		}
	}
}

// floorEncounters deals out one floor's encounters the way
// Game.spawnEncounterMonsters does: every room but the spawn room draws a template its size allows, and a template that costs more
// than the remaining enemy budget is skipped.
func (r *runSim) floorEncounters() []Encounter {
	rooms := FloorRooms - untargetedRooms
	budget := EnemyBudget(r.floor) + r.rng.IntN(EnemyBudgetExtra)

	var out []Encounter
	var eligible []Encounter
	for range max(rooms, 1) {
		if budget <= 0 {
			break
		}
		rank := RoomRankLarge
		switch roll := r.rng.Float64(); {
		case roll < RoomShareSmall:
			rank = RoomRankSmall
		case roll < RoomShareSmall+RoomShareMedium:
			rank = RoomRankMedium
		}
		eligible = eligible[:0]
		total := 0.0
		for _, e := range Encounters {
			if r.floor >= e.MinFloor && e.MinRoomRank <= rank {
				eligible = append(eligible, e)
				total += e.Weight
			}
		}
		if len(eligible) == 0 {
			continue
		}
		pick := eligible[len(eligible)-1]
		roll := r.rng.Float64() * total
		for _, e := range eligible {
			roll -= e.Weight
			if roll <= 0 {
				pick = e
				break
			}
		}
		if pick.size() > budget {
			continue
		}
		budget -= pick.size()
		out = append(out, pick)
	}
	return out
}

// spawn puts an encounter's enemies in front of the player.
func (r *runSim) spawn(enc Encounter) {
	diff := FloorDifficulty(r.floor, RunFloors)
	r.enemies = r.enemies[:0]
	r.px, r.py = 0, 0
	for _, slot := range enc.Slots {
		def, ok := enemyByRole(r.biome, slot.Role)
		if !ok {
			continue
		}
		hp, dmg := ScaledEnemy(def, diff)
		for range max(slot.Count, 1) {
			dist := spawnDistMin + r.rng.Float64()*(spawnDistMax-spawnDistMin)
			ang := (r.rng.Float64()*2 - 1) * math.Pi / 3
			e := simEnemy{
				role: def.Role, hp: max(hp, 1), maxHP: max(hp, 1), dmg: dmg,
				x: dist * math.Cos(ang), y: dist * math.Sin(ang),
				speed: 60.0 / float64(max(def.BaseSpeed, 1)),
				atk:   EnemyAttackForRole(def.Role, def.AttackRate),
			}
			if e.atk.Ranged {
				e.atk.StartRange = RangedEnemyReach
			} else {
				e.sprint = 60.0 / float64(max(def.BaseSpeed/2, ChargeMinTicks))
			}
			r.enemies = append(r.enemies, e)
		}
	}
	r.target = -1
	r.logf("ROOM %s: %d enemies", enc.ID, len(r.enemies))
}

// walk passes the time between two rooms: cooldowns run, mana comes back,
// lingering effects end. Nothing attacks.
func (r *runSim) walk() {
	st := &r.state
	st.HasTarget = false
	st.IsAutoAttacking = false
	st.TargetIsDead = false
	st.TargetRooted = false
	st.RootTimer = 0
	st.DeltaTime = idleStepSec
	for t := 0.0; t < roomWalkSec; t += idleStepSec {
		ns, _ := r.engine.Tick(*st, nil)
		*st = ns
		r.time += idleStepSec
		r.regenMana(idleStepSec)
		r.tickHealField(idleStepSec)
	}
	st.DeltaTime = tickDuration
}

func (r *runSim) regenMana(dt float64) {
	st := &r.state
	if st.PlayerMana >= st.PlayerMaxMana {
		r.manaRegenAccum = 0
		return
	}
	r.manaRegenAccum += float64(1+st.PlayerIntelligence/5) * dt
	if whole := int(r.manaRegenAccum); whole > 0 {
		r.manaRegenAccum -= float64(whole)
		st.PlayerMana = min(st.PlayerMana+whole, st.PlayerMaxMana)
	}
}

// heal restores HP and records it.
func (r *runSim) heal(amount int) {
	st := &r.state
	if st.EnemyHealReductionPct > 0 {
		amount = amount * (100 - st.EnemyHealReductionPct) / 100
	}
	got := min(amount, st.PlayerMaxHP-st.PlayerHP)
	if got <= 0 {
		return
	}
	st.PlayerHP += got
	r.stats.healed += got
}

// tickHealField runs a healing field (fractal_canopy) the player stands in:
// once a second it heals an amount that grows as the field does.
func (r *runSim) tickHealField(dt float64) {
	if r.healLeft <= 0 {
		return
	}
	r.healLeft -= dt
	r.healAge += dt
	r.healTick += dt
	if r.healTick < 1 {
		return
	}
	r.healTick = 0
	frac := 1.0
	if r.healEff.HealGrowSec > 0 {
		frac = min(r.healAge/r.healEff.HealGrowSec, 1)
	}
	r.heal(int(float64(r.healEff.HealPerSecMin) + float64(r.healEff.HealPerSecMax-r.healEff.HealPerSecMin)*frac))
}

func (r *runSim) dist(e *simEnemy) float64 { return math.Hypot(e.x-r.px, e.y-r.py) }

// pickTarget turns the player to the nearest living enemy.
func (r *runSim) pickTarget() bool {
	best, bestD := -1, math.MaxFloat64
	for i := range r.enemies {
		if e := &r.enemies[i]; e.alive() {
			if d := r.dist(e); d < bestD {
				best, bestD = i, d
			}
		}
	}
	r.target = best
	st := &r.state
	if best < 0 {
		st.HasTarget = false
		return false
	}
	e := &r.enemies[best]
	st.HasTarget = true
	st.IsAutoAttacking = true
	st.TargetIsDead = false
	st.TargetHP, st.TargetMaxHP = e.hp, e.maxHP
	st.TargetName = e.role
	st.TargetRooted = e.rootTimer > 0
	st.RootTimer = e.rootTimer
	// A mark and lingering effects belong to the enemy they were put on.
	ClearMark(st)
	clearDoTs(st)
	r.enemyRegenAccum = 0
	return true
}

// fight plays one room to the end. It returns false if the player died or
// could not finish the room.
func (r *runSim) fight() bool {
	st := &r.state
	limit := int(roomTimeoutSec / tickDuration)
	for tick := 0; ; tick++ {
		if tick >= limit {
			r.stalled = true
			r.logf("STALLED: the room was not cleared in %ds", roomTimeoutSec)
			return false
		}
		if (r.target < 0 || !r.enemies[r.target].alive()) && !r.pickTarget() {
			return true // room cleared
		}
		tgt := &r.enemies[r.target]

		// The player closes to attack reach.
		d := r.dist(tgt)
		if d > st.PlayerAttackRange*0.95 && d > 0 {
			step := min(playerWalkSpeed*tickDuration, d-st.PlayerAttackRange*0.9)
			r.px += (tgt.x - r.px) / d * step
			r.py += (tgt.y - r.py) / d * step
			d = r.dist(tgt)
		}
		st.PlayerX, st.PlayerY = r.px, r.py
		st.TargetX, st.TargetY = tgt.x, tgt.y
		st.TargetDist = d
		st.TargetInRange = d <= st.PlayerAttackRange
		st.TargetHP = tgt.hp

		r.playerTick(tgt)
		if st.PlayerHP > 0 {
			r.enemiesAct()
		}
		r.regenMana(tickDuration)
		r.tickHealField(tickDuration)

		if st.PlayerHP < r.minHP {
			r.minHP = st.PlayerHP
			r.stats.minHPPct = math.Max(0, float64(st.PlayerHP)/float64(st.PlayerMaxHP))
		}
		if st.PlayerHP <= 0 {
			r.logf("PLAYER DIED on floor %d after %d kills", r.floor, r.stats.kills)
			return false
		}
	}
}

// playerTick presses the rotation, runs the engine for one tick and carries
// its events out on the room.
func (r *runSim) playerTick(tgt *simEnemy) {
	st := &r.state

	var actions []Action
	slot := -1
	r.pressWait--
	if n := len(r.s.SkillRotation); n > 0 && r.pressWait <= 0 {
		// Press the next skill in the rotation that would do something.
		for range n {
			entry := r.s.SkillRotation[r.rotIdx%n]
			r.rotIdx++
			cand := parseSlotIdx(entry)
			if entry == "auto" || cand < 0 || cand >= maxArtifactSlots || st.EquippedArtifacts[cand] == "" {
				continue
			}
			if r.blockReason(cand) == "" {
				slot = cand
				break
			}
		}
		if r.s.PrimerFirst {
			slot = r.synergySlot(slot)
		}
	}
	if slot >= 0 {
		actions = []Action{{Type: ActionActivateSkill, SlotIdx: slot}}
		r.pressWait = pressIntervalTicks
	}
	r.noteBlocked()

	newState, events := r.engine.Tick(*st, actions)
	*st = newState
	r.time += tickDuration

	fired, failReason, projectile := false, "", false
	targetHP := tgt.hp
	flight := int(st.TargetDist / projectileSpeed / tickDuration)
	for _, ev := range events {
		switch ev.Type {
		case EventDamageDealt:
			eff := min(ev.Value, max(targetHP, 0))
			targetHP -= ev.Value
			r.stats.rawDmg += ev.Value
			r.stats.effDmg += eff
			tag := ev.Tag
			if tag == "" {
				tag = AutoAttack
			}
			r.totals.dmgByTag[strings.TrimSuffix(tag, BurnSuffix)] += int64(eff)
			if r.trace != nil {
				r.logf("%-22s hits %s for %d (%d/%d)", tag, tgt.role, ev.Value, max(targetHP, 0), tgt.maxHP)
			}
			if ev.Tag != "" {
				r.splashFrom(tgt, ev.Tag, ev.Value)
			}
		case EventTargetDied:
			r.killed(false)
		case EventStreakChange:
			r.stats.maxStreak = max(r.stats.maxStreak, ev.Value)
		case EventDamageTaken:
			if ev.Value < 0 {
				r.stats.healed += -ev.Value
			}
		case EventDetonation:
			r.logf("%s by %s (%d)", ev.Tag, ev.Source, ev.Value)
			if ev.Radius > 0 && ev.Value > 0 {
				r.areaHit(tgt, ev.Radius, len(r.enemies), ev.Tag, ev.Value)
			}
		case EventSkillFired:
			fired = true
			r.logf("CAST %s", ev.Tag)
			eff := ArtifactEffects[ev.Tag]
			projectile = eff.IsProjectile
			if eff.IsBlinkStrike {
				// The blink puts the player beside the target.
				if d := r.dist(tgt); d > 1 {
					r.px = tgt.x - (tgt.x-r.px)/d
					r.py = tgt.y - (tgt.y-r.py)/d
				}
			}
			if eff.HealFieldSec > 0 {
				r.healEff, r.healLeft, r.healAge, r.healTick = eff, eff.HealFieldSec, 0, 0
			}
		case EventSkillFailed:
			failReason = ev.Reason
		}
	}

	if slot >= 0 && fired {
		r.totals.casts[slot]++
	}
	_ = failReason

	// Nothing to cast: click the basic attack instead.
	r.primaryCD -= tickDuration
	primaryKill := false
	if slot < 0 && r.pressWait <= 0 && !st.TargetIsDead {
		tgt.hp = st.TargetHP
		primaryKill = r.clickPrimary(tgt)
	}

	// Carry the engine's view of the target back to the enemy.
	if primaryKill {
		st.HasTarget = false
		r.target = -1
	} else if st.TargetIsDead {
		tgt.hp = 0
		if projectile {
			tgt.doomTicks = flight
		}
		st.TargetIsDead = false
		st.HasTarget = false
		r.target = -1
	} else {
		tgt.hp = st.TargetHP
		tgt.rootTimer = 0
		if st.TargetRooted {
			tgt.rootTimer = st.RootTimer
		}
	}
}

// clickPrimary is one left click: the class's own attack, outside the engine
// as in the game. It reports whether the target died.
func (r *runSim) clickPrimary(tgt *simEnemy) bool {
	st := &r.state
	eff := r.primary
	reach := eff.CastRange
	if reach == 0 {
		reach = st.PlayerAttackRange
	}
	if r.primaryCD > 0 || st.TargetDist > reach || st.PlayerMana < eff.ManaCost {
		return false
	}
	st.PlayerMana -= eff.ManaCost
	r.primaryCD = eff.Cooldown
	r.pressWait = pressIntervalTicks
	dmg := PrimaryDamage(eff, st.PlayerDamage, st.PlayerStrength, st.PlayerIntelligence)
	// As in the game: the wearer's passive damage bonuses apply to the click
	// attack, and a melee swing sets ember_mantle's burn.
	dmg = int(float64(dmg) * passiveDmgBonusMult(st))
	if dmg <= 0 {
		return false
	}
	if !eff.IsProjectile && tgt.hp > dmg {
		var ev []Event
		applyPassiveBurn(st, &ev)
	}
	if eff.AOERadius > 0 {
		r.areaHit(tgt, eff.AOERadius, len(r.enemies), r.primaryID, dmg)
	}
	dealt := min(dmg, tgt.hp)
	tgt.hp -= dmg
	st.TargetHP = tgt.hp
	r.stats.rawDmg += dmg
	r.stats.effDmg += dealt
	r.totals.dmgByTag[r.primaryID] += int64(dealt)
	if tgt.hp > 0 {
		return false
	}
	tgt.hp = 0
	if eff.IsProjectile {
		tgt.doomTicks = int(st.TargetDist / projectileSpeed / tickDuration)
	}
	clearDoTs(st)
	ClearMark(st)
	r.killed(true)
	return true
}

// blockReason says why pressing a slot now would do nothing ("" = it would
// fire): cooldown, mana, or the engine's own cast check.
func (r *runSim) blockReason(slot int) string {
	st := &r.state
	id := st.EquippedArtifacts[slot]
	eff, ok := ArtifactEffects[id]
	if !ok || (eff.IsPassive && eff.Cooldown == 0) {
		return "passive"
	}
	if st.ArtifactCooldowns[slot] > 0 {
		return "cooldown"
	}
	if manaShort(st, eff) {
		return BlockNoMana
	}
	if st.EnemyBlockBlink && eff.IsBlinkStrike {
		return BlockEnemy
	}
	if st.EnemySilenceRadius > 0 && st.TargetDist <= st.EnemySilenceRadius {
		return BlockEnemy
	}
	_, fail := checkCast(st, id, eff)
	return fail
}

// noteBlocked counts, for every skill in the rotation, a tick it spent off
// cooldown but uncastable, by reason.
func (r *runSim) noteBlocked() {
	for slot := range maxArtifactSlots {
		if r.inRotation[slot] {
			if reason := r.blockReason(slot); reason != "" && reason != "cooldown" && reason != "passive" {
				r.totals.blocked[slot][blockReasonIdx(reason)]++
			}
		}
	}
}

// killed records a kill: the count, the experience and any level gained.
// bySplash kills also apply what the engine applies for a kill of its target.
func (r *runSim) killed(bySplash bool) {
	st := &r.state
	if bySplash {
		st.KillStreak++
		st.StreakTimer = streakResetTime
		r.stats.maxStreak = max(r.stats.maxStreak, st.KillStreak)
		var passive []Event
		applyKillPassives(st, &passive)
		for _, p := range passive {
			if p.Type == EventDamageTaken && p.Value < 0 {
				r.stats.healed += -p.Value
			}
		}
	}
	r.stats.kills++
	st.PlayerEXP += calcEXPRewardSim(r.floor, st.PlayerLevel)
	for st.PlayerEXP >= st.PlayerEXPToNext {
		st.PlayerEXP -= st.PlayerEXPToNext
		st.PlayerLevel++
		st.PlayerEXPToNext = expToLevelSim(st.PlayerLevel)
		for i := range StatPointsPerLevel {
			switch r.priority[i%len(r.priority)] {
			case "str":
				st.PlayerStrength++
				st.PlayerDamage += 2
			case "vit":
				st.PlayerMaxHP += 5
				r.vit++
			case "int":
				st.PlayerIntelligence++
				st.PlayerMaxMana += manaPerINT
			}
			// Dexterity changes nothing under the artifact combat path.
		}
		r.heal(st.PlayerMaxHP * LevelUpHealPct / 100)
		st.PlayerMana = st.PlayerMaxMana
		r.logf("LEVEL %d (HP %d/%d)", st.PlayerLevel, st.PlayerHP, st.PlayerMaxHP)
	}
	r.stats.level = st.PlayerLevel
}

// splashFrom repeats a skill's hit on the enemies around the target: all of
// them inside an area skill's radius, the nearest few for a chain.
func (r *runSim) splashFrom(tgt *simEnemy, tag string, value int) {
	eff, ok := ArtifactEffects[tag]
	if !ok {
		return // burn ticks and detonations carry their own tags
	}
	switch {
	case eff.AOERadius > 0:
		r.areaHit(tgt, eff.AOERadius, len(r.enemies), tag, value)
	case eff.IsAOEField:
		r.areaHit(tgt, fieldSplashTiles, len(r.enemies), tag, value)
	case eff.IsChain:
		r.areaHit(tgt, chainReachTiles, eff.ChainCount-1, tag, value)
	}
}

// areaHit deals value to up to limit living enemies within radius of the
// target, nearest first, the target itself excluded.
func (r *runSim) areaHit(tgt *simEnemy, radius float64, limit int, tag string, value int) {
	for limit > 0 {
		best, bestD := -1, radius
		for i := range r.enemies {
			e := &r.enemies[i]
			if e == tgt || !e.alive() || e.splashed {
				continue
			}
			if d := math.Hypot(e.x-tgt.x, e.y-tgt.y); d <= bestD {
				best, bestD = i, d
			}
		}
		if best < 0 {
			break
		}
		limit--
		e := &r.enemies[best]
		dealt := min(value, e.hp)
		e.hp -= value
		r.stats.rawDmg += value
		r.stats.effDmg += dealt
		r.totals.dmgByTag[tag] += int64(dealt)
		if e.hp <= 0 {
			r.killed(true)
			r.logf("KILL %s by %s splash", e.role, tag)
		}
		e.splashed = true
	}
	for i := range r.enemies {
		r.enemies[i].splashed = false
	}
}

// enemiesAct moves every enemy and runs its attack: walk into reach, wind up,
// strike, recover.
func (r *runSim) enemiesAct() {
	st := &r.state
	for i := range r.enemies {
		e := &r.enemies[i]
		if !e.alive() {
			if e.doomTicks <= 0 {
				continue
			}
			e.doomTicks-- // the projectile that kills it has not landed yet
		}
		if st.EnemyHPRegenPerSec > 0 && e.alive() {
			e.regenAccum += float64(st.EnemyHPRegenPerSec) * tickDuration
			if whole := int(e.regenAccum); whole > 0 {
				e.regenAccum -= float64(whole)
				e.hp = min(e.hp+whole, e.maxHP)
			}
		}
		if e.rootTimer > 0 {
			if i != r.target {
				e.rootTimer -= tickDuration
			}
			continue // a rooted enemy neither moves nor attacks
		}
		d := r.dist(e)
		switch e.phase {
		case phaseIdle:
			if d > e.atk.StartRange {
				speed := e.speed
				if e.sprint > 0 && d > ChargeMinTiles {
					speed = e.sprint
				}
				step := min(speed*tickDuration, d-e.atk.StartRange*0.9)
				e.x -= (e.x - r.px) / d * step
				e.y -= (e.y - r.py) / d * step
				continue
			}
			e.phase, e.ticks = phaseWindup, 0
		case phaseWindup:
			e.ticks++
			if e.ticks < e.atk.WindupTicks {
				continue
			}
			e.phase, e.ticks = phaseRecover, 0
			if e.atk.Ranged || d <= e.atk.HitRange+0.25 {
				r.enemyStrikes(e)
				if st.PlayerHP <= 0 {
					return
				}
			}
		case phaseRecover:
			e.ticks++
			if e.ticks >= e.atk.RecoverTicks {
				e.phase, e.ticks = phaseIdle, 0
			}
		}
	}
}

// enemyStrikes lands one enemy attack on the player, through the same
// protections the game applies: shadow, damage reduction and the damage cap.
func (r *runSim) enemyStrikes(e *simEnemy) {
	st := &r.state
	if st.InShadow {
		return
	}
	if r.dodge > 0 && r.rng.Float64() < r.dodge {
		return
	}
	spread := 1 + (r.rng.Float64()*2-1)*enemyDmgVariance
	dmg := int(math.Round(float64(e.dmg) * spread))
	if dmg <= 0 {
		return
	}
	raw := dmg
	// The order entities.Player.TakeDamage applies them in: the damage cap,
	// damage reduction, then armor from Vitality (0.5% a point, at most 40%).
	thorns := 0
	scanArtifacts(st, func(_ string, eff ArtifactEffect) bool {
		if eff.DamageCapPct > 0 {
			dmg = min(dmg, max(st.PlayerMaxHP*eff.DamageCapPct/100, 1))
		}
		thorns = max(thorns, eff.ThornsPct)
		return true
	})
	if st.DamageReductionPct > 0 {
		dmg = max(int(float64(dmg)*(1.0-float64(st.DamageReductionPct)/100.0)), 1)
	}
	if armor := min(float64(r.vit)*0.005, 0.40); armor > 0 {
		dmg = max(int(float64(dmg)*(1-armor)), 1)
	}
	if thorns > 0 && !e.atk.Ranged && e.hp > 1 {
		back := min(raw*thorns/100, e.hp-1)
		e.hp -= back
		r.stats.rawDmg += back
		r.stats.effDmg += back
		r.totals.dmgByTag["thorns"] += int64(back)
	}
	if st.EnemyDamageCapBypass && st.PlayerHP*2 < st.PlayerMaxHP {
		dmg = raw
	}
	st.PlayerHP -= dmg
	r.stats.dmgTaken += dmg
	if r.trace != nil {
		r.logf("%s hits for %d (player %d/%d)", e.role, dmg, max(st.PlayerHP, 0), st.PlayerMaxHP)
	}
	if st.EnemyInstakillPct > 0 && st.PlayerHP > 0 && st.PlayerHP <= st.PlayerMaxHP*st.EnemyInstakillPct/100 {
		st.PlayerHP = 0
	}
	if st.KillStreak > 0 {
		st.KillStreak = 0
		st.StreakTimer = 0
	}
}

// simulateRun is Simulate for run-mode scenarios.
func simulateRun(scenario Scenario, opts SimOptions) SimResult {
	iterations := max(scenario.Iterations, 1)
	totals := &simTotals{dmgByTag: make(map[string]int64)}
	runs := make([]iterStats, iterations)
	goal := runGoal(scenario)
	reached := make([]int, goal)
	endHP := 0.0
	stalled := 0

	for i := range iterations {
		seed := iterSeed(scenario.Name, opts.Seed, i)
		engine := opts.Engine
		if engine == nil {
			engine = NewDefaultCombatEngine(seed)
		}
		run := newRunSim(scenario, engine, rand.New(rand.NewPCG(seed, seed^0xcafebabe)), totals, opts, i == opts.TraceIteration)
		run.play()
		run.stats.timeAlive = run.time
		runs[i] = run.stats
		for f := range run.floorsCleared {
			reached[f]++
		}
		if !run.stats.died {
			endHP += float64(run.state.PlayerHP) / float64(run.state.PlayerMaxHP)
		}
		if run.stalled {
			stalled++
		}
	}

	res := aggregate(scenario, opts.Seed, 0, runs, totals)
	res.Mode = ModeRun
	res.Floor = goal
	n := float64(iterations)
	res.FloorClearRate = make([]float64, goal)
	for f, c := range reached {
		res.FloorClearRate[f] = float64(c) / n
		res.AvgFloorsCleared += float64(c) / n
	}
	if cleared := reached[goal-1]; cleared > 0 {
		res.EndHPPctAvg = endHP / float64(cleared)
	}
	res.StalledRate = float64(stalled) / n
	return res
}
