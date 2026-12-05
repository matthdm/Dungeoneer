---
plan-id: AI1-enemy-senses-telegraphs
status: active
owner: unassigned
branch: main          # per standing instruction: work on main, no worktrees; only Matthew commits
depends-on: []
last-touched: 2026-10-08
---

# Plan: Enemy senses and telegraphed attacks

## Goal

Fights become readable and learnable. An enemy notices the player only when it can see or hear them, shows that it has noticed before it acts, loses the player when they break line of sight, and eventually gives up and goes back to its post. Every enemy attack has a visible wind-up, so a hit the player takes is one they could have seen coming and avoided. "Done" means the six regular enemy behaviours run on one shared awareness state machine and one shared attack state machine, both covered by unit tests, with on-screen cues for "noticing", "engaged" and "about to strike".

This is the first of four planned enemy-AI plans. The other three are not drafted and are not in the queue yet:

- **AI2 — role tactics:** flanking, attack turns, ranged enemies seeking sightlines, swarm surround.
- **AI3 — character:** a temperament profile and one signature move per named monster.
- **AI4 — Living Dungeon hooks:** `DungeonMood` adjusts temperament, not only which encounter templates spawn.

AI1 comes first because the other three need its two state machines to hang behaviour on.

## Background (read before starting)

Read on 2026-10-08. Line numbers are from that date.

**Every enemy has the same brain.** All six behaviours (`src/entities/*.monster.go`) are "do an idle routine until the player is within `TriggerRadius` tiles, then call `BasicChaseLogic` forever". Ranged and caster add "step away if too close, fire on a timer".

**Waking is a distance check and nothing else.** No line of sight, so enemies wake through walls. `Triggered` is never cleared, so nothing ever loses the player.

**Melee damage has no wind-up.** `Monster.CombatCheck` (`monster.go:275`) calls `player.TakeDamage` the tick its timer fills while the player is within `coords.MeleeRange`.

**Ranged enemies fire without checking line of sight** (`ranged.monster.go:55`, `caster.monster.go:64`).

**Three things in the current code look like bugs. Phase 0 pins each down with a test before anything changes:**

1. `BasicChaseLogic` runs `m.AttackTick++` every call (`monster.go:178`) and `CombatCheck` runs it again (`monster.go:281`). A stationary, adjacent chaser should therefore swing every `AttackRate/2` ticks, not every `AttackRate`. The timer is also never reset out of range, so the first hit on contact is instant.
2. `SwarmBehavior.Update` increments `AttackTick` itself and calls `CombatCheck` a second time (`swarm.monster.go:29`, `:66`), on top of the call in `Monster.Update`.
3. `Monster.Update` calls `UpdateMovement`, and `BasicChaseLogic` then advances the same interpolation again (`monster.go:182-199`). Behaviours that return early on `m.Moving` avoid it; `AmbushBehavior` and the taunt path do not, so those monsters should move at twice their `MovementDuration`.

**What must not be disturbed:**

- Bosses (`boss.go`, `varn_boss.go`) and echoes (`echo.go`) share `Monster.Update`, `CombatCheck` and `BasicChaseLogic`. Their damage rate depends on the double-count above. They keep the legacy path, byte for byte.
- `src/game/new_adapter.go:365-372` snapshots player HP after monsters update and restores it if the player was in shadow. A telegraphed strike still calls `player.TakeDamage` from inside `Monster.Update`, so that mechanism keeps working with no change to the adapter.
- The benchmarker has its own enemy model (`src/combat/sim.go:107`: one attack per 2.0 s, damage `10 + 3×floor`). It does not read `entities`. Nothing in this plan changes `go run ./cmd/benchmarker --check`.

## Design

Two new files in `src/entities`, both pure logic with no Ebiten calls.

### Awareness (`src/entities/perception.go`)

