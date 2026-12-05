# Handoff — 2026-12-05, after lore objects, skill synergies, the spell redraws and the knight pass

Read `CLAUDE.md` first, then this file. Read a plan only when you start work in it.

## Hard limits

- Never commit; Matthew commits. Never use git worktrees; work in `C:\Github\Dungeoneer\src` on main.
- Everything from PT1, AI1, FP1, VP1, HP1 and these sessions is uncommitted in the working tree. `git log` does not reflect `src/`.
- Run the bot only from an empty directory (it writes `meta.json` where it runs). Build to a scratch exe and run it there, or use `src\autoplay.bat [speed] [runs]`.
- The rules in `CLAUDE.md` still hold: coordinate invariant, no `os.ReadFile` for game data, regular enemies never call `BasicChaseLogic`/`CombatCheck`, floor setup depends only on the seed, per-level state goes in `levelSide`.
- Propose test cases to Matthew before implementing (project rule). Each plan below already lists its own.
- Ask Matthew for the session's budget; on 2026-12-05 he answered "no strict budget".

## State

`go build ./...`, `go test ./...` and `GOOS=js GOARCH=wasm go build .` passed at the end of the session. `go run ./cmd/benchmarker --check` passed at the end of the session against the baseline rewritten for SY1 (25 scenarios).

## The four plans, A–D

These are the remaining requests of Matthew's fun pass. On 2026-12-05 he approved A as drafted and answered C's text question; only D still waits on him.

| | Plan | State | Blocked on |
|---|---|---|---|
| A | `SY1-skill-synergies.md` | Built 2026-12-05, unplaytested | Matthew confirming the agent's interpretations of the table, then tuning |
| B | `VP1-spell-menu-polish.md` | Phase 1 done; Phase 2: nine effects redrawn (Matthew approved the first four), the artifact skills lit only | Matthew's eyes on the five new redraws; artifact-skill redraws if he wants them; menus can be worked now |
| C | `LR1-lore-in-game.md` | Systems half built 2026-12-05 | Nothing: the next step is the draft of 40 entries for Matthew to approve |
| D | `LG1-level-generator-rework.md` | Options only | Matthew saying what is wrong with today's floors |

### Also built 2026-12-05, outside the four: `KN1-knight-melee-and-animation.md`

Matthew asked for it after playing the redrawn spells (he liked them, the grapple most). Blink fixed, blink and dash redrawn, every character given procedural motion, and the knight's melee given lunge, hit-stop, drawn automatic swings, a staggering finisher and a dash strike. All of it is unplaytested, and the plan lists six decisions the agent made without asking. Read the plan before touching `src/entities/anim.go`, `src/game/pose.game.go` or `src/game/melee.game.go`. Suggested next: Matthew's verdict, then a block or parry, a class choice outside the dev menu, and the artifact-skill redraws.

### A. Skill synergies (`SY1`)

- **Built 2026-12-05.** Rules in `src/combat/synergy.go` and the skill-activation block of `engine.go`; cues, the mark label and area splash in `src/game/synergy.game.go`; `ui.SynergyLine` in the tooltip and artifact library; the bot presses primers and detonators (`AutoPlay.nextSkillSlot`); the benchmarker has `--primers` and four `synergy_*` scenarios.
- **Matthew has not seen the interpretations.** He approved the table as drafted, and it did not fit the artifacts that exist. The plan's "How it was built" lists eight points; the ones that change play are: fireball now leaves a burn (6 a second for 4 s), any rooting skill leaves Rooted, Entangle roots the target for 3 s, auto-attacks never detonate, and the knight's starter kit has no pair. Ask him to confirm or change them before tuning.
- **Benchmark test 7 is partly met.** Only one of the original builds (Perma Shadow) gains 10% from playing primer-first; three of the four new pair builds do. The old builds mostly hold no ring pair, and Collapse and Wildfire do nothing against a single enemy. The plan has the table.
- **Watch:**
  - Run `go run ./cmd/benchmarker --check` after any change, and compare with `--primers`.
  - `resonance_crystal` (bonus per DoT) and Overload (an arcane skill ends the burn) pull against each other.
  - A mark belongs to the engine's one target; two enemies cannot be marked at once.
  - The legacy combat path has no marks.

### B. Spell, menu and depth polish (`VP1`)

- **Done:** Phase 1 (depth) except the stair transition (1.7). Phase 2 redraws for Lightning Strike, Lightning Storm, Fractal Bloom and Chaos Ray. Floor light and scorch marks for every other spell and artifact skill (`src/spells/polish_glows.spells.go`, 2026-12-05), with nothing redrawn. **Matthew then played the four and liked them, so fireball, arcane spray, fractal canopy, the slash combo and the grapple were redrawn in the same style (2026-12-05, bot screenshots only).** Shared helpers in `src/spells/polish.spells.go` (`DrawSoftDot`, `fillGroundFan`, `strokeGlow`, `strokeGroundRing`, `hash01`); the grapple is drawn in `src/game/grapple.game.go`.
- **Left, in suggested order:**
  1. Matthew's verdict on the five new redraws in motion (see "For Matthew to check" below). The artifact skills (ground slam, shadow strike, taunt, root bind, execute, arcane surge, blood price), arcane bolt and blink are lit but not redrawn; ask before doing them.
  2. A cast flash at the caster (2.3).
  3. Phase 3 menus and HUD: start with a screenshot of each screen; none has been reviewed. The flat red and blue discs and the debug-text prompts are the most visible.
  4. Shaders (2.4): waits on the Void Rift pilot's one manual check.
  5. The stair transition (1.7).
