---
id: FP1
title: Fun pass — enemy pressure, lit and dressed floors, stair vaults
status: in-progress
last-touched: 2026-12-04
---

# Plan: Fun pass — enemy pressure, lit and dressed floors, stair vaults

Three of Matthew's five fun-pass requests (see the end of `PT1-playtest-fixes.md`), done in one session on 2026-12-04 and kept in one plan to save budget. The other two (spell and menu polish; lore in the game) and the second half of request 1 (skill synergies) are not started.

## Goal

Make a run something a build has to answer, and make the floors worth looking at and exploring: enemies that reach and shoot back at a ranged player, rooms lit by fire and dressed with props, and a staircase on each floor leading to a sealed side room with a reward.

## Scope

In: regular-enemy movement, alerting and reach; regular-enemy HP and damage scaling; room decoration; per-tile dynamic lighting; one stair-linked vault per floor; the playtest bot's handling of vaults.

Out: skill and artifact changes, the benchmarker, bosses and echoes, healing constants, the level generator's layout (one determinism fix aside), spell and menu visuals.

## File envelope

**Touched**
- `src/entities/monster.go`, `perception.go`, `attack.go`, `swarm.monster.go`, `ranged.monster.go`, `caster.monster.go`, new `pressure_test.go`
- `src/game/encounters.go` (scaling constants), `game.go` (fields, two calls), `hub.go` (floor setup calls), `draw.game.go`, `render_collect.game.go`, `npc.game.go` (one avoid entry), `autoplay.go`
- new `src/game/decor.game.go`, `lighting.game.go`, `vault.game.go`, `decor_test.go`
- `src/levels/generate64.go` (sort in `connectKNN`), new `levels/determinism_test.go`

**Forbidden / untouched**: `src/combat/`, `src/cmd/benchmarker/`, bosses, echoes, `src/spells/`, `src/ui/`, `src/hud/`.

## Acceptance criteria

- [x] `go build ./...`, `go test ./...`, the wasm build and `benchmarker --check` pass.
- [x] The bot takes real damage with a ranged build and builds differ in outcome.
- [x] Decoration never cuts a floor in two and is the same for the same seed (tests).
- [x] The vault is a separate level reachable only by its stair, and the bot enters, loots and leaves it.
- [ ] Human playtest of all three parts (see Open questions for what to look at).

## Part 1 — Enemy pressure

The finding from PT1: a mage that out-ranges (8 tiles) and out-walks (5 tiles/s against about 2) every enemy is never touched, so no build choice matters.

| Change | Where | Knob |
|---|---|---|
| **Charge.** An engaged melee enemy more than 3 tiles from the player moves at double speed, then drops to its normal pace so the wind-up can still be side-stepped. Ranged and caster enemies do not charge. | `monster.go` `charging`, `chargeTicks`; `swarm.monster.go` | `chargeMinTiles`, `chargeMinTicks` |
| **Call out.** An enemy that is hit, or that notices the player by itself, alerts every regular enemy within 7 tiles that has a clear line to it. An alerted enemy does not call out in turn, so it does not chain across the floor. One-shot kills stay silent. | `perception.go` `SpreadAlerts`, called once a tick from `game.go` | `packAlertRange` |
| **Reach.** Ranged and caster enemies fire from 8 tiles (were 6 and 7), see 10 (was 9), and projectiles fly at 12 tiles/s (was 9). | `ranged.monster.go`, `caster.monster.go`, `perception.go`, `attack.go` | `AttackRange`, `monsterProjectileSpeed` |
| **Scaling.** Regular-enemy HP is base × (1.25 + 1.0·d) and damage base × (1.25 + 0.75·d), d = 0 on floor 1 to 1 on the last. Was 1.0 + 0.5·d and 1.0 + 0.3·d. | `encounters.go` | `enemyHPBase`, `enemyHPRamp`, `enemyDmgBase`, `enemyDmgRamp` |

Bot results, full 7-floor runs unless stated (damage taken is gross, before healing):

