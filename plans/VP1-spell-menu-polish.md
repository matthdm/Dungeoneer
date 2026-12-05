---
plan-id: VP1-spell-menu-polish
status: in-progress
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: [FP1-fun-pass]
last-touched: 2026-12-04
---

# Plan: Spell, menu and depth polish (fun pass, request 4)

**Status: Phase 1 (depth) implemented 2026-12-04, except the stair transition (1.7). Phase 2: four spells redrawn 2026-12-04, and every other spell and artifact skill given floor light and scorch marks 2026-12-05; fireball, arcane spray, fractal canopy, the slash combo and the grapple redrawn 2026-12-05 after Matthew approved the first four; the cast flash (2.3) and shaders (2.4) are not started. Phase 3 (menus) not started. All of it seen in bot screenshots only; human playtest open.**

## Goal

The game should read as a lit, three-dimensional place with weight, and its spells and menus should look like one finished product. Nothing here changes a rule of play.

## What exists already

- Per-tile dynamic lighting (FP1, `src/game/lighting.game.go`): ambient, the player's light, torch props with flicker and wall shadows. Matthew: "the lighting effect looks good".
- A Kage shader pipeline piloted on the Void Rift artifacts (`src/spells/vfx_shaders.go`; the active plan in `_QUEUE.md`, one manual step from done). Other spells are sprite- or vector-drawn in `src/spells/*.spells.go`.
- A particle pool, damage numbers, screen shake and fade transitions (`src/game/`, plans 9A and 9B, queued, partly built).
- Menus in `src/ui/` (not reviewed screen by screen for this draft; Phase 3 starts with a screenshot of each). The HUD's health and mana are plain red and blue discs.
- Plans `9A`–`9D` already cover transitions, particles, audio and HUD navigation. This plan does not repeat them; where they overlap it says so.

## Phases

### Phase 1: Depth (the "less flat" pass)

Ordered by effect for the effort. Each is independent and can be judged from a bot screenshot.

- [x] 1.1 **Contact shadows.** A soft dark band on the floor along the foot of every wall (`drawContactShadows`, one batched triangle draw) and a blob under every statue.
- [x] 1.2 **Blob shadows under bodies.** Under the player, monsters, NPCs, chests, loot, enemy projectiles, fireballs and arcane bolts (`drawGroundShadows`). Each is pushed up to 0.3 tiles directly away from the nearest light in reach and darkens as it nears it (`shadowPush`).
- [x] 1.3 **Torch glow.** An additive halo over each light prop, in the light's colour and flickering with it (`glowRenderable`). It is depth-sorted just in front of the prop, so a nearer wall still covers it. The warm wash on the walls beside a light is the halo plus the per-tile lighting that was already there; no separate wall pass was added.
- [x] 1.4 **Tall walls, faded near walls.** A wall whose upper cell would cover only rock is drawn two cells high, the upper one a little darker (`wallMayBeTall`: the six tiles one and two steps behind it must be solid). Walls between rooms stay one cell high. Any wall cell standing between the camera and the player is drawn at 35% opacity (`wallHidesBody`), which also closes PT1's "player is hidden behind walls". Draw order was not changed: the upper cell is the same sprite at the same sort depth plus 0.01.
- [x] 1.5 **Something below the void.** Two tileable generated textures behind the level in place of black: a far floor (the lines of an isometric lattice, in patches) at 0.30 of the camera's movement and drifting fog at 0.55 (`drawVoid`). Both are very dark so remembered-but-unseen tiles still stand out from them.
- [~] 1.6 **Height in motion.** Done: a struck monster hops 5 px, a dying one is thrown 12 px as it fades, new loot pops 18 px and lands (`monsterLiftPx`, `lootLiftPx`; `ItemDrop.BornTick`), and every projectile has a shadow on the floor under it. **Arcs: only the player's targeted fireball** (`Fireball.ArcLift`, 2026-12-04), which homes and cannot miss. Every other projectile stays flat: one drawn on an arc is not where its hit test is, which misleads a player trying to dodge or aim; the shadow gives the height cue without that.
- [ ] 1.7 **Stairs that read as going down.** The trip to a vault slides the view down through a short dark band, and the vault is drawn cooler and dimmer than the floor above. Not asked for in the first pass.