```go
type AlertState uint8

const (
	AlertIdle      AlertState = iota // idle routine: dormant, patrol, wander
	AlertNoticing                    // sensed the player; reaction delay running
	AlertEngaged                     // fighting; knows where the player is or was
	AlertSearching                   // lost the player; going to the last known tile
	AlertReturning                   // gave up; walking home
)

type Senses struct {
	SightRange    float64 // tiles; needs line of sight
	HearRange     float64 // tiles; ignores walls
	ReactionTicks int     // Noticing -> Engaged
	LoseTicks     int     // Engaged with no contact -> Searching
	SearchTicks   int     // wait at the last known tile -> Returning
}

type Awareness struct {
	State                  AlertState
	StateTicks             int // ticks since the last state change (drives the "!" cue)
	Senses                 Senses
	LastKnownX, LastKnownY int
	HomeX, HomeY           int
	// unexported: timers, cached sense result, provoked flag, stagger offset
}

// LineClear reports whether no unwalkable tile lies strictly between the two
// tiles. It allocates nothing.
func LineClear(level *levels.Level, x1, y1, x2, y2 int) bool

func SensesForRole(role string) Senses
func (m *Monster) updateAwareness(p *Player, level *levels.Level)
```

Rules:

| From | Event | To |
|---|---|---|
| Idle | senses the player | Noticing; `LastKnown` = player tile |
| Noticing | contact kept for `ReactionTicks` | Engaged |
| Noticing | contact lost | Searching |
| Engaged | no contact for `LoseTicks` | Searching (`LastKnown` stays at the last tile seen) |
| Searching | senses the player | Engaged, no reaction delay |
| Searching | reached `LastKnown` and waited `SearchTicks` | Returning |
| Returning | senses the player | Noticing |
| Returning | reached `Home` | Idle |
| any | took damage, or was taunted | Engaged; `LastKnown` = player tile |

- **Senses:** the player is sensed when within `HearRange`, or within `SightRange` with `LineClear`. Distances are between `Pos().BodyCenter()` points (coordinate invariant). `LineClear` takes the two tiles those points fall in.
- **`LineClear`** walks the grid with integer Bresenham. Endpoints are not tested. A diagonal step is blocked when both tiles it squeezes between are unwalkable, so nothing sees through a wall corner. Closed doors are unwalkable and therefore block sight.
- **Cost:** the sense check runs every 6th tick per monster, offset per monster so they do not all run on the same tick; the result is cached between checks. `fov.TraceLineToTiles` returns a slice and is not used here (no per-frame allocation in a hot path).
- **Zero value is safe:** on first update a monster with `SightRange == 0` gets `SensesForRole(m.Role)` and `Home` = its current tile, the same way `HitRadius` is defaulted today. No spawner has to change.
- **Damage hook:** `Monster.TakeDamage` sets a `provoked` flag; `updateAwareness` consumes it on the next tick, where the player is available.

Starting values (60 ticks = 1 s). They are tuned in Phase 5; treat them as a first guess.

| Role | Sight | Hear | Reaction | Lose | Search |
|---|---|---|---|---|---|
| melee | 7 | 2.5 | 24 | 90 | 180 |
| ranged | 9 | 2.5 | 24 | 90 | 180 |
| caster | 9 | 2.5 | 30 | 90 | 180 |
| elite | 8 | 2.5 | 36 | 120 | 240 |
| swarm | 6 | 2.5 | 12 | 60 | 120 |
| ambush | 3 | 2.0 | 6 | 90 | 180 |
| (empty or unknown) | as melee | | | | |

### Attacks (`src/entities/attack.go`)

```go
type AttackKind uint8

const (
	AttackMelee AttackKind = iota
	AttackProjectile
	AttackSpell
)

type AttackDef struct {
	Kind         AttackKind
	WindupTicks  int
	RecoverTicks int
	StartRange   float64 // begin the wind-up when the player is this close
	HitRange     float64 // melee: the strike lands if the player is still this close
	LockAim      bool    // spell: aim at where the player stood when the wind-up began
	SpellName    string
}

type AttackPhase uint8

const (
	AttackReady AttackPhase = iota
	AttackWindup
	AttackRecover
)

type AttackState struct {
	Phase      AttackPhase
	Ticks      int
	AimX, AimY float64 // world point, set when the wind-up begins
}

func AttackDefForRole(role string, attackRate int) AttackDef
func (m *Monster) BeginAttack(p *Player, level *levels.Level) bool // ranged and caster behaviours call this
func (m *Monster) Committed() bool                                 // true during wind-up and recovery
func (m *Monster) WindupProgress() float64                         // 0..1, for drawing
func (m *Monster) updateAttack(p *Player, level *levels.Level)
```

