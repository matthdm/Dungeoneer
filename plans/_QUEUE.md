# Work Queue

Single source of truth for what's active, queued, blocked, and done. Update this whenever a plan changes status. Plans not in this file do not exist as far as agents are concerned.

---

## Active plan

The one plan currently being worked. There is only ever one active plan at a time.

> **Active:** [`../docs/superpowers/plans/2026-07-26-void-rift-vfx-pilot.md`](../docs/superpowers/plans/2026-07-26-void-rift-vfx-pilot.md)
>
> Void Rift VFX shader pilot — Kage-shader glow/rift primitives proving out a new visual pipeline on two new CR1 void-domain artifacts (`void_rift_catalyst`, `voidbound_pendant`). Lives outside `plans/` (written under `docs/superpowers/`) but is tracked here as the actual in-flight work — do not treat it as untracked ad-hoc work. **Status as of 2026-09-15: Tasks 1–6/7 code-complete** (shader primitives, artifact registration + engine tests, both visuals, game-layer wiring, icons/flavor — all present and uncommitted; `go build ./...` clean, `go test ./combat/... ./items/... ./game/...` all `ok`). Only Task 7 Step 5 remains — manual in-game verification via the new "Void Rift Test" dev-menu entry, plus screenshot-based visual tuning per the design spec's Open Question #2 — deferred to a later session. Design spec: `docs/superpowers/specs/2026-07-26-void-rift-vfx-pilot-design.md`, plan: `docs/superpowers/plans/2026-07-26-void-rift-vfx-pilot.md`.
>
> ⚠️ Phase 6 (6A/6B/6C) is implemented but **untested**. Manual test plan T1–T9 remains deferred. See CLAUDE.md for test scenarios.

---

## Queued (priority order)

Plans ready to be picked up next. Top of list = next active. When the active plan completes, promote #1 below.

