# The First Arrival: onboarding, the Proving Ground, first-time moments, the Marks page and the unstuck rescue

Design, 2026-12-05. Status: approved by Matthew 2026-12-05. Nothing is built.

Suggested plan id: `OB1`. The implementation plan goes in `plans/OB1-first-arrival.md` once this is approved.

## Why

The game explains almost nothing. A new player is not told how to move, target, attack or cast, what a wind-up is, that skills mark and detonate, what the camp is, or what any of it means. A player who ends up inside a wall has no way out.

Matthew's brief, in his words: "the game does not do a good job explaining lore, game mechanics, controls, how to get unstuck when you get stuck in a wall".

He asked that it follow four rules (from a talk on onboarding he summarised):

1. Introduce a mechanic in a safe place, then require the player to use it to progress.
2. Combine earlier mechanics into a stacked challenge.
3. Present it with the same graphics, sound and story as the rest of the game.
4. Do it inside the opening of the game, so the player feels they are playing and not being taught.

He also asked for the feel of the Guild at the start of Fable: the player learns the systems in the home place, is progressing while they do, and is then sent out.

## Goals

- A new save's first minutes in the Threshold teach moving, interacting, reading lore, targeting and attacking, getting out of a wind-up, and mark-then-detonate, each by requiring it.
- The player earns their four starter artifacts there, one lesson at a time.
- The first lore the player reads tells them where they are.
- The room where the lessons happen stays as a place to try builds against traces the player sets up, with damage measured on the spot.
- Things that cannot be staged in the camp (a vault stair, a lore object, a chest, an artifact that did not fit) are explained once, the first time they come up on a floor.
- Everything learned can be read again from the pause menu.
- A player inside a wall is moved out without doing anything, and can ask to be moved if stuck some other way.

## Non-goals

- No separate tutorial level and no change to floor generation.
- No restyle of the existing prompts, toasts or menus (`VP1` Phase 3 and `HP1` Phase 3 own those).
- No new lore facts. `design-docs/lore/` is Matthew's and is not edited.
- No teaching for the knight. The knight is only reachable from the dev menu and its starter kit has no mark-and-detonate pair. A knight skips the arrival.
- No fix for the cause of wall-sticking. The rescue records where it happens so the cause can be found in a later plan.
- The stat screen, the shop, upgrades and the echo shrine are not taught here. Each only appears after a milestone and can be given a first-time line later through the same mechanism.

## Anti-goals

These would make it a failure even if it works:

- A popup box of instructions over the game, or the game pausing to explain.
- A lesson the player can walk past.
- A player who can die, lose progress or get locked out during the arrival.
- A returning player made to sit through it again.
- A save that reaches a run without its starter artifacts.

## What the project already has

- **The Threshold** is built in code (`src/game/camp.game.go`): a ledge over the void with a central fire and four places joined to it by causeways (the Descent with the portal, the Empty Thrones, the Still Pool, the Library). Tiles off the ledge are closed and have no sprite. What stands on it is read from the meta save. A first-run camp is the fire and the portal and nothing else.
- **Combat runs in the camp.** The hub and a floor share one update loop; monsters, spells and the combat engine are not switched off there. Nobody has fought in the camp, so this is unproven (see Risks).
- **Starter artifacts** are four mage items given to every save by `migrateMetaSave` (`StarterArtifacts` in `src/game/metasave.go`): arcane bolt, arcane spray, blink, fireball. Fireball leaves Burning and an arcane skill detonates it (Overload), so the kit already holds one pair.
- **The mage has no dash.** Dash comes from the knight's boots or the `innate_dash` upgrade. The mage's way out of a wind-up is to walk or blink.
- **Lore objects and the reader** exist (`src/game/lore_objects.game.go`, `src/ui/lore_reader.go`): an `entities.NPC` with `OnInteract`, a pale glow until read, `[E] Read`, the world waits while the panel is open. `g.readLore(id)` unlocks and shows an entry.
- **Toasts** queue through `g.pendingToasts`. **Prompts** are a single one-second debug-text line (`ShowHint`).
- **Keys are rebindable** (`src/controls`); any text that names a key must read the binding.
- **The lore** says the Threshold "did not exist before you arrived" and accretes from the player's cycling (`the-hub.md`), and that earlier cyclers left warnings for whoever came after (`the-player.md`, `glyph-language.md` Category III). The "Oracle" in the camp's Library is a placeholder with no lore of its own; the Oracle sprite belongs to the Hollow Monk and to Mira's last form.