| Build | Before this plan | After the three mechanisms | After scaling as well |
|---|---|---|---|
| Starter mage | 0–78 over 3 floors | 65 over 3 floors | won on 23/140 HP (483 taken); won on 142/150 (262); died on floor 2 (183); two runs reached the dead boss with 366 and 388 taken |
| Iron Flurry (melee) | — | 109 over 3 floors | died on floor 4 (679 taken); won after finding a blink (438) |

So the mechanisms alone were not enough: enemies arrived but did not hurt. With the scaling change the same two builds now end runs anywhere from a comfortable win to a floor-2 death.

## Part 2 — Lighting and decoration

- **Decoration** (`decor.game.go`): a room gets zero to two lights set against its walls (four in the boss arena), at most one standing prop and 0–2 floor marks, from a per-biome set built from sprites already in the sheet; the counts and the reason for them are in the progress log's first "Playtest fix" row. Props are ordinary tile sprites with ID prefixes `prop_light_`, `prop_statue_` and `floor_decal_`. Statues block movement and sight (cover); lights and floor marks block nothing. A statue only goes on a tile whose eight neighbours are open floor, which is why it cannot cut the floor in two. Placement uses only the floor seed.
- **Lighting** (`lighting.game.go`): every visible tile is drawn at ambient + the player's own light + whatever light props reach it, as a colour multiplier on floor, walls, props, items, chests, monsters and NPCs. Fire is warm, the moss biome's rune stones are cold blue, lights flicker. Which tiles a light reaches is computed once per level with walls and props casting shadow; per frame there is no allocation. Remembered-but-unseen tiles keep the flat fog dimming. The hub and dev full-bright mode are unlit. Knobs: `ambientLight`, `torchRadius`, `playerLightRadius`, `playerLightPower`, `lightColor`.

## Part 3 — Stair vaults

`vault.game.go`. One room on each floor (never the spawn room or the boss arena) has a spiral stair. Stepping on it fades to the vault: a small level of its own, one to three rooms in a row, holding a gold chest in the last room and either guardians (two ambushers; an elite and a ranged enemy from floor 3) or, 40% of the time while any lore is still locked, a lore entry that unlocks on entering. The stair back is where the player arrives; it is inert until they step off it.

**A separate level, since Matthew's playtest.** The first version carved the vault into unused rock on the floor's own grid. Matthew: a room that takes up space on the same map makes the game feel flat, and a staircase leading to a room on the same floor makes no sense. The vault is now its own `levels.Level` (`newVaultLevel`, 30×16 with rock around it). Only one level is live at a time. Everything that belongs to a level and must not cross (monsters, drops, chests, NPCs, enemy projectiles, fog of war, sight walls, the exit, the boss and its room, the event room) is held in a `levelSide` and exchanged with the game's own fields by `swapVaultSide` when the player takes the stair; spells in flight and the current target are dropped. The floor above stands still while the player is below. Lighting rebuilds itself for whichever level is live. The run is saved only on entering a floor, so no save holds a player in a vault.

