---
plan-id: AB1-abilities-pass
status: active
owner: agent
branch: main (Matthew commits)
depends-on: []
last-touched: 2026-12-05
---

# Plan: Abilities pass — benchmarker, balance, effects, icons

## Goal

Matthew's request, 2026-12-05: go through every ability and build, make them look better, balance them, improve the skill icons, and make the benchmarker give build evaluations that can be trusted. Done means: the benchmarker plays a build through the floors the game actually generates and its numbers agree with a bot run; every named build wins a run 60–85% of the time in it and none is unkillable; every ability effect is drawn in the style Matthew approved on 2026-12-05; every skill and artifact has a shaded icon.

## Approved by Matthew (2026-12-05)

- Order: benchmarker, balance, effects, icons.
- Balance goal: a build clears the floor it is made for 60–85% of the time.
- The tests listed under Acceptance criteria.

## Why the old benchmarker could not be trusted

Found by reading `src/combat/sim.go`, `sim_run.go` and the game's own numbers:

| | Old simulator | The game |
|---|---|---|
| Enemy HP | `50 + 25×floor` (225 on floor 7) | role `BaseHP` × (1.25 + difficulty): a floor-7 crypt melee has 67 |
| Enemy damage | `10 + 3×floor` every 2 s | role `BaseDamage` × (1.25 + 0.75×difficulty), on the role's own wind-up cycle |
| Fight | one endless stream, never a pause | rooms of 1–5 enemies with walks between, 25% heal on descending, 40% on level-up |
| Player stats | whatever the scenario says (most have ~50 points) | all 1 at the start, 3 points a level; about 20 points by floor 6 |
| Auto-attack damage | `10 + STR` | `5 + 2×STR` |
| Mage reach | 6 tiles | 8 tiles |
| `enemy_pool`, `biome` | never read | decide which enemies appear |

## Approaches considered

1. **Patch the stream model's numbers.** Cheap, but an endless stream with no rooms, no rest and no level-ups still cannot say whether a build finishes a run.
2. **Drive the real game headless.** Most faithful, but the `game` package needs Ebiten and a window; seconds per run instead of milliseconds, so no tuning loop.
3. **A run simulator in `src/combat` that mirrors the game's data (chosen).** Enemy stats, scaling, encounter templates and enemy budget are copied into `combat` and a test in `game` fails if either side changes alone. Fast enough to run 25 builds × 500 runs in seconds; checked against `-autoplay` bot runs.

## Scope

**In scope:** `src/combat` (simulator, skill numbers), `src/cmd/benchmarker`, scenarios and baseline, `src/spells` (effect drawings), `src/items/artifact_icons.go` and icon loading, the tests above, this plan and the status docs.

**Out of scope:** enemy numbers (balance is done on skills), the legacy combat path, boss fights, `cmd/combatvis` beyond keeping it building, menus, anything in `design-docs/lore/`.

## Acceptance criteria

- [ ] A test fails if the simulator's enemy stats, scaling, templates or budget differ from the game's.
- [ ] The same scenario and seed give the same result.
- [ ] A build with no skills dies; a floor with no enemies costs no HP.
- [ ] Simulator and bot agree on the same loadout (floor reached, within the spread of the bot's runs).
- [ ] Every named build wins 60–85% of runs; none takes zero damage.
- [ ] Every artifact and spell has a bespoke icon; no two are the same image.
- [ ] Every redrawn effect draws without error and finishes.
- [ ] `go build ./...`, `go test ./...`, the wasm build and `benchmarker --check` pass.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-05 | Plan | Approved | Order and balance band approved by Matthew in the session. |

## What was NOT changed (intentional)

_None yet._

## Open questions

_None yet._