| # | Plan | Size | Depends On | Notes |
|---|------|------|------------|-------|
| 1 | `W1-web-desktop-deploy.md` | Medium | — | Chrome (WASM) build alongside the Windows build from one codebase: embed read-only data (`src/gamedata`), build-tagged save storage with a `localStorage` backend (`src/storage`), web bundle + CI. **In progress since 2026-10-08 at Matthew's request, alongside the Active plan above:** Phases 1–3 and 5 code-complete and uncommitted (embedding, storage, web bundle, CI workflow); boots and saves in headless Chrome. Open: manual Chrome playtest (Phase 4), itch.io upload, first CI run, main-menu Exit entry on web (see the plan's Open questions). |
| 2 | `AI1-enemy-senses-telegraphs.md` | Large | — | Enemy senses and telegraphed attacks: line-of-sight and hearing, notice → engage → search → return states, wind-up before every regular enemy attack, on-screen cues. First of four planned enemy-AI plans (AI2 tactics, AI3 character, AI4 Living Dungeon hooks are not drafted). Drafted 2026-10-08 at Matthew's request. **In progress since 2026-10-08:** Phases 0–4 code-complete and uncommitted (senses, behaviours, telegraphed attacks, cues; biome casters now cast); build, wasm build, `go test ./...` and `benchmarker --check` pass. Open: the game has not been launched since, so the cues are unseen and Phase 5 (playtest and tuning) is untouched. Swarm enemies now deal damage where before they dealt none. |
| — | `PT1-playtest-fixes.md` | Medium | — | Playtest-driven bug and feel fixes plus the `-autoplay` bot. **In progress since 2026-12-04 at Matthew's request, alongside the plans above:** 14 fixes code-complete and uncommitted (runs started with no abilities, upgrades applied twice, floor skipping, world not pausing in dialogue, doors, boss camera, healing); all tests, wasm build and `benchmarker --check` pass. **Third pass 2026-12-04:** fireball and arcane bolt damage now lands when the projectile does (homing projectiles, `src/game/pending_hits.go`, `Monster.PendingDamage`); unit-tested and bot-run, not watched by a human. Open: human playtest, difficulty tuning, Matthew's call on how artifacts are acquired. |
| — | `FP1-fun-pass.md` | Medium | `PT1` | Fun pass, first three of Matthew's five requests. **In progress since 2026-12-04, code-complete and unit-tested, no human playtest:** enemy pressure (melee charge, call-out to nearby enemies, ranged reach, steeper HP/damage scaling), room decoration and per-tile torch lighting, one stair-linked vault per floor. Also fixes floor generation not being repeatable for a seed. Not started: skill synergies, spell/menu polish, lore in the game. **Matthew playtested Parts 2 and 3 on 2026-12-04:** torches thinned, moved to walls and made walkable; the vault moved off the floor's grid into a level of its own. Re-playtest open. |
| — | `SY1-skill-synergies.md` | Medium | `FP1` | Fun pass request 1, second half: marks one domain leaves that another detonates. **Implemented 2026-12-05, bot screenshots only:** design approved by Matthew as drafted; marks and detonations in `src/combat/synergy.go`, cues and splash in `src/game/synergy.game.go`, tooltip line, bot and benchmarker policies (`--primers`), four pair scenarios, new baseline (25 scenarios). The table had gaps; the agent's interpretations are listed in the plan for Matthew to confirm (fireball now burns; any root leaves Rooted; Entangle roots; auto-attacks never detonate; the knight starter has no pair). Benchmark test 7 partly met. Open: human playtest, tuning. |
| — | `KN1-knight-melee-and-animation.md` | Medium | `VP1` | At Matthew's request 2026-12-05. **Implemented the same day, bot screenshots only, unplaytested:** blink fixed (a stale click path dragged the player through walls), blink and dash redrawn with afterimages, procedural motion for every character (walk, breathing, turn, wind-up, lunge, recoil), and melee feel for the knight (drawn automatic swings, lunge, hit-stop, a finisher that staggers, a dash strike). Six decisions in the plan wait on Matthew. A block or parry is the suggested next step. |
| — | `VP1-spell-menu-polish.md` | Large | `FP1` | Fun pass request 4, plus a "depth" phase. **Phase 1 (depth) implemented 2026-12-04, unplaytested:** contact shadows, body shadows pushed away from lights, torch glow, two-cell-high outer walls with walls in front of the player faded, a parallax far floor and fog below the level, hit hops, death tosses and loot pops (`src/game/depth.game.go`). The player's targeted fireball now arcs (it homes, so it cannot miss); every other projectile stays flat on purpose. **Phase 2 done for four spells 2026-12-04** (Lightning Strike, Lightning Storm, Fractal Bloom, Chaos Ray: spell light on the floor, fading scorch marks, new draw routines), seen in bot screenshots only. **2026-12-05:** every other spell and artifact skill now lights the floor and, where it strikes, leaves a mark (`src/spells/polish_glows.spells.go`); nothing redrawn. Not done: the stair transition, the cast flash, shaders (2.4), panel open/close animation (3.4). Overlaps `9A`–`9D`, which it does not repeat. **2026-12-05: Matthew approved the four redrawn spells; fireball, arcane spray, fractal canopy, the slash combo and the grapple redrawn to match, bot screenshots only.** **Phase 3 (menus and HUD) implemented 2026-12-05, screenshots only:** one look for every menu (`src/ui/skin`), glass orbs and a framed skill belt, the hero panel merged into the inventory as one Character screen, Escape closes what is open before it opens the pause menu, the wheel over a panel no longer zooms the world. `-ui-shots <dir>` saves a picture of every screen. |
| — | `HP1-hub-polish.md` | Medium | `VP1` | Hub polish, at Matthew's request 2026-12-04. **Phase 1 implemented 2026-12-04, one bot screenshot, unplaytested:** lighting and the depth pass now run in the hub, the portal and campfires are lights, campfires placed around the portal and the NPC row, zoom reset on entering the hub. **Phase 1b 2026-12-05:** the hub is now a camp built in code (`src/game/camp.game.go`, switch `useCampHub`), dressed from the meta save; bot screenshots only. Phases 2 (bare quarters, dressing, portal as focal point) and 3 (prompts) wait on Matthew's answers in the plan. |
| — | `LR1-lore-in-game.md` | Medium | `FP1` | Fun pass request 5: readable lore objects on floors, read-on-find, about 40 more entries from `design-docs/lore/`, bestiary and artifact pages. **Systems half implemented 2026-12-05 at Matthew's request, bot screenshots only:** lore objects on floors (`src/game/lore_objects.game.go`), a reader panel that opens where the entry is found (`src/ui/lore_reader.go`), world paused while reading. Not started: the 40 new entries (agent drafts, Matthew approves), bestiary and artifact pages, library polish. |
| — | `LG1-level-generator-rework.md` | Large | `FP1` | Reworked level generator. **Drafted 2026-12-04 as options only; needs Matthew to say what is wrong with today's floors before it can be planned.** |
| — | `OB1-first-arrival.md` | Large | — | Onboarding, at Matthew's request 2026-12-05. **Designed and planned the same day; nothing built.** A new save is taught by the Oracle in the hub (move, interact, read lore), then in a room under the fire, the Proving Ground (target and attack, get out of a wind-up, mark and detonate), earning its four starter artifacts one lesson at a time; the portal opens when the lessons are done. After a save's first ended run the Proving Ground gains practice stones (stance, number, kind, depth, endless, loadout) and a damage tally. Also: one-time lines for things first met on floors, a Marks page in the pause menu, and a rescue for a player stuck in a wall. Design approved by Matthew, including 30 test cases: `docs/superpowers/specs/2026-12-05-first-arrival-onboarding-design.md`. Task 1 is a throwaway check that a monster can be fought in the hub, which nobody has done. |
| — | `QS1-quest-system.md` | Large | — | Quest system, quest set and quest log. **Design only; nothing implemented.** Matthew liked the log layout and rejected the first 31 quests. **2026-12-05, second session:** at his instruction the agent ruled on every open conflict (the lore folder wins over the game's text; five-beat quests that never close; no Reach number or any meter; `10B`'s alignment score cut) and rewrote the quest set from `design-docs/lore/characters/` (Varn V1–V7, five minor souls). **Matthew has not read the rulings.** Next: his answers to the plan's seven open questions, then one draft file of every line for his approval; the engine and log can start once the rulings are approved. Start from `QS1-HANDOFF.md`. Mockup: `design-docs/mockups/quest-log.html`. |
| 3 | `8A-item-sets.md` | Large | — | Set registry, set bonuses (2-piece and 3-piece), tooltip + HUD UI. 3 starter sets: Stormcaller, Fractalist, Chainbreaker. Not yet started (drafted 2026-04-30 only) — was incorrectly marked Active while unstarted; demoted here until Void Rift pilot completes. |
| 4 | `8B-hub-shop-upgrades.md` | Large | `8A` | Shop NPC, upgrade station, 8 starter upgrades. |
| 5 | `9A-polish-transitions-camera.md` | Small | `8B` | Fade transitions, screen shake, boss intro pan. |
| 6 | `9B-polish-visual-effects.md` | Medium | `9A` | Particle system, damage numbers, death fades. |
| 7 | `9C-polish-audio.md` | Medium | `9B` | Audio engine, SFX hookups, music, volume wiring. |
| 8 | `9D-polish-hud-navigation.md` | Small | `9A` | Minimap, floor indicator, status effect icons. |
| 9 | `10A-additional-npcs.md` | XL | `9D`, `9C` | Seris, Mira, Kael — full arcs + boss fights. |
| 10 | `10B-abaddon-meta-narrative.md` | Large | `10A` | Abaddon, alignment system, endgame dialogue. |
| 11 | `10C-world-expansion.md` | Large | `10B` | 4 new biomes, hub evolution, cross-NPC dialogue. |
| 12 | `11A-glyph-language.md` | Large | `10C`, `10B` | NG+ glyph cipher system — inscription stones, fragment items, codex UI, 25–30 authored shrine messages. |

