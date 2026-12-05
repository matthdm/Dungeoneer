---
plan-id: OB1-first-arrival
status: queued
owner: unassigned
branch: main            # Matthew's rule: work on main in src/, never a worktree, never commit
depends-on: []
last-touched: 2026-12-05
---

# The First Arrival Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A new save is taught to play inside its first minutes in the hub by the Oracle, earns its four starter artifacts in a room under the fire (the Proving Ground), and later uses that room to practise and measure builds; a player stuck in a wall is rescued.

**Architecture:** Everything is game-layer (`src/game`) plus two small hooks in `src/entities` and data files. The arrival is a step counter in the meta save; the camp ledge, the Oracle and the lesson traces are all derived from that step. The Proving Ground is a second level attached to the hub through the same `levelSide` swap floors use for vaults. Traces are regular monsters with one damage hook that serves the ward, the lesson gate and the damage tally. `src/combat` is not touched.

**Tech Stack:** Go, Ebiten v2.8, `basicfont.Face7x13` for all new text, JSON data through `src/gamedata`, saves through `src/storage`.

**Spec:** `docs/superpowers/specs/2026-12-05-first-arrival-onboarding-design.md` (approved by Matthew 2026-12-05, including its 30 test cases). Read it before any task; this plan does not repeat its reasoning or its text drafts.

## Global Constraints

- **Never commit.** Matthew commits. There are no commit steps in this plan; end each task with the build and tests green and the task's boxes checked.
- Work in `C:\Github\Dungeoneer\src` on main. No worktrees.
- `cd src && go build ./...`, `go test ./...` and `GOOS=js GOARCH=wasm go build .` pass at the end of every task.
- Game data is read through `src/gamedata`, saves through `src/storage`. No `os.ReadFile` / `os.WriteFile`. A new data directory needs the `go:embed` line in `src/embed.go` (new files in `data/` and `dialogues/` are already covered; confirm).
- World space only: compare `Pos().BodyCenter()`, draw points with `groundToScreen` / `bodyToScreen`, never add a constant offset.
- Traces are regular enemies: they never call `BasicChaseLogic` or `CombatCheck`.
- `src/combat` is not modified. If a task seems to need it, stop and write it under Open questions.
- No per-frame allocations in new draw or update code.
- All new on-screen text uses `basicfont.Face7x13` and takes key names from `g.Controls` (`controls.GetKeyName`).
- Player-facing words come from the spec's section 8, verbatim.
- The player is never taken below 1 HP in the hub or on the Proving Ground, and traces give no experience, gold, loot or statistics.
- Run the bot only from an empty directory (it writes `meta.json` where it runs).

## Review Focus

Conditions the spec implies that are most likely to bite a player; each has a test in the task named.

1. **Quitting mid-lesson.** The save holds step N while traces for lesson N+1 were alive. On reload the lesson restarts cleanly with the artifacts already earned, never a dead end. (Task 9)
2. **A projectile in the air when a trace's ward or gate changes, or when the player takes the stair.** Pending hits resolve or drop; no damage lands on the other level and no trace is left "doomed" forever. (Tasks 5, 6)
3. **Rebinding a key while a prompt is showing.** The prompt shows the new key on the next frame. (Task 7)
4. **A player who never finishes the arrival but owns artifacts from an older build of the game** (`RunCount == 0`, starters already in the collection). Lessons award nothing twice and the loadout is not emptied. (Task 2)
5. **The unstuck rescue firing when it should not:** during a dash, blink or grapple that legitimately crosses a closed tile for a few frames. (Task 3)

---

## File structure

| File | Responsibility |
|---|---|
| `src/game/arrival.go` (new) | Pure arrival state on `MetaSave`: steps, awards, skip, migration, "practice open". No `Game`. |
| `src/game/arrival.game.go` (new) | The arrival director: what each step needs in the world, when a step is done, the Oracle's place and lines. |
| `src/game/camp.game.go` | The ledge as a function of the arrival step; the stair tile. |
| `src/game/proving.game.go` (new) | The Proving Ground level, going down and up, traces, stance, the practice stones. |
| `src/game/tally.go`, `tally.game.go` (new) | Damage tally: pure arithmetic, then drawing. |
| `src/game/worldtext.game.go` (new) | Text anchored to a world point: key prompts, the Oracle's short lines, stone labels. |
| `src/game/keytext.go` (new) | `[placeholder]` → key name. Pure. |
| `src/game/moments.go`, `moments.game.go` (new) | First-time moments: data, once-per-save rule, triggers. |
| `src/game/unstuck.go`, `unstuck.game.go` (new) | Finding an open tile (pure), the rescue and its record. |
| `src/ui/marks_page.go` (new) | The Marks page. |
| `src/entities/monster.go`, `attack.go`, `player.go` | Three hooks: `OnDamage`, `OnStrike`, `MinHP`; `IsTrace`, `HoldGround`. |
| `src/data/arrival.json` (new) | Prompts, the Oracle's short lines, first-time lines, Marks entries. |
| `src/dialogues/oracle_arrival.json` (new) | The talk at the Library. |
| `src/data/lore.json` | One new entry, `the_threshold`. |

## File envelope

**Touched:** the files above, plus `src/game/metasave.go`, `hub.go`, `game.go` (update/draw call sites, pause-menu wiring), `vault.game.go` (extract the swap), `encounters.go` and `runstate.go` (extract scaling helpers, no behaviour change), `progression.game.go` (trace early return), `npc.game.go` (one dialogue action), `synergy.game.go` (one call), `autoplay.go`, `ui/pause_menu.menu.go`, and `_test.go` files beside each.

**Forbidden:** `src/combat/`, `src/coords/`, `src/levels/` generation, `src/spells/`, `design-docs/lore/`, existing dialogue trees, `src/ui/toast.go` and the existing prompt code (`ShowHint`).

---

## Phase 1: Check and rescue

### Task 1: Prove a trace can be fought in the hub (throwaway)

**Files:** none kept. A temporary dev-menu entry or a temporary line in `loadHub`.

- [ ] **Step 1:** Temporarily spawn one regular melee monster (built as `spawnTemplateInRoom` builds one, crypt biome, `BiomeConfigs[BiomeCrypt]`) on the camp ledge at `(15, 11)` and give the save all four `StarterArtifacts` equipped via `equipArtifactLoadout()`.
- [ ] **Step 2:** Run the game by hand or with a temporary bot hook and record in this plan's progress log, for each of arcane bolt, arcane spray, blink and fireball: does it fire, does damage land, does the monster wind up and strike, does fireball leave Burning and does arcane spray detonate it (`onDetonation` reached), and does the kill path run without a nil dereference (`RunState` and `FloorCtx` are nil in the hub).
- [ ] **Step 3:** Record the order of events for an Overload: whether `EventDamageDealt` for the detonating hit arrives before or after the detonation reaches `onDetonation`. Task 6 depends on it.
- [ ] **Step 4:** Remove the temporary code. `git diff --stat` shows no change under `src/`.