- **Watch:** drawing only, no rule changes. Draw time was 0.56 ms a frame in the last bot run (five artifact skills) against a 25% limit on 0.53.

### C. Lore in the game (`LR1`)

- **What:** readable objects on floors (stones, journals, murals) that open the text where they stand; any unlock offers the text at once; about 40 more entries cut down from `design-docs/lore/`; bestiary and artifact pages that unlock on first kill and first pickup; library categories and counts.
- **Built 2026-12-05:** up to two lore objects a floor (`src/game/lore_objects.game.go`), the reader panel (`src/ui/lore_reader.go`), read-on-find for vault and dialogue unlocks, world paused while reading. A lore object is an `entities.NPC` with `OnInteract`, so it lives in the NPC list and needed nothing new in `levelSide`. The plan's "How it was built" section has the details.
- **Matthew answered 2026-12-05:** the agent drafts the 40 cut-down entries in one file, inventing nothing; he approves or rewrites before they ship. Still open: a reward for finding lore, and whether two objects a floor is right.
- **Left, in suggested order:** the 40-entry draft with `biomes` tags (nothing is tagged yet, so the biome preference does nothing today); test 1's length and category checks; bestiary and artifact pages; library categories, counts and "new" markers.
- **For Matthew to check in play:** whether the pale glow is enough to notice an object from a doorway; whether the text is readable; that in the crypt an inscribed stone uses the same sprite as one of the statues.
- **Watch:**
  - Object placement must depend only on the floor seed, and which entry an object holds must not change the floor's layout.
  - Save through `src/storage`; new data directories need the `go:embed` line.
  - In the hub the lore library is opened by speaking to the Oracle at the Library (`camp.game.go`, NPC id `librarian`). Design the reader so he can open it, and consider giving him a line about the newest entry found.

### D. Level generator rework (`LG1`)

- **What:** options, not a plan. A: build a graph of the floor first (main path of beats, side branches with rewards). B: hand-drawn room templates. C: floors of several small levels joined by stairs. D: tidy only (remove the package-level state, give the generator its own `rng`). Recommended: D, then A with a few of B's templates; C later.
- **Needs from Matthew:** what is wrong with today's floors, in his words. Also how long a floor should take, whether structure differs by biome, whether he will draw templates.
- **Can start without him:** option D. It changes no layout if done carefully, and `levels/determinism_test.go` will say so. It is a precondition for the others.
- **Watch:** this is the riskiest of the four. Decoration, the vault stair, chests, NPC placement and the bot all assume today's rooms; the floor-7 doorway stall is still unexplained. Run the plan's tests on 100 seeds per biome and several full bot runs before calling anything done.

### Also designed 2026-12-05, outside the four: `QS1-quest-system.md`

Design only; nothing is built. Read `QS1-HANDOFF.md` first.

- **What happened:** Matthew asked for a quest system from his lore, liked the quest log's layout and rejected the first 31 quests. He then said "resolve the conflicts… I really need the quests to capture the true spirit of the philosophy of the game." In a second session the agent read `design-docs/lore/`, ruled on every open conflict and rewrote the plan.
- **The rulings (Matthew has not read them):** the lore folder wins over the text in the game, so Varn's thirteen dialogue trees are to be rewritten from `characters/varn.md`; quests have five beats (the ask, the use, what it left, the absence, the return) and their log entries never close; no Reach number, meter or score anywhere; plan `10B`'s alignment score is cut in favour of a ledger of what the player did.
- **The quest set:** Varn V1–V7 and one quest for each of the five minor souls, playable with what the game has. Seris, Mira and Kael are an outline for `10A`.
- **Changed files:** `QS1-quest-system.md` (rewritten), `QS1-HANDOFF.md`, `design-docs/mockups/quest-log.html` (wording and sample data; layout unchanged), a row in `_QUEUE.md`, an entry and a table row in `CLAUDE.md`, and a one-line canon note at the top of `10A`, `10B` and `LR1`. Nothing under `src/` or `design-docs/lore/`.
- **Blocked on:** Matthew's answers to the plan's seven open questions. After that, one draft file of every line for his approval. The engine and log can start once the rulings are approved.
- **Affects other plans:** LR1's 40-entry draft must follow ruling 1 (which `lore.json` entries stay, go, or become the Mad Scholar's accounts). Do not build `10B`'s alignment system before Matthew answers.

## Other open items

### Hub (`HP1-hub-polish.md`)