This is the per-level storage the first version avoided. It is deliberately not built on `switchLayer`/`LayeredLevel`, which belong to the level editor and throw away monsters and drops on every switch; `currentWorld` still points at the floor alone. If multi-level floors are wanted (see `LG1-level-generator-rework.md`, option C), `levelSide` is the piece to generalise: a list of sides in place of one `away`.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-04 | Part 1 | done, unplaytested | Charge, call-out, reach, scaling. 6 new tests in `entities/pressure_test.go`. |
| 2026-12-04 | Part 2 | done, unplaytested | Decoration and lighting. Seen in bot screenshots. |
| 2026-12-04 | Part 3 | done, unplaytested | Vaults; bot enters, opens the chest and leaves on every floor of three runs. |
| 2026-12-04 | Fix | done | **Floor generation was not repeatable.** `connectKNN` returned edges in map order, so one seed built a different floor each time and a resumed run came back on a different layout from the one saved. Edges are now sorted; `levels/determinism_test.go` guards it. |
| 2026-12-04 | Playtest fix | done, re-playtest open | **Matthew played Part 2: lighting looks good, but there were too many torches, placed haphazardly, and they blocked movement.** Lights no longer block. Each goes on a floor tile with a wall directly beside it, nearest a room corner, never in or beside a doorway (`canHoldLight`, `lightSpot` in `decor.game.go`). One per room, a third of smaller rooms left dark, two in rooms of 140+ tiles, four in the boss arena, and none within `lightSpacing` (10) tiles of another. About 18 per floor, down from roughly one to four per room. Standing props cut to at most one, in half of the rooms of 60+ tiles; they still block. The vault light follows the same rule. Tests updated: lights are walkable, against a wall and spaced. Seen in bot screenshots only. |
| 2026-12-04 | Playtest fix | done, re-playtest open | **Vault moved to its own level** (see Part 3) after Matthew's playtest. Tests rewritten: `TestBuildVault_SeparateLevel` (floor untouched, every vault room reachable from the stair, walled, lit, same for a seed, more than one layout), `TestTakeStairs_SwapsLevelState`, `TestUpdateStairs_RoundTripNeedsSteppingOff`. Bot: handles the vault before the floor's room list, and steps off an inert stair (`stairGoal`); the stall that fixed is written up in `PT1-playtest-fixes.md`. `logStuck` added to the bot. |
| 2026-12-04 | Verification | done | Final build: `go build`, `go test ./...`, wasm build, `benchmarker --check` pass. Two full bot runs, both wins with no stall, each entering and leaving the vault on all seven floors: starter mage (200 damage taken) and the Iron Flurry loadout `ironbreaker_gauntlets,ember_mantle,quicksilver_talisman,soul_harvest,lifedrinker_robe,grave_reaper` (1,103 taken). One-, two- and three-room vaults all appeared. The bot logs "in the vault" only once the guardians are dead, so "monsters 0" on that line is expected. |

## What was NOT changed (intentional)

- Healing (`floorRestHealPct`, `levelUpHealPct`): Matthew chose to leave it.
- The benchmarker and `src/combat/`: untouched, baseline still passes. It still models constant pressure; the real game is now closer to that but nothing was re-measured against it.
- Enemy projectiles still aim at where the player is, not where they will be. A player who keeps moving is not hit by them; they punish standing still.
- Light reach is not recomputed when a door opens.
- Bosses, echoes: no charge, no call-out, no scaling change.

## Open questions

- **Difficulty is a guess.** The four scaling constants were set from seven bot runs. The bot aims perfectly and never dodges a wind-up, so a person may find it easier or harder. Floors 1–2 are still gentle for the mage in most runs.
- **The bot stalling on floor 7:** written up with leads and how to close it in `PT1-playtest-fixes.md` ("Bug report — the bot stops moving"). One stall found there was the bot and is fixed; the doorway stall was not reproduced and stays open.
- Charging has no visual cue of its own; the enemy simply moves faster.
- Standing props (statues) block sight for monsters and the player alike. Intended as cover, not playtested. Lights block nothing, so a monster, chest or the player can stand on one.
- A save made before this plan resumes onto a floor that now has props and a vault: a saved monster or the player could be standing on a prop tile.
- Vault guardians and the lore share are first guesses.
- The player can walk back up the stair mid-fight and the vault's guardians do not follow; equally, a floor monster chasing the player is left behind when they go down. Not decided whether that is a fair escape or a hole.
- The echo recorder does not know about levels: steps recorded inside a vault are stored as positions on the floor.
- The vault always uses the floor's biome sprites, three fixed layouts in a row, and the same fade as a floor change. See `VP1-spell-menu-polish.md` 1.7 for making the trip read as going down.
- `fov.BuildShadowImage` allocates a screen-sized image every call. It is not called by the game today; fix it before anyone uses it.