If anything in Step 2 fails, fix the cause in the game layer as the first step of Task 5 and note it; if the cause is inside `src/combat`, stop and write it under Open questions.

### Task 2: Arrival state in the meta save

**Files:**
- Create: `src/game/arrival.go`, `src/game/arrival_test.go`
- Modify: `src/game/metasave.go` (`MetaSave`, `migrateMetaSave`), `src/game/playtest_fixes_test.go` (its new-save test now expects an empty collection)

**Interfaces — Produces:**

```go
// ArrivalSave is the onboarding state of a save. Zero value: a new save.
type ArrivalSave struct {
    Step  int             `json:"step"`            // lessons completed, 0..7
    Done  bool            `json:"done"`            // true once the save has arrived
    Seen  map[string]bool `json:"seen,omitempty"`  // first-time moments shown
    Marks map[string]bool `json:"marks,omitempty"` // Marks entries revealed
}
// field on MetaSave:  Arrival ArrivalSave `json:"arrival"`

const ArrivalSteps = 7
const ArrivalRemnants = 10

// arrivalAwards[step] is what completing that step gives.
//   2: item_2_44 (arcane bolt)   3: item_0_9 (blink)
//   4: item_2_24 (fireball), item_0_2 (arcane spray)   5: ArrivalRemnants
func (m *MetaSave) CompleteArrivalStep(step int) (items []string, remnants int) // no-op unless step == m.Arrival.Step+1
func (m *MetaSave) SkipArrival()          // Done, Step 7, all starters owned, loadout filled; no remnants, no lore
func (m *MetaSave) PortalOpen() bool      // Arrival.Done || Arrival.Step >= 6
func (m *MetaSave) PracticeOpen() bool    // Arrival.Done && RunCount >= 1
func (m *MetaSave) RevealMark(id string) bool
func (m *MetaSave) MarkSeen(id string) bool // true the first time
```

`CompleteArrivalStep(7)` sets `Done`. Every completion reveals that step's Marks ids (ids in Task 11's data).

- [ ] **Step 1: Write failing tests** in `arrival_test.go` for spec tests 1 to 5 and Review Focus 4:
  - `TestNewSaveStartsUnarrived`: `m := &MetaSave{}; migrateMetaSave(m)` → `Step == 0`, `!Done`, `len(ArtifactCollection) == 0`, loadout all empty.
  - `TestSaveWithRunsMigratesArrived`: `RunCount: 3`, a custom collection and loadout → `Done`, `Step == 7`, collection and loadout unchanged apart from starters being present; a second `migrateMetaSave` changes nothing (`reflect.DeepEqual`).
  - `TestStepAwardsOnce`: steps 1..7 in order give exactly the table above; calling a step twice, or out of order, returns `nil, 0` and changes nothing.
  - `TestSkipFromAnyStep`: for each start step 0..6, `SkipArrival()` → `Done`, all four `StarterArtifacts` owned, loadout non-empty, `Remnants` unchanged.
  - `TestFinishEqualsSkipApartFromGifts`: finishing 1..7 vs skipping from 0 leave the same `Arrival.Step`, `Arrival.Done`, collection and loadout; they differ only in `Remnants` (+10). (The lore entry is unlocked by the dialogue action in Task 8, not by `CompleteArrivalStep`.)
  - `TestOldUnarrivedSaveKeepsWhatItOwns`: `RunCount: 0` with all four starters already owned and a filled loadout → migrate leaves both intact, `!Done`; completing steps 2..4 adds no duplicates.
  - `TestPracticeOpensAfterAnEndedRun`: `Done` with `RunCount` 0 → false; 1 → true; not `Done` with `RunCount` 5 cannot occur after migrate (assert migrate sets `Done`).
- [ ] **Step 2:** Run `go test ./game/ -run 'Arriv|Skip|Practice|StepAwards|NewSave|OldUnarrived|Finish'`. Expected: compile failure (undefined).
- [ ] **Step 3:** Implement `arrival.go`. In `migrateMetaSave`: if `m.RunCount > 0 && !m.Arrival.Done` call `SkipArrival()` and reveal every arrival Mark; grant `StarterArtifacts` and call `fillEmptyLoadout` **only when `m.Arrival.Done`**.
- [ ] **Step 4:** Update `TestMigrateMetaSave_NewSaveOwnsStarterArtifactsAndLoadout` to build its save with `RunCount: 1` (it tests the arrived path); run `go test ./game/`. Expected: PASS.

### Task 3: The unstuck rescue

**Files:**
- Create: `src/game/unstuck.go`, `unstuck.game.go`, `unstuck_test.go`
- Modify: `src/game/game.go` (call `g.updateUnstuck()` in `updatePlaying` after movement; set the level entry point where the player is placed in `loadHub`, `startFloorWithContext`, `takeStairs`), `src/ui/pause_menu.menu.go` and its wiring in `game.go` (`OnUnstuck`)

**Interfaces — Produces:**

```go
// nearestOpenTile returns the walkable tile closest to (x, y) that is
// connected to (homeX, homeY) by walkable tiles. ok is false if none.
func nearestOpenTile(lvl *levels.Level, x, y, homeX, homeY int) (tx, ty int, ok bool)

const unstuckTicks = 15            // a quarter second at 60 TPS
const unstuckLogCap = 200          // lines kept in the record
const unstuckLogPath = "unstuck.log"

func (g *Game) updateUnstuck()                 // automatic rescue
func (g *Game) unstuckByHand() (ok bool, why string) // pause menu; why is shown when refused
func (g *Game) noteMove(kind string)           // "walk", "blink", "dash", "grapple", "knockback"
// g.levelHomeX, g.levelHomeY int — where the player entered the current level
```

Rules pinned by the spec: automatic rescue when the tile under `player.Pos().BodyCenter()` has been unwalkable for `unstuckTicks` consecutive ticks; it is suspended while a dash, blink or grapple is in flight. By hand: moves to `(levelHomeX, levelHomeY)`; refused with `"Not while something is hunting you."` if any living monster has `Awareness.State == entities.AlertEngaged`. Both move the player with `teleportPlayerBodyTo`. `levelHomeX/Y` is per-level: add it to `levelSide` and the swap.

