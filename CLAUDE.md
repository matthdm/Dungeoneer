# CLAUDE.md — Agent Entry Point

> Read this first. It is intentionally short and points you at the right doc for the task at hand instead of the whole codebase. Update it when the project's current focus changes.

YOU MAY NOT COMMIT ANYTHING EVER, ONLY MATTHEW MORALES WILL COMMIT.

## What this is

Dungeoneer is a 2D isometric dark-fantasy roguelike in Go on Ebiten v2.8. Real-time tile combat, procedurally generated floors, item-gated abilities, and NPCs that ascend into the run's final boss. Single-player, offline. Source lives in `src/` (~24K lines of Go); the `dungeoneer` Go module sits there too.

## Current state — last updated 2026-09-13

- **Phases 1, 2, 3: complete.** Run loop, combat depth (6 enemy roles, status effects, multi-phase boss), NPCs & dialogue (room-tag placement, branching JSON trees, Varn arc through phase 2 + boss).
- **Phase 4: complete.** Ability gating, 13 ability items, stat modifiers, gold economy, item quality tiers, loot refinement, chest variants, RunState serialization, mid-run save/load.
  - **Coordinate unification: root cause fixed 2026-10-05, ⚠️ playtest open.** Attack/spell logic and visuals now share one world frame and one ground projection (`src/coords`); `BodyDX/BodyDY` are gone. See the top section of `plans/OFFSET_UNIFICATION_PLAN.md`. Wall-collision anchor and interaction-prompt anchors are the remaining un-migrated offsets.
- **Phase 5: complete.** NPC Phase Tracker, Varn arc (4 phases + boss fight with pre/post dialogue), boss selection engine, hub NPC quarter (Varn appears in hub after first meeting).
- **Phase 6: implemented, ⚠️ UNTESTED.** Code is written and unit-tested (46 tests pass) but manual testing per `design-docs/test-cases.md` T1–T9 has not been done. See manual test plan in session context.
  - 6A: MetaSave v1 (`CompletedRuns`, `TotalDeaths`, `TotalRemnants`, `LoreUnlocked`, `HubState`, `Upgrades`, `Betrayed`), milestone system (4 milestones), toast UI.
  - 6B: `meta_flag_gte/equals` conditions, `SelectTree` NG+ branching (betrayed → ng{N} → phase), `varn_ng1/2/3.json` + `varn_betrayed.json` with new quest content, `set_betrayed` cross-run persistence.
  - 6C: Lore registry, 15 lore entries in `data/lore.json`, `unlock_lore` action, lore library UI, hub lore pedestal (milestone-gated), `NPC.OnInteract`.
- **Phase 7: complete.** 7A Echoes of Self (recorder, Wicked/Hero/Memory echo types, ghost tint, Echo Shrine UI). 7B Living Dungeon AI (BehaviorTracker, PlayerProfile, DungeonMood inference, adaptive GenParams, dungeon whispers).
- **CR1 Combat Overhaul: complete (2026-07-06).** A parallel, non-phase-numbered rewrite — see `plans/COMPLETED/CR1-combat-overhaul.md`. Full GW1-style artifact-driven combat: decoupled `src/combat/` engine (zero Ebiten deps), 23 artifacts across 6 domains, 14 verified builds (≥90% survival), standalone benchmarker, artifact library + loadout UI, bespoke skill visuals. Runs behind `src/dev_settings.json` → `use_legacy_combat` toggle; both paths are safe. This was the real focus of the last several sessions even though `plans/_QUEUE.md` had marked it (and moved past it) prematurely on 2026-06-29 — the queue has now been corrected to reflect its true 2026-07-06 completion.
  - **Benchmarker overhaul (2026-10-07): the "≥90% survival" figure above is from the old simulator.** The benchmarker now models continuous enemy pressure, mana, range and no mid-run leveling, and under it 6 of the 14 builds die at their own floor. Run `go run ./cmd/benchmarker --check` from `src/` after any combat change (baseline in `src/cmd/benchmarker/baseline.json`; `--update-baseline` after an intended change). See the 2026-10-07 row in `plans/COMPLETED/CR1-combat-overhaul.md`.
