---
plan-id: LG1-level-generator-rework
status: queued
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: [FP1-fun-pass]
last-touched: 2026-12-04
---

# Plan: Reworked level generator

**Status: drafted 2026-12-04 as a list of problems and options. It cannot be planned in detail until Matthew says what he dislikes about today's floors (see Open questions).**

## Goal

Floors that feel designed: rooms with a purpose and a shape, a route with a beginning, a build-up and an end, side paths worth taking, and vertical structure, in place of today's even scatter of rectangles joined by corridors.

## What exists already

`levels.Generate64x64` (`src/levels/generate64.go`, about 2,000 lines): BSP regions, Poisson-spread room centres, rectangular rooms grown from them, nearest-neighbour edges cut to a spanning tree plus extras, L-shaped corridors, a coverage pass that adds filler rooms, door placement at "throats", dash lanes and grapple anchors, dead-end pruning. `room_tagger.go` then labels rooms (spawn, exit, treasure, event, boss) and the game layer spawns by tag. `GenParams` carries sizes and counts; the Living Dungeon AI nudges two of them. The floor is one 64×64 grid; FP1 added one separate vault level per floor reached by a stair.

Observed from bot screenshots and the code, not from play:
- Every room is a rectangle of similar size; the largest becomes the boss arena by size alone.
- Layout is uniform: no sense of a main route against side branches, and the exit is simply the farthest tile.
- A floor has 21–27 rooms, most of them with nothing particular in them.
- The generator keeps its state in package-level variables (`rng`, `currentParams`, masks), which is what made floors non-repeatable until FP1 sorted the edge list. It cannot be run for two levels at once.

## Options

**A. Structure first (recommended).** Generate a small graph of the floor before any tiles: entrance, a main path of 5–7 "beats" (fight, rest, fight, set piece, arena or exit), two or three side branches ending in a reward, a locked shortcut. Then lay rooms out to fit the graph and pick each room's shape and size from its role. The existing carving, door and tagging code is reused underneath. Gives pacing and purpose; moderate size.

**B. Room templates.** A library of hand-drawn room shapes (L, cross, pillared hall, ring, bridge over a pit) stamped into the layout in place of bare rectangles, each with marked spots for lights, props, chests and spawns. Gives character per room; needs the templates authored (the level editor exists). Combines with A.

**C. Multi-level floors.** Build on the FP1 vault's level-swap: a floor is two or three small levels joined by stairs, not one large one. Gives the vertical feel Matthew asked for in the stair feedback; needs the run save to record which level the player is on, and per-level minimap.

**D. Tidy only.** Remove the package-level state, make the generator a value with its own `rng`, add shape variety to rooms. Small, safe, and a precondition for A–C in any case.

Recommendation: D, then A with a first handful of B's templates; C as its own plan after the vault has been playtested.

## Scope

**In (once chosen):** `src/levels/`, the spawn code's use of room roles, the bot, generator tests. **Out:** biome art, enemy definitions, combat.

## File envelope

**Touched:** `src/levels/generate64.go` and new files beside it, `room_tagger.go`, `src/game/hub.go` (floor setup), `encounters.go` and `npc.game.go` only where they read room tags, `src/game/biome.go` (params), `src/game/autoplay.go`.

**Forbidden:** `src/combat/`, `src/entities/`, `src/spells/`, `src/ui/`.

## Test cases (to be approved with the chosen option)

Carried over from today, and required of any new generator:
1. The same seed builds the same floor (exists: `levels/determinism_test.go`).
2. Every walkable tile is reachable from the spawn, going through doors.
3. Spawn and exit exist, are walkable and are far apart; on a boss floor the arena is reachable and can be sealed by its doors alone.
4. Decoration, the vault stair, chests and NPCs all find a place on 100 seeds per biome.
5. Generation time for a floor stays under a set budget (measure today's first).

New with option A: the main path has the requested number of beats; every side branch ends in a reward room; no branch is required to reach the exit.

## Acceptance criteria

- [ ] Matthew has chosen an option and answered the questions below.
- [ ] The tests above pass on 100 seeds per biome; `go build ./...`, `go test ./...`, the wasm build pass.
- [ ] Five full bot runs on two builds complete without a stuck bot.
- [ ] Human playtest.

## Open questions (Matthew)

1. **What is wrong with today's floors, in your words?** Too big, too samey, too mazy, too empty, too many doors, corridors too long? The answer picks the option.
2. How long should a floor take to clear? Today the bot needs about 4 minutes of game time per floor with exploration on.
3. Should floors differ in structure by biome (crypt as tight corridors, gallery as large halls), or only in dressing?
4. Multi-level floors (C): wanted as the default, or kept to optional vaults?
5. Hand-made rooms: are you willing to draw templates in the level editor?

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-04 | Draft | awaiting Matthew | Options written from a read of the generator's function list and `GenParams`, and from bot screenshots. Nothing implemented. |
