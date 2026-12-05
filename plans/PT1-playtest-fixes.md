---
id: PT1
title: Playtest fixes and autoplay harness
status: in-progress
last-touched: 2026-12-04
---

# PT1 — Playtest fixes and autoplay harness

Started 2026-12-04 from Matthew's request: "good bones but not really fun to play and has a bunch of bugs".
The work was driven by actually running the game through a new bot (`-autoplay`) and reading its screenshots and logs.

## The autoplay harness

`src/game/autoplay.go`, enabled by flags in `src/main.go`. A bot plays from the main menu: starts a run, fights what it can see, opens doors, visits every room, descends, and logs each floor.

Run it from an **empty working directory** so its saves do not touch the real `src/meta.json` (data falls back to the embedded copy):

```
cd <empty dir>
<path>\dungeoneer.exe -autoplay -autoplay-shots shots -autoplay-shot-every 600 -autoplay-runs 2 -autoplay-speed 8
```

`src/autoplay.bat [speed] [runs]` does this for you: it rebuilds the game, runs the bot from a scratch folder under `%TEMP%`, and prints where the screenshots went.

Flags: `-autoplay-ticks`, `-autoplay-runs`, `-autoplay-speed`, `-autoplay-explore`, `-autoplay-shots`, `-autoplay-shot-every`. It prints per-floor HP/level/kills, `STUCK` when it stands still for 10 s, and average/max update and draw times on exit.

## What was found and fixed

| # | Problem | Fix |
|---|---------|-----|
| 1 | **Every real run started with no abilities.** Nothing ever wrote to `MetaSave.ArtifactCollection`, so the loadout screen was empty and `equipArtifactLoadout` replaced the starter gear with nothing. The whole CR1 artifact system was unreachable outside the dev menu. | `metasave.go`: every save owns `StarterArtifacts`; an untouched loadout is filled with them. `game.go` `discoverArtifact`: picking up an artifact in a run adds it to the collection for good (toast). |
| 2 | Permanent upgrades applied twice (return to hub, then run start), and again on every cancelled loadout. | `hub.go` `applyMetaUpgrades` rebuilds stats from the defaults; `StartRun` only opens the loadout, `launchRun` commits on confirm. |
| 3 | Pressing E repeatedly on the exit counted a cleared floor per press. | `advanceFloor` ignores presses while the fade is running. |
| 4 | Monsters kept attacking during dialogue, event choices and the floor fade; W/S moved the player behind the event panel. | `worldPaused()` in `game.go`; input guard in `handlers.game.go`. |
| 5 | Echo files: every death between two wins overwrote the same `run_N.json` and listed it again; evicting one deleted a file still listed. | Indexed by `RunCount`; list de-duplicated on load and on write. |
| 6 | Target-nearest (C) picked monsters through walls and walked the player across the map. | Only visible monsters. |
| 7 | Pathfinding ran twice a frame for the hover preview, searched the whole floor when the cursor was on a wall, and re-ran every tick while auto-attacking an unreachable target. | Goal early-out in `pathing/astar.go`; hover path cached; approach re-planned every 10 ticks. |
| 8 | Monsters killed by a damage-over-time effect gave no XP, gold, loot or kill. | `Monster.DiedFromEffect`, handled in the monster loop. |
| 9 | "+N Max HP" on items was shown and ignored. | `RecalculateStats` adds it. |
| 10 | Debug readout (FPS/camera) and spell debug text were always on screen, over the floor label. | Off by default; "FPS / Camera Readout" in the F12 dev menu. |
| 11 | Doors could only be opened by clicking them. | E opens/unlocks the nearest door; walking into an unlocked door opens it. |
| 12 | Boss intro left the camera on the boss. | Camera glides back to the player when the fight starts (`camRecenter`). |
| 13 | No healing anywhere in a run. | 25% max HP on descending; 40% HP and full mana on level-up, with a toast pointing at the stat points. |
| 14 | 640×480 window at 1× zoom. | 1280×720 at 1.5×. |

Tests: `src/game/playtest_fixes_test.go`. `go test ./...`, the wasm build and `benchmarker --check` pass.

## Open — needs Matthew