### Backlog (schedule when triggered)

These are independent and can be slotted into any available position. See the roadmap's Backlog section for trigger conditions.

| ID | Plan | Trigger |
|----|------|---------|
| B.1 | `backlog-fov-dynamic-ray.md` | Before any map size increase beyond 64×64 |
| B.2 | `backlog-astar-heap.md` | When monster count or map size causes frame drops |

---

## Blocked

Plans that cannot start until a dependency clears. Each entry must name what it's waiting on.

_None._

---

## In-flight legacy plans

Plans that predate this system but follow the same conventions.

- [`../OFFSET_UNIFICATION_PLAN.md`](../OFFSET_UNIFICATION_PLAN.md) — coordinate system stabilization. Phases 0–2 done; 3–5 open. Treated as concurrent with the active plan because it touches a different file envelope (`src/coords/`, `src/collision/`, render code).

---

## Completed

Most recent first.

| Date | Plan | Notes |
|------|------|-------|
| 2026-07-06 | `CR1-combat-overhaul.md` | GW1-style artifact combat: 23 items, 14 builds, decoupled engine, benchmarker. All 14 builds verified ≥90% survival. Corrected completion date — plan was marked done 2026-06-29 but continued to accumulate real work (spell migration, bespoke artifact visuals, playtest fixes, mana routing) through 2026-07-06; that follow-on work was never reflected here until this reconciliation pass. Moved to `plans/COMPLETED/` (first plan to actually follow that step — see `_PROTOCOL.md` session-end #6; historical entries below predate this and were never physically moved). |
| 2026-07-05 | `7A-echoes-of-self.md` | Echo recorder, 3 entity types (Wicked/Hero/Memory), ghost tint, spawner, Echo Shrine UI, Remnant award on WickedEcho death. |
| 2026-07-04 | `7B-living-dungeon-ai.md` | BehaviorTracker, PlayerProfile, DungeonMood inference, GenParamsDelta, dungeon whispers. All wired; build and tests pass. |
| 2026-06-02 | `6C-lore-system` | Lore registry, 15 entries, unlock_lore action, lore library UI, hub pedestal. ⚠️ Untested. |
| 2026-06-02 | `6B-ng-plus-dialogue` | meta_flag conditions, SelectTree NG+ branching, varn_ng1/2/3+betrayed trees. ⚠️ Untested. |
| 2026-06-02 | `6A-full-meta-save` | MetaSave v1, milestones (4), toast UI, run-end stat tracking, hub guards. ⚠️ Untested. |
| 2026-06-01 | `5C-boss-selection` | Varn boss entity, pre/post dialogue, arena chain tint, boss selection engine |
| 2026-06-01 | `5D-hub-npc-quarter` | Hub NPC spawning, varn_hub.json wired, npc_positions in hub.json |
| 2026-05-28 | `5B-varn-arc` | varn_phase3.json (ascension trigger) + phase 3 spawn rule. All other content was already implemented. |
| 2026-05-28 | `5A-npc-phase-tracker` | NPCPhaseTracker, floor-entry auto-advance hook, add_trust clamping, trust_decay action, unit tests. |
| 2026-05-28 | `runstate-serialization` | Full mid-run save/load via RunSave + PlayerSnapshot; save on floor transition, clear on death/victory. |
| 2026-05-28 | `options-menu` | Options screen with fullscreen toggle, volume slider, controls rebind via ControlsMenu. |
| 2026-05-28 | `load-game-menu` | Load Game screen with run summary and Resume Run detection. |
| 2026-05-27 | `4F-loot-refinement` | Chest variants, Iron Key, locked-chest interaction, loot rarity scaling, loot tests. |

---

## How to update this file

- **Promote a queued plan to active:** edit the plan's frontmatter `status: active`, move the entry from Queued to Active, set its `last-touched` date.
- **Complete a plan:** move the plan file to `plans/COMPLETED/<plan-id>.md`, append to Completed section here, pick #1 from Queued and promote it.
- **Block a plan:** move from Queued to Blocked, name the dependency.
- **Add a new plan:** copy `_TEMPLATE.md` to `plans/<plan-id>.md`, fill it in, append to Queued at the appropriate priority.
- **Slot a backlog item:** when the trigger condition is met, move the backlog entry to Queued at the appropriate priority position.

## Queue health rules

- Queued list should never exceed ~25 plans. If it grows beyond that, consolidate or defer.
- Every plan in Queued must have its `depends-on` list satisfied by plans above it (or by Completed plans).
- If two plans have no dependency on each other, they can technically run in parallel on separate branches. The agent protocol still works one at a time; parallelism requires human coordination.
