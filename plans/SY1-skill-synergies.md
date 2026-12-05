---
plan-id: SY1-skill-synergies
status: in-progress
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: [FP1-fun-pass]
last-touched: 2026-12-05
---

# Plan: Skill synergies (fun pass, request 1, second half)

**Status: implemented 2026-12-05, human playtest open.** Engine rules, game cues, tooltip line, bot and benchmarker are done and tested. Benchmark test 7 is only partly met (see "Benchmark" below). The table had gaps that needed interpretation; they are listed under "How it was built" for Matthew to confirm or change.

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

## How it was built (2026-12-05)

Rules live in `src/combat/synergy.go` (table, numbers, mark and detonation helpers) and in the skill-activation block of `engine.go`. The game side is `src/game/synergy.game.go`.

**Where the approved table did not fit the artifacts that exist, and what was done.** Matthew approved the table as drafted; these are the agent's interpretations and are his to overrule.

1. *Burning needs a flame skill that burns, and fireball did not burn.* The only burn was `ember_mantle`'s passive. **Fireball now leaves a burn of 6 a second for 4 s** (24 damage), which is a buff to fireball and is what makes the starter mage's kit a working pair. Its ticks are tagged `fireball_burn` so they are not mistaken for the fireball's area hit.
2. *Rooted is "left by nature root skills", and no nature skill roots.* The two skills that root (`ashbound_chain`, `void_rift_catalyst`) are void. **Any skill that roots leaves Rooted** (in place of its domain's mark). So nature leaves no mark at all today.
3. *Entangle doubles "the root or field", and of the nature skills only `fractal_canopy` is a field.* **Entangle roots the target for 3 s, and a field cast by the detonating skill lasts twice as long.** That gives `fractal_bloom` something to do.
4. *Auto-attacks.* **They never detonate.** They mark only from shadow form (Exposed) or, with `ember_mantle`, an unmarked target (Burning). Otherwise a mage's basic bolt would detonate and re-mark on every shot and nothing would be a decision.
5. *Collapse and Wildfire hit "every enemy within 2 tiles", and the engine knows one target.* The engine emits `EventDetonation` with a value and a radius; the game layer deals it to the other enemies in reach and in sight (`onDetonation`), and the simulator to the rest of the pack. Wildfire's spread is the doubled burn's whole damage at once, since only the engine's target can carry a burn.
6. *A mark belongs to the current target.* It is cleared when the target dies and when the player switches target (`ClearMark`, called from `ProcessTick`). Two enemies cannot be marked at once.
7. *Arcane spray runs outside the engine* (it is a held channel). Each spray tick on the targeted monster is reported to the engine as `ActionExternalHit`, so the spray detonates Burning and leaves Charged like any arcane skill.
8. *The knight's starter kit (`slash_combo`, `dash`) holds no pair*, since `dash` is not an engine skill. The mage's default loadout does (fireball, then arcane spray or any arcane skill: Overload). **Open: what the knight's pair should be.**

**Timing.** A detonation set off by a projectile (fireball: Wildfire) shows its cue and deals its splash when the projectile lands; the detonation rides on the pending hit (`pendingHit.det`). The mark a projectile leaves, and Overload's own damage, still appear at cast.

**Cues.** The mark's name with a coloured pip over the targeted enemy; the detonation's name in large type rising off the target, a burst of particles and a shake of 4. One line in the item tooltip and the artifact library ("Leaves Charged. Detonates Burning (Overload)", `ui.SynergyLine`).

**Bot and simulator.** The bot presses a ready detonator when the target is marked and a primer when it is not (`AutoPlay.nextSkillSlot`), logs each detonation and screenshots the first six. The simulator has the same policy behind `primer_first` in a scenario or `--primers` on the benchmarker (`simRun.synergySlot`); it only reorders presses, because holding a skill back to protect a mark cost more than the detonation returned.

### Benchmark (plan test 7)

`go run ./cmd/benchmarker --check` passed against the old baseline before any change and, with the new rules, the 21 old scenarios stayed within 5% of it: the largest moves were CC Chain 86.6 to 88.5 DPS and Knight Slash 57.8 to 59.2; the rest did not move, because few of the old builds hold a ring pair. Four scenarios built from pairs were added (`synergy_*.json`) and the baseline rewritten (25 scenarios).

Pressed as written against primer-first (`--primers`), same build, 1000 iterations:

| Build | DPS | Time per kill |
|---|---|---|
| Perma Shadow, floor 8 | 64.0 to 79.2 (+24%) | 3.96 s to 3.22 s (-19%) |
| Synergy: Wildfire Chain, pack of 4 | 147.8 to 187.8 (+27%) | 3.73 s to 2.65 s (-29%) |
| Synergy: Storm Collapse, pack of 4 | 194.5 to 228.0 (+17%) | 2.52 s to 2.13 s (-15%) |
| Synergy: Ember Arcanist | 67.1 to 72.8 (+9%) | 2.88 s to 2.60 s (-10%) |
| Synergy: Hex Blade | 112.6 to 113.8 (+1%) | 1.69 s to 1.57 s (-7%) |
| every other build | within 0.5% | within 1% |

**Test 7 asked for four of the 14 original builds to gain 10% or more. One does (Perma Shadow).** Three of the four new pair builds reach it or sit at it. No build gets worse by more than 1%. The reasons the old builds do not move: most hold one domain or a pair that is not on the ring; Rend is one crit; and Collapse and Wildfire are area effects, invisible against a single enemy. If the system should matter more in single-target fights, the numbers on Overload, Rend and Ambush are the ones to raise.

## What was NOT changed (intentional)

- The legacy combat path (`use_legacy_combat`) has no marks.
- Enemies do not mark the player (Matthew, 2026-12-05).
- No new artifacts, and the starter items are unchanged.
- `TestResonanceCrystalStacksPerActiveDoT` now clears the Burning mark before its arcane cast: an arcane skill on a burning target ends the burn (Overload), so `resonance_crystal`'s per-DoT bonus and Overload pull against each other. That is the table as approved; noted for tuning.

## Scope

**In:** marks and detonations in `src/combat/`; the game-layer cue and tooltip line; the bot and the benchmarker pressing skills in an order that uses them; a new benchmarker baseline.

**Out:** new artifacts, item sets (plan 8A, which this should be designed to sit beside), enemy changes, the legacy combat path (`use_legacy_combat`).

## File envelope

**Touched:** `src/combat/skills.go`, `state.go`, `engine.go`, `actions.go`, `sim*.go`, new `combat/synergy_test.go`; `src/cmd/benchmarker/` (rotation order, baseline); `src/game/new_adapter.go`, `telegraph.game.go` or a new `synergy.game.go` (cues); `src/ui/tooltip.go`, `artifact_library.go` (one line); `src/game/autoplay.go` (press primers first).

**Forbidden:** `src/entities/` monster AI, `src/levels/`, `src/spells/` beyond a one-line hook if a cue needs it, the legacy combat path.

## Test cases (to be approved before implementation)

*Tests 1 to 6 are in `src/combat/synergy_test.go` and pass, with tests for auto-attacks, external hits and the tooltip tables; the game side is in `src/game/synergy_game_test.go` and `src/ui/synergy_lines_test.go`. Test 7: see "Benchmark" above.*

1. A burn followed by an arcane skill deals the remaining burn ×1.5 at once and clears the burn; an arcane skill with no burn on the target deals its normal damage.
2. A skill does not detonate a mark of its own domain.
3. A detonating hit leaves no new mark; the next primer does.
4. A second primer replaces the first mark; only one detonation follows.
5. Marks expire on their timers and are cleared when the target dies or changes.
6. Each of the six detonations produces its event exactly once (the game layer draws from events).
7. Benchmarker: for at least four of the 14 builds, the primer-first rotation beats the press-on-cooldown rotation by 10% or more in time to kill, and no build gets worse.

## Acceptance criteria

- [x] Matthew has approved or changed the table above. (Approved as drafted 2026-12-05; the interpretations under "How it was built" still need his eye.)
- [ ] Tests 1–7 pass; `go build ./...`, `go test ./...`, the wasm build pass. (1–6 pass and the builds pass; 7 is partly met.)
- [x] `benchmarker --check` passes against a new baseline, with the old-versus-new numbers recorded here.
- [x] Two bot builds (`-autoplay-loadout`) show detonations in their screenshots and logs. (Fireball + lightning: 5 Overloads; lightning + chaos ray + fireball: 6 Collapses, in 9000 ticks each.)
- [ ] Human playtest.

## Open questions (Matthew)

**Answered 2026-12-05: Matthew approved the design as drafted.** Primers and detonators, the six pairs and their numbers as written (question 2), enemies do not mark the player (question 3), each starter kit holds one working pair (question 4). The questions are kept below for the record.

1. **Is primer/detonator the right shape?** The alternatives are (a) stance or resource builders, where skills fill a meter a finisher spends, or (b) pairwise item bonuses, which is what plan 8A item sets already is. Recommendation: primers, because they change what you press and when, not just what you equip.
2. Are the six pairs right, and should the numbers start this high? They are deliberately large so the effect can be felt and tuned down.
3. Should enemies be able to mark the player (a burn that an enemy caster detonates)? Recommendation: not in this plan.
4. The starter loadouts: should each starting kit contain one working pair, so a new player meets the system on floor 1? Recommendation: yes.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-04 | Draft | awaiting review | Design proposal written from a read of `combat/skills.go` and `state.go`. Nothing implemented. |
| 2026-12-05 | Draft | approved | Matthew approved the mark table, the numbers, one working pair per starter kit and no enemy marks. Nothing implemented. The tooltip example "Detonates Shocked" in the design section names a mark that is not in the table; fix it when the tooltips are written. |
| 2026-12-05 | All | implemented, human playtest open | Marks and detonations in the engine, cues and splash in the game, tooltip line, bot and simulator policies, four pair scenarios, new baseline. Build, wasm build, `go test ./...` and `benchmarker --check` pass. Bot runs showed OVERLOAD, COLLAPSE and the "Charged" mark label on screen. Test 7 partly met. See "How it was built". |