All of Phase 1 lives in `src/game/depth.game.go`, is switched by `depthOn()` (off in the hub and in dev full-bright), and is tuned by the constants at the top of that file.

### Phase 2: Spells

- [x] 2.1 Decide the list with Matthew: Lightning Strike, Lightning Storm, Fractal Bloom, Chaos Ray (2026-12-04).
- [x] 2.2 (every spell and artifact skill, 2026-12-05) Every spell lights the tiles around it for its lifetime (a moving light in `lightBuf`), in its domain colour.
- [~] 2.3 (trail, impact burst and scorch done for the redrawn spells; the wind-up flash at the caster is not) Cast, travel and impact each get a distinct beat: a short wind-up flash at the caster, a trail, an impact burst with a ground scorch decal that fades.
- [ ] 2.4 Move the two or three weakest spells onto the shader primitives from the Void Rift pilot, once that pilot's manual check is done.

### Phase 3: Menus and HUD

- [x] 3.1 (2026-12-05, every screen except the main menu, which already has its own lettering and art) One panel style (frame, background, title bar, selection highlight) and one font scale. The shared look is the package `src/ui/skin`.
- [x] 3.2 (2026-12-05) Health and mana orbs with a fill level, a rim and a low-health pulse, in place of the flat discs.
- [x] 3.3 (2026-12-05) Skill bar: cooldown sweep, a clear "not enough mana" state, key labels that are readable.
- [ ] 3.4 Open and close animation for panels (short slide or fade).
- [x] 3.5 (2026-12-05, added at Matthew's request) The hero panel and the inventory are one "Character" screen; Escape closes the thing that is open and only opens the pause menu when nothing is; the wheel and clicks over a floating panel no longer reach the world.

## Scope

**In:** drawing code only. **Out:** combat rules, level layout, new art assets that need an artist (everything above is built from existing sprites, generated gradients and shaders), audio (9C), the minimap (9D).

## File envelope

**Touched:** `src/game/draw.game.go`, `render_collect.game.go`, `render_order.game.go`, `depth_weights.game.go`, `lighting.game.go`, `vault.game.go` (1.7), `transition.go`, a new `src/game/shadows.game.go`; `src/spells/*.go`; `src/ui/*.go`, `src/hud/hud.go`.

**Forbidden:** `src/combat/`, `src/entities/` logic, `src/levels/`, `src/coords/` (use it, do not change it).

## Test cases (to be approved before implementation)

Drawing is checked by eye, so the tests guard what must not break:
1. Draw time per frame in a bot run stays within 25% of today's (the bot logs `draw avg`; 0.4–0.5 ms on 2026-12-04).
2. No allocation per frame in the new drawing paths. **Not met and not measured:** contact shadows reuse their buffers, but each blob and each glow builds draw options the way every other renderable in `render_collect.game.go` does. Left as is because the frame cost moved by 0.06 ms; revisit with the renderer's own per-tile allocations.
3. The shadow and glow anchors are computed through `coords.GroundToIso` from `Pos().BodyCenter()`. Met by construction (`groundToScreen`, `glowRenderable`); checked by eye with a magenta blob under the player, not by a unit test.
4. A near wall never fully hides the player: for every tile next to a near wall on ten seeds, the player's sprite rectangle is not covered by an opaque wall draw.
5. The wasm build passes and the shaders compile there.

## Acceptance criteria

- [ ] Before and after screenshots for each Phase 1 item, attached to the progress log.
- [ ] Tests 1–5, `go build ./...`, `go test ./...`, the wasm build pass.
- [ ] Human playtest of each phase.

## Open questions (Matthew)

1. Which spells and which menus bother you most? The plan orders work by guess until you say.
2. Tall walls (1.4) change how much of a room is hidden behind its near side. Fade the near walls, cut them to half height, or leave walls one cell high and rely on 1.1–1.3?
3. Is new art an option (an artist, or generated sprites), or should everything stay within the current sheet?
4. Should Phase 1 be split out and done first? Recommendation: yes; 1.1–1.3 are about a session and change every screenshot.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-04 | Draft | awaiting review | Nothing implemented. |
| 2026-12-04 | Phase 1 | done except arcs and 1.7, unplaytested | Items 1.1–1.6 as described under Phase 1. New `src/game/depth.game.go` and `depth_test.go`; hooks in `draw.game.go` (three calls), `render_collect.game.go` (wall fade, upper cell, glow, lifts), `lighting.game.go` (a light now records its tile and flicker), `game.go` (four fields, `BornTick` on drops), `entities/itemdrop.go` (`BornTick`). Tests: wall fade predicate; on ten generated floors no tall wall covers an open tile and no wall that covers the player goes unfaded; edge bits; shadow push; lift curves; noise wraps. Bot draw time 0.51 ms a frame against 0.45 before. **Finding while tuning:** body shadows at 60% looked absent because the sprite covers most of the blob; they are now 80% with a fuller edge. Before-and-after is the screenshots in the session, not kept in the repo. |
| 2026-12-04 | Phase 1.6 arcs | done for one case, unseen | The player's targeted fireball now homes on its target (`PT1-playtest-fixes.md`, third pass), so it can arc without misleading anyone: `Fireball.ArcLift` in `src/spells/fireball.spells.go`, up to 14 px, shadow stays on the floor. Enemy projectiles, untargeted casts and arcane bolts stay flat on purpose. Unit-tested; not looked at in the game. Phase 2 (Lightning Strike, Lightning Storm, Fractal Bloom, Chaos Ray) still not started: none of the four draw routines has been read. |
| 2026-12-04 | Phase 2, four spells | done, seen in bot screenshots only | Matthew chose the list (2.1): Lightning Strike, Lightning Storm, Fractal Bloom, Chaos Ray. **Shared (2.2, part of 2.3):** `src/spells/polish.spells.go` adds `Glower` (a spell lights the floor; `addSpellGlows` in `lighting.game.go` adds it to `lightBuf` each frame, blocked by walls) and `GroundMarker` (a scorch that fades over 4 s; `groundMarks`, drawn first in `drawGroundShadows`, cleared on vault swap and new floor), plus `strokeGlow` and `strokeGroundRing`. The fireball also glows. **Strike:** two-strand bolt re-rolled every frame for 0.14 s (height and jitter now scale with zoom), shockwave ring, burst that swells and fades, hard flash of light, scorch, 2 px shake. No whole-view white flash: the light on the tiles does that job. **Storm:** darkens only the walkable tiles it covers and swells; the next strike's tile is picked one strike ahead and a ring closes on it; gaps between strikes are uneven (0.5–1.5 × tick rate, same average count). **Bloom:** each node swells from a bud with easing and rises 6 px, tinted green, with a ring under it and a tendril growing from its parent node, so the generations read as a tree. No shadow under the burst. **Ray:** lances out over 0.07 s, three-layer beam whose width throbs and whose colour runs magenta/violet/cyan along its length, interior points shimmer, flare and sparks at the end (at the target, not only at walls). **Not done:** 2.4 (shaders), a cast wind-up flash at the caster, the other spells. Checks: build, `go test ./...`, wasm, `benchmarker --check` pass; one bot run with the four spells, draw 0.60 ms a frame (0.53 before, inside the 25% limit of test 1). No per-frame slices in the new draw code except the glow buffer, which is reused. |
| 2026-12-04 | Phase 1 verification | done | `go build`, `go test ./...`, wasm build, `benchmarker --check` pass. Two full bot runs on the final build, no stall or panic: starter mage won floor 7; the Iron Flurry loadout died on floor 6. Draw 0.53–0.54 ms a frame. |
| 2026-12-05 | Phase 2, the other spells | floor light and marks done, unplaytested | At Matthew's request, without waiting for his verdict on the first four, so this pass adds light and marks only and redraws nothing: if he dislikes the style it is one file to change. New `src/spells/polish_glows.spells.go`: `AppendGlows` for arcane spray, arcane bolt, fractal canopy, blink, ground slam (ironbreaker), shadow strike (shroud cloak), taunt pulse, root bind, reaper execute, arcane surge, blood price and void rift; `TakeGroundMark` for ground slam, arcane surge (when it detonates), blood price (when the lance lands) and void rift. Tests in `polish_glows_test.go`. Not touched: the slash arc (several a second), the voidbound aura (it is drawn on the player, not an `ActiveSpells` entry). Draw time 0.56 ms a frame in a bot run with five artifact skills, against 0.57 before. Seen: void rift's violet light in one bot screenshot; the others were shot but not all reviewed. |
| 2026-12-05 | Phase 2, five more redraws | done, seen in bot screenshots only | Matthew saw the first four in play and liked them, and asked for the same on fireball, arcane spray, fractal canopy, the slash combo and the grapple. **Shared:** `polish.spells.go` gains `DrawSoftDot` (a soft additive light, one shared sprite), `fillGroundFan` (an additive wedge or disc on the floor, every vertex projected) and `hash01` (steady scatter without stored state). **Fireball:** a cooling tail (ring buffer of its last 10 positions, with the arc's lift), embers shed behind it, a halo and a hot core round the sprite; the burst is a flash, a disc and two rings of fire running out to `BurstRadius` (the game sets it to the level's blast area), the burst sprite swelling and fading, and ten falling sparks; it lasts 22 updates (was 16); it scorches the floor unless it burst in a wall; the player's own shakes the view 2 px. **Arcane spray:** the tested cone is lit on the floor with its far edge traced; the dots became streaks with bright heads, violet cooling to cyan; three arcs crackle through the cone each frame; a flare at the hands; the light swells in over 0.12 s and outlives the channel by 0.25 s (`power`). **Fractal canopy:** the tree now stands upright on its ground point in its own local frame (`Branch` U/V, not world space), 7 generations (255 limbs, was up to 2047), each fork nudged so no two are alike, swaying, with twinkling leaves at the tips; the ground is the true healing circle (the old drawing was a diamond of tiles, the heal test was always a circle) with roots, a breathing rim, a ripple and rising motes; the per-frame `ebiten.NewImage` is gone. **Slash combo:** each sweep is a crescent wake whose outer edge is `ArcPoints` (the tested arc), bright behind the blade and thinning to its ends, with a hard cutting edge, the blade and a glint at its tip; every struck body gets a crossed cut and a flash (`HitTargets`, now filled by `applySlashDamage`); the third hit also flashes the struck circle, sends out a shockwave and cracks, marks the floor and shakes 2.5 px; all three light the floor. **Grapple** (`src/game/grapple.game.go`, moved out of `draw.game.go`): a braided rope with a dark outline that snakes and hangs slack in flight and snaps taut with a quiver when the hook bites, a steel hook with two barbs, a flash, sparks, a floor light and a 2 px shake at the bite, and a pulse running down the taut rope; `entities.Grapple` gained `Age`, `LatchAge`, `JustLatched` (drawing only). Tests: `spells/redraw_test.go`, `game/grapple_test.go`. Checks: build, `go test ./...`, wasm, `benchmarker --check` pass; a scripted bot showcase shot each effect (hook removed afterwards); an ordinary bot run draws in 0.49-0.57 ms a frame (0.56 before). **Not checked:** any of it in motion; the slash cut on a real monster (the showcase faked the struck point); hits 1-2 of the combo against the dark floor at normal zoom may read thin. |
| 2026-12-05 | Phase 3, menus and HUD | 3.1–3.3 and 3.5 done, seen in screenshots only | At Matthew's request: a fidelity pass on every menu, the HUD and the inventory, with Diablo 2, Guild Wars 1 and Fable named as the look, plus two menu bugs. **The look (3.1):** new leaf package `src/ui/skin` (`skin.go` palette, panels, slots, buttons, bars; `text.go` faces, wrapping, key-cap hints; `icon.go` icons). Dark stone, a bronze and gold frame with corner studs, parchment text, a blood-red selection row. The faces are the Go fonts that ship in `golang.org/x/image` (regular, bold, small caps), so there is no font file and no new module (`go mod tidy` added `golang.org/x/text` as an indirect line only). Every screen that used the debug font or flat rectangles was redrawn with it: pause, settings, controls, options, the list menus (load, save, level generation), character, tooltip, shop, upgrades, echo shrine, lore library and reader, artifact library, loadout, dialogue, toast, dev tools, the item spawner, floor banner, load screen, death and victory, event rooms, the target panel, the boss bar and the minimap. Several of these built a new image every frame; none do now. **HUD (3.2, 3.3):** glass orbs rendered once from pixel maths, liquid level, numbers above, a pulse under 30% life; a framed belt of six sockets with the key top-left, mana cost bottom-right, a clipped cooldown sweep, a blue-drained icon when mana is short, the XP bar on the belt's top edge. **Character screen (3.5):** `src/ui/inventory.go` rewritten; `src/ui/heropanel.go` deleted. One window: hero (portrait, level, XP, life and mana bars, attributes with their effect in words and + / − buttons), a paper doll of all seven slots (Feet was never shown before), and the pack. `I` and `H` both open it. **Bugs:** (a) Escape. `handlePause` opened the pause menu on any Escape, whatever was open, and was called twice a tick, so the same press that closed the pause menu reopened it. Now `handleEscape` in `handlers.game.go` gives the press to one owner: the pause menu steps back one level (`PauseMenu.Back`), a modal screen closes itself, a dev panel closes, and only with nothing open does the pause menu open. (b) Wheel and clicks. `handleZoom` and `handleClicks` now return when `uiHasPointer()` (dev tools under the cursor, the item spawner, the controls menu, the editor palettes). **Layout rule used throughout:** the click test and the drawing of a thing read the same rectangle function, so they cannot drift. **Behaviour that changed on the way, each small:** dragging an item onto the doll now refreshes abilities (the right-click path already did); icons are cropped to their painted part and scaled to the socket (`skin.Icon`), so 32 px and 64 px art look alike; the lore library scrolls one entry per press; Backspace in a text box repeats when held; toasts moved from above the belt to the top of the screen, where they cover no button; a hint with no position ("No target") sits above the belt and no longer under it; the minimap moved to the top right; the dialogue panel is 900 px wide at most so the orbs and gold stay in view. **Tool:** `-ui-shots <dir>` (`src/game/uishots.go`) opens every screen in turn, saves a PNG of each and exits; run it from an empty directory. **Tests:** `ui/escape_layout_test.go` (pause Back, character-screen sockets distinct and inside the window, no close while dragging), `ui/skin/text_test.go` (wrap, fit, hints). `go build ./...`, `go vet`, `go test ./...` and the wasm build pass. **Not verified:** nobody has played with it. The Escape and wheel fixes were reasoned from the code and are covered only at `PauseMenu.Back`; the full key path has no test. |

## Phase 3: what was NOT changed (intentional)

- **The main menu.** It has its own blackletter labels over painted art and already looks finished; putting it in a stone panel would be a step back.
- **Open and close animation (3.4).** Not started.
- **Level editor palettes (`src/leveleditor/`), `game/combat_debug.go`, the F-key debug readout.** Developer tools outside the envelope; still in the debug font. The pause menu's developer entries (Load Level, Generate Level and so on) are restyled but still listed for every player.
- **The controls list still has a "Toggle Hero Panel" binding.** It now opens the character screen, the same as the inventory key. Renaming or removing it changes saved key bindings, so it is left for Matthew to decide.
- **Items with no icon** show their name in the socket (pack) or an empty socket (item spawner), as before.
- **No game rule changed.** `src/combat/`, `src/entities/`, `src/levels/`, `src/coords/` are untouched by this phase.