The hub is now **the Threshold**, a camp built in code (`src/game/camp.game.go`): a ledge over the void with a central fire and four places (the Descent with the portal, the Empty Thrones, the Still Pool, the Library), dressed from the meta save (a grave per death up to 16, small fires at 1, 3, 6 and 10 completed runs, a light at each place once an NPC is met or its milestone is earned). `useCampHub` in that file switches back to `levels/hub.json`, which is untouched. Hub people are placed through `g.hubSpot` and `campSpots`. Seen only in bot screenshots with a made-up save.

- **The Library:** the lore library is opened by speaking to the Oracle (NPC id `librarian`) at the Library; the wall and the lore pedestal are gone. He has no dialogue of his own yet. The Artificer lost the Oracle sprite to him and uses `Minotaur` as a placeholder; Matthew to confirm or pick another.
- **Never seen:** a first-run camp (fire and portal only), walking the camp, the portal prompt and entering a run by hand (the bot calls `StartRun` directly), the shop and artificer at their new spots.
- **Matthew to decide:** whether the camp stays; whether it is too dark (`hubAmbientLight` in `lighting.game.go`); whether the zoom should reset on every return; whether `8B-hub-shop-upgrades.md` should be rewritten for the camp, since it assumes the old map's coordinates.
- **Not built, from the camp idea:**
  - The Reliquary: the loadout as a wall of niches (`MetaSave.ArtifactCollection`, `ArtifactLoadout`). A fifth lobe must take an axis from the fire, where the graves are now.
  - Echoes as figures at the pool (`MetaSave.EchoFiles`, `g.openEchoShrine()`); they must be NPCs or props, never `Monsters`.
  - The defeated NPC back at their plinth and betrayal shown (`NPCMetaState.DefeatCount`, `Betrayed`; `spawnHubNPCs` already swaps Varn's sprite after a defeat). `campPlinths` needs keying by NPC id.
  - The Descent showing the next floor's biome. Settle first whether the hub can know it: there is no `RunState` in the hub, and it must not show a biome the run then does not use.
  - What killed you on each grave: needs a new capped list in `MetaSave` with a zero-safe migration.
  - A visible thickness at the ledge's edge.

### For Matthew to check in play (PT1 third pass, VP1 Phase 2, SY1, KN1)

- KN1: blink after a right-click move (it used to slide back through walls); how the walk hop, lean and breathing read at normal zoom, and whether any of it is too much; hit-stop length; whether stagger and the dash strike make the knight too strong; the knight is chosen from the dev menu ("Play as Knight").

- Skill synergies: whether the mark label over the target and the detonation pop-up read well in a fight, whether the shake of 4 per detonation is too much, and whether fireball with its new burn is too strong.
- The fireball no longer leaves the room after a kill, and whether the delay before projectile damage feels fair.
- The targeted fireball's arc.
- Lightning Strike, Lightning Storm, Fractal Bloom and Chaos Ray in motion: **seen and liked, 2026-12-05.**
- The five redraws made after that: fireball (tail, burst, 2 px shake), arcane spray (lit cone, streaks, arcs), fractal canopy (upright tree, round healing ground), slash combo (crescent, cuts, slam with a 2.5 px shake), grapple (rope, hook, bite). None has been seen in motion by anyone.
- Whether the 2 px shake per strike is too much during a storm (about fifteen strikes in three seconds).
- Fractal Bloom's colour: it rendered cyan, the tint was changed to green and never re-shot.

He should know: a doomed monster can still land a hit before the projectile arrives; a homing projectile passes through a wall if the target steps behind one after the cast.

### Older, still open

- Human playtests of AI1, PT1, FP1 and the VP1 depth pass; difficulty is tuned from bot runs only and is probably too low.
- The floor-7 boss-doorway bot stall: not reproduced; report and leads at the end of `PT1-playtest-fixes.md`.
- Void Rift VFX pilot: one manual in-game check left (the Active plan in `_QUEUE.md`).
- W1 web build: manual Chrome playtest.
- Phase 6 manual tests T1–T9.

## To take a screenshot

- **Hub:** the bot starts a run at tick 120, so `-autoplay -autoplay-shots shots -autoplay-shot-every 60 -autoplay-ticks 110` gives one hub shot. Put a `meta.json` in the scratch directory to choose what the camp shows, for example `{"version":1,"completed_runs":4,"total_deaths":9,"npc_meta":{"varn":{"met":true}},"hub_state":{"shop_unlocked":true,"upgrades_unlocked":true,"echo_shrine_unlocked":true,"lore_library_unlocked":true}}`. For a view of the whole camp, temporarily set the zoom to about 0.62 after `hubCamScale` is applied in `loadHub`, and remove it afterwards.
- **A spell:** `-autoplay-loadout item_0_3,item_0_26,item_0_35,item_2_63` is chaos ray, lightning, lightning storm, fractal bloom. Shots are on a timer, so add a temporary hook in `AutoPlay.step` that sets `a.shotDue` a few ticks after the spell first appears in `g.ActiveSpells`, and remove it afterwards.

## End of session

Update the progress log of the plan you worked in, `plans/_QUEUE.md` and `CLAUDE.md` so they agree, delete or rewrite this file, and report what was verified and what was not.