Rules:

- A wind-up begins only when the monster is `AlertEngaged`, `AttackReady`, alive and not mid-step. Melee begins by itself when the player is within `StartRange`. Projectile and spell begin when the behaviour calls `BeginAttack`, which also requires `LineClear`.
- While `Committed()` the monster does not move: `Monster.Update` skips `Behavior.Update`, exactly as it does for `IsRooted`.
- When the wind-up ends:
  - **Melee:** if the player's body centre is within `HitRange` of the monster's, deal `Damage × Effects.DamageModifier()` and apply `OnHitEffect`. Otherwise it is a miss. Either way go to recovery.
  - **Projectile:** append one `MonsterProjectile` aimed at the player's body centre at that moment.
  - **Spell:** append one `PendingSpellCast` aimed at `AimX/AimY` (locked when the wind-up began, so the ground marker is honest).
- A monster that dies during a wind-up does not strike.
- Full cycle = `WindupTicks + RecoverTicks` = the monster's `AttackRate`. This fixes the double-count; see Open questions for the balance consequence.

Starting values:

| Role | Kind | Windup | Recover | StartRange | HitRange |
|---|---|---|---|---|---|
| melee | melee | 30 | `AttackRate − 30`, min 12 | 1.5 | 1.5 |
| elite | melee | 45 | `AttackRate − 45`, min 15 | 1.5 | 2.0 |
| swarm | melee | 15 | `AttackRate − 15`, min 10 | 1.5 | 1.5 |
| ambush | melee | 20 | `AttackRate − 20`, min 12 | 1.5 | 1.5 |
| ranged | projectile | 20 | 40 | behaviour's `AttackRange` | — |
| caster | spell, `LockAim` | 40 | 50 | behaviour's `AttackRange` | — |

The player walks 3 tiles per second, so a 30-tick wind-up from one tile away leaves about a third of a second to react before stepping clear. Swarm is deliberately fast and weak: hard to dodge one at a time, which is the point of a pack.

### Who uses what

```go
// telegraphs reports whether this monster runs the new awareness and attack
// state machines. Bosses keep their scripted kits and echoes replay a recording.
func (m *Monster) telegraphs() bool // !m.IsEcho && m.Role != "boss" && behaviour is not *BossBehavior
```

`Monster.Update` becomes:

```
interpolate movement; tick caster; tick effects
if telegraphs():
    updateAwareness
    if taunted: force Engaged, chase the player
    else if not rooted and not Committed(): Behavior.Update
    updateAttack
else:
    (today's code, unchanged: taunt/behaviour, then CombatCheck)
```

### Behaviours

Each of the six behaviours keeps its struct and its idle routine. The `Triggered` and `TriggerRadius` fields go away; the behaviour switches on `m.Awareness.State` instead:

| State | What the behaviour does |
|---|---|
| Idle | its own idle routine (dormant, patrol route, wander, drift near siblings) |
| Noticing | stand still, face the player |
| Engaged | its combat routine, moving toward `LastKnown`, not the player's true position |
| Searching | walk to `LastKnown`, then stand and flip facing every 30 ticks |
| Returning | walk to `Home` |

Noticing, Searching and Returning are identical for all six, so they live in one shared helper in `perception.go`. A new `chaseTile(tx, ty, level)` on `Monster` does the pathing: it is `BasicChaseLogic` without the extra interpolation and without `AttackTick++`. `BasicChaseLogic` itself stays as it is for bosses and echoes.

Swarm keeps its group rule in the new terms: when one sibling becomes Engaged, the others become Engaged with the same `LastKnown`.

`NewXBehavior(radius int)` constructors keep their signatures so callers outside the envelope still compile; the radius argument is ignored and documented as such.

### What the player sees (`src/game/telegraph.game.go`)

Drawn in world space with the existing helpers (`drawWorldCircle`, `groundToScreen`, `bodyToScreen`); no constant offsets.

| Cue | When | Drawing |
|---|---|---|
| "?" above the head | Noticing | fades in over the reaction delay |
| "!" above the head | first 30 ticks of Engaged | pops, then fades |
| Ground ring around the monster, radius `HitRange` | melee wind-up | amber to red, stroke thickens with `WindupProgress()` |
| Line from monster to player | projectile wind-up | alpha rises with progress |
| Ground ring at `AimX/AimY` | spell wind-up | amber to red |
| Sprite tints toward red | any wind-up | in `collectMonsterRenderables`, scaled by progress |
| Grey "?" above the head | Searching | steady |