- [ ] **Step 1: Write failing tests** (spec 11 to 13, Review Focus 5):
  - `TestNearestOpenTile_InsideWall`: 7×7 level, walls around a 3×3 room, a second sealed 1-tile pocket nearer to the start than the room → returns a room tile, never the pocket.
  - `TestNearestOpenTile_OnOpenTile`: start on an open tile → returns that tile.
  - `TestRescue_NotBeforeQuarterSecond`: player body in a wall for 14 ticks → not moved; 15 → moved onto a walkable tile connected to home.
  - `TestRescue_SuspendedDuringDash`: body over a closed tile for 30 ticks with a dash in flight → not moved.
  - `TestRescue_NeverMovesAPlayerOnOpenGround`: 600 ticks on open tiles → position unchanged.
  - `TestUnstuckByHand_RefusedWhenHunted`: one monster `AlertEngaged` → `ok == false`, position unchanged; none → `ok`, player at home.
  - `TestUnstuckRecord_Capped`: 250 rescues → the stored record has exactly 200 lines, the newest last.
- [ ] **Step 2:** Run `go test ./game/ -run 'Unstuck|NearestOpen|Rescue'`. Expected: FAIL (undefined).
- [ ] **Step 3:** Implement. `nearestOpenTile` is a breadth-first flood from home marking reachable tiles, then a ring search outward from `(x, y)`. The record line is `level-kind floor seed tileX tileY lastMove`, appended through `src/storage` and trimmed to the cap. Call `g.noteMove` from the walk, blink, dash and grapple code paths and wherever a monster hit displaces the player.
- [ ] **Step 4:** Add `OnUnstuck func()` to `ui.PauseMenuCallbacks` and an "Unstuck" entry after "Resume"; wire it to `unstuckByHand`, closing the menu and showing the refusal through `g.ShowHint` when refused.
- [ ] **Step 5:** Run `go test ./game/ ./ui/` and the three builds. Expected: PASS.

---

## Phase 2: The Proving Ground as a place

### Task 4: One level swap for vaults and the hub

**Files:**
- Modify: `src/game/vault.game.go`
- Test: `src/game/vault_test.go` (existing vault tests must still pass unchanged)

**Interfaces — Produces:**

```go
// swapLevelSide exchanges every per-level field of the game with a, lands
// pending hits first and drops what cannot cross. It does not move the player.
func (g *Game) swapLevelSide(a *levelSide)
```

