---
plan-id: VP1-spell-menu-polish
status: queued
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: [FP1-fun-pass]
last-touched: 2026-12-04
---

# Plan: Spell, menu and depth polish (fun pass, request 4)

**Status: drafted 2026-12-04, not started. Phase 1 (depth) was added the same day after Matthew asked how to make the game look less flat.**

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

- [ ] 1.1 **Contact shadows.** Darken the floor where it meets a wall (a soft band on the tiles next to wall faces) and under every standing prop. Cheapest strong cue that walls stand on the floor.
- [ ] 1.2 **Blob shadows under bodies.** A soft ellipse under the player, monsters, NPCs and chests, offset away from the nearest light and fading with distance from it. Uses `coords.GroundToIso`; no new offsets.
- [ ] 1.3 **Torch glow.** An additive halo sprite on each light prop and a faint warm wash on the wall faces beside it, flickering with the light it already has.
- [ ] 1.4 **Tall walls, cut away near the camera.** Draw far walls (those behind the floor they bound) two cells high, and fade or shorten near walls that would hide the player. Needs a look at `depth_weights.game.go` and `render_order.game.go` first; highest effect, highest risk.
- [ ] 1.5 **Something below the void.** Replace flat black outside the walls with a slow parallax layer (fog, a far cavern floor, hanging chains) that moves less than the camera.
- [ ] 1.6 **Height in motion.** Projectiles arc, knocked-back or dying enemies leave the ground briefly, loot pops up and lands, all drawn with a height above their ground point and a shadow that stays on the floor.
- [ ] 1.7 **Stairs that read as going down.** The trip to a vault slides the view down through a short dark band, and the vault is drawn cooler and dimmer than the floor above.

### Phase 2: Spells

- [ ] 2.1 Decide the list with Matthew: which spells look weakest today (see Open questions).
- [ ] 2.2 Every spell lights the tiles around it for its lifetime (a moving light in `lightBuf`), in its domain colour.
- [ ] 2.3 Cast, travel and impact each get a distinct beat: a short wind-up flash at the caster, a trail, an impact burst with a ground scorch decal that fades.
- [ ] 2.4 Move the two or three weakest spells onto the shader primitives from the Void Rift pilot, once that pilot's manual check is done.

### Phase 3: Menus and HUD

- [ ] 3.1 One panel style (frame, background, title bar, selection highlight) and one font scale, applied to main menu, pause, options, loadout, library, shop, dialogue.
- [ ] 3.2 Health and mana orbs with a fill level, a rim and a low-health pulse, in place of the flat discs.
- [ ] 3.3 Skill bar: cooldown sweep, a clear "not enough mana" state, key labels that are readable.
- [ ] 3.4 Open and close animation for panels (short slide or fade).

## Scope

**In:** drawing code only. **Out:** combat rules, level layout, new art assets that need an artist (everything above is built from existing sprites, generated gradients and shaders), audio (9C), the minimap (9D).

## File envelope

**Touched:** `src/game/draw.game.go`, `render_collect.game.go`, `render_order.game.go`, `depth_weights.game.go`, `lighting.game.go`, `vault.game.go` (1.7), `transition.go`, a new `src/game/shadows.game.go`; `src/spells/*.go`; `src/ui/*.go`, `src/hud/hud.go`.

**Forbidden:** `src/combat/`, `src/entities/` logic, `src/levels/`, `src/coords/` (use it, do not change it).

## Test cases (to be approved before implementation)

Drawing is checked by eye, so the tests guard what must not break:
1. Draw time per frame in a bot run stays within 25% of today's (the bot logs `draw avg`; 0.4–0.5 ms on 2026-12-04).
2. No allocation per frame in the new drawing paths (a benchmark with `-benchmem` on the shadow and glow collectors).
3. The shadow and glow anchors are computed through `coords.GroundToIso` from `Pos().BodyCenter()`; a unit test places a body on a known tile and checks the shadow's screen point against the tile's ground point.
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