Monsters outside the player's field of view draw no cues (use the same visibility test their sprites use).

## Scope

**In scope:**
- Awareness state machine with sight, hearing, reaction delay, search and return.
- Telegraphed melee, projectile and spell attacks for the six regular roles.
- The six behaviours moved onto both.
- On-screen cues for noticing, engaged and wind-up.
- Unit tests for all pure logic; a playtest tuning pass.

**Out of scope (do not change in this plan):**
- Bosses and echoes. `BossAttack.WindupTime` exists and is unused; boss telegraphs are their own plan.
- Flanking, attack turns, group spacing, calling for help beyond the existing swarm rule (AI2).
- New attacks, temperaments, signature moves (AI3).
- Facing or vision cones, stealth items, noise from the player's own actions.
- Interrupting or staggering a wind-up by hitting the monster.
- Encounter templates, spawn budgets, enemy stats.
- The benchmarker's enemy model.

## File envelope

**Touched (modify freely within this plan):**
- New: `src/entities/perception.go`, `src/entities/perception_test.go`
- New: `src/entities/attack.go`, `src/entities/attack_test.go`
- New: `src/entities/behavior_awareness_test.go`, `src/entities/legacy_baseline_test.go`
- `src/entities/monster.go`
- `src/entities/ambush.monster.go`, `caster.monster.go`, `ranged.monster.go`, `roaming.monster.go`, `swarm.monster.go`, `patrol.monster.go`
- `src/entities/taunt_test.go` (only if a helper it uses moves)
- New: `src/game/telegraph.game.go`
- `src/game/draw.game.go` — two calls inside `drawPlaying` only (ground cues before the actors, head marks after)
- `src/game/render_collect.game.go` — the wind-up tint in `collectMonsterRenderables` only (added 2026-10-08: the plan first said `Monster.Draw`, but monsters are drawn here and `Monster.Draw` has no caller in the play screen)
- `src/game/enemy_intro.go` — the "has started chasing" test only
- `src/game/biome.go` — the `Behavior` value of the four `*_caster` entries only (added 2026-10-08 with Matthew's approval)
- `CLAUDE.md`, `design-docs/roadmap.md`, `plans/_QUEUE.md`

**Forbidden (do not modify in this plan, even if it would be convenient):**
- `src/entities/boss.go`, `varn_boss.go`, `echo.go`, `player.go`
- `src/game/new_adapter.go`, `src/game/encounters.go`, `src/game/hub.go`, and the rest of `src/game/biome.go`
- `src/combat/`, `src/cmd/`
- `src/coords/`, `src/collision/` — owned by `OFFSET_UNIFICATION_PLAN.md`
- `src/pathing/`, `src/fov/`, `src/levels/`

## Acceptance criteria

- [x] An enemy on the far side of a wall, outside hearing range, does not react to the player. (test)
- [ ] An enemy that sees the player waits its reaction delay before engaging, and shows "?" then "!". (test for the delay; manual for the cue)
- [x] Breaking line of sight for long enough sends the enemy to the last tile it saw the player on, then home, where it resumes its idle routine. (test)
- [x] No regular enemy damages the player without a completed wind-up, and stepping out of `HitRange` during a melee wind-up avoids the hit. (test)
- [x] A stationary adjacent enemy lands exactly one hit per `AttackRate` ticks. (test)
- [x] Ranged and caster enemies never begin an attack without line of sight. (test)
- [x] Bosses and echoes deal damage on exactly the same ticks as before this plan. (the Phase 0 baseline tests pass unmodified at the end)
- [x] `LineClear` and the per-tick awareness update allocate nothing. (`testing.AllocsPerRun`)
- [ ] Phase 5 tuning table is filled in, with each row either adjusted or accepted.
- [x] `cd src && go build ./...` passes
- [x] `cd src && GOOS=js GOARCH=wasm go build -o NUL .` passes
- [x] `cd src && go test ./...` passes
- [x] `cd src && go run ./cmd/benchmarker --check` reports no change

## Phases

Test first in every phase: write the listed tests, watch them fail, then implement. Each phase ends with a green build and test run. No phase ends with a commit by an agent: stop, report, Matthew commits.

Test fixtures: a small `levels.NewEmptyLevel` with every tile walkable plus hand-placed walls, a `Player` placed by setting its tile and interpolated position, and monsters built as struct literals. `taunt_test.go` shows the pattern.

### Phase 0: Baseline

- [x] 0.1 Run `go build ./...`, the wasm build, `go test ./...` and `go run ./cmd/benchmarker --check`. Record the results in the Progress log.
- [x] 0.2 `legacy_baseline_test.go` — characterisation tests of today's behaviour. These record what the code does now, right or wrong, and are not changed later:
  - `TestLegacy_RoamingAdjacentHitInterval` — a triggered roaming monster standing next to a stationary player for 600 ticks: record the ticks on which the player's HP drops.
  - `TestLegacy_SwarmAdjacentHitInterval` — the same for a swarm monster.
  - `TestLegacy_AmbushStepDuration` — a triggered ambush monster with `MovementDuration` 30: record how many ticks one tile takes.
  - `TestLegacy_BossMeleeHitTicks` and `TestLegacy_EchoHitTicks` — the same hit-tick recording for a boss and for each echo type. **These two must still pass, unmodified, when the plan is complete.**
- [x] 0.3 Write the measured numbers into the Progress log and say whether each of the three suspected bugs in Background is confirmed. If one is not, correct Background before going on.

### Phase 1: Perception

`perception_test.go`:

- [x] 1.1 `TestLineClear_OpenGround` — true across empty floor, in all eight directions.
- [x] 1.2 `TestLineClear_WallBetween` — false with one unwalkable tile on the line.
- [x] 1.3 `TestLineClear_EndpointsIgnored` — true when only the start or end tile is unwalkable (a closed door sees out; a monster in a doorway is seen).
- [x] 1.4 `TestLineClear_SameAndAdjacentTile` — true.
- [x] 1.5 `TestLineClear_NoPeekThroughCorner` — a diagonal step between two unwalkable tiles is false; with only one of them unwalkable it is true.
- [x] 1.6 `TestLineClear_OutOfBounds` — a line leaving the map is false, no panic.
- [x] 1.7 `TestLineClear_ZeroAllocs`.
- [x] 1.8 `TestAwareness_DefaultsFromRole` — a zero-value monster gets `SensesForRole(Role)` and `Home` = its tile on first update; an unknown role gets the melee values.
- [x] 1.9 `TestAwareness_OutOfSightRangeStaysIdle`.
- [x] 1.10 `TestAwareness_WallBlocksSight` — the player 4 tiles away behind a wall: Idle. (Today this wakes the monster.)
- [x] 1.11 `TestAwareness_HearsThroughWall` — the player inside `HearRange` behind a wall: Noticing.
- [x] 1.12 `TestAwareness_ReactionDelay` — Noticing lasts `ReactionTicks` of kept contact, then Engaged; not one tick earlier.
- [x] 1.13 `TestAwareness_NoticingLosesContact` — the player steps behind a wall during the delay: Searching, `LastKnown` = the tile they were seen on.
- [x] 1.14 `TestAwareness_EngagedLosesContact` — Searching after `LoseTicks`, not before; `LastKnown` frozen.
- [x] 1.15 `TestAwareness_SearchingResightsImmediately` — Engaged on the next sense check, no delay.
- [x] 1.16 `TestAwareness_SearchThenReturnThenIdle` — drive `State` by hand through arrival at `LastKnown`, `SearchTicks`, arrival at `Home`.
- [x] 1.17 `TestAwareness_DamageProvokes` — `TakeDamage` on an Idle monster with the player out of sight: Engaged next tick, `LastKnown` = player tile.
- [x] 1.18 `TestAwareness_TauntEngages`.
- [x] 1.19 `TestAwareness_DeadMonsterDoesNothing`.
- [x] 1.20 `TestAwareness_SenseCheckIsStaggered` — two monsters with different offsets do not run the sense check on the same tick; each runs it once per 6 ticks.
- [x] 1.21 `TestAwareness_UpdateZeroAllocs`.
- [x] 1.22 Implement `perception.go`. Add the `Awareness` field to `Monster`, set `provoked` in `TakeDamage`, add `telegraphs()`, and call `updateAwareness` from `Monster.Update` for telegraphing monsters. Nothing reads the state yet, so the game plays exactly as before.

### Phase 2: Behaviours on awareness

`behavior_awareness_test.go`:

- [x] 2.1 `TestChaseTile_OneStepPerMovementDuration` — a monster walking a straight corridor covers one tile per `MovementDuration` ticks (the ambush double-speed is gone).
- [x] 2.2 `TestChaseTile_DoesNotTouchAttackTick`.
- [x] 2.3 For each of the six behaviours, `TestX_IdleUntilEngaged` — with the player 3 tiles away behind a wall and outside hearing, the monster runs its idle routine and never paths toward the player.
- [x] 2.4 `TestX_NoticingStandsStill` — no movement during the reaction delay; `LeftFacing` matches the player's side.
- [x] 2.5 `TestX_EngagedMovesTowardLastKnown` — with the player moved after contact was lost, the monster's path ends beside `LastKnown`, not beside the player.
- [x] 2.6 `TestPatrol_ResumesRouteAfterReturning`.
- [x] 2.7 `TestAmbush_DormantAgainAfterReturning` — back at `Home` and Idle, it does not move.
- [x] 2.8 `TestSwarm_SiblingEngagementSpreads` — one sibling Engaged makes the rest Engaged with the same `LastKnown`; a dead sibling spreads nothing.
- [x] 2.9 `TestRanged_FleesOnlyWhenEngaged`.
- [x] 2.10 Implement: `chaseTile`, the shared Noticing/Searching/Returning helper, then each behaviour file. Remove `Triggered` and `TriggerRadius`; grep the repo for remaining readers first and record any outside the envelope under Open questions.
- [x] 2.11 `src/game/enemy_intro.go`: fire the first-encounter line when `m.Awareness.State == entities.AlertEngaged` instead of when `len(m.Path) > 0` (a patrol route or a walk home also has a path now).
- [ ] 2.12 `taunt_test.go` passes (done). Run the game once: enemies still fight. **Not done: no agent has launched the game since these changes.**

### Phase 3: Telegraphed attacks

`attack_test.go`:

- [x] 3.1 `TestAttackDefForRole` — each role's row from the Design table, including the recovery minimum when `AttackRate` is smaller than the wind-up.
- [x] 3.2 `TestMelee_NoDamageBeforeWindupEnds`.
- [x] 3.3 `TestMelee_StrikesOnceAtWindupEnd` — damage equals `Damage × DamageModifier`, exactly once.
- [x] 3.4 `TestMelee_StepOutDodges` — the player beyond `HitRange` when the wind-up ends: no damage, and the monster still enters recovery.
- [x] 3.5 `TestMelee_CycleEqualsAttackRate` — 600 ticks adjacent: hits land every `AttackRate` ticks, first hit after `WindupTicks`.
- [x] 3.6 `TestMelee_NeedsEngaged` — Idle and Noticing monsters next to the player never begin a wind-up.
- [x] 3.7 `TestMelee_NotWhileMoving`.
- [x] 3.8 `TestCommitted_BlocksBehaviour` — the monster's tile does not change during wind-up or recovery, and its behaviour's `Update` is not called (use a counting stub behaviour).
- [x] 3.9 `TestAttack_DeathCancelsStrike`.
- [x] 3.10 `TestMelee_OnHitEffectOnlyOnHit` — applied on a landed strike, not on a miss; the clone is independent of the template.
- [x] 3.11 `TestMelee_RootedStillAttacks` — `IsRooted` blocks movement, not the attack (today's behaviour).
- [x] 3.12 `TestMelee_InvulnerablePlayerTakesNothing` — `player.IsInvulnerable`: the strike resolves, HP is unchanged.
- [x] 3.13 `TestProjectile_OneShotAimedAtRelease` — after the wind-up there is exactly one `PendingProjectile`, aimed at where the player is then.
- [x] 3.14 `TestSpell_AimLockedAtWindupStart` — the `PendingSpellCast` target is where the player stood when the wind-up began.
- [x] 3.15 `TestBeginAttack_RefusedWithoutLineOfSight`, `_RefusedOutOfRange`, `_RefusedWhileCommitted`.
- [x] 3.16 `TestWindupProgress` — 0 when ready, rises to 1 across the wind-up, 0 in recovery.
- [x] 3.17 `TestUpdateAttack_ZeroAllocs` (melee path).
- [x] 3.18 Implement `attack.go`; switch `Monster.Update` to the shape in the Design section; make `RangedBehavior` and `CasterBehavior` call `BeginAttack` and drop their own `ShootCounter` / `CastCounter` timers; remove the extra `AttackTick` and `CombatCheck` lines from `SwarmBehavior`.
- [x] 3.20 `src/game/biome.go`: change `Behavior` on the four `*_caster` entries from `"ranged"` to `"caster"` (approved 2026-10-08). Nothing else in that file.
- [x] 3.19 The two boss/echo baseline tests from 0.2 pass unmodified. Update the three "legacy regular enemy" baseline tests from 0.2 to assert the new cadence, and say so in the Progress log.

### Phase 4: Cues

- [x] 4.1 `src/game/telegraph.game.go`: `drawEnemyCues(target, scale, cx, cy)` drawing the table in the Design section. Reuse `drawWorldCircle`; no image allocation per frame.
- [x] 4.2 One call from `drawPlaying` in `src/game/draw.game.go`, after floor tiles and before actors for ground rings, after actors for "?" and "!".
- [x] 4.3 Sprite tint during wind-up in `collectMonsterRenderables` (`src/game/render_collect.game.go`).
- [ ] 4.4 Manual: with the dev-menu enemy spawns, confirm each cue appears, sits on the monster's feet or head at every zoom level, and is hidden outside the field of view. If a cue is offset, one side is not in world space; do not add a constant.

### Phase 5: Playtest and tuning

Play two full floors. One row per finding; "OK" rows are still recorded.

| Check | Result | Action |
|---|---|---|
| Can a melee wind-up be dodged by walking, without dash? Is it too easy? | | |
| Elite wind-up reads as heavier than regular melee | | |
| Swarm of five: threatening, not unavoidable | | |
| Caster ground ring matches where the fireball lands | | |
| Sneaking past a room by staying out of sight works at least sometimes | | |
| Pulling one enemy to a doorway works | | |
| Enemies notice from off-screen (sight range vs the player's view) | | |
| Search and return feel deliberate, not broken | | |
| Ambush enemy re-hiding after a lost chase is fair | | |
| Overall difficulty against the pre-plan build (see Open questions) | | |
| Frame rate on a 25-enemy floor, desktop and Chrome | | |

- [ ] 5.1 Fill in the table.
- [ ] 5.2 Adjust the two value tables in `perception.go` and `attack.go`; update the tests that assert them.

### Phase 6: Cleanup

- [ ] 6.1 `design-docs/roadmap.md`: add the row and mark it ✅.
- [ ] 6.2 `CLAUDE.md`: status block entry and an "Enemy AI" row in the "Where to look" table pointing at `perception.go` and `attack.go`.
- [ ] 6.3 Move this plan to `plans/COMPLETED/` and update `plans/_QUEUE.md`.

## Review focus

Conditions the tests do not fully cover, most likely first:

1. **A monster stuck in a state.** Searching for a `LastKnown` tile that became unreachable (a door closed behind the player), or Returning to a `Home` that is now blocked. Expected: when no path exists, treat the destination as reached and move to the next state. Add a test if Phase 2 does not already cover it.
2. **Two monsters on one tile.** Monsters still do not avoid each other; a returning patrol and a searching ambusher can overlap. Unchanged from today and left for AI2.
3. **Ranged enemy with the player just round a corner.** It is Engaged, cannot begin an attack without line of sight, and its behaviour must move it rather than stand still. Covered by `TestRanged_MovesWhenNoLine`; watch in play that it does not walk right up to the player before it gets a line.
4. **Mid-run save loaded with monsters mid-wind-up.** Check whether `RunSave` stores monsters at all; if it does not, nothing to do.

## Progress log

Append-only. Newest at the bottom. One row per session, not per commit.

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-10-08 | — | drafted | Plan written from a read of the six behaviour files, `monster.go`, `encounters.go`, `biome.go`, `boss.go` and the benchmarker's enemy model. No code changed. The three suspected bugs in Background come from reading, not from a test or a play session; Phase 0 confirms or corrects them. |

| 2026-10-08 | 0–4 | code complete; nothing seen in-game | Matthew answered the three open questions and said go. **Phase 0 (measured, not kept as tests):** all three suspected bugs confirmed. A roaming or ambush monster with `AttackRate` 45 hit a stationary adjacent player every 23 ticks. Ambush and taunted monsters crossed a tile in 16 ticks at `MovementDuration` 30 (roaming and patrol: 30). A swarm monster never landed a hit in 300 ticks: it re-stepped every time it arrived, often onto the player's own tile, and the attack check needs it standing still. Boss (hit every 15 ticks at rate 30) and Wicked Echo (every 10 at rate 30) are pinned in `legacy_baseline_test.go` and still pass. The three regular-enemy baselines named in 0.2 were recorded here instead of as tests, since they would have been rewritten in Phase 3. **Phase 1:** `perception.go` + 24 tests. Tests and code were written together, so the tests were not watched failing one by one; three hand mutations (sight ignoring walls, no reaction delay, corner peeking) each turned the matching test red. **Phase 2:** six behaviours on the alert states, `stepToward` replaces `BasicChaseLogic` for them, 12 tests (several table-driven over all six behaviours). **Phase 3:** `attack.go` + 22 tests; five failed on first run, two for a real fault (a wind-up begun from a behaviour was one tick shorter than one begun automatically; fixed with the `fresh` flag) and three for a test-setup mistake. The four biome casters now use `CasterBehavior` (3.20). **Phase 4:** cues drawn in `telegraph.game.go`; wind-up tint in `render_collect.game.go`. **Verified:** `go build ./...`, wasm build, `go vet` on `entities` and `game`, `go test ./...` all pass; `benchmarker --check` passed (21 scenarios within 5%). **Not verified:** the game has not been launched. No cue has been seen on screen, and no fight has been played. 2.12, 4.4 and all of Phase 5 are open. |

## What was NOT changed (intentional)

- **`BasicChaseLogic` and `CombatCheck` are untouched.** Bosses and echoes still use both, double-counted timer included; their damage rate depends on it.
- **Swarm enemies now deal damage; before, they dealt none.** Not a tuning choice: `chaseWithGroupBias` stops a monster that is already beside its target. Expect swarm rooms to be noticeably harder than they were. Tune in Phase 5.
- **Ambush and taunted monsters move at their stated speed, half as fast as before.** The double interpolation is gone for telegraphing monsters.
- **`NewXBehavior(radius)` constructors keep the argument and ignore it**, so `encounters.go` and `hub.go` (outside the envelope) compile unchanged.
- **Wind-up length is the same however it began.** `AttackState.fresh` skips the tick a wind-up starts on, so a shot begun by a behaviour and a swing begun automatically both take exactly `WindupTicks` further ticks.
- **Melee needs a clear line as well as range**, so nothing swings diagonally through a wall corner. The plan only required this of ranged attacks.
- **A taunted ranged or caster monster swings with the melee attack definition**, telegraphed like any other, instead of its own. This keeps the old meaning of taunt (close and fight in melee).
- **Monster fireballs fly along a line and hit on contact; they do not land on a spot.** So the caster cue is a fixed aim line plus a small mark at the locked aim point, not a blast ring.
- **Swarm movement while engaged is still the greedy one-step rule**, which can snag on walls. Searching and returning use real pathing. Left for AI2.
- **`gofmt -w` was run on `ranged.monster.go` and `caster.monster.go` only**, because removing struct fields left them misaligned.

## Open questions

All three answered by Matthew on 2026-10-08 ("go with your suggestions"):

- ~~**Enemy melee will hit about half as often as it does today.**~~ Decided: accept it. The full cycle equals `AttackRate`; difficulty is settled in Phase 5 by adjusting damage, not by restoring a hidden double speed.
- ~~**Biome casters do not cast.**~~ Decided: switch the four `*_caster` entries in `src/game/biome.go` to `Behavior: "caster"` once Phase 3 is in (task 3.20). Only those four `Behavior` values are added to the envelope; nothing else in `biome.go`.
- ~~**Queue position.**~~ Decided: stays at #2, ahead of `8A-item-sets`.