## Approaches considered

**A. Popup hints that react to what the player does, plus a guide page.** Cheap, never forces anything. Rejected as the main approach: it breaks rules 1, 3 and 4. A slice survives as the first-time moments and the Marks page.

**B. A scripted tutorial level before the first hub.** Guarantees every lesson. Rejected: breaks rule 4, is the largest build, and would need re-scripting whenever combat changes.

**C. A fixed run of opening rooms on floor 1.** Meets all four rules. Rejected after Matthew's Fable suggestion: it needs the floor generator to pin rooms, which is the riskiest code in the project and has a rework pending (`LG1`).

**D. The arrival, taught in the Threshold. Chosen.** The camp is built in code, is safe by nature, and is the true opening of the game. Matthew approved the flow on 2026-12-05 and then shaped it further (see Decisions).

## The design

### 1. The arrival

On a new save the player wakes by the fire. The ledge is the fire's own ground, one causeway, and the Library at its end, where a figure stands in a small light. There are no other places and no portal light. Each lesson done makes the next piece of ledge form out of the dark, so the camp is built by the player's own progress.

**The teacher is the Oracle** (Matthew's decision, 2026-12-05), using the Oracle sprite and portrait. He is the same person who later keeps the lore library at that spot (NPC id `librarian`); from the first arrival he is always there, and speaking to him opens the library once its milestone is earned, as today.

- He speaks through the existing dialogue panel when the player talks to him, and his trees live in `src/dialogues/` like every other NPC's.
- During a lesson he says one short line at a time without stopping play. It appears over his head in the world and fades; it is never a box over the game.
- He goes where the lessons are: at the Library for lessons 1 and 2, at the edge of the Proving Ground for 3 to 6, back at the Library afterwards.
- He says nothing about who he is. His lines teach and point; they add no lore facts (see section 8).

Where a lesson needs a key, the key is shown in the world beside the thing it acts on, not in his speech:

```
                 [C]              <- over the trace: "choose it"
                 ╱▔╲
                 ▏☗▕   trace
                 ▔▔▔
       "It will not strike back. Choose it."     <- over the Oracle
```

Words are drawn in the world with the UI face (`basicfont.Face7x13`), and key names come from the player's bindings.

The opponents are **traces**: what is left of earlier cyclers, drawn with the existing echo ghost tint. A trace's blow cannot take the player below 1 HP. Standing by the fire restores health and mana. Killing a trace gives no experience, gold or loot (the player must still be level 1 when the run starts).

Lessons 3 to 6 happen on **the Proving Ground**, a single open room reached by a stair down from beside the fire. Matthew asked for this on 2026-12-05: one place that holds the arrival's lessons and, afterwards, is where builds are practised and measured (section 2). It is a level of its own, built in code like the camp, and the stair stays for good.

| # | Where | What the player must do | What it teaches | What they receive | What forms next |
|---|---|---|---|---|---|
| 1 | The fire | Walk to the figure at the Library | Moving | — | — |
| 2 | The Library | Speak to the Oracle (`[E]`) and hear him out | Interacting, dialogue, reading lore | The first lore entry, opened in the reader when the talk ends. Arcane bolt, equipped at once | The stair down, beside the fire |
| 3 | The Proving Ground | A trace rises and stands still. Target it and kill it | Targeting, the basic attack | Blink | A second trace |
| 4 | The Proving Ground | A trace with a slow, heavy wind-up. It cannot be hurt until two of its blows have missed | Reading a wind-up, stepping or blinking out | Fireball and arcane spray | A third trace |
| 5 | The Proving Ground | A warded trace. Only a detonation breaks the ward: burn it, then strike with an arcane skill | Marks and detonations (Overload) | 10 remnants | Three traces |
| 6 | The Proving Ground | Three at once: one warded, one that winds up, one plain | All of it together | — | The stair up lights. Above, the rest of the ledge has formed and the portal is lit |
| 7 | The Descent | Enter. The loadout screen opens with the four artifacts in place, as it does today | The loadout exists | — | Floor 1, unchanged |

On rule 4: the Proving Ground is a separate room, but the player reaches it by playing, inside the first minutes of a real save, earning real artifacts, and it stays part of the home place afterwards. It is the Guild's training yard, not a level select.

Rules that hold throughout:

- **A lesson cannot be skipped by walking.** The next ground does not exist until the lesson is done.
- **A lesson cannot be failed for good.** A trace that is somehow lost (falls off, despawns) is raised again. A player at 1 HP can walk to the fire.
- **Progress is saved after each lesson.** Quitting and returning rebuilds the ledge to the saved step, with the artifacts already earned.
- **Leaving early is allowed.** During the arrival the pause menu has "Skip the arrival". It grants everything the arrival would have, forms the whole ledge and lights the portal.
- **Existing saves are not sent through it.** A save with any run started counts as arrived.
- **It can be replayed.** Asking the Oracle on the Proving Ground runs lessons 3 to 6 again. It gives nothing a second time. There is no menu entry for it.
- **Existing saves find the stair already there**, with the Proving Ground in its practice state.
- **The bot and the dev menu bypass it.** `-autoplay` treats the arrival as done, and so does a knight.
- **After the arrival the camp is exactly today's camp.**

### 2. The Proving Ground after the arrival: practice and measurement

Matthew's request: "practice different builds and benchmark dps… different modes where we can test DPS output, or set the demo enemy to attack or spawn more".

**When it opens (Matthew's decision, 2026-12-05).** Before the first run the Proving Ground is only the place of the lessons. The practice stones and the tally are earned: they appear once the save's first run has ended. Until then, after the arrival, the room holds one still trace to hit and the Oracle, who will run the lessons again. This keeps the first descent a step into the unknown and makes the practice room something the player comes back to with questions.

"The first run has ended" is read here as: the player has returned to the camp from a run by dying or by winning (`RunCount ≥ 1` on arriving in the hub). If Matthew meant a *won* run, the condition is `CompletedRuns ≥ 1` instead; nothing else changes.

On the return that unlocks it, the stones rise along one wall and the Oracle says one line pointing down the stair.

**Why level 1 is right.** A character's level resets when a run ends, and what a save keeps is its artifacts. The Proving Ground measures exactly what is kept: the build. There is no stone for the player's level.

Once open, the room holds one trace and a row of standing stones along one wall. Each stone is used with `[E]` and changes one thing, and shows its current setting as a word over it. Nothing here is a menu over the game except the existing loadout screen.

| Stone | What it does |
|---|---|
| **Stance** | Cycles the traces between *still* (never attacks, never moves), *striking* (attacks with wind-ups, stays put) and *hunting* (full enemy behaviour) |
| **Number** | Cycles how many traces stand: 1, 3, 6. In a group they are spaced so area skills and Collapse/Wildfire splash can be tried |
| **Kind** | Cycles the trace's role through the game's enemy roles, so a build can be tried against a ranged or a swarm enemy |
| **Depth** | Cycles which floor the traces are scaled for (1 to the last floor), using the same HP and damage scaling as real encounters |
| **Endless** | On: a trace that falls rises again at once and its health is not shown as a limit, so damage can be measured without stopping. Off: traces die and the stone raises a new set |
| **Loadout** | Opens the existing loadout screen. Confirming re-equips the player on the spot |

The lessons are not a stone: the Oracle runs them again when asked.

**The tally.** While the player is dealing damage, a tally is carved in light on the floor in front of the traces: damage per second over the last five seconds, damage per second since the first hit, total damage, time, and the largest single hit. Detonations are counted separately (count and share of damage), since they are what a build is meant to find. It clears when the player stops dealing damage for five seconds or uses any stone.

Rules:

- The 1 HP floor holds here in every stance. Health and mana refill when all traces are down or still, so one test does not starve the next.
- Traces give no experience, gold or loot, and kills here are not counted in any save statistic, behaviour profile or echo recording.
- Damage is counted when it lands, not when it is cast, so homing projectiles are measured fairly (`src/game/pending_hits.go`).
- The player here is level 1 with their permanent upgrades. Numbers are for comparing builds with each other, not for predicting a level-9 character on floor 7. The tally says so in one line the first time it shows.
- Only artifacts the save owns can be equipped (Matthew's decision), so finding one on a run still matters.
- This is live play. It does not replace the simulator (`cmd/benchmarker`), which stays the tool for balance.

### 3. Starter artifacts

Today every save owns the four starters from the moment it is created. That changes for new saves only:

- A new save owns none. Each is added to the collection and equipped when its lesson awards it.
- Finishing or skipping the arrival guarantees all four are owned and the default loadout is filled.
- A save that already counts as arrived is migrated exactly as today.
- No path reaches `launchRun` with the arrival unfinished: the portal cannot be used before step 7, and skip grants everything first.

### 4. First-time moments on floors

Some things only exist on a floor. Each gets one line, once per save, the first time the player comes near it. The line is shown the way the game already speaks on floors (the toast panel, like the dungeon's whispers and enemy introductions) and names the bound key where one applies.

| Moment | Trigger |
|---|---|
| A vault stair | First time one is in view |
| A lore object | First time an unread one is in view |
| A chest | First time one is in view |
| A locked door | First time the player is turned away by one |
| An artifact that did not fit | First time a pickup goes to the bag for want of a slot |
| Stat points | First level gained (replaces today's level-up toast wording only on that first time) |
| Returning to the camp after a first death | First death: one line at the fire about what was kept and what was lost |

The set is data, so a later plan can add a line for the shop, the echo shrine or anything new without code. A line never fires during the arrival, during a dialogue or the reader, or in a boss fight; it waits.

### 5. The Marks page

A new entry in the pause menu, "Marks", lists what this save has learned, under four headings: Moving, Fighting, The Dungeon, The Threshold. An entry appears when its lesson is done or its first-time moment has fired, and reads as one or two lines with the current key bindings filled in. Nothing appears before it has been met, so the page is never a manual handed to a new player.

It is plain: the same list style and font as the lore library. It does not replace the lore library; lore entries stay there.

### 6. The unstuck rescue

- **Automatic.** If the centre of the player's body is on a tile that cannot be walked on, and has been for a quarter of a second, the player is moved to the nearest open tile that connects to the rest of the level. The move goes through `teleportPlayerBodyTo`, which already drops the walk under way.
- **By hand.** The pause menu gets "Unstuck". It returns the player to where they entered the current level (the fire, in the camp). It is refused while any enemy is engaged with the player, so it is not an escape from a fight, and says so.
- **A record.** Every automatic rescue writes one line through `src/storage`: level kind, floor, seed, tile, and the last movement ability used (walk, blink, dash, grapple, knock-back). The file is capped. Its purpose is finding the cause later.
- A rescue works the same on a floor, in a vault and in the camp.

### 7. What is saved

One new group in the meta save, zero-safe on old saves:

- the arrival step reached (0 to 7) and whether it is done,
- the set of first-time moments already shown,
- the set of Marks entries revealed.

The practice stones' settings and the tally are not saved; the room starts each visit with one still trace at depth 1.

Migration: a save with `RunCount > 0` is marked arrived, and every Marks entry for the arrival is revealed for it.

### 8. Words on screen

Every line the player reads is data, so text can be changed without code: the Oracle's talk at the Library is a dialogue tree in `src/dialogues/`, and his short lines, the key prompts and the first-time lines are one file under `src/data/`.

Matthew left the words to the agent (2026-12-05). They ship as drafted below and he edits the files when he wants them different. The lines teach and point; they say nothing about who the Oracle is, what the player is, or anything the lore folder does not already say.

`[..]` is a placeholder resolved when drawn: either an action's bound key, or the key of the bar slot that holds a named skill (`[blink]` means "the slot blink is in"). The keys and mouse buttons below are today's defaults as read from `src/controls`; the builder confirms each against the input code before the text ships.

| # | Key prompt in the world | The Oracle's line |
|---|---|---|
| 1 | `[W][A][S][D]` · `right-click` at the player's feet until they have moved | *(he is too far to hear; a light at the Library is the only instruction)* |
| 2 | `[E]` over the Oracle | The talk below |
| 3 | `[C]` then `[Space]` over the trace | "It will not strike back. Choose it, then go to it." |
| 4 | `[blink]` at the player's feet while a blow is gathering | "Watch it gather. Be somewhere else when it lands." Then, when the ward drops: "Now." |
| 5 | `[fireball]` over the trace, then `[arcane spray]` once it burns | "Nothing you have will cut that. Burn it first. Then break the burn." |
| 6 | none | "All of them. You know enough." |
| 7 | `[E]` at the portal | "The way down is open. It was waiting on you." |

The talk at the Library (lesson 2), as a short tree with one question the player may ask:

> **Oracle:** You came back. Most do not. Sit a moment; the fire is yours.
> **Oracle:** This place did not exist before you arrived. It gathers a little more each time you return.
> **Oracle:** Take this. It is the least of what you will carry, and it is enough to begin.
> *(arcane bolt is given)*
> **Player:** What is below? → **Oracle:** The way down is not open yet. First, the ground beneath the fire. Go and learn what your hands do.

When the talk ends the reader opens on a new lore entry, `the_threshold`, cut from `the-hub.md` with nothing added:

> This place did not exist before you arrived. It has no coordinates in the Dungeon. Each time you return, you leave a trace, and the traces gather into something with weight. It keeps asking one thing: what did you come back for?

Other lines of his:

- On the return that opens the practice stones: "The ground below answers to you now. Go and ask it something."
- On the first return after a death: "You kept what you learned and lost what you carried. That is the bargain here."
- Asked to run the lessons again: "Again, then."

First-time moments on floors are plain and short, in the game's toast panel, for example: "A stair down. Something is kept below this floor. [E]". The full list is written in the plan's data file.

## Decisions

Matthew's, 2026-12-05:

1. **A speaking teacher: the Oracle.** An earlier draft used carved stones because the lore has the Threshold empty on a first arrival; Matthew chose the Oracle. The Oracle has no entry in `design-docs/lore/`, so his lines carry no facts about himself.
2. **The fighting lessons are on the Proving Ground, down a stair by the fire,** and the same room is later the practice room.
3. **Practice opens after the first run has ended;** before that the room is only for the lessons.
4. **Owned artifacts only** on the Proving Ground.
5. **The practice settings are stones in the room,** not a panel.
6. **No level setting.** Level resets with every run; the build is what is kept and what is measured.
7. **The room is called the Proving Ground.**

The agent's, for Matthew to overrule:

- The words above (he said "you choose").
- The arrival gives 10 remnants (he said "you choose").
- Blink is taught where the first flow had dash, because the default class has no dash.
- The opponents are called traces, because the Weeping Shade is a named character.
- The Oracle at the Library is the same person as the existing lore-library keeper.
- "The first run has ended" means a death or a win.

## Left to the builder

- How ledge pieces appear (walkable flag, floor sprite, FOV and wall caches) and what the forming looks like. A short fade-in of the tiles with a light is enough.
- Which monster template a trace uses, its numbers, and how "cannot be hurt until two blows miss" and "only a detonation breaks the ward" are enforced. Prefer flags read in the game layer over changes inside `src/combat`.
- How the 1 HP floor is applied in the camp.
- How a first-time moment detects "in view".
- Exact tiles for stones and traces, the size and look of the Proving Ground, and where the stair stands by the fire (it must not sit on a grave slot, a run fire or an NPC spot).
- How the player moves between the camp and the Proving Ground. Floors already swap with their vaults (`swapVaultSide` in `src/game/vault.game.go`) and worlds already have stairwell links; reuse whichever fits. The room below must count as the hub for every rule that reads `IsInHub` (no run state, no minimap, safe).
- How a stone shows its current setting (a word over it, in the same drawn text as the key prompts) and how the tally is drawn on the floor.
- How the tally hears about damage: one place in the game layer that every landed hit passes through, including detonation splash and damage over time.
- Whether the Marks page is its own UI type or a mode of the lore library's list.
- The name and cap of the rescue record.

## Constraints

- Never commit; Matthew commits. Work on main in `src/`.
- Game data is read through `src/gamedata` and saves through `src/storage`; a new data file must be covered by the `go:embed` line in `src/embed.go`. The web build must keep passing.
- World-space rule: positions compare as `Pos().BodyCenter()`; points are drawn with `groundToScreen` / `bodyToScreen`; no constant offsets.
- Anything that belongs to one level goes in `levelSide` and `swapVaultSide`. Arrival state belongs to the camp only and is dropped on leaving it.
- Traces are regular enemies: they use the perception and wind-up code and never `BasicChaseLogic` / `CombatCheck`.
- `src/combat` should not need to change. If it does, run `go run ./cmd/benchmarker --check`.
- No per-frame allocations in the new draw code.
- The bot must still reach a run: run `-autoplay` from an empty directory after the change.

## Risks

- **Fighting in the camp is unproven.** There is no `RunState` or `FloorCtx` in the hub. The first task of the plan is a throwaway check that a monster can be spawned, targeted, hit by each of the four starter skills, marked and detonated in the camp. If it cannot, the fix is found before anything else is built.
- **The loadout is not what is equipped in the camp.** In the hub the player wears class starter gear, not the chosen loadout. The arrival equips each award directly; the builder must make sure the hub's own reset does not hand a new save skills it has not earned.
- **A second level under the hub is new.** The hub has never had another level attached, and several systems assume "in the hub" means the camp map. Leaving and re-entering must restore the camp exactly, and a death-proof room must never leak its rules onto a floor.
- **Scope has roughly doubled.** The practice stones and the tally are a second piece of work on top of the arrival. They are ordered last (see Build order) so the arrival can be played before they exist.
- **Lesson 4's gate may read as a bug** (hits that do nothing). The trace needs a visible sign that it cannot be hurt yet, and the sign must go when it can.
- **Seen by nobody.** Like most recent work this will be bot-checked and unit-tested, then need Matthew to play it. The bot cannot judge whether a lesson reads.

## Test cases (approved by Matthew 2026-12-05)

Unit tests, no game launch needed:

1. A new meta save starts at arrival step 0 with an empty artifact collection.
2. A save with `RunCount > 0` migrates to arrived, keeps its collection and loadout, and migrating twice changes nothing.
3. Completing each step awards exactly that step's artifacts, once; completing it again awards nothing.
4. Skipping from any step leaves the save arrived with all four starters owned and a filled loadout.
5. Finishing step 7 leaves the same save state as skipping from step 0, apart from the remnants and the lore entry.
6. The ledge built for step N contains every tile of step N−1, and every walkable tile at every step connects to the fire.
7. At step 7 the ledge's walkable tiles equal today's camp exactly.
8. The portal cannot start a run before step 7.
9. A first-time moment fires once per save, not during the arrival, and not while a dialogue or the reader is open; a held moment fires when the hold ends.
10. Text with a key placeholder shows the rebound key after a rebind.
11. A player placed inside a wall is moved to an open tile connected to the level entrance; a player on an open tile is never moved.
12. "Unstuck" is refused while an enemy is engaged and allowed otherwise.
13. The rescue record never grows past its cap.
14. A trace's blow never takes the player below 1 HP in the camp; the same monster on a floor can kill.
15. Killing a trace leaves the player's level, experience and gold unchanged.
16. A warded trace takes no damage from a plain hit and dies to an Overload; a gated trace takes no damage until two of its attacks have missed.

The Proving Ground:

17. Going down and coming back leaves the camp as it was (same NPCs, props, lights, player loadout) and never creates run state.
18. Each stone cycles through its settings in order and wraps; the traces standing match the stones (stance, number, kind, depth) after every change.
19. A trace scaled for depth N has the same health and damage as a real enemy of that role on floor N.
20. In *still* stance no trace ever starts an attack; in *striking* none ever moves.
21. With Endless on, a trace that falls is standing again by the next tick and the tally keeps running.
22. The tally: a known list of timed hits gives the expected five-second rate, overall rate, total, largest hit and detonation share; it clears after five seconds without damage.
23. A projectile skill's damage reaches the tally when the projectile lands, once.
24. Confirming a loadout on the Proving Ground changes the player's skills there and is what the next run starts with.
25. Kills on the Proving Ground change nothing in the meta save's counters or the behaviour profile.
30. On a save whose first run has not ended, the Proving Ground has no practice stones and no tally; after one ended run it has both. A migrated save with runs has both.

By bot and by hand:

26. A new save played by hand: the stair appears after lesson 2 and the portal cannot be used before lesson 6 is done.
27. `-autoplay` from an empty directory still starts and plays a run.
28. `go build ./...`, `go test ./...` and `GOOS=js GOARCH=wasm go build .` pass.
29. Matthew plays a new save from waking to floor 1 without being told anything outside the game.

## Build order

Each part can be played when it is done; later parts do not block earlier ones.

1. **Check:** a monster can be fought in the hub (throwaway).
2. **The unstuck rescue.** Independent of everything else and the smallest part.
3. **The Proving Ground as a place:** the stair, the room, going down and up, traces with the 1 HP floor.
4. **The arrival:** save state, the forming ledge, the Oracle and his lines, the key prompts, lessons 1 to 7, skip, migration.
5. **First-time moments and the Marks page.**
6. **Practice:** the stones, the tally, the loadout stone.

## Open questions for Matthew

None. On 2026-12-05 Matthew confirmed that practice opens after any ended run (death or win) and approved the 30 test cases.
