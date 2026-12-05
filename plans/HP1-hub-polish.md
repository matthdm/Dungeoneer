---
plan-id: HP1-hub-polish
status: in-progress
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: [VP1-spell-menu-polish]
last-touched: 2026-12-04
---

# Plan: Hub polish

**Status: Phase 1 implemented 2026-12-04 at Matthew's request ("hub polish"), seen in one bot screenshot of the portal room, human playtest open. Phases 2 and 3 wait on Matthew's answers below.**

## Goal

The hub should look like a place in the same world as the floors: lit, with depth, with the eye drawn to the portal and the NPCs, and without large blank areas.

## What exists already

- `src/levels/hub.json`: a hand-built 64×64 map. The portal is at (32, 32) in a small walled room; the NPC spots are at x 12–18, y 10–12 (`npc_positions`); the rest is four large quarters of open floor, two of them bare.
- `loadHub` in `src/game/hub.go` sets `FullBright`, so the whole hub is in view with no fog of war.
- Lighting (`lighting.game.go`) and the depth pass (`depth.game.go`) were both switched off in the hub.

## Phases

### Phase 1: Light, depth, camera (done)

- [x] 1.1 Lighting and the depth pass run in the hub (`lightingOn`, `depthOn`: on in the hub whatever `FullBright` says; the dev full-bright toggle therefore does nothing in the hub).
- [x] 1.2 The hub has its own ambient (`hubAmbientLight`, a little brighter than a floor's).
- [x] 1.3 A `Campfire` or `Portal` sprite painted into any map is a light (`isLightProp`); the portal's light is violet (`lightColor`).
- [x] 1.4 `lightHub` places campfires at the four diagonals three tiles from the portal (where the tile is open) and at four fixed spots around the NPC row (`hubNPCRowLights`).
- [x] 1.5 Entering the hub resets the zoom to 1.5 (`hubCamScale`), the dungeon's default.

### Phase 1b: The Threshold, a camp built in code (done 2026-12-05)

Matthew asked to "see your hub version" of the reimagined hub. `src/game/camp.game.go` builds it; `useCampHub` at the top of that file switches back to `levels/hub.json`, which is untouched.

- [x] A 28×28 level: a ragged ledge over the void (tiles off it are closed and carry no sprite, so the depth pass's backdrop shows through). A central fire, and four places each joined to it by a causeway: the Descent (portal, two guardians, violet light), the Empty Thrones (four plinths; Varn stands before his once met), the Still Pool (water, echo shrine), the Library (the Oracle, who keeps the lore; see the 2026-12-05 Library row in the progress log).
- [x] The camp is read from the meta save in `dressCamp`: a grave marker per death on the rim of the fire's ground (cap 16), small fires that light at 1, 3, 6 and 10 completed runs, and a light at the Thrones, Pool and Wall once an NPC is met or the milestone is earned.
- [x] Hub people stand at `campSpots` through `g.hubSpot(name, oldX, oldY)`; the old coordinates still apply when `useCampHub` is false.
- [x] The player wakes by the fire, not beside the portal.
- [x] A light that lies on the floor (the portal) now gets its glow halo.
- [ ] Not built: the Reliquary (loadout as a wall of niches), echoes shown as reflections, the defeated NPC returned to their plinth, betrayal shown, the next floor's biome at the Descent, what killed you on each grave (needs new save data), ambient NPCs at the fire.

### Phase 2: The place itself (needs Matthew)

- [ ] 2.1 The two bare quarters: wall them off until a milestone opens them, or shrink the hub.
- [ ] 2.2 Dress each quarter with the dungeon's props (statues by the lore pedestal, a fire by Varn, a rune circle under the portal); break up the straight rows.
- [ ] 2.3 Make the portal the focal point: a stronger glow, a slow pulse, rising particles.
- [ ] 2.4 Progress shown in the hub: fires that light as milestones are earned, a trophy per boss.

### Phase 3: Prompts and HUD (overlaps VP1 Phase 3)

- [ ] 3.1 A framed prompt above the object in place of the debug-text "[E] Enter the Dungeon"; a proper gold readout.

## File envelope

**Touched:** `src/game/camp.game.go`, `camp_test.go`, `npc.game.go` (hub slots only), `render_collect.game.go` (portal glow), `game.go` (one field), `src/game/hub.go`, `lighting.game.go`, `depth.game.go`, `decor.game.go`, `decor_test.go`; `src/levels/hub.json` (Phase 2 only, and only with Matthew's say: it is his hand-built map).

**Forbidden:** `src/combat/`, `src/entities/`, `src/levels/*.go`, `src/coords/`.

## Open questions (Matthew)

1. What are the two bare quarters for? Wall off, shrink, or fill?
2. May an agent edit `hub.json`, or do you want to redraw the hub yourself in the editor?
3. Is the hub too dark now? `hubAmbientLight` in `lighting.game.go` is the one number to change.
4. Resetting the zoom on every return to the hub: wanted, or should it keep the player's zoom?

## What was NOT changed (intentional)

- `hub.json` is untouched; the campfires are added in code at load.
- Hub walls stay one cell high: the tall-wall pass only applies to sprites whose ID contains "wall", and the hub's are `*_chunk`.
- The wall tops in the hub are black in the screenshot. That is the chunk sprites as drawn, not a lighting fault; not looked into further.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-04 | Phase 1 | done, one bot screenshot | Items 1.1–1.5. `TestLightAt_OffInHubAndFullBright` now asserts full-bright is unlit and the hub is lit at its ambient. `go build ./...`, `go test ./...`, wasm build pass. One bot shot of the portal room: campfire pools, wall shading and contact shadows are there; the portal's violet light is faint and its halo hard to see (2.3). **Not seen:** the NPC row and its four fires, the hub in motion, the hub at Matthew's window size. Draw 0.80 ms a frame in the hub (the whole 64×64 map is in view). |
| 2026-12-05 | Phase 1b | done, two bot screenshots | The camp as described above. `hubAmbientLight` lowered to a floor's level so unlit places read as dark. Tests (`camp_test.go`): every spot and the portal can be walked to from the fire with no save, a new save and a full one; graves follow the death count up to the cap. `go build ./...`, `go test ./...`, wasm build pass. Screenshots (wide and at play zoom) taken with a made-up save: 9 deaths, 4 runs, Varn met, all four milestones. Draw 0.3 ms a frame. **Not seen:** a first-run camp (fire only), walking it, the portal prompt and entering a run by hand (the bot starts a run directly), dialogue with the shop and artificer at their new spots. **Findings:** grave markers at 4.5 tiles crowded the fire, so its ground was widened and the ring moved to 5.7; the ledge has no visible thickness at its edge. |
| 2026-12-05 | Phase 1b, the Library | done, one bot screenshot | At Matthew's request the Wall of Names is gone. The place is now the Library and its keeper is the Oracle (NPC id `librarian`, "The Oracle, Keeper of Records", Oracle sprite and portrait, prompt "[E] Speak"); speaking to him opens the lore library. Two stone heads stand behind him. The lore pedestal (a chest sprite) no longer exists in either hub. **Consequence:** the Artificer used the Oracle sprite, so he now uses `Minotaur`; that choice is a placeholder for Matthew to confirm. The Mad Scholar on gallery floors also uses the Oracle sprite and portrait and was left alone. **Not done:** the Oracle has no dialogue of his own; he opens the library directly. Build, `go test ./...`, wasm build pass. |