- **Artifact acquisition is my choice, not a documented design.** Starters owned from the start, the rest discovered by picking them up. Change `StarterArtifacts` / `discoverArtifact` if the intent was different (shop, quest rewards).
- **Difficulty is now probably too low.** Before the healing change the bot died on floors 4, 4 and 2; after it, it wins or reaches floor 7 having taken very little damage. The bot never dodges but aims perfectly from 8 tiles. `floorRestHealPct` (hub.go) and `levelUpHealPct` (progression.game.go) are the two knobs; enemy damage/HP is the other.
- Not checked by a human: boss camera return, door E/bump feel, the loadout screen with the starter artifacts.
- Fixed since (VP1 Phase 1, 2026-12-04): walls in front of the player are faded. Seen, not fixed: the kill-streak label overlaps its bar; audio is still a stub (the game is silent); locked doors unlock for free.

## Progress log — 2026-12-04, second pass (Matthew's feedback on the bot)

- Bot can be toggled in the F12 dev menu ("Autoplay Bot (uses real save)").
- Bot now walks to loot, blinks or dashes out of melee, and takes a build: `-autoplay-loadout id1,id2,...`. Its log line shows blinks, dashes and the current skill bar. It still does not use grapple.
- Game: loot is collected within 1.6 tiles in line of sight (`pickupItemsNear`), not only on the exact tile. An artifact found mid-run is equipped into the first free slot at once (`autoEquipArtifact`), so its skill appears on the bar.
- **Combat finding (not fixed): there is no pressure on a ranged build.** Three builds (starter, tank, nuker) each took 0–78 damage over three floors. The mage attacks from 8 tiles and moves at 4 tiles/s; regular enemies move at about 2 tiles/s and wind up before every hit, so they rarely arrive. The benchmarker's "continuous enemy pressure" does not exist in the real game. Until enemies can close, shoot back or force movement, build choices cannot matter. This is the first thing to fix in the combat/build work (it overlaps the undrafted AI2 tactics plan).
- **2026-12-04, later session:** the pressure finding above, level decoration and torch lighting, and stair side rooms are done in `FP1-fun-pass.md` (unplaytested). Still not started: skill synergies, spell and menu polish, lore in the game, a reworked generator.
- Requested by Matthew and **not started** (as of the second pass; see the line above for what has since been done): combat and build-system fun pass, spell and menu visual polish, putting the written lore into the game, staircases leading to side rooms (loot, encounters, quest or lore), level decoration and dynamic torch lighting, a reworked level generator. Each needs its own plan.

## Progress log — 2026-12-04, third pass (fireball damage before impact)

**Matthew's report:** a targeted enemy took a fireball's damage the moment it was cast, often died, and the fireball flew on and exploded on a far wall.

**Cause:** the combat engine deals damage the tick a skill fires; the projectile was a separate, straight-flying visual. Same for `arcane_bolt`, the mage's auto-attack.

**Fix (no change to `src/combat/` or the benchmarker):**

- `spells.Fireball` and `spells.ArcaneBolt` have a homing mode (`HomeOn`, the `spells.Homer` interface). A homing projectile steers to a destination, ignores walls and other bodies, and lands exactly on it. `spawnSkillVisual` turns it on whenever the cast has a target. Untargeted casts fly straight as before.
- New `src/game/pending_hits.go`. In `NewCombatAdapter.ProcessTick`, an `EventDamageDealt` that belongs to a projectile (a skill with `IsProjectile`, or the untagged auto-attack right after `EventAutoAttack`) is queued against the projectile spawned for it, not applied. `updateSpells` points each projectile at its target's `BodyCenter()` every tick (a dead target keeps its last position) and applies the hit, its death handling and its AoE/chain splash when the projectile lands, or after 90 ticks if it never does.
- `Monster.PendingDamage` holds the queued amount; the engine is fed `HP - PendingDamage`. `Monster.Doomed()` is true when the hits in flight will kill. A doomed monster is dropped as the target at once, the engine's heal-on-kill is applied at once, and no target picker (click, nearest, auto-acquire, the bot) will choose it. It keeps acting until the projectile arrives.
- `swapVaultSide` lands every pending hit before the swap. A new floor and the return to the hub drop them (the monsters are discarded) and now also clear `ActiveSpells`.
- The AoE/chain code moved unchanged from the event loop into `applyEngineSplash`. A queued hit splashes around where the monster is when the projectile lands, not where it was at cast.

**Also done: the homing fireball arcs** (VP1 item 1.6). `Fireball.ArcLift`: sprite lifted by `sin(pi * progress)` times up to 14 px (3 px per tile of throw), shadow left on the floor. Only the homing fireball arcs, because it cannot miss. Enemy projectiles, untargeted casts and arcane bolts stay flat.