- **Active: Void Rift VFX pilot (in progress, ~1/7 tasks).** A new Kage-shader visual-effects pipeline, piloted on two new CR1 void-domain artifacts (`void_rift_catalyst`, `voidbound_pendant`) rather than retrofitted onto existing spells. Spec + task-by-task implementation plan live under `docs/superpowers/specs/2026-07-26-void-rift-vfx-pilot-design.md` and `docs/superpowers/plans/2026-07-26-void-rift-vfx-pilot.md` (tracked as the Active plan in `plans/_QUEUE.md` despite the nonstandard location). Only Task 1 (`src/spells/vfx_shaders.go` — shader primitives) is done; the artifacts are not yet registered in `src/combat/skills.go`/`src/items/load.go`, no visuals are wired into the game layer, and no dev-menu test entry exists.
- **W1 Web + desktop builds: in progress (2026-10-08), ⚠️ manual playtest open.** One codebase now builds the Windows exe and a Chrome (WASM) bundle. Read-only data is embedded and read through `src/gamedata` (disk first, embedded fallback); saves go through `src/storage` (files on desktop, `localStorage` on web). `build_web.ps1` at the repo root builds `dist/web`; `go run ./cmd/webserve` from `src/` serves it. Verified in headless Chrome: boots, loads the hub from embedded data, options persist across reload. **Not verified:** walking and entering the hub portal in the browser (synthetic key input turned the player but did not move it — unknown whether that is the test harness or a real problem), a full run, echoes, CI. See `plans/W1-web-desktop-deploy.md`.
- **AI1 Enemy senses and telegraphed attacks: in progress (2026-10-08), ⚠️ never seen in-game.** Regular enemies now notice the player by sight (range + line of sight) or hearing, run idle → noticing → engaged → searching → returning (`src/entities/perception.go`), and wind up every attack before it lands (`src/entities/attack.go`); cues are drawn in `src/game/telegraph.game.go`. Bosses and echoes are untouched and still use `BasicChaseLogic` / `CombatCheck`. Unit-tested (`go test ./entities/`), but no agent has launched the game since: the cues, the feel and the difficulty are unchecked. Known balance shifts: melee hits about half as often as before (a double-counted timer is gone), swarm enemies now deal damage where they dealt none, biome casters now cast fireballs. See `plans/AI1-enemy-senses-telegraphs.md` (Phase 5 playtest table). AI2–AI4 (tactics, per-monster character, Living Dungeon hooks) are not drafted.
- **PT1 Playtest fixes: in progress (2026-12-04), ⚠️ human playtest open.** A bot (`-autoplay`, `src/game/autoplay.go`) now plays real runs and saves screenshots; use it to watch any gameplay change. It showed that every real run started with **no abilities** (nothing ever filled `MetaSave.ArtifactCollection`); fixed with starter artifacts plus discovery on pickup, along with 13 other bugs and feel fixes (upgrades applied twice, floor skipping, monsters attacking through dialogue, doors, boss camera, healing). Difficulty is probably too low now. Third pass, same day: a targeted fireball or arcane bolt now homes on its target and its damage lands on impact, not at cast (`src/game/pending_hits.go`, `Monster.PendingDamage` / `Doomed()`); unit-tested and bot-run, not watched by a human. See `plans/PT1-playtest-fixes.md`.
- **FP1 Fun pass: in progress (2026-12-04), ⚠️ human playtest open.** Three of Matthew's five requests. (1) Enemy pressure: melee enemies charge, a hit or alerted enemy calls nearby ones, ranged enemies match the player's reach, and regular-enemy HP/damage scale harder (`enemyHPBase` etc. in `src/game/encounters.go`). (2) Rooms are dressed with props and lit per tile by braziers and the player's own light (`src/game/decor.game.go`, `lighting.game.go`). After Matthew's first playtest the lights were thinned out, moved against walls and made walkable; statues still block. (3) Each floor has a stair down to a vault, a small separate level with a gold chest and guardians or lore (`src/game/vault.game.go`); after Matthew's playtest it is no longer a room on the floor's own grid, and per-level state is swapped by `swapVaultSide`. Difficulty numbers come from bot runs only. Known open: a bot stall in a boss-room doorway on floor 7, not reproduced since (bug report with leads at the end of `plans/PT1-playtest-fixes.md`). See `plans/FP1-fun-pass.md`.
- **VP1 depth pass: implemented 2026-12-04, ⚠️ human playtest open.** Drawing only, all in `src/game/depth.game.go`: contact shadows at wall feet, blob shadows pushed away from lights, torch glow, outer walls two cells high with walls in front of the player faded, a parallax far floor and fog below the level, hit hops, death tosses and loot pops. Off in the hub and dev full-bright (`depthOn`). The player's targeted fireball also arcs (`Fireball.ArcLift` in `src/spells/fireball.spells.go`); every projectile that can miss stays flat on purpose. **Phase 2 (spells) is done for Lightning Strike, Lightning Storm, Fractal Bloom and Chaos Ray** (2026-12-04, seen in bot screenshots only): a spell can light the floor (`spells.Glower`, `addSpellGlows` in `lighting.game.go`) and leave a fading scorch (`spells.GroundMarker`, `groundMarks`); shared helpers in `src/spells/polish.spells.go`. **Since 2026-12-05 every other spell and artifact skill also lights the floor and, where it strikes, leaves a mark** (`src/spells/polish_glows.spells.go`), with nothing redrawn. **Matthew approved the first four in play, and fireball, arcane spray, fractal canopy, the slash combo and the grapple were redrawn to match the same day** (bot screenshots only; grapple drawing is `src/game/grapple.game.go`; shared `spells.DrawSoftDot`, `fillGroundFan`). The artifact skills are still lit but not redrawn. The cast flash and shaders of `plans/VP1-spell-menu-polish.md` are not started.
- **VP1 Phase 3, menus and HUD: implemented 2026-12-05, ⚠️ human playtest open.** Every menu, panel and the HUD share one look, the package `src/ui/skin` (stone panels, bronze frame, the Go fonts compiled in; no debug font left outside developer tools). Health and mana are glass orbs, the skill bar is a framed belt. The hero panel is gone: `src/ui/inventory.go` is one "Character" screen (hero, paper doll, pack), opened by `I` or `H`. Escape now closes the open thing and only opens the pause menu when nothing is open (`handleEscape` in `src/game/handlers.game.go`); the wheel and clicks over a floating panel no longer reach the world (`uiHasPointer`). `-ui-shots <dir>` (`src/game/uishots.go`) saves a screenshot of every screen. Seen in those screenshots only. Not done: panel open/close animation; the main menu was left as it is on purpose.
- **HP1 Hub polish: Phase 1 implemented 2026-12-04, ⚠️ human playtest open.** The hub is now lit and gets the depth pass (`lightingOn` / `depthOn` are on in the hub even though it sets `FullBright`), with its own ambient (`hubAmbientLight`), campfires placed in code by `lightHub` in `src/game/hub.go`, and the portal as a violet light. A `Campfire` or `Portal` sprite in any map is now a light (`isLightProp`). Zoom resets to 1.5 on entering the hub. **Since 2026-12-05 the hub is a camp built in code** (`src/game/camp.game.go`, "the Threshold"): a ledge over the void with a central fire and four places (Descent/portal, Empty Thrones, Still Pool, and the Library, where the Oracle NPC opens the lore library), dressed from the meta save (a grave per death, fires per completed run, a light per milestone). `useCampHub` in that file switches back to the hand-built `levels/hub.json`. Hub people are placed through `g.hubSpot`. Seen in bot screenshots only; not walked by anyone. See `plans/HP1-hub-polish.md`.
- **LR1 Lore in the game: systems half implemented 2026-12-05, ⚠️ human playtest open.** Each floor has up to two lore objects (an inscribed stone or hanging remains) that glow until read; `[E] Read` opens the entry in a reader panel on the spot and unlocks it, and the world waits while it is open (`src/game/lore_objects.game.go`, `src/ui/lore_reader.go`). A vault or dialogue unlock opens the same reader. A lore object is an `entities.NPC` with `OnInteract`, not a tile prop. Seen in one bot run's screenshots. Not started: about 40 more entries (the agent drafts them from `design-docs/lore/`, Matthew approves), bestiary and artifact pages, library polish. See `plans/LR1-lore-in-game.md`.
- **SY1 Skill synergies: implemented 2026-12-05, ⚠️ human playtest open.** A skill leaves a mark on the target (Burning, Charged, Hexed, Staggered, Rooted, Exposed) and a skill of the next domain in the ring detonates it (Overload, Collapse, Rend, Entangle, Wildfire, Ambush). Rules and numbers are in `src/combat/synergy.go`; the game shows the mark's name over the target and the detonation's name on the hit, and deals Collapse and Wildfire to nearby enemies (`src/game/synergy.game.go`). Matthew approved the table as drafted, but it had gaps the agent filled and he has not yet seen: **fireball now leaves a burn**, any rooting skill leaves Rooted, Entangle roots the target, auto-attacks never detonate, the knight's starter kit has no pair. The benchmarker has `--primers` and four `synergy_*` scenarios; the baseline was rewritten (25 scenarios; the 21 old ones moved by under 3%). See `plans/SY1-skill-synergies.md`.
- **KN1 Knight melee, character animation, blink fix: implemented 2026-12-05, ⚠️ human playtest open.** Sprites are still single images but now move: `entities.Anim` (walk hop and lean, breathing, turning, wind-up crouch, lunge, recoil, hit flash, cast) applied at draw time only (`src/game/pose.game.go`), plus afterimages for dash and blink. Blink no longer drags the player back along a stale click path (the cause of "blinks into walls"). Melee: the engine's automatic swings are now drawn, swings lunge and hit-stop, the combo's third hit staggers enemies out of their wind-up, and a swing out of a dash is a long "dash strike" (`src/game/melee.game.go`). Nothing in `src/combat` changed. The knight is still only selectable from the dev menu. See `plans/KN1-knight-melee-and-animation.md` (it lists six decisions Matthew has not seen).
- **QS1 Quest system: design only (2026-12-05), ⚠️ waiting on Matthew.** Nothing is built. `plans/QS1-quest-system.md` holds the agent's rulings on the conflict between the game's text and `design-docs/lore/` (the lore folder wins; Varn's dialogue trees are to be rewritten from `characters/varn.md`), a quest shape in five beats whose entries never close, and a quest set for Varn and the five minor souls. No meter or score of any kind. Matthew approved the log's layout only; he has not read the rulings or the quest set. No quest content, dialogue rewrite or lore change goes into the game before he approves the text. Start from `plans/QS1-HANDOFF.md`.
- **OB1 The First Arrival (onboarding): designed and planned 2026-12-05, nothing built.** A new save is taught by the Oracle in the hub and in a room under the fire (the Proving Ground), earning its starter artifacts lesson by lesson; after the first ended run that room becomes a practice and damage-measuring room. Also first-time lines on floors, a Marks page in the pause menu, and a rescue for a player stuck in a wall. Matthew approved the design and its 30 test cases. Teaching follows his four rules: staged in the world and required, never a popup. Design: `docs/superpowers/specs/2026-12-05-first-arrival-onboarding-design.md`; plan: `plans/OB1-first-arrival.md`.
- **Fun pass, remaining request.** `plans/LG1-level-generator-rework.md`: options only, waiting on Matthew saying what is wrong with today's floors.
- **Phases 8–10: not started.** Item sets, hub shop/upgrades, polish, additional NPCs, Abaddon. (`8A-item-sets.md` was briefly and incorrectly marked Active in the queue while still in drafted-only state; corrected — it's queued, not started.)

> **Housekeeping note:** as of 2026-09-13, everything since commit `b02d69b` (2026-07-05) — the rest of the CR1 playtest-fix work plus the entire Void Rift pilot — was sitting uncommitted in the working tree. Verify a clean commit exists before starting new work; don't assume `git log` reflects the true state of `src/`.

## Where to look (by task type)

| Task type | Read this first |
|---|---|
| Coordinate, hit detection, render offset | `src/coords/worldpos.go` (package doc), `src/game/worldspace.go`, `plans/OFFSET_UNIFICATION_PLAN.md` |
| Add or modify an ability/item | `design-docs/ability-items.md`, `src/items/load.go`, `src/entities/player.go` (`RefreshAbilities`, `EquipStarter`) |
| Skill synergies (marks, detonations) | `plans/SY1-skill-synergies.md`, `src/combat/synergy.go`, the skill-activation block of `src/combat/engine.go`, `src/game/synergy.game.go`, `ui.SynergyLine`. The engine knows one target, so a mark belongs to the current target and the adapter clears it on a target switch; area detonations are an `EventDetonation` the game layer and the simulator carry out. A skill that runs outside the engine must report its hits with `g.noteExternalHit`. After any change run `go run ./cmd/benchmarker --check` and compare `--primers`. |
| Projectile skills (damage that lands on impact) | `src/game/pending_hits.go`, the `EventDamageDealt` case in `src/game/new_adapter.go`, `spells.Homer`. The engine deals damage at cast; the game layer holds a projectile skill's damage until its homing projectile lands. Feed the engine `HP - PendingDamage`, skip `Doomed()` monsters in any new target picker, and resolve or drop pending hits wherever monsters change level or are discarded. |
| NPC or dialogue work | `design-docs/dialogue-system.md`, `src/dialogue/`, `src/dialogues/*.json`, `src/game/npc.game.go`, `src/game/npc_data.go` |
| Enemy AI (senses, alert states, attack wind-ups) | `src/entities/perception.go`, `src/entities/attack.go`, `src/entities/*.monster.go`, `src/game/telegraph.game.go`, `plans/AI1-enemy-senses-telegraphs.md`. Regular enemies only; never call `BasicChaseLogic` or `CombatCheck` from a regular behaviour (they double-count the attack timer and are kept for bosses and echoes). |
| Boss / Varn arc | `design-docs/boss-system.md`, `src/entities/varn_boss.go`, `src/game/boss.game.go` |
| Lore objects on floors, the lore reader | `plans/LR1-lore-in-game.md`, `src/game/lore_objects.game.go`, `src/game/lore.go`, `src/ui/lore_reader.go`. Call `g.readLore(id)` to unlock and show an entry at once, `g.offerLore(id)` when a dialogue or fade has the screen. Object placement depends only on the floor seed; the entry an object holds does not. |
| Room decoration, torch lighting, stair vaults | `plans/FP1-fun-pass.md`, `src/game/decor.game.go`, `src/game/lighting.game.go`, `src/game/vault.game.go`. Props are tile sprites with ID prefixes `prop_light_`, `prop_statue_`, `floor_decal_`; only statues block movement; placement must depend only on the floor seed, because a resumed run regenerates its floor from that seed. Anything that belongs to one level (a new entity list, a per-level flag) must be added to `levelSide` and `swapVaultSide` in `vault.game.go`, or it will follow the player between the floor and its vault. |
| Character motion (walk, breathing, recoil, lunge), afterimages | `src/entities/anim.go`, `src/game/pose.game.go`, `plans/KN1-knight-melee-and-animation.md`. Drawing only: never read `Anim` or `Pose` in game logic. Start a motion with `Anim.Lunge` / `Recoil` / `Hit` / `Casting`; `updateAnims` already detects hits and strikes. |
| Melee feel (hit-stop, stagger, dash strike, automatic swings) | `src/game/melee.game.go`, `handleSlashCombo` in `src/game/spells.game.go`, `spells.SlashComboHits`, `entities.Monster.Stagger`. A teleport must go through `teleportPlayerBodyTo`, which drops the walk under way. |
| Menus, panels, HUD look; adding a screen | `src/ui/skin/` (`Panel`, `PanelTitled`, `Slot`, `Button`, `Text`, `Wrap`, `Hints`, `Icon`), `src/ui/inventory.go` as the worked example, `plans/VP1-spell-menu-polish.md` Phase 3. Never use `ebitenutil.DebugPrint` or a bare `vector` rectangle in a player-facing screen, and never make an image inside `Draw`. Hit tests and drawing must read the same rect function. A new modal screen must be added to `modalOpen` in `src/game/handlers.game.go` (so Escape closes it and not the pause menu), a new floating panel to `uiHasPointer`, and a step to `src/game/uishots.go`; check the result with `-ui-shots <dir>` run from an empty directory. |
| Shadows, glow, wall height and fade, the void backdrop | `src/game/depth.game.go` (constants at the top), `plans/VP1-spell-menu-polish.md` Phase 1. A wall is only drawn tall if `wallMayBeTall` says its upper cell covers no open tile; project every point with `groundToScreen`, never a constant. |
| Level generation / biomes / room tags | `design-docs/biome-system.md`, `design-docs/room-tagging.md`, `src/levels/generate64.go`, `src/levels/room_tagger.go`, `src/game/biome.go` |
| Pathing / FOV / movement | `src/pathing/astar.go`, `src/fov/`, `src/movement/controller.movement.go`, `src/collision/box.collision.go` |
| Loading data files, saving, web build | `src/gamedata/gamedata.go`, `src/storage/doc.go`, `src/embed.go`, `plans/W1-web-desktop-deploy.md`. Never call `os.ReadFile`/`os.WriteFile` directly for game data or saves: it breaks the browser build and the lone exe. New data directories must also be added to the `go:embed` line in `src/embed.go`. |
| Watching the game play / checking a gameplay change | `plans/PT1-playtest-fixes.md` (the `-autoplay` bot; run it from an empty directory so it does not write to the real save), `src/game/autoplay.go` |
| Quests, the quest log, which lore is canon | `plans/QS1-HANDOFF.md`, `plans/QS1-quest-system.md` ("What the quests have to say" and the rulings), `design-docs/lore/`. The lore folder is the source of truth and is Matthew's: propose edits, do not make them. |
| Phase planning, what's next | `design-docs/roadmap.md` |
| Test scenarios / acceptance | `design-docs/test-cases.md` |

## How agents pick up work

Work is chunked into **plans** under `plans/`. One plan = one branch = one bounded scope. An agent never needs to load the whole repo — the plan tells them what to read, what to touch, and what to leave alone.

To start a session: read this file, then `plans/_QUEUE.md`, then the **Active plan** named there. Follow `plans/_PROTOCOL.md` for the start-and-end ritual. Build must pass on every commit.

When the active plan is empty, promote the top-priority queued plan. When a session's work is incomplete, leave the unchecked boxes and append to the plan's progress log so the next agent resumes cleanly.

## Working contract

- **Engineering principles:** `.github/agents/instructions.md`. Performance-first, surgical edits, no per-frame allocations in hot paths, idiomatic Go.
- **Bound your scope.** Each plan has a **File envelope: Touched / Forbidden**. Do not modify forbidden files even if it would be convenient. Out-of-envelope changes go in **Open questions**, not the diff.
- **`OFFSET_UNIFICATION_PLAN.md` is the prototype** for the plan format and predates the `plans/` directory. It is followed under the same conventions and treated as a concurrent in-flight plan.
- **End every session by updating the active plan doc.** The next agent reads it cold; if your reasoning isn't in the progress log or "What was NOT changed (intentional)" section, the context is gone.
- **No tests exist yet.** Adding `_test.go` for pure-logic packages (`coords`, `pathing`, `levels/room_tagger`, `entities/effects`) is the highest-leverage thing you can do for AI maintainability — it's the only feedback loop available without launching the game.

## Coordinate invariant (do not violate)

There is one logical frame — **world space**: tile `(x, y)` covers `[x, x+1) × [y, y+1)` on the ground. All game logic compares world points with each other and never adds an offset.

- An entity's stored position (`InterpX/InterpY`, `Pos()`) is the origin corner of its cell. Its location for combat is `Pos().BodyCenter()` (`+0.5, +0.5`, the middle of the cell). Use that for every distance check, hit test and spell origin. Never raw `TileX/TileY` (lags during interpolation) and never raw `InterpX/InterpY`.
- Cursor: `g.cursorGround()` for floor targets, `g.cursorAim()` for anything aimed at a body (`src/game/worldspace.go`).
- Drawing a world point: `coords.GroundToIso` (floor) or the same minus `coords.BodyHeightPx` (on a body). In `spells/` that is `groundIso` / `bodyIso`; in `game/` it is `groundToScreen` / `bodyToScreen`.
- `ToIso` / `cartesianToIso` are **sprite blit origins**, not point projections. Use them only to blit tile-sized cells.
- If something does not line up, one side is not in world space. Do not add a constant. The package doc in `src/coords/worldpos.go` is authoritative; `plans/OFFSET_UNIFICATION_PLAN.md` (top section) records why.

## Build & run

- `cd src && go build ./...` must pass before any commit.
- `src/build_and_run.bat` builds and launches on Windows.
- Web: `.uild_web.ps1` from the repo root, then `cd src && go run ./cmd/webserve` and open `http://localhost:8080`. `GOOS=js GOARCH=wasm go build .` from `src/` must keep passing.
- Tests: none yet. Add them as you change pure-logic code.

## Files to keep current

- This file (`CLAUDE.md`) — current phase status and the "where to look" table.
- `README.md` — public-facing status, feature checklist, bug bounties.
- `design-docs/roadmap.md` — phase planning and `Last updated` date.
- `plans/_QUEUE.md` — active and queued plans. Always reflects reality.
- `OFFSET_UNIFICATION_PLAN.md` — progress log for the in-flight refactor.

If those agree, an agent starting cold can be productive in one session.

# Coding Agent Standards

These rules apply to all coding work across the project. Follow them in every session.

## Commit Discipline

- Atomic commits: one logical change per commit.
- Commit messages: imperative mood, under 72 chars for the subject line. Body explains WHY, not WHAT.
- Always commit and push before marking work as complete. Unpushed work does not count.
- Never force-push to main/master. Feature branches only.
- Never skip pre-commit hooks (`--no-verify`). If a hook fails, fix the issue.

## Branch Naming

- Feature: `feature/<issue-number>-<short-description>`
- Bugfix: `fix/<issue-number>-<short-description>`
- Chore: `chore/<short-description>`
- Always branch from the latest main. Rebase before PR if behind.

## Pull Requests

- Title: short, under 70 characters.
- Body: summary of changes, test plan, and link to the GitHub issue.
- One PR per issue. Do not bundle unrelated changes.
- All CI checks must pass before requesting review.

## Tool Usage

### RTK (Rust Token Killer)

RTK runs transparently via a PreToolUse hook. You do not need to invoke it manually.
If `rtk --version` fails or returns unexpected output, stop and report.

### LSP

Use LSP for code navigation: go-to-definition, find-references, hover info.
Enabled via `ENABLE_LSP_TOOL=1`. Available for Python (pyright), Go (gopls), TypeScript.

### jcodemunch

Use for structural code queries: symbol search, file outlines, blast radius analysis.
Must run `index_repo` before queries return results for a repo.

### jdocmunch

Use for navigating large markdown docs by section rather than reading entire files.
Must index the repo or directory first via `doc_index_repo` or `index_local`.

## Memory and Knowledge Graphs

Before asking clarifying questions, check these sources in order:

### claude-mem (cross-session memory)

Search prior session context via the `mcp__plugin_claude-mem_mcp-search__*` tools:
1. `search(query)` → get index with IDs
2. `timeline(anchor=ID)` → surrounding context
3. `get_observations([IDs])` → full details

### graphify knowledge graphs

Query in this order (most specific to broadest):
1. **Project-local**: `./graphify-out/` — repo-specific code and docs
2. **Wiki graph**: `~/workspace/data-worklog/graphify-out/` — Partseeker docs, ADRs, domain knowledge
3. **Supergraph**: `~/workspace/.partseeker-supergraph/` — cross-repo relationships

Start with `GRAPH_REPORT.md` for god nodes and community structure.

### When to ask the user

Only ask if the answer is genuinely not in memory or graphs. When you do ask, state what you already checked.

## Code Standards

Follow the standards in `core/docs/standards/`. Key files:
- `code-quality.md` — structure, naming, dependencies
- `testing.md` — test coverage requirements
- `error-handling.md` — logging and error patterns
- `security.md` — input validation, auth, TLS
- `workflow-discipline.md` — how to approach work

Do not deviate from these standards without explicit user approval.

## Completion Protocol

When your task is done:
1. All tests pass.
2. All changes are committed and pushed.
3. Write a completion report to `completions/` in the worklog repo (if applicable).
4. Include: what was done, evidence of verification, any architectural escalations.

## Project-Specific Context

Load repo-specific overrides, paths, and conventions:

```
@.claude/repo-context.md
```

---

# Project Standards

## Language & Technology Defaults

- Prefer Go. Python 3 acceptable with strict type hints (mypy strict). TypeScript strict mode for frontend.
- When in doubt, choose the strongest type system available.
- AWS serverless over self-managed (SQS over Kafka, Aurora Serverless over self-hosted Postgres, Secrets Manager over Vault).
- Open source over proprietary at comparable quality.
- OpenTelemetry for observability. Structured JSON logging only.

## Behavioural Rules

- Propose test cases before writing implementation. Get approval.
- Before modifying existing code, run existing tests to confirm a passing baseline.
- When asked to "make it work" or "just get it done", do not skip error handling, logging, validation, or tests.
- If a required external dependency is missing (secrets manager, auth provider, log collector, CI pipeline), stop and flag it to the user. Do not work around it with placeholders or local substitutes.
- When generating files in a specific domain (API, database, auth), read the relevant pillar doc in `docs/standards/` first.
- Use conventional commits format for commit messages.
- Prefer small, reviewable changesets over large monolithic changes.
- State assumptions before acting. When ambiguous, present interpretations and ask — do not guess silently.
- Minimum code that solves the problem. No speculative features, premature abstractions, or error handling for impossible scenarios.
- Touch only what the task requires. Do not improve, refactor, or restyle adjacent code you were not asked to change.
- Close the loop: define verifiable success criteria before starting, run tests to confirm each step, do not mark done until verified.

## Critical Rules (always apply)

### Security

- Never hardcode secrets, tokens, keys, or connection strings. No exceptions. No "temporary" ones.
- Parameterised queries only. No string concatenation for SQL or NoSQL queries.
- Input validation at every boundary (API, queue consumer, file ingestion). Allowlists over denylists.
- Centralised auth middleware. Never check permissions inside individual handlers.

### Data Privacy

- Every data access must be scoped by tenant. No unscoped queries, no optional tenant filters.
- PII fields annotated in schema. PII masked in all log output.
- Soft delete with retention hooks. No hard deletes of user data without explicit policy.

### Testing

- No feature code merged without tests. Tests are not optional under time pressure.
- Every test suite must include: happy path, edge cases, error/failure conditions, auth enforcement, tenant isolation.
- Specifically test that user A cannot access user B's data.

### Error Handling

- No swallowed exceptions. Every catch block must handle, log, or re-throw.
- User-facing errors: generic, safe, no internal details. Internal errors: specific, contextual, actionable.
- Every log entry: structured JSON, correlation ID, timestamp, service name.

### MCP Server Safety

- All tools and integrations are read-only by default. Write, mutate, or destroy operations require explicit user approval and must be logged (who approved, what changed, which environment).
- AWS MCP must be read-only. Propose all changes as CloudFormation templates with a cost summary.
- Never create, modify, or delete cloud resources without explicit user confirmation. Describe what will happen, state the estimated cost, and confirm the target environment (dev/staging/prod) first.
- Cheapest viable option. Use the smallest resource that works. Flag costs before the user deploys anything.
- Tag every cloud resource and IaC template: `Project`, `Environment`, `CreatedBy: claude-code`.
- Read `docs/standards/mcp-safety.md` before any MCP server interaction that involves write operations.

## PR Merge Checklist

Before accepting any PR, run all three:

1. `/review-pr` — code review
2. `/security-review` — security review
3. `/simplify` — code simplifier

## Detailed Standards

Read the relevant file before working in that domain:

- [Security](docs/standards/security.md)
- [Data Privacy & Tenant Isolation](docs/standards/data-privacy.md)
- [Secrets Management](docs/standards/secrets.md)
- [Testing](docs/standards/testing.md)
- [Error Handling & Logging](docs/standards/error-handling.md)
- [Observability](docs/standards/observability.md)
- [API Design](docs/standards/api-design.md)
- [Database](docs/standards/database.md)
- [Code Quality](docs/standards/code-quality.md)
- [Scaffolding & External Dependencies](docs/standards/scaffolding.md)
- [MCP Server Safety](docs/standards/mcp-safety.md)
- [Workflow Discipline](docs/standards/workflow-discipline.md)