`swapVaultSide` becomes: `g.swapLevelSide(&v.away); v.Inside = !v.Inside`. Add to `levelSide` and the swap: `homeX, homeY int` (Task 3), `hubPortalX, hubPortalY int` (so the portal prompt does not exist below), and the lights (call `g.rebuildLights()` at the end of the swap if `takeStairs` relies on it today; keep today's behaviour for vaults exactly).

- [ ] **Step 1:** Run `go test ./game/ -run Vault` and note the passing baseline.
- [ ] **Step 2:** Add `TestSwapLevelSide_RoundTrip`: fill every swapped `Game` field with distinct values, swap twice with one `levelSide`, assert every field equals its original (use reflection over `levelSide`'s fields so a field added later without a swap line fails the test).
- [ ] **Step 3:** Extract `swapLevelSide`. Run `go test ./game/`. Expected: PASS, vault tests unchanged.

### Task 5: The room, the stair, traces and the 1 HP floor

**Files:**
- Create: `src/game/proving.game.go`, `proving_test.go`
- Modify: `src/entities/monster.go`, `attack.go`, `player.go`; `src/game/camp.game.go` (`campStair`), `hub.go` (`loadHub`, `launchRun`), `game.go` (`updatePlaying`), `progression.game.go`, `encounters.go`, `runstate.go`, the monster draw code (ghost tint)

**Interfaces — Produces:**

```go
// entities
type Monster struct { ...
    IsTrace    bool                             // hub opponent: no rewards, ghost tint
    HoldGround bool                             // never moves; honoured wherever IsRooted is
    OnDamage   func(m *Monster, dmg int) int    // returns the damage to apply; nil = all of it
    OnStrike   func(m *Monster, hit bool)       // called once when a wind-up resolves
}
type Player struct { ...
    MinHP int // TakeDamage never leaves HP below this; 0 = no floor
}

// game
var campStair = [2]int{13, 8}

const (
    provingW, provingH = 22, 16 // level size, rock included
    provingStairX, provingStairY = 3, 8
)

type Proving struct {
    Inside bool
    away   levelSide
    // practice state lives here (Task 12)
}
// g.Proving *Proving — nil outside the hub

func (g *Game) buildProving() *levels.Level
func (g *Game) takeProvingStair()                 // down or up; fades like takeStairs
func (g *Game) updateProvingStair()               // step-on trigger with the same arming rule as updateStairs
func (g *Game) newTrace(role string, depth, x, y int) *entities.Monster
func (g *Game) raiseTraces(n int, role string, depth int) []*entities.Monster // spaced 2 tiles apart, centred at (14, 8)

func floorDifficulty(floor, totalFloors int) float64           // extracted from BuildFloorContext
func scaledEnemy(def *EnemyDef, difficulty float64) (hp, dmg int) // extracted from spawnTemplateInRoom
```

Decisions:
- `Monster.TakeDamage`: `if m.OnDamage != nil { dmg = m.OnDamage(m, dmg) }`; when the result is `<= 0` the monster is still provoked, shows no damage number and returns `false`.
- `OnStrike` is called from `strike` in `entities/attack.go`: `hit` is true when a melee blow lands; for projectile and spell attacks it is called with `false` at release and the projectile's own hit is not reported (lesson 4 uses a melee trace only).
- `HoldGround` is checked beside each `IsRooted` test in `entities/monster.go` (do not reuse `IsRooted`: the combat adapter overwrites it every tick).
- A trace is built exactly like an encounter monster (`BiomeConfigs[BiomeCrypt].EnemyByRole(role)`, `scaledEnemy(def, floorDifficulty(depth, DefaultRunFloors))`, `Level: depth`, `Role: role`, `makeBehavior(def.Behavior)`) with `IsTrace: true`. It must **not** set `IsEcho` (echoes do not wind up).
- `handleMonsterDeath` returns at its top for `m.IsTrace`. Wherever the echo ghost tint is applied when drawing a monster, apply it for `IsTrace` too.
- `Player.MinHP` is set to 1 at the end of `loadHub` and to 0 in `launchRun` and `resumeFromSave`.
- Standing within 2.5 tiles of the camp fire (`campFire`) restores 20 HP and 20 mana a second, hub only.
- `g.Proving` is created in `loadHub`, the stair sprite and trigger exist only when `g.Meta.Arrival.Step >= 2 || g.Meta.Arrival.Done`. `IsInHub` stays true below. On every descent: if the save has arrived, call `equipArtifactLoadout()`.
- The room: one open rectangle inside rock, floor and wall sprites sampled the way `newVaultLevel` samples them from the crypt set, four wall braziers (`placeLight`), no doors.

- [ ] **Step 1: Write failing tests** (spec 14, 15, 17, 19; Review Focus 2):
  - `TestTraceCannotKillInHub`: `MinHP: 1`, player HP 5, `TakeDamage(500)` → HP 1, `!IsDead`. Same player with `MinHP: 0` → dead.
  - `TestKillingATraceGivesNothing`: player level, EXP and gold, `Meta.TotalKills`, and the drop list are unchanged after `handleMonsterDeath(trace)`; `BehaviorTracker` records no kill.
  - `TestTraceScalesLikeARealEnemy`: for depth in {1, 4, DefaultRunFloors} and each role the crypt biome defines, `newTrace(role, depth, 0, 0)` has the same `MaxHP` and `Damage` as a monster from `spawnTemplateInRoom` with `BuildFloorContext(depth)` in the crypt.
  - `TestOnDamageHook`: hook returns 0 → HP unchanged, no damage number appended, return false; hook returns half → half applied.
  - `TestHoldGroundNeverMoves`: a melee trace with `HoldGround`, player 6 tiles away in sight, 600 updates → `TileX/TileY` and `InterpX/InterpY` unchanged.
  - `TestProvingRoundTrip`: load the hub, record NPC ids, prop sprite ids on every tile, light count, portal position, player equipment; go down, go up; all equal; `g.RunState == nil` throughout; `IsInHub` true throughout.
  - `TestStairDropsPendingHits`: queue a projectile hit on a trace, take the stair → `PendingDamage == 0` on that trace and nothing is queued.
  - `TestCampStairIsFreeGround`: `campStair` is on the ledge and is not `campFire`, `campSpawn`, any `campSpots` value, any `campRunFires` entry, any `campGraveSlots()` entry, any `campPlinths` entry.
- [ ] **Step 2:** Run `go test ./game/ ./entities/ -run 'Trace|OnDamage|HoldGround|Proving|CampStair|StairDrops'`. Expected: FAIL (undefined).
- [ ] **Step 3:** Extract `floorDifficulty` and `scaledEnemy` with no behaviour change; run `go test ./game/` and `go run ./cmd/benchmarker --check` from `src/`. Expected: both pass unchanged.
- [ ] **Step 4:** Implement the entity hooks, then `proving.game.go`.
- [ ] **Step 5:** Run `go test ./...` and the three builds. Expected: PASS.
- [ ] **Step 6:** Bot check: from an empty scratch directory containing a `meta.json` with `{"version":1,"run_count":1}`, run `-autoplay -autoplay-ticks 110 -autoplay-shots shots -autoplay-shot-every 60`. Expected: one hub screenshot showing a stair sprite on the fire's ground at tile `(13, 8)`, five tiles from the fire; record what is seen in the progress log.

---

## Phase 3: The arrival

### Task 6: The ledge follows the step

**Files:**
- Modify: `src/game/camp.game.go`, `hub.go`
- Test: `src/game/camp_test.go`

**Interfaces — Produces:**

```go
// onCampLedgeAt reports whether (x, y) is ledge at an arrival step.
// step < 6: the fire's lobe, the Library's lobe and the causeway between them.
// step >= 6: exactly onCampLedge(x, y).
func onCampLedgeAt(x, y, step int) bool
func (g *Game) growCamp(step int) // makes newly-ledge tiles walkable with a floor sprite; rebuilds walls, FOV cache, lights
```

`buildCamp` uses the save's step (7 when arrived). The portal sprite is placed only when `PortalOpen()`; `loadHub` then finds no portal and leaves `hubPortalX = -1`, which already disables the prompt. `dressCamp` skips anything whose tile is not ledge (it already checks `open`).

- [ ] **Step 1: Write failing tests** (spec 6, 7, 8):
  - `TestLedgeOnlyGrows`: for step 1..7, every tile ledge at step−1 is ledge at step.
  - `TestLedgeAlwaysConnectedToFire`: at every step, a flood from `campSpawn` reaches every ledge tile.
  - `TestFullLedgeIsTodaysCamp`: at step 6 and 7, `onCampLedgeAt == onCampLedge` for all 28×28 tiles.
  - `TestLibraryReachableAtStepZero`: `campSpots["librarian"]` is ledge and reachable at step 0; `campStair` is ledge at step 0.
  - `TestPortalClosedBeforeStepSix`: hub loaded with step 0..5 → `hubPortalX < 0` and `StartRun` is unreachable (assert the portal block in `updatePlaying` is guarded by `PortalOpen()`: call a new `g.tryEnterPortal()` and assert it returns false).
- [ ] **Step 2:** Run `go test ./game/ -run 'Ledge|Portal|Library'`. Expected: FAIL.
- [ ] **Step 3:** Implement. Move the body of the "Hub portal interaction" block of `updatePlaying` into `func (g *Game) tryEnterPortal() bool`, guarded by `g.Meta == nil || g.Meta.PortalOpen()`.
- [ ] **Step 4:** Run `go test ./game/`. Expected: PASS.

### Task 7: Words in the world

**Files:**
- Create: `src/game/keytext.go`, `keytext_test.go`, `worldtext.game.go`, `src/data/arrival.json`, `src/game/arrival_data.go`
- Modify: `src/game/game.go` (draw call after entities, before HUD)

**Interfaces — Produces:**

```go
// expandKeys replaces [action:<ActionID>] with the action's primary key name,
// [skill:<ability>] with the key of the bar slot holding that ability
// (slotKey returns "" if the player does not have it; the placeholder then
// becomes "?"), and leaves any other bracket text alone.
func expandKeys(s string, c *controls.Controls, slotKey func(ability string) string) string

type worldText struct {
    At       coords.WorldPos
    OnBody   bool    // bodyToScreen (over a head) or groundToScreen (at feet)
    Text     string  // may hold placeholders; expanded when drawn
    Ticks    int     // remaining; < 0 = until removed
    ID       string  // replaces any text with the same ID
}
func (g *Game) sayAt(id string, at coords.WorldPos, onBody bool, text string, ticks int)
func (g *Game) unsay(id string)
func (g *Game) drawWorldTexts(screen *ebiten.Image)

type ArrivalText struct {
    Prompts map[string]string `json:"prompts"` // "step1".."step7"
    Oracle  map[string]string `json:"oracle"`  // "step3", "step4", "step4_open", "step5", "step6", "step7", "practice_open", "first_death", "again"
    Moments []MomentDef       `json:"moments"` // Task 11
    Marks   []MarkDef         `json:"marks"`   // Task 11
}
var ArrivalTexts ArrivalText // loaded through gamedata at startup, like the lore registry
```

`arrival.json` holds the spec's section 8 lines verbatim, with keys written as placeholders: step 1 `"[action:move_up][action:move_left][action:move_down][action:move_right] · right-click"`, step 2 `"[action:interact]"`, step 3 `"[action:target_nearest] then [action:move_to_attack]"`, step 4 `"[skill:blink]"`, step 5 `"[skill:fireball]"` then `"[skill:arcane_spray]"`, step 7 `"[action:interact]"`. Confirm against the input code that right-click moves and that the two targeting actions do what the prompt says for the mage; if not, change the prompt to what the code does and note it in the progress log.

A world text fades in over 10 ticks and out over its last 20; texts are stored in a slice reused each frame, and the expanded string is cached per text and re-expanded only when `g.Controls` reports a change (add a `Version() int` counter to `controls.Controls`, bumped by `SetBinding`, `SetSecondaryBinding`, `Reset`, `ResetBinding`).

- [ ] **Step 1: Write failing tests** (spec 10, Review Focus 3):
  - `TestExpandKeys_Action`: default bindings, `"[action:interact]"` → `"E"`.
  - `TestExpandKeys_AfterRebind`: `SetBinding(ActionInteract, ebiten.KeyR)` → `"R"`; and a `worldText` already drawn once shows `"R"` on the next expansion (`Version` changed).
  - `TestExpandKeys_Skill`: `slotKey("blink") == "3"` → `"[skill:blink]"` → `"3"`; missing → `"?"`.
  - `TestExpandKeys_LeavesOtherBrackets`: `"[E] Read"` unchanged.
  - `TestArrivalTextsLoad`: every key listed above is present and non-empty; every placeholder in the file names a real `ActionID` or one of `arcane_bolt`, `arcane_spray`, `blink`, `fireball`.
  - `TestSayAt_ReplacesSameID`: two `sayAt` with one ID leave one text.
- [ ] **Step 2:** Run `go test ./game/ ./controls/ -run 'ExpandKeys|ArrivalTexts|SayAt'`. Expected: FAIL.
- [ ] **Step 3:** Implement. Draw with `text.Draw` and `basicfont.Face7x13`, a 1 px dark outline, centred on the projected point, 14 px above it.
- [ ] **Step 4:** Run `go test ./...`, builds. Expected: PASS.

### Task 8: The Oracle

**Files:**
- Create: `src/dialogues/oracle_arrival.json`
- Modify: `src/game/hub.go` (the librarian block of `loadHub`), `npc.game.go` (`execDialogueAction`), `src/data/lore.json`, `src/game/arrival.game.go` (new)

**Interfaces — Produces:**

```go
func (g *Game) spawnOracle()            // always, at hubSpot("librarian"); replaces the milestone-gated block
func (g *Game) oracleInteract()         // routes by state, see below
func (g *Game) oracleSay(key string)    // sayAt over the Oracle for 240 ticks, text from ArrivalTexts.Oracle[key]
func (g *Game) completeArrivalStep(step int) // Meta.CompleteArrivalStep, equip awards, save, growCamp / reveal stair, toast for remnants
func (g *Game) equipArrivalKit()        // Equipment = exactly the owned StarterArtifacts, in loadout slot order
// dialogue action:  {"type": "arrival_step", "value": 2}
```

`oracleInteract`: arrival at step 1 → open `oracle_arrival`; not arrived, other steps → repeat the current step's Oracle line; arrived and `MilestoneLoreLibrary` earned → `openLoreLibrary()`; arrived otherwise → `oracleSay("step7")`. On the Proving Ground a second Oracle NPC stands at `(4, 4)`; interacting with him when no lesson is running restarts the lessons (`oracleSay("again")`, Task 9's `startLessons(3)`).

`oracle_arrival.json` is the spec's talk, three Oracle nodes and one optional player question; its last node carries the actions `{"type":"arrival_step","value":2}` and `{"type":"unlock_lore","flag":"the_threshold"}` (match the field names the existing `unlock_lore` action reads). Add `the_threshold` to `lore.json` with category `"world"` (use an existing `LoreCategory` value) and the spec's body verbatim.

In `resetPlayerForHub`, after `EquipStarter()`: if the save has not arrived, call `g.equipArrivalKit()` so a new save holds only what it has earned.

- [ ] **Step 1: Write failing tests:**
  - `TestOracleAlwaysInCamp`: hub loaded with an empty save, and with a save lacking `MilestoneLoreLibrary`, both contain an NPC with ID `librarian`.
  - `TestNewSaveHasNoSkillsInCamp`: empty save, hub loaded → `len(player.Abilities) == 0`.
  - `TestArrivalStepAction`: step 1 save, `execDialogueAction({Type:"arrival_step", Value:2})` → `Step == 2`, `item_2_44` owned and equipped, `player.HasAbility("arcane_bolt")`; running the action again changes nothing.
  - `TestOracleTreeLoads`: `oracle_arrival` parses, every `next_node` exists, the terminal node has both actions.
  - `TestThresholdLoreExists`: `loreByID("the_threshold") != nil` and its body equals the spec text.
  - `TestOracleRoutes`: arrived + milestone → library opens; arrived, no milestone → no panel, a world text with the Oracle's ID exists.
- [ ] **Step 2:** Run `go test ./game/ -run 'Oracle|NewSaveHasNoSkills|ArrivalStepAction|ThresholdLore'`. Expected: FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run `go test ./...`, builds. Expected: PASS.

### Task 9: The lessons

**Files:**
- Modify: `src/game/arrival.game.go`, `game.go` (call `g.updateArrival()` in `updatePlaying` when `IsInHub`), `synergy.game.go` (`onDetonation`), `hub.go` (`launchRun`), `ui/pause_menu.menu.go` (+ wiring), `autoplay.go`
- Test: `src/game/arrival_game_test.go`

**Interfaces — Produces:**

```go
type lessonState struct {
    step    int                  // the lesson running: 3..6; 0 = none
    traces  []*entities.Monster
    misses  int                  // lesson 4
    replay  bool                 // run again by the Oracle: awards nothing
}
func (g *Game) updateArrival()
func (g *Game) startLessons(from int)     // from 3; sets lessonState, raises the lesson's traces
func (g *Game) raiseLesson(step int)
func (g *Game) skipArrival()              // Meta.SkipArrival, equip, growCamp(7), save
func (g *Game) breakWard(m *entities.Monster)
```

Step completion, each checked in `updateArrival`:

| Step | Done when | Then |
|---|---|---|
| 1 | player's body is within 3 tiles of the Oracle | `completeArrivalStep(1)` |
| 2 | the `arrival_step` action (Task 8) | stair revealed |
| 3 | lesson 3's trace is dead | `completeArrivalStep(3)`, `raiseLesson(4)` |
| 4 | lesson 4's trace is dead | `completeArrivalStep(4)`, `raiseLesson(5)` |
| 5 | lesson 5's trace is dead | `completeArrivalStep(5)`, `raiseLesson(6)` |
| 6 | all three of lesson 6's traces are dead | `completeArrivalStep(6)`: ledge grows to full, portal appears |
| 7 | `launchRun` | `completeArrivalStep(7)` before `RunCount++` |

Lessons 3 to 6 are raised when the player is on the Proving Ground and `Meta.Arrival.Step` is 2..5 with no lesson running (this is what restarts a lesson after a reload), or by `startLessons(3)` for a replay.

The traces (all depth 1, crypt):

| Lesson | Trace | Hooks |
|---|---|---|
| 3 | melee, `HoldGround`, behaviour replaced by one that never attacks | none |
| 4 | melee, `HoldGround`, `AttackState` wind-up three times the role's default | `OnDamage` returns 0 while `misses < 2`; `OnStrike` with `hit == false` increments `misses`; at 2, `oracleSay("step4_open")` |
| 5 | melee, `HoldGround`, never attacks | `OnDamage` returns 0 always; `breakWard` kills it |
| 6 | three, 3 tiles apart: lesson 5's, lesson 4's (gate already open: `misses = 2`), and a plain melee trace with normal behaviour | as above |

`onDetonation(ev, m)` gains one line at its top: `if m != nil && g.isWarded(m) { g.breakWard(m) }`. `breakWard` clears `OnDamage`, then `m.TakeDamage(m.HP, …)` and `handleMonsterDeath`. If Task 1 found that the detonating hit's damage arrives after the detonation, clearing the hook is enough and the hit kills it; keep whichever Task 1's record supports and say so in the progress log.

A trace that cannot be hurt is drawn with a pale ring at its feet (`strokeGroundRing` in `src/spells/polish.spells.go` is in a forbidden package for edits but may be called); the ring goes the moment it can be hurt.

A lesson trace that is not dead but is no longer in `g.Monsters`, or stands on a non-walkable tile, is raised again.

Pause menu: add `OnSkipArrival func()` and `ArrivalActive func() bool` to `PauseMenuCallbacks`; the "Skip the arrival" entry is present only while `ArrivalActive()` is true (rebuild the main menu's options on `Show()`).

Bot and knight: `EnableAutoplay` and the dev-menu "Play as Knight" call `g.skipArrival()`.

- [ ] **Step 1: Write failing tests** (spec 16, 26 by unit, Review Focus 1 and 2):
  - `TestStepOneOnReachingTheOracle`.
  - `TestGatedTraceIgnoresDamageUntilTwoMisses`: `TakeDamage(50)` → HP unchanged; `OnStrike(m, true)` twice → still gated; `OnStrike(m, false)` twice → `TakeDamage(5)` reduces HP by 5.
  - `TestWardedTraceDiesOnlyToADetonation`: `TakeDamage(9999)` → alive, HP unchanged; `onDetonation(combat.Event{Tag: combat.DetOverload}, m)` → dead.
  - `TestLessonsChain`: on the Proving Ground at step 2, `updateArrival` raises lesson 3; kill → step 3, blink owned and equipped, lesson 4 raised; … after lesson 6, `Step == 6`, `PortalOpen()`, and going up finds the portal sprite on the camp level.
  - `TestReloadMidLesson`: save at step 3 with lesson 4 alive; build a new `Game` from that meta, go down → exactly one lesson-4 trace with `misses == 0`; collection unchanged.
  - `TestReplayAwardsNothing`: arrived save, `startLessons(3)`, kill all four lessons → collection, remnants and `Step` unchanged.
  - `TestProjectileInFlightWhenWardBreaks`: queue a pending hit on a warded trace, `breakWard` → no pending hits remain for it, no panic when the projectile lands.
  - `TestSkipArrivalInGame`: from steps 0, 3, 5: `skipArrival()` → portal sprite present, four abilities on the player, `Meta.Arrival.Done`.
  - `TestLaunchRunCompletesArrival`: step 6 save, `launchRun()` → `Done`, `Step == 7`, `RunCount == 1`.
  - `TestAutoplaySkipsArrival`: `EnableAutoplay` on an empty save → `Done`.
- [ ] **Step 2:** Run `go test ./game/ -run 'StepOne|Gated|Warded|LessonsChain|ReloadMid|Replay|WardBreaks|SkipArrivalInGame|LaunchRunCompletes|AutoplaySkips'`. Expected: FAIL.
- [ ] **Step 3:** Implement `updateArrival` and the lessons; place prompts with `sayAt` per the table in Task 7 (step 4's prompt shows only while the trace's `WindupProgress() > 0`; step 5's switches from fireball to arcane spray while `g.targetMark() == combat.MarkBurning`).
- [ ] **Step 4:** Run `go test ./...`, the three builds, `go run ./cmd/benchmarker --check`. Expected: PASS, baseline unchanged.
- [ ] **Step 5 (spec 27):** From an empty scratch directory run the bot for one run. Expected: it starts and plays a run; attach the log's last lines to the progress log.

---

## Phase 4: First-time moments and the Marks page

### Task 10: First-time moments

**Files:**
- Create: `src/game/moments.go`, `moments.game.go`, `moments_test.go`
- Modify: `src/data/arrival.json`, `game.go` (`updatePlaying`), `progression.game.go` (first level-up wording), `hub.go` (first death)

**Interfaces — Produces:**

```go
type MomentDef struct {
    ID   string `json:"id"`   // "vault_stair", "lore_object", "chest", "locked_door", "bag_overflow", "stat_points", "first_death", "practice_open"
    Text string `json:"text"` // may hold key placeholders
    Mark string `json:"mark"` // Marks entry revealed with it; "" for none
}
func (g *Game) moment(id string)   // queue; shows once per save
func (g *Game) updateMoments()     // releases one queued moment when the game is free
func momentHeld(arrived, dialogueOpen, readerOpen, bossActive bool) bool
```

A moment goes to `g.pendingToasts` (expanded through `expandKeys`) and calls `Meta.MarkSeen` and `RevealMark`, then `SaveMeta`. `first_death` and `practice_open` are spoken by the Oracle (`oracleSay`) on arriving in the hub instead of toasted. Triggers: "in view" means the thing's tile is currently visible (`g.isTileVisible`) and within 8 tiles of the player's body; `locked_door` where `ShowHint("Door is locked")` is called; `bag_overflow` where the "no free slot" toast is queued; `stat_points` replaces the level-up toast the first time only; `first_death` when `loadHub` runs with `Meta.TotalDeaths == 1`; `practice_open` when `loadHub` runs with `PracticeOpen()` true and not yet seen.

- [ ] **Step 1: Write failing tests** (spec 9):
  - `TestMomentFiresOncePerSave`: `moment("chest")` twice across two `Game`s sharing a meta → one toast.
  - `TestMomentHeldDuringArrival`, `…DuringDialogue`, `…DuringReader`, `…DuringBoss`: queued, no toast; when the hold ends, `updateMoments` releases it.
  - `TestMomentsData`: all eight ids present, text non-empty, every `Mark` names a `MarkDef`.
  - `TestFirstDeathSpokenByOracle`: hub loaded with `TotalDeaths == 1` → a world text over the Oracle, no toast.
- [ ] **Step 2:** Run `go test ./game/ -run Moment`. Expected: FAIL.
- [ ] **Step 3:** Implement; write the eight lines in `arrival.json` in the plain style of the spec's example.
- [ ] **Step 4:** Run `go test ./...`, builds. Expected: PASS.

### Task 11: The Marks page

**Files:**
- Create: `src/ui/marks_page.go`, `marks_page_test.go`
- Modify: `src/data/arrival.json`, `ui/pause_menu.menu.go` (+ wiring in `game.go`)

**Interfaces — Produces:**

```go
// game
type MarkDef struct {
    ID      string `json:"id"`
    Heading string `json:"heading"` // "Moving", "Fighting", "The Dungeon", "The Threshold"
    Text    string `json:"text"`    // placeholders allowed
}
// ui
type MarksEntry struct{ Heading, Text string }
type MarksPage struct{ Active bool /* … */ }
func NewMarksPage(w, h int) *MarksPage
func (p *MarksPage) Open(entries []MarksEntry) // already filtered to revealed, already key-expanded, in data order
func (p *MarksPage) Update()                   // scroll; Esc closes
func (p *MarksPage) Draw(screen *ebiten.Image)
```

Marks ids revealed by arrival steps: 1 `move`; 2 `interact`, `lore`; 3 `target`, `attack`; 4 `windup`, `blink`; 5 `marks`; 6 none; 7 `loadout`, `threshold`. Moments reveal: `vault`, `lore_object`, `chest`, `locked_door`, `bag`, `stats`, `death`, `practice`. Each entry is one or two sentences in the plain style of the spec. An empty page shows `"Nothing yet."`.

The page reuses the lore library's list look (`src/ui/lore_library.go`) by calling its shared drawing helpers; do not copy them. Pause menu: `OnMarks func()`, entry "Marks" after "Unstuck".

- [ ] **Step 1: Write failing tests:**
  - `TestMarksPage_GroupsByHeadingInOrder`: entries from three headings → headings drawn in the fixed order Moving, Fighting, The Dungeon, The Threshold, entries in data order (assert on a `layout()` method returning the lines to draw).
  - `TestMarksPage_Empty`: no entries → the single line `"Nothing yet."`.
  - `TestMarksData` (in `game`): every id above has a `MarkDef`; headings are one of the four.
  - `TestMarksRevealedMatchMeta` (in `game`): a save at step 3 opens the page with exactly `move`, `interact`, `lore`, `target`, `attack`.
- [ ] **Step 2:** Run `go test ./ui/ ./game/ -run Marks`. Expected: FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run `go test ./...`, builds. Expected: PASS.

---

## Phase 5: Practice

### Task 12: The practice stones

**Files:**
- Modify: `src/game/proving.game.go`, `proving_test.go`

**Interfaces — Produces:**

```go
type practiceSetting struct {
    Stance  int  // 0 still, 1 striking, 2 hunting
    Number  int  // index into {1, 3, 6}
    Kind    int  // index into the crypt biome's enemy roles, in its declared order
    Depth   int  // 1..DefaultRunFloors
    Endless bool
}
func (s practiceSetting) next(stone string) practiceSetting // "stance", "number", "kind", "depth", "endless"; wraps
func (s practiceSetting) label(stone string) string         // the word shown over the stone
func (g *Game) applyPractice()                              // clears and raises traces to match Proving.setting
func (g *Game) spawnPracticeStones()                        // six NPCs with OnInteract along y = 2, x = 6, 8, 10, 12, 14, 16
```

A stone is an `entities.NPC` (like a lore object) with a statue sprite, `HintText` `"[E] <Stone name>"`, and its label kept on screen with `sayAt(id, …, ticks: -1)`. Stones exist only when `Meta.PracticeOpen()`. The sixth, Loadout, opens `g.ArtifactLoadout` with `OnConfirm` set to save the loadout and call `equipArtifactLoadout()` (not `launchRun`). Before practice opens, an arrived save finds one still trace (`practiceSetting{}`) and no stones.

Stance: still = `HoldGround` and a behaviour that never attacks; striking = `HoldGround` with the role's normal behaviour; hunting = the role's normal behaviour. With Endless on, a dead trace is replaced in the same tick by a fresh one on its tile. With all traces down or in still stance, the player's HP and mana are refilled once.

Every stone use, and every descent, resets the tally (Task 13). Settings are not saved; each descent starts from `practiceSetting{Depth: 1}`.

- [ ] **Step 1: Write failing tests** (spec 18, 20, 21, 24, 30):
  - `TestStoneCyclesAndWraps`: for each stone, applying `next` as many times as it has settings returns the start value, and visits each value once.
  - `TestTracesMatchStones`: after every one of 20 pseudo-random stone presses (fixed seed), the living traces number `{1,3,6}[Number]`, share the selected role and depth scaling, and stand at least 2 tiles apart.
  - `TestStillNeverAttacks`: stance still, player adjacent, 600 updates → no trace ever `Committed()`.
  - `TestStrikingNeverMoves`: stance striking, player 6 tiles away then adjacent, 600 updates → positions unchanged, at least one attack begun.
  - `TestEndlessRaisesAtOnce`: Endless on, kill a trace, one `updatePlaying` tick → a living trace stands on its tile.
  - `TestLoadoutStoneReequips`: confirm a loadout that swaps blink for nothing → `!player.HasAbility("blink")`, `Meta.ArtifactLoadout` saved, `RunState == nil`; `launchRun` afterwards starts with that loadout.
  - `TestPracticeLockedBeforeFirstRun`: arrived, `RunCount == 0` → no stone NPCs, no tally, one still trace; `RunCount == 1` → six stones; a migrated save with runs → six stones.
- [ ] **Step 2:** Run `go test ./game/ -run 'Stone|TracesMatch|StillNever|StrikingNever|Endless|PracticeLocked'`. Expected: FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run `go test ./...`, builds. Expected: PASS.

### Task 13: The tally

**Files:**
- Create: `src/game/tally.go`, `tally_test.go`, `tally.game.go`
- Modify: `src/game/proving.game.go` (every practice trace's `OnDamage` records then returns `dmg`), `synergy.game.go` (`onDetonation` tells the tally a detonation happened), `game.go` (draw)

**Interfaces — Produces:**

```go
const (
    tallyWindow = 5.0 // seconds for the recent rate
    tallyIdle   = 5.0 // seconds without damage before it clears
)
type Tally struct { /* ring buffer of (time, damage), sized once */ }
func (t *Tally) Hit(now float64, dmg int)
func (t *Tally) Detonation(now float64, dmg int) // counted in Total as well: call instead of Hit for that damage, never both
func (t *Tally) Tick(now float64)                // clears after tallyIdle
func (t *Tally) Reset()
func (t *Tally) Active() bool
func (t *Tally) Recent(now float64) float64      // damage in the last tallyWindow seconds / min(tallyWindow, elapsed)
func (t *Tally) Overall(now float64) float64     // Total / seconds since the first hit (at least 1)
func (t *Tally) Total() int
func (t *Tally) Seconds(now float64) float64
func (t *Tally) Largest() int
func (t *Tally) Detonations() (count int, share float64) // share of Total, 0..1
```

Damage reaches the tally in `Monster.OnDamage`, which runs when the hit lands (a projectile's pending hit calls `TakeDamage` on impact), so nothing is counted at cast. Detonation damage: `onDetonation` sets a one-tick flag on the tally so the next `OnDamage` call for the same target in that tick is recorded as detonation damage; splash dealt by `onDetonation` itself is recorded as detonation damage directly.

Drawn on the floor two tiles in front of the traces with `groundToScreen`, five short lines, and under them, the first three times it shows in a save (`Meta.MarkSeen("tally_note_1..3")`), the line `"At level 1. For comparing builds."`. Strings are rebuilt only when a value changes.

- [ ] **Step 1: Write failing tests** (spec 22, 23, 25):
  - `TestTally_KnownSequence`: hits of 10 at t = 0, 1, 2, …, 9 → at t = 9: `Total() == 100`, `Recent(9) == 10.0` (the hits at t = 5..9 are 50 damage over 5 s; the window is `(now-5, now]`), `Overall(9) == 100/9.0`, `Largest() == 10`, `Seconds(9) == 9`.
  - `TestTally_DetonationShare`: `Hit(0, 60)`, `Detonation(1, 40)` → count 1, share 0.4, `Total == 100`.
  - `TestTally_ClearsAfterIdle`: hit at 0, `Tick(4.9)` → active; `Tick(5.1)` → not active, `Total == 0`.
  - `TestTally_NoAllocsPerHit`: `testing.AllocsPerRun(100, …Hit…) == 0`.
  - `TestProjectileCountedOnImpactOnce`: fire a queued projectile hit at a practice trace → `Total == 0` while it flies, equals the hit's value after `resolvePendingHits`, and does not change on later ticks.
  - `TestPracticeKillsChangeNoStatistics`: `Meta.TotalKills`, `RecentBehavior`, `CurrentProfile` and the echo recorder's state are identical before and after 20 practice kills.
- [ ] **Step 2:** Run `go test ./game/ -run 'Tally|CountedOnImpact|PracticeKills'`. Expected: FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run `go test ./...`, the three builds, `go run ./cmd/benchmarker --check`. Expected: PASS.

---

## Phase 6: Close out

### Task 14: Whole-thing checks and documents

- [ ] **Step 1 (spec 28):** `cd src && go build ./... && go test ./... && GOOS=js GOARCH=wasm go build .` Expected: all pass.
- [ ] **Step 2 (spec 27):** Bot, empty scratch directory, two runs at speed 4. Expected: both runs start; no "STUCK" line caused by the hub.
- [ ] **Step 3:** Bot screenshots of: a new save's camp at step 0 (set `"arrival":{"step":0}` and stop the bot from skipping with a temporary flag, removed afterwards), the Proving Ground with six stones and a running tally. Look at each; record what is seen and anything wrong in the progress log.
- [ ] **Step 4:** Update `CLAUDE.md` (a status entry and a "Where to look" row for the arrival, the Proving Ground, world text and the rescue; the rule that anything per-level goes through `swapLevelSide`), `plans/_QUEUE.md`, `plans/_HANDOFF.md`, `README.md` and `design-docs/roadmap.md` so they agree. State plainly what was and was not seen by a human.
- [ ] **Step 5 (spec 29):** Hand Matthew the playtest list below. This box stays unchecked until he has played it.

**For Matthew to play (new save, delete or move `meta.json` first):**
1. Wake by the fire with no skills; only the Library is lit. Walk there.
2. Speak to the Oracle; the lore reader opens; you hold arcane bolt; a stair appears by the fire.
3. Below: kill the still trace; get blink.
4. Hits do nothing to the second trace until two of its blows miss; then kill it; get fireball and arcane spray.
5. The third only dies to fireball then arcane spray.
6. Three at once. Then the stair up, the whole camp, a lit portal.
7. Die on floor 1. Back at the fire the Oracle speaks; below, six stones and a tally.
8. Pause: Marks lists what you learned; Unstuck returns you to the fire.

## Acceptance criteria

- [ ] All 30 spec test cases have a passing test or a recorded bot/hand result (the mapping is in each task's Step 1).
- [ ] The five Review Focus conditions have passing tests.
- [ ] `go build ./...`, `go test ./...`, the wasm build and `benchmarker --check` pass; the benchmark baseline is unchanged.
- [ ] No file outside the envelope is modified; `src/combat` has no diff.
- [ ] Matthew has played the list above.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-05 | — | Planned | Design approved by Matthew the same day; plan written. Nothing built. |

## What was NOT changed (intentional)

- The cause of wall-sticking. The rescue records where it happens (`unstuck.log`); finding the cause is a later plan.
- The existing debug-text prompts and the toast panel's look (owned by `VP1` Phase 3 and `HP1` Phase 3).
- The knight has no arrival; the dev-menu knight skips it.
- The hub's own gear outside the Proving Ground: an arrived player in the camp still wears class starter gear until they go down the stair or start a run.

## Open questions

_None yet._