**Verified:** new tests `spells/homing_test.go` (reaches a moving target; lands on the last position and never passes it; only a homing fireball arcs) and `game/pending_hits_test.go` (HP unchanged until landing, applied once, `PendingDamage` back to zero, lethal pending hit drops the target, fallback timer, flush on vault swap, hit on an already dead monster). `go build ./...`, `go test ./...`, wasm build, `benchmarker --check` (unchanged) pass. One bot run, starter mage, floors 1–4, 57 kills: 67 projectile hits were queued and every one landed with its projectile after 5–28 ticks; none needed the fallback; 6 arrived at a monster something else had already killed.

**Not verified:** nobody has watched it. The arc and the feel of the delay (up to about half a second at full range) are unseen. Kill count, heal-on-kill and kill streak were not compared number for number with a run before the change.

**Known consequences, for Matthew to judge:** the mage's damage now arrives up to half a second later than the benchmarker assumes, and a monster that is already doomed can still land a hit. A homing projectile passes through walls if its target steps behind one after the cast (line of sight is still required to cast).

## Bug report — the bot stops moving (opened 2026-12-04, partly resolved)

**Report.** In FP1's bot runs the bot stopped for good on floor 7 in 2 of the 5 runs that got that far. As recorded then: it stood on or beside a boss-room door with "Door opened" showing and the exit portal already up. Matthew had also seen the bot stuck twice in the session before; where is not recorded. Matthew's view: more likely a bot fault than something a player would hit.

**What the bot does when stuck.** If the player's tile has not changed for 10 s with nothing to fight it logs `STUCK`, and after 30 s it ends the run. Since 2026-12-04 the `STUCK` line is followed by a dump (`logStuck` in `src/game/autoplay.go`): the goal, whether a path to it exists, the first four steps of that path, and the walkable, door and door-state values of the nine tiles around the player. That dump tells a bot fault (no goal, no path, goal is its own tile) from a game fault (a path whose next tile the player cannot enter).

**Found and fixed with the dump: stall on the vault stair (bot fault).** One of four full-length runs stalled, on floor 5, not at a door. The dump read: goal = the player's own tile, path length 0, every surrounding tile open, two monsters left alive. The tile was the vault's stair. The bot had gone down, fled back up mid-fight using a movement skill, and now stood on the stair with the vault still on its to-do list. A stair the player arrives on is inert until they step off it, and the bot's goal was the tile it stood on, so it never stepped off. Fixed in `stairGoal`: a bot standing on an inert stair walks to the tile beside it first. A player is not affected: they step off without thinking. It does show that a player can leave a vault mid-fight and the guardians do not follow; that is left as it is.

**The floor-7 doorway stall: not reproduced.** The one run of that batch that reached floor 7 killed the boss and won. It may have been the stair stall above misread (a floor's exit always exists, so "exit already up" does not prove the boss was dead), or it may be a separate fault. It stays open until a run with the dump either shows it or enough floor-7 runs pass without it.

**Leads for the doorway stall, from reading the code, none confirmed:**
1. `sealBossRoom` and `unsealBossRoom` (`src/game/boss.game.go`) set a door's state and walkability but do not call `setDoorSprite`. A door that was open when the arena sealed still looks open while locked, and after the boss dies every arena door is walkable whatever it looks like. This is a real, player-visible mismatch between what a door looks like and what it does, whether or not it is what stopped the bot.
2. The bot opens any closed door on its path with `openDoor`, and if that fails calls `unlockDoor`. That lets it unlock a sealed arena door mid-fight, which no player can do, and repeated calls would explain "Door opened" staying on screen.
3. The arena seals when the pre-fight dialogue ends. If the player is standing in the doorway at that moment the door tile under them becomes unwalkable. Not checked whether movement out of an unwalkable tile is allowed.

**After the stair fix:** two more full runs (mage and a melee build) both reached and won floor 7 with no stall. That makes three floor-7 clears and no doorway stall since the dump was added.

**To close it:** run `src\autoplay.bat 8 4` a few times, search the log for `STUCK`, and read the dump and the screenshot saved with it. If the next step of the path is a door tile with `walkable=false`, it is lead 1 or 3 and a player can hit it. If the goal is the bot's own tile or there is no path, it is the bot.

