---
plan-id: QS1-quest-system
status: queued
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: []
last-touched: 2026-12-05
---

# Plan: Quest system, quest set and quest log

**Status: design resolved on paper 2026-12-05 (second session). Nothing implemented. The rulings and the quest set below are the agent's, made because Matthew said "resolve the conflicts". He has not yet read them. Nothing is written into the game until he approves this file, and no line of dialogue ships until he approves the text.**

Mockup of the log, updated to this design: `design-docs/mockups/quest-log.html`.

## Goal

Quests become a real system: defined in data, tracked by a small engine, shown in a quest log and a HUD tracker. The quests are the arcs already written in `design-docs/lore/`, given a frame that makes the game's philosophy something the player does and then has to live beside.

## What the quests have to say

This section is the test every quest is held to. It is assembled from Matthew's own statements and the lore folder.

1. **The Dungeon has no meaning, so everyone in it makes a purpose.** A purpose needs power to be made real. Reaching for power is what a purpose looks like from outside. Matthew: "everyone is reaching for power."
2. **None of them would call it power.** Varn calls it the weight of holding things together. Seris calls it keeping the line. Mira calls it care. Kael calls it clarity. Both are true at once: the word they use is honest, and so is Matthew's. The game never puts the word "power" in their mouths before the ascension.
3. **They are right about the problem.** "Being right about the problem is not the same as knowing what to build" (the archivist's coda). This repeats at every scale: the Unnamed, the six Severed, the four inheritors, and the enemies, who are what is left running when the builder is gone.
4. **Each of the four is breaking their founder's rule, for a good reason.** Varn binds souls who never signed ("We do not govern the unconsenting"). Seris burns where nothing comes after. Mira decides what truth each soul can hold. Kael is the hand on the scale.
5. **Helping is a transfer.** Every item handed over moves shard-power from the ruins into the one who asked. "The player helped build the god they now have to kill."
6. **The player is the tool.** Asked, used, never consulted, like Gordon Freeman. The lore has an exact office for this: in The Bound every contract needed "a witness who had no stake in the outcome". Varn's first line to the player is "I don't trade. I witness." The player is the witness with no stake, and the hand that carries.
7. **It does not end.** The ascended one is felled, returns, and asks again. "Every hero becomes a tyrant. Every tyrant becomes a memory. The player is the one who remembers them." The quest log is that memory.
8. **The game does not say who is right.** No meter, no alignment, no verdict on the player. "Trust the player."

A quest fails this test if it warns the player in advance, scores them, lets them fix it, or closes.

## Rulings on the open conflicts

Each was open in `QS1-HANDOFF.md`. Each ruling has its reason, so Matthew can overturn one without unpicking the rest.

### 1. The lore folder wins over the text in the game

`design-docs/lore/README.md` calls the folder the source of truth, and Matthew asked for quests "based on the lore I have written". The text in the game was written without it.

A piece of existing game text survives only if it is true in the folder's world, or can be credited to a voice the folder says is unreliable.

| In the game today | Ruling |
|---|---|
| Varn chained to a post as the lock on a sealed prison (`src/dialogues/varn_*.json`, 13 trees) | Rewritten from `characters/varn.md`. One thing carries over: he wears chains he bound himself with, so "the Chainkeeper, chained" stays true. |
| Varn's quests: clear the floor, bring the Grips, bring the Chaos Emblem | Replaced by the four beats in his file (below). The two items stay in the game as ordinary loot. |
| `src/data/lore.json`: the Sealing, the Chain War, Varn "after the Sealing" | These contradict "no one built it as a place". They become the Mad Scholar's accounts: the lore says he reports "histories that could have happened" with full confidence. They leave the library and appear only as things he told you. |
| `lore.json`: the First Returner, the Loop Mechanism, Abaddon Observes, What Remnants Are | Compatible with the folder (previous cyclers, the player's return, Abaddon's attention). Kept, with small wording fixes, under LR1. |
| `lore.json`: Hollow Monk's vow, Weeping Shade's guilt | Replaced by `minor-npcs.md`. The Monk keeps a ritual, not names of the dead. The Shade lost a self; she is not guilty and does not speak. |
| Minor-soul lines (the "expedition", "I chose this", "Oi!") | Rewritten from `minor-npcs.md`. |
| `biome_flavor.json`, `enemy_flavor.json` in the player's first person ("I can feel them watching") | Rewritten with no "I". The player has no inner voice. Same content, said by nobody. |
| Item text naming a "Hollow Citadel" | Rewritten when the item is next touched; artifacts are shard fragments of the six domains. |
| Minor souls' biomes | The lore puts three of them in biomes that do not exist until `10C`. Until then they stay where the game has them, as souls that drifted (the lore says souls drift between layers). Origin and voice come from the lore now. |
| Minor souls' sprites | Keep the game's. The lore's choices collide with later uses: Oracle is the hub librarian, Tortured Soul is Varn's last form, BlueChampion is the Door-Warden in `bestiary.md`. Proposed edit to `minor-npcs.md` for Matthew to make or refuse. |
| `design-docs/quest-system.md` (old template) | Replaced by this design when Matthew approves it. |
| `design-docs/hub-world.md` ("inside the Dungeon") | `the-hub.md` wins. The camp built in HP1 (a ledge over the void) already fits it. |
| Plan `10B`: Order/Chaos and Creation/Destruction scores | Cut. A score is the game deciding what the player's acts meant, and Abaddon's own line is "I have not decided that for you." His dialogue tiers read the ledger instead: who was raised, who was felled, what was handed over. |
| Combat domains (flame, arcane, void, iron, nature, shadow) against the six lore domains | Not the same list and not reconciled here. A quest item names its lore domain in quest data. Open question 5. |

The dialogue choices stay (Baldur's Gate panel, Matthew's 2026-03-20 decision). The player's lines are written as acts: ask, report what was seen, agree, refuse. Never a feeling or an opinion about themselves. Wherever an NPC asks what the player thinks, one choice is to say nothing.

### 2. The quest shape

The three beats proposed last session stand, with two added. The lore's own line calls for the additions: "dethroned, they return".

| Beat | What happens | Where it comes from |
|---|---|---|
| **The ask** | The giver wants a thing from the ruins that carries shard-power, or wants the player present as a witness. In their words, reasonable, no warning attached. | Varn: a chain-fragment "for a binding". Seris: "Just look and come back." |
| **The use** | The player is there when it is used. It works, and it is the giver at their best. An objection is answered with "Tell me what you would have done instead. Specifically." The choices offered are only things the player could really have done. | `varn.md`, the thief |
| **What it left** | Later, the one it landed on speaks, in the manner of the four testimonies in `lore-fragments.md`. It cannot be called wrong and cannot be called fine. | `lore_varn_origin`, `lore_mira_truth` |
| **The absence** | After the player fells the ascended giver, the next run shows what they were holding back. | "The alternative is what you see when you look away from me." The Overgrowth is "exactly what Kael warned would happen if he stopped tending." |
| **The return** | The giver is back and asks again, the same first ask. The old entry is still in the log beside the new one. | Varn's three defeats; Matthew's core irony |

The entry never closes. It moves from *Asked* to *Standing* and can gain lines on any later run.

Refusing is allowed and is not safe either: an unfed giver does not ascend, their order does not form, and the same absence shows up sooner. There is no clean choice and nobody says so.

### 3. Do they know they are reaching for power?

See points 1 and 2 above. Yes, all of them reach, the minor souls too, and the player (every reward taken is someone's answer placed in the player's body). No, none of them name it. So nothing in the interface names it either.

### 4. What stays and goes from the mockup

Matthew liked the layout. The layout is unchanged. What the panels say changes.

| In the mockup | Ruling | Why |
|---|---|---|
| Reach pips | Cut. In their place, a row of the actual things handed over. | The eye still sees it pile up, as goods and not as a score. |
| The throne at the end of the row | Hidden until the player has seen that giver ascend in any run. After that it is shown. | The log knows what the player knows. From the second cycle on the player sees where the row leads and hands things over anyway. That is the irony Matthew described, and the player does it to themselves. |
| "YOU RECEIVE / THEY TAKE +2" | Becomes **HANDED OVER** and **CARRIED**, filled in after the fact. | Same two columns. No number, no forecast. |
| TERMS list | Cut from the screen. The giver says what they want inside the ask. The engine still watches for the deviation silently and writes it into the record afterwards. | Persuade first; the cost arrives later. |
| The three stamps | Kept as a small mark in the giver's colour (As asked, Otherwise, Left undone), all the same ink. The large stamp that lands on a closed quest is cut. | A tool is measured by whether it did as asked. That is the giver's measure, not the game's. Nothing is stamped shut. |
| Tabs: Asked, Done, Unasked | **Asked, Standing, Unasked.** | Nothing is done. A sentence stands. |

### 5. Mira editing the log once

Kept, on paper, for `10A`. It is in her file already: "She is deciding what you can hold." The reveal shows the struck line with the true line under it. Once per run at most.

### 6. Who writes the lines

As in LR1. The agent drafts every ask, record line and testimony in one file, quoting the lore where a line exists and marking each new line as new. Matthew approves or rewrites before any ship.

## The quest set

The major arcs are the ones already in `characters/*.md`. This plan adds no major quest that is not a beat in those files. Lines in quotes are Matthew's, from the lore. Everything else is described, not written; the wording is drafted later for his approval.

### Varn, the Chainkeeper (playable now)

First cycle, one run:

| # | Quest | The ask | The player does | Silently watched | What it leaves |
|---|---|---|---|---|---|
| V1 | **A Link of the First Chain** | "I don't trade. I witness. Help me and I will witness your worth." A chain-fragment from a ruin of The Bound, for a binding. | Go down the floor's vault stair, bring the link back. While carried it is a usable Bound artifact; handing it over removes it from the build. | Keeping it and using it. | Handed over: the link. Nothing is carried back. |
| V2 | **Testimony** | Someone is poisoning trust in the community he has built. Gather what three souls say. Do not act. | Hear three accounts to the end, then report. The report can only contain what was heard. | Warning the manipulator. They run, and are not on the next floor; a mark where a soul dissolved is. | He speaks with them alone. They sign a chain-contract and the harm stops. This is Varn at his best and should impress. On a later floor the signer is safe and says, in their own words, what Kael says to Varn: it was the contract or the Dungeon. |
| V3 | **The Third Warning** | Nothing is asked. The Scavenger, whom the player has traded with, steals a preservation-shard: his third offence. Varn binds him to a radius with a chain made from the link the player carried in V1. "The suffering you see is one man's consequence… I'm asking you to look at what the cost bought." | Be there. Object, and get "Tell me what you would have done instead. Specifically." If trust is high and the player presses: "You're right that I'm not the Lawgiver. But someone has to be. Tell me who, and I will serve them." | Paying the debt from the player's own gold (the law is satisfied; he steals again on the next floor). Breaking the chain (the existing betrayal path). | The Scavenger cannot follow to later floors, so the player's trader is gone for the run. The record notes whose link it was. |
| V4 | **What You Made** | Nothing. "He doesn't ask the player's permission." | Nothing. The entry appears already standing and lists everything handed over. | — | The boss, who says: "You built this… I can't unmake it. And the law is the law." |

After he is felled, every later run:

| Beat | What the player finds |
|---|---|
| **The absence** | His sanctuary rooms stand empty. Fewer minor souls are met on Bound floors, and marks where they dissolved are. |
| **Still running** | The Scavenger is still inside his radius. V3's entry gains a line: *Sentence: one cycle. To be lifted by: Varn.* Varn is back but no longer holds what made the chain; "I can't unmake it." Over three runs the Scavenger goes from trading, to reaching at whoever passes, to a Bound Penitent wearing his sprite. The player can break the chain themselves. That is the player deciding alone what is good for someone, and Varn, returned, says so. |
| **The signer** | Stands in Varn's empty room keeping the terms of a contract nobody guarantees. The Forgotten Soldier does the same thing at his post, and the player has now seen how a soul gets that way. |
| **The return** | Varn is on floor 1 and asks for a link of the first chain. |

His three later cycles, from the "NG+ Dialogue" section of his file:

| # | After | Quest | The ask | The player does |
|---|---|---|---|---|
| V5 | first defeat | **The Unfinished Appeal** | He "does not question whether the system is right. He questions whether he implemented it correctly." He was writing an appeal when The Bound ended, and wants the pages. | Find three pages on Catacomb floors. Each is a readable object and a lore entry (`lore_bound_collapse` is one). The last stops mid-sentence. He files them. There is no court to file them with, so he becomes it. |
| V6 | second defeat | **What the Law Is Missing** | "Is there something in the law I am missing? Not in my enforcement — in the law itself." | Bring him the words of the ones the law landed on: the bound Scavenger, the signer, and the civic primer whose last line is "We do not govern the unconsenting." The report holds only what the player heard or carried. He changes one thing and not the premise. |
| V7 | third defeat | **Someone Better** | "Perhaps order requires someone better than me." He hands over his own chain. | Carry it to anyone, or to no one. Whoever receives it holds what he held. If the player keeps it, it hangs at his plinth in the camp, and the game does not say what that means. |

Agent's calls here that the lore does not settle: the thief in V3 is the Scavenger (the lore says "a survivor from one of the lesser domain ruins" and separately "someone the player knows"; the Scavenger is both, and stealing is his reflex in `minor-npcs.md`); the link from V1 is the chain in V3; the binding outlasts Varn's defeat.

### The minor souls (playable now)

Each one is a small copy of where a great arc ends: a purpose still running with nothing behind it. None of them is a puzzle. None pays shard-power.

| Soul | Reaches for | Quest | The player does | What it leaves |
|---|---|---|---|---|
| Forgotten Soldier | An end to duty that only an authority can grant | **Relief** — "I have not been relieved." | Stand the post while he steps off it. He takes one step and stops: the player has no authority to relieve him. Tell Varn about the post and Varn relieves him properly, by procedure, and gives him a new one at Varn's door. | He is better. He is also the first soul the player delivered to Varn. After Varn falls he is at the empty door: "I have not been relieved." |
| Hollow Monk | The form holding | **The Third Observance** — "The third observance holds the form regardless." | Wait until he finishes before he will speak. Then stand where the second celebrant stood. Nothing to time, nothing to solve. He shares a record; it may be one of the wrong ones. | On later runs the observance has a pause in it for the one who stood there. If the player does not come, he waits in the pause. Help gave him more form to keep. |
| Weeping Shade | Nothing she can name | **(no title)** | Stay near and do nothing. Pieces of a life in The Veil surface as lore "when something coherent is nearby". Fighting in her room sinks them. | The entry takes its title from the last piece that surfaced. Next run she has lost it again and the log has not. The log is the only place her self is kept. |
| Scavenger | One more useful thing | **Be Specific** — "What's it worth to you? Be specific." | Each run, one thing the player is really carrying buys one portion of how The Endless ended. Five portions. The last costs an equipped artifact. | The player knows him and has paid him by the time V3 happens. |
| Mad Scholar | Relief from the weight of what he holds | **The Eighteenth Paper** | Listen to the end. He says he cannot vouch for it, once, and keeps talking. | His accounts go into the log, all in the same ink. An account gains the line *You saw this.* only if the player later sees the thing. The old game lore (the Sealing, the Chain War) lives here. He does not remember the player next time. |

### Unasked

| # | Quest | What happens | Ships with |
|---|---|---|---|
| U1 | **Go Back Before the Floor Forgets You** | A previous cycler's warning (`glyph-language.md`). Returning to the floor's first room before the exit finds what they left. | this plan |
| U2 | **Assessed** | A deep room with Azazel's weight in it. The record reads only: *You were assessed.* | `10C` |
| U3 | **What Was It For** | After the boss, one more page: "What do you believe this was for?" No objectives. | `10B` |

### Seris, Mira, Kael (on paper until `10A`)

Their asks are the Phase 0–3 beats and the three defeats in their files, in the same five-beat frame. This table is the outline; the old plan's per-quest tables for them are withdrawn.

| | The ask (their words) | The use, at their best | What it left | The absence | Asks the player to be the check |
|---|---|---|---|---|---|
| Seris | "Don't burn anything. Don't try to help. Just look and come back." | Burns corruption out of a soul who then persists. | `lore_seris_distinction`: "I think the quality is already changing. I do not know how to tell her." A Keeper's Echo. | Blight spreads on Gehenna floors. | "I need someone who will tell me honestly if they see me stop being careful." |
| Mira | "Don't correct them. Don't help. Don't tell them I sent you. Just listen." | A story that holds a dissolving soul together. | `lore_mira_truth`: "correct in her assessment and still wrong to make it." | Souls she held come apart; more of the Dissolved. | "Tell me when I'm doing it." |
| Kael | "If it's invasive, don't touch it. Come back." | A firebreak that saves a section; the displaced are frightened and orderly. | `lore_kael_garden`: "the gardener and the garden are never as separate as the gardener believes." | The Overgrowth. | "The gardener is part of the ecology." |

Withdrawn from the old set: *You Have Dressed It Differently* (the lore says Seris said it once and chose never to repeat it; a quest that makes her send it again contradicts her), the pick-a-side quests that paid one giver or the other, the Monk's timed ritual, the Scholar's true-or-false check.

## Approaches considered (engine)

| | Approach | Good | Bad |
|---|---|---|---|
| A | Keep quests as dialogue flags; add a log that reads the flags | Cheapest. | Cannot express "be present", "refrain", "report what you saw", or an entry that changes on a later run. |
| **B** | **Quests defined in data, tracked by a small engine in a new pure package (`src/quest`, no Ebiten imports, like `src/combat`). The game layer feeds it events.** | One place for quest logic; unit-testable without launching the game; the log draws from the same data. | A new package and two save fields. |
| C | Each quest scripted in Go | Anything is possible. | No shared log format; hard to author. |

**Recommended: B.**

## How the system works

### Quest definition (data)

One JSON file per giver under `src/data/quests/`.

| Field | Meaning |
|---|---|
| `id`, `giver`, `title` | Identity. The giver is an NPC id, or `none` for unasked quests. |
| `ask` | The giver's words, quoted in the log. May be empty. |
| `offer` | When it can be offered: giver phase, biome, floor range, earlier marks, meta-save conditions (reuses the dialogue condition types). |
| `objectives` | Ordered steps, each of one kind (below). |
| `watch` | Deviations the engine notices without telling the player. One being seen sets the mark to Otherwise and adds a record line. It never fails the quest. |
| `handed` | What goes to the giver: item ids, each with its lore domain. |
| `carried` | What the player has afterwards. |
| `record` | The bare lines written as steps complete. Nobody's voice: *Floor 4. You watched the chain go on.* |
| `after` | Lines added to the standing entry on later runs, each with a meta-save condition, and the id of a world consequence (an absence, a remnant). |

### Objective kinds

| Kind | The player must | Driven by |
|---|---|---|
| `reach` | get to a marked room or spot | room-entry check (as event rooms do today) |
| `carry` | bring an item to someone | existing `has_item` / `take_item` |
| `listen` | hear a soul out to the end | dialogue-ended event |
| `witness` | be present, and do nothing, while something happens | a timer that runs while the player is in the room and has not attacked |
| `hold` | stay on a spot, or keep enemies off it, for a time | timer; optional wave spawn |
| `slay` | kill one named target | monster-death event |
| `report` | tell the giver what was seen | a dialogue node whose choices are unlocked only by what the player did |

### Watch kinds

`harm` (damage dealt in the marked room), `domain` (a skill of a named domain used), `touch` (marked tiles stepped on), `tell` (a marked dialogue choice picked), `left` (the floor left first), `paid` (the player's own gold or item given in place of the subject's), `kept` (a quest item still held or used past a step).

### Engine and wiring

- `src/quest`: definitions, per-run state, `Apply(event) []Change`. Pure Go, no Ebiten.
- The game layer raises events: entered room, dialogue ended, choice picked, item gained or given, monster killed, skill used, floor left.
- Dialogue gets actions `offer_quest`, `advance_quest`, `hand_over` and conditions `quest_state`, `quest_mark`, so existing trees keep working.
- Run state: a `Quests` field on `RunState`, saved with the run.
- Meta save: a capped list of **standing entries** (quest id, run number, mark, what was handed over, lines added since), and per giver whether the player has seen them ascend. Saved through `src/storage`.
- **No Reach number anywhere.** `SelectBoss` picks the giver with the most things handed over this run; a tie goes to higher trust; nothing handed over gives the generic guardian.
- World consequences are small and named: `absence_<giver>` (fewer minor souls, dissolved-soul marks, an empty sanctuary) and `remnant_<quest>` (an NPC or enemy with a chosen sprite at a seed-picked spot). Both depend only on the floor seed and the meta save at run start, so a resumed run rebuilds them.
- Quest places are picked from room tags by the floor seed.
- At most three quests open and two offered per floor.

## The quest log

Title on screen: **ASKED OF YOU**. Opened with `J`.

```
┌──────────────────────────────────────────────────────────────────────────────┐
│  ASKED OF YOU                           [ Asked ]  Standing  Unasked    Esc  │
├───────────────────────────┬──────────────────────────────────────────────────┤
│ VARN · The Chainkeeper    │  ┌────┐  THE THIRD WARNING                        │
│  ▣ link  ▣ three accounts │  │ por│  Varn, the Chainkeeper · Catacomb · Fl 4  │
│  > The Third Warning      │  └────┘                                           │
│    Testimony     as asked │  "The suffering you see is one man's consequence  │
│                           │   ... I'm asking you to look at what the cost     │
│ THE FORGOTTEN SOLDIER     │   bought."                                        │
│    Relief                 │                                                   │
│                           │  ASKED OF YOU                                     │
│ THE SCAVENGER             │   ▸ Be present                                    │
│    Be Specific            │                                                   │
│                           │  HANDED OVER            CARRIED                   │
│                           │   —                      —                        │
│                           │                                                   │
│                           │  RECORD                                           │
│                           │   Floor 4. The chain was made from the link       │
│                           │   you carried.                                    │
└───────────────────────────┴──────────────────────────────────────────────────┘
```

- **Left: by giver.** Under a major giver's name, the things handed to them this run, as small icons. A throne ends the row only once the player has seen that giver ascend.
- **Right: one entry.** Portrait, title, where and when. The ask in quotes. Steps. The two columns. The record.
- **Tabs.** *Asked*: open this run. *Standing*: everything done, on this run and every earlier one, newest first; an entry that gained a line this run is marked. *Unasked*: what nobody requested.
- **Marks.** A standing entry shows *as asked*, *otherwise* or *left undone* beside its title in the giver's colour.
- **HUD tracker.** Top right: the tracked quest's title, its current step, an arrow at the screen edge toward that step's room. Three lines. `T` cycles.
- **Polish.** Panels, portraits and the bitmap font the dialogue box uses. The panel slides in and the world pauses. A finished step is struck through. A new entry pulses once; a standing entry that changed pulses once. Each giver's section is tinted by domain.
- **In the hub** the Standing tab is the whole ledger, and the Empty Thrones in the camp show, per giver, how many times the player raised them and how many times felled them.

## Scope

**In:** the `src/quest` engine and tests; quest data; game-layer events and seed-picked places; dialogue actions and conditions; the log and tracker; `SelectBoss`; Varn V1–V7 with his trees rewritten from the lore; the five minor souls with their lines rewritten; U1; the absence and remnant consequences for Varn; the hub ledger.

**Out, authored here and delivered elsewhere:** Seris, Mira, Kael (`10A`); U2 (`10C`); U3 (`10B`); `lore.json` and the flavor files (LR1, under ruling 1).

**Out entirely:** any meter, score or alignment; quest-giver map icons beyond the tracker arrow; voice.

## File envelope

**Touched:** new `src/quest/`; new `src/data/quests/*.json`; `src/embed.go`; new `src/game/quests.game.go`, `quest_places.game.go`; `src/game/npc.game.go`, `npc_data.go`, `boss_selection.go`, `progression.game.go` (retire `activeQuestItems`), `runstate.go`, `runsave.go`, `metasave.go`, `vault.game.go` (`levelSide`), `autoplay.go`, `camp.game.go`; `src/dialogue/types.go`, `loader.go`; `src/dialogues/varn_*.json` and the five minor-soul files; new `src/ui/quest_log.go`; `src/hud/`; `src/controls/`; `design-docs/quest-system.md`.

**Forbidden:** `src/combat/`, `src/entities/` AI and bosses, `src/levels/` generation, `src/coords/`, and `design-docs/lore/` (Matthew's; propose edits, do not make them).

## Test cases (to be approved before implementation)

1. Every quest file loads; ids are unique; every objective and watch kind is known; every `offer` and `after` reference resolves; every giver exists; every handed item names a lore domain.
2. Each objective kind advances on its event and on nothing else; steps complete in order.
3. A watched deviation sets the mark to Otherwise, adds its record line, and never blocks completion. Nothing about it is exposed before it happens.
4. Leaving the floor with a floor-bound quest open marks it Left undone.
5. `report` choices are offered only for things the player did.
6. The giver with the most things handed over is the boss; a tie goes to higher trust; none gives the guardian.
7. Quest state survives a mid-run save and load.
8. A finished quest becomes a standing entry in the meta save through `src/storage`; the list is capped and old saves load with it empty.
9. An `after` line is added exactly once when its condition first holds, and the entry is flagged as changed for that run.
10. The throne is hidden for a giver until the meta save records their ascension.
11. Quest places and world consequences are the same for the same seed and meta save, and never sit on a door, the spawn, the exit or a blocked tile.
12. No more than three quests open and two offered per floor.
13. The world is paused while the log is open; the bot can open, read and close it.

## Phases

### Phase 0: Approval
- [ ] 0.1 Matthew reads the rulings and the quest set and approves or changes them.
- [ ] 0.2 One draft file of every line (asks, records, testimonies, Varn's trees, the minor souls' lines), lore lines marked as his and new lines as new. Matthew approves or rewrites.

### Phase 1: Engine
- [ ] 1.1 `src/quest`: definitions, state, events, marks. Tests 1–6, 12.
- [ ] 1.2 Run-save and meta-save fields, standing entries. Tests 7–10.

### Phase 2: Game wiring
- [ ] 2.1 Events from the game layer; places by seed. Test 11.
- [ ] 2.2 Dialogue actions and conditions; `SelectBoss`.

### Phase 3: The log
- [ ] 3.1 `ui/quest_log.go` to the mockup; tracker and edge arrow; bindings. Test 13.
- [ ] 3.2 Marks, strike-through, pulses, domain tints.

### Phase 4: Content (needs 0.2)
- [ ] 4.1 Varn V1–V4; his trees rewritten.
- [ ] 4.2 The five minor souls.
- [ ] 4.3 The absence, the bound Scavenger and the signer on later runs; the return.
- [ ] 4.4 V5–V7; U1.
- [ ] 4.5 Bot runs across three cycles with a prepared meta save; screenshots of the log.

### Phase 5: Cleanup
- [ ] 5.1 Hub ledger and Empty Thrones.
- [ ] 5.2 `CLAUDE.md`, `_QUEUE.md`, `design-docs/roadmap.md`, `design-docs/quest-system.md`; notes in `10A`, `10B`, LR1.

Phases 1–3 need only Phase 0.1's answer on the engine and log. Phase 4 needs 0.2.

## Acceptance criteria

- [ ] Varn's first cycle is playable end to end and he ascends because of what was handed to him.
- [ ] On the run after he is felled, the player meets the absence, the bound Scavenger, the changed V3 entry and Varn's first ask again.
- [ ] No number, meter or forecast of consequences appears anywhere in the log.
- [ ] Each of the three marks is reachable in at least one quest.
- [ ] Tests 1–13, `go build ./...`, `go test ./...`, the wasm build and `benchmarker --check` pass.
- [ ] Human playtest: Matthew says the quests say what the lore says.

## Open questions (Matthew)

1. **Do the rulings stand?** Most of all ruling 1 (the lore folder wins, so Varn's thirteen dialogue trees are rewritten, not extended) and ruling 2 (the five beats).
2. **The Scavenger as the thief, bound past Varn's defeat, ending as a Bound Penitent after three runs.** It costs the player a trader and a soul they know. Is that the weight you want, or too much to do to one of five minor souls?
3. **The throne that appears only after you have seen the ascension.** Yes, or never show it?
4. **Refusing a giver.** As drafted, an unfed giver does not ascend and the absence shows anyway. Should a run with nobody fed end at the generic guardian as today, or at something the lore names (a Chain-Warden grown large, as "what is left running")?
5. **Artifact domains.** The combat system has flame, arcane, void, iron, nature, shadow. The lore has Bound, Pyre, Veil, Canopy, Pale, Endless. "Your artifact set is your answer" only works if an artifact belongs to a lore domain. Map the six onto the six, tag each artifact by hand, or leave it?
6. **Quest rewards.** The 2026-03-24 decision says the best ability items are quest rewards. Under "a transfer", what a giver hands back should be a piece of their own domain. Varn's first ask gives nothing by his own word. What should V2 and V3 leave the player carrying?
7. **Names.** *Asked of You*, *Standing*, *Handed over*, *Carried*. Yours to change.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-05 | Draft | awaiting review | First draft: 31 quests, a visible Reach meter, stamps and terms. Nothing implemented. |
| 2026-12-05 | Draft | quest set rejected, log liked | Matthew: "I like the quest log, but the quests themselves, I'm not sure they really capture what we are trying to evoke." A three-beat shape was proposed and left unanswered. The game's text and the lore folder were found to describe different worlds. |
| 2026-12-05 | Draft | conflicts resolved on paper, awaiting Matthew | Matthew: "resolve the conflicts… I really need the quests to capture the true spirit of the philosophy of the game." The agent re-read all of `design-docs/lore/`, the Varn trees, `lore.json`, the flavor files and `npc_data.go`, then ruled on every open conflict and rewrote the quest set, the log wording and the engine fields in this file. The mockup was updated to match and was not opened in a browser. The old 31-quest set and the Reach sections were removed from this file; they are in the committed version (`git show HEAD:plans/QS1-quest-system.md`). No code, data, dialogue or lore file was touched. |

## What was NOT changed (intentional)

- Nothing under `src/`. No dialogue, data or lore entry was rewritten; ruling 1 says what will be, after approval.
- Nothing under `design-docs/lore/`. One edit is proposed for Matthew to make or refuse: the sprite lines in `minor-npcs.md` (ruling 1).
- `design-docs/quest-system.md` is still the old template until this is approved.
- Plans `10A`, `10B` and LR1 were given a one-line pointer to the rulings and are otherwise unchanged.
