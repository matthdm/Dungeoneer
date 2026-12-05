---
plan-id: SY1-skill-synergies
status: queued
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: [FP1-fun-pass]
last-touched: 2026-12-04
---

# Plan: Skill synergies (fun pass, request 1, second half)

**Status: drafted 2026-12-04, design not yet approved by Matthew. Do not implement before he has answered the Open questions.**

## Goal

Make the order and the pairing of skills matter. Today each artifact is judged alone: a build is the sum of its parts, and the best play is to press everything as it comes off cooldown (which is exactly what the playtest bot does). After this plan, one skill leaves the target in a state that a skill of another domain cashes in for a clearly bigger, clearly visible result, so that "which two domains do I carry" and "what do I press first" are real decisions.

## What exists already

- `src/combat/` is a pure engine (no Ebiten). `ArtifactEffect` in `skills.go` is a flat struct of flags and numbers; `CombatState` in `state.go` carries the target's lingering effects in `DoTs` (up to 4, one per source) plus `TargetRooted`, `InShadow`, `BurnActive`.
- Three artifacts already reward combining: `resonance_crystal` (+spell damage per DoT on the target), `arcane_surge` (damage per artifact on cooldown), `shadows_return` (resets Shroud Cloak on a hit from shadow). They are item-specific, not a system, and nothing on screen tells the player they happened.
- FP1 made enemies pressure the player, so time-to-kill now matters; the bot's starter mage and Iron Flurry runs end very differently.

## Proposed design: primers and detonators

A small, closed set of **marks** a skill can leave on its target, each tied to a domain, and a **detonation** when a skill of a *different* domain hits a marked target. The mark is consumed.

The engine's six domains (`flame`, `arcane`, `void`, `iron`, `nature`, `shadow`) form a ring: each one sets up the next.

| Mark | Left by | Lasts | Detonated by | Result |
|---|---|---|---|---|
| Burning | `flame` skills that apply a burn | the burn | `arcane` | **Overload**: the remaining burn damage is dealt at once, ×1.5 |
| Charged | `arcane` skills | 4 s | `void` | **Collapse**: the hit also strikes every enemy within 2 tiles for half damage |
| Hexed | `void` skills | 5 s | `iron` | **Rend**: guaranteed crit, and the skill's cooldown is cut by 30% |
| Staggered | `iron` skills | 3 s | `nature` | **Entangle**: the root or field lasts twice as long |
| Rooted | `nature` root skills | the root | `flame` | **Wildfire**: the burn is applied at double strength and spreads to enemies within 2 tiles |
| Exposed | any hit made from `shadow` form | 3 s | any other domain | **Ambush**: +40% damage |

Rules: one mark per target at a time (a new mark replaces the old), a skill never detonates its own domain's mark, and a detonating skill does not leave its own mark on the same hit. That keeps it to two-step combos and stops one skill doing both jobs.

Feedback, which is half the feature: a small icon over a marked enemy, a named pop-up ("OVERLOAD") in the damage-number style with a short flash and screen shake on detonation, and one line in each artifact's tooltip ("Leaves Burning" / "Detonates Shocked").

The six artifact counts per domain are uneven (two `flame`, about ten `void`), so the ring will favour some pairs until more artifacts exist; the benchmarker run in test 7 is what shows how uneven.

Why this shape: it is data on the existing struct (a mark field and a domain check), the engine stays pure and testable, the benchmarker can measure it, and every one of the 23 artifacts takes part through its domain without bespoke code.

## Scope

**In:** marks and detonations in `src/combat/`; the game-layer cue and tooltip line; the bot and the benchmarker pressing skills in an order that uses them; a new benchmarker baseline.

**Out:** new artifacts, item sets (plan 8A, which this should be designed to sit beside), enemy changes, the legacy combat path (`use_legacy_combat`).

## File envelope

**Touched:** `src/combat/skills.go`, `state.go`, `engine.go`, `actions.go`, `sim*.go`, new `combat/synergy_test.go`; `src/cmd/benchmarker/` (rotation order, baseline); `src/game/new_adapter.go`, `telegraph.game.go` or a new `synergy.game.go` (cues); `src/ui/tooltip.go`, `artifact_library.go` (one line); `src/game/autoplay.go` (press primers first).

**Forbidden:** `src/entities/` monster AI, `src/levels/`, `src/spells/` beyond a one-line hook if a cue needs it, the legacy combat path.

## Test cases (to be approved before implementation)

1. A burn followed by an arcane skill deals the remaining burn ×1.5 at once and clears the burn; an arcane skill with no burn on the target deals its normal damage.
2. A skill does not detonate a mark of its own domain.
3. A detonating hit leaves no new mark; the next primer does.
4. A second primer replaces the first mark; only one detonation follows.
5. Marks expire on their timers and are cleared when the target dies or changes.
6. Each of the six detonations produces its event exactly once (the game layer draws from events).
7. Benchmarker: for at least four of the 14 builds, the primer-first rotation beats the press-on-cooldown rotation by 10% or more in time to kill, and no build gets worse.

## Acceptance criteria

- [ ] Matthew has approved or changed the table above.
- [ ] Tests 1–7 pass; `go build ./...`, `go test ./...`, the wasm build pass.
- [ ] `benchmarker --check` passes against a new baseline, with the old-versus-new numbers recorded here.
- [ ] Two bot builds (`-autoplay-loadout`) show detonations in their screenshots and logs.
- [ ] Human playtest.

## Open questions (Matthew)

1. **Is primer/detonator the right shape?** The alternatives are (a) stance or resource builders, where skills fill a meter a finisher spends, or (b) pairwise item bonuses, which is what plan 8A item sets already is. Recommendation: primers, because they change what you press and when, not just what you equip.
2. Are the six pairs right, and should the numbers start this high? They are deliberately large so the effect can be felt and tuned down.
3. Should enemies be able to mark the player (a burn that an enemy caster detonates)? Recommendation: not in this plan.
4. The starter loadouts: should each starting kit contain one working pair, so a new player meets the system on floor 1? Recommendation: yes.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-04 | Draft | awaiting review | Design proposal written from a read of `combat/skills.go` and `state.go`. Nothing implemented. |
