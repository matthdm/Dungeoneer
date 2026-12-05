---
plan-id: QS1-quest-system
status: queued
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: []
last-touched: 2026-12-05
---

# Plan: Quest system, quest set and quest log

**Status: proposal drafted 2026-12-05 at Matthew's request. Nothing implemented. Waiting on Matthew's answers to the Open questions at the end.**

A mockup of the quest log can be opened in a browser: `design-docs/mockups/quest-log.html`.

## Goal

Quests become a real system: defined in data, tracked by a small engine, shown in a quest log and a HUD tracker. The quests themselves come from `design-docs/lore/` and ask the player to look, listen, witness, carry and refrain, not only to fetch. Every quest makes the game's central point playable: the person asking is reaching for power, the player is the hand they reach with, and the log shows honestly what each of them got out of it.

## What exists today

- A quest is a few dialogue flags in `RunState.QuestFlags` and one hard-coded map (`activeQuestItems` in `src/game/progression.game.go`).
- Only Varn has quests. Both are the same: an item is injected into enemy loot and carried back.
- Nothing on screen tracks a quest. There is no log and no objective marker.
- `SelectBoss` returns Varn if one flag is set, otherwise a generic boss.
- The five minor souls have dialogue and no quests. Seris, Mira and Kael are not in the game (plan `10A`).

## The idea

Three rules, taken from the lore. Everything else follows from them.

### 1. A quest is a transfer of power

`cosmology.md` already says it: every task done for an NPC moves shard-power out of the ruins and into them, and "the player helped build the god they now have to kill". The system makes that literal.

- Every quest has two payouts: **You receive** (an item, gold, Remnants, lore, a passive) and **They take** (shard-power for the giver, called **Reach** in the UI).
- The log shows both, side by side, before the player accepts. Nobody hides what they are doing. The player does it anyway, because the reward is good. That is the trap, and it is the same trap each NPC is in.
- Each major NPC has a Reach meter for the run. Whoever has the most at the last floor before the boss ascends and is the boss. `SelectBoss` reads Reach. If nobody was fed, the generic guardian stands, as today.

### 2. The player is the instrument

The player has no opinions the game records. There is no morality meter and no alignment.

- A quest is an **instruction**, in the giver's own words, often with a term attached: *"Don't burn anything. Just look and come back."*
- The engine watches what the player **did**, not what they said. Each quest ends with one of three plain stamps: **As asked**, **Otherwise**, **Left undone**.
- "Otherwise" is not a failure state. It is the only way the player speaks. The giver reacts to it in their own voice (Seris sighs, Kael notes it, Varn files it), and it is remembered across runs.
- The log is written in nobody's voice. It holds the giver's words and a bare record of events: *"Floor 3. You found the pocket. You burned nothing."*

### 3. Everyone is reaching, and they reach past each other

The four major NPCs disagree in specific, written ways (`npc-relationships.md`). Some quests are the same act asked for by two people who want opposite things. The player cannot satisfy both; doing one is "Otherwise" for the other. This is where the player moves power between claimants without ever being asked what they think.

Even the minor souls reach: for relief, for a ritual to hold, for one more useful thing. Their quests are small, pay no Reach, and exist to show that reaching is not only what the powerful do.

## Approaches considered

| | Approach | Good | Bad |
|---|---|---|---|
| A | Keep quests as dialogue flags; add a log that reads the flags | Cheapest. No new engine. | Cannot express "be present", "refrain", "report what you saw". Log text would be duplicated by hand per flag. Every new quest is more hard-coding. |
| **B** | **Quests defined in data, tracked by a small engine in a new pure package (`src/quest`, no Ebiten imports, like `src/combat`). The game layer feeds it events; dialogue gets a few new actions and conditions.** | One place for quest logic; unit-testable without launching the game; 30 quests are authored as JSON; the log draws straight from the same data. | A new package and a new save field. A handful of odd quests need a small Go hook. |
| C | Each quest scripted in Go | Anything is possible. | 30 hand-written quests, no shared log format, hard for an agent or Matthew to author. |

**Recommended: B.** It is the only one that carries the quest set below, and the repo already has the pattern (`src/combat` is pure and tested; the game layer adapts it).

## How the system works

### Quest definition (data)

One JSON file per giver under `src/data/quests/`. Each quest has:

| Field | Meaning |
|---|---|
| `id`, `giver`, `title` | Identity. The giver is an NPC id or `none` for unasked quests. |
| `ask` | The giver's words, quoted in the log. |
| `offer` | When it can be offered: giver phase, biome, floor range, earlier outcomes, meta-save conditions (reuses the dialogue condition types). |
| `objectives` | Ordered steps, each of one kind (below). |
| `terms` | Things the player was told not to do. Breaking one never fails the quest; it changes the stamp to "Otherwise". |
| `receive` | What the player gets, per stamp. |
| `take` | Reach the giver gains, per stamp. |
| `record` | The bare lines written to the log as steps complete. |
| `rival` | Another quest id that this one's completion resolves as "Otherwise". |

### Objective kinds

A small fixed set. Each is driven by an event the game layer already has or can raise cheaply.

| Kind | The player must | Driven by |
|---|---|---|
| `reach` | get to a marked room or spot | room-entry check (as event rooms do today) |
| `carry` | bring an item to someone | existing `has_item` / `take_item` |
| `listen` | hear a soul out to the end of their dialogue | dialogue-ended event |
| `witness` | be present, and do nothing, while something happens | a timer that runs while the player is in the room and has not attacked |
| `hold` | keep enemies off a spot or a person for a time | wave spawn at a spot; timer |
| `slay` | kill one named target | monster-death event |
| `report` | tell the giver what was seen | a dialogue node whose choices are unlocked by what the player actually did |

### Term kinds

| Term | Broken when |
|---|---|
| `no_harm` | the player damages anything in the marked room |
| `no_domain` | the player uses a skill of a named domain (Seris: no fire) |
| `no_touch` | the player steps on marked tiles |
| `no_tell` | the player picks a marked dialogue choice (Mira: do not say who sent you) |
| `in_time` | the player leaves the floor first |

### Engine and wiring

- `src/quest`: definitions, per-run state, `Apply(event) []Change`. Pure Go, no Ebiten.
- The game layer raises events: entered room, dialogue ended, choice picked, item gained, monster killed, skill used, floor left.
- Dialogue gets three actions (`offer_quest`, `resolve_quest`, `add_reach`) and two conditions (`quest_state`, `quest_stamp`), so existing trees keep working and new ones can branch on what the player did.
- Run state: a `Quests` field on `RunState`, saved with the run. Meta save: per quest, the last stamp and a count, so NG+ versions can refer to it.
- Quest places are picked from room tags by the floor seed, like props and vaults, so a resumed run puts them in the same rooms.
- At most three quests are open at once and at most two are offered per floor. A run is seven floors; more than that is noise.

### What Reach changes in the world (later phase)

A giver with Reach leaves marks on the floors that follow, in the same run. This is the Fable part: the world shows what you fed.

| Giver | Mark |
|---|---|
| Varn | Chained doors that open only when the room is cleared; bound souls standing at intersections. |
| Seris | Rooms burned clean: fewer enemies, and whatever was in them is ash. |
| Mira | One thing per floor is not what it appears (a wall, a chest, a marker). Always accurate on second look. |
| Kael | Overgrowth closes some paths and opens others; the floor's resting spot may be gone. |

This hooks into the Living Dungeon generation deltas (7B) and is the last phase, after the quests themselves are playable.

## The quest log

Working title on screen: **ASKED OF YOU**. Opened with `J`. Mockup: `design-docs/mockups/quest-log.html`.

```
┌──────────────────────────────────────────────────────────────────────────────┐
│  ASKED OF YOU                              [ Asked ]  Done   Unasked    Esc  │
├───────────────────────────┬──────────────────────────────────────────────────┤
│ VARN · The Chainkeeper    │  ┌────┐  THE THIRD WARNING                        │
│  Reach ■■■□□□ ♛           │  │ por│  Varn, the Chainkeeper · Catacomb · Fl 4  │
│  > The Third Warning      │  └────┘                                           │
│    Testimony        done  │  "Set the anchor where he can see it. He was      │
│                           │   warned three times. This is the fourth thing."  │
│ SERIS · The Ember         │                                                   │
│  Reach ■□□□□□ ♛           │  ASKED OF YOU                                     │
│    Look, and Come Back    │   ✓ Be present for the sentence                   │
│                           │   ▸ Set the anchor at the thief's feet            │
│ THE FORGOTTEN SOLDIER     │   · Return to Varn                                │
│    Relief                 │                                                   │
│                           │  TERMS                                            │
│                           │   Do not pay his debt for him.                    │
│                           │                                                   │
│                           │  YOU RECEIVE            THEY TAKE                 │
│                           │   Warden's Link          Varn  +2 Reach           │
│                           │   40 gold                                         │
│                           │                                                   │
│                           │  RECORD                                           │
│                           │   Floor 4. You watched the chain go on.           │
└───────────────────────────┴──────────────────────────────────────────────────┘
```

**Parts**

- **Left: by giver.** Each major giver has a header with their Reach as pips and a throne at the end of the row. The throne is what the pips are counting toward. Minor souls have no meter.
- **Right: one quest.** Portrait, title, where and when. The ask, in quotes. Objectives. Terms. The two payouts side by side. The record.
- **Tabs.** *Asked* (open). *Done* (closed this run, each with its stamp). *Unasked* (things nobody requested that the Dungeon noticed; see the quest set).
- **Stamps.** A closed quest gets one of three stamps pressed across its header: AS ASKED, OTHERWISE, LEFT UNDONE. No colour says good or bad; all three are the same ink.
- **HUD tracker.** Outside the log, top right: the tracked quest's title, its current step, and a small arrow at the screen edge pointing to that step's room on this floor. Three lines, no more. `T` cycles which quest is tracked.

**Polish**

- Drawn with panels, portraits and the bitmap font the dialogue box and tooltips already use, not debug text.
- The panel slides in; the world pauses while it is open (the rule PT1 set for dialogue).
- A completed step is struck through with a short stroke animation; a stamp lands with a small shake.
- A new quest pulses once in the list and the tracker shows a one-line toast in the existing toast style.
- Each giver's section is tinted by their domain: Bound steel, Pyre ember, Veil violet, Canopy green.
- Mouse and keys both work (arrows to move, Enter to track, 1/2/3 for tabs).
- **Once, the log lies.** In Mira's third quest she edits an entry in the player's own log. When the player finds out, the edited line is shown struck through with the true line beneath it, in her violet. It happens once per run at most, and the log is never wrong again that run.
- **In the hub**, the Done tab becomes a ledger across all runs: for each major NPC, how many times the player raised them and how many times the player felled them. The Empty Thrones in the camp show the same thing in the world.

## The quest set

31 quests. Titles and the givers' lines are proposals; where a line is in quotes and comes from `design-docs/lore/`, it is Matthew's. "Otherwise" lists the deviations the engine would recognise.

### Varn, the Chainkeeper (The Bound · Catacomb)

What his quests are about: you are the instrument between judgment and consequence, which is exactly what he was.

| # | Quest | He asks | You do | Otherwise | They take |
|---|---|---|---|---|---|
| V0 | **A Link of the First Chain** | *"I don't trade. I witness. Help me and I will witness your worth."* Recover a chain-fragment from a ruin of The Bound. | `reach` the floor's vault, `carry` the fragment back. The fragment hangs at the Forgotten Soldier's post, and he has not been relieved. | Kill the Soldier to take it. (Doing his quest, *Relief*, first lets you take it freely.) | +1 |
| V1 | **Testimony** | Gather, do not act: three souls' accounts of someone poisoning trust in his community. | `listen` ×3, then `report`. The choices you can report are only the accounts you heard to the end. | Warn the manipulator before reporting (they run); or leave out the account that shows they act from fear. | +2 |
| V2 | **The Third Warning** | The thief is the **Scavenger**, whom you have traded with. Varn passes sentence and hands you the anchor. *"The suffering you see is one man's consequence."* | `witness` the sentence, then set the anchor (`reach`). The Scavenger is bound to a radius for the rest of the floor and cannot trade beyond it. | Pay the debt yourself from your own gold (*"You paid. The law is satisfied. Nothing is solved."*); or break the anchor, which is the existing betrayal path. | +2 |
| V3 | **What You Made** | Nothing. The entry appears in the log already closed, with one record line: *He did not ask.* | — | — | all of it |
| V+1 | **The Unfinished Appeal** (after one defeat) | He arrived in the Dungeon mid-sentence. Pages of the appeal he was writing are in the Catacomb. He wants them. | `reach` ×3 readable pages, `carry` them back. Each page is also a lore entry. | Read the last page yourself before returning it: it is an appeal against his own enforcement. | +1 |
| V+2 | **A Piece of the Break** (after two) | The existing NG+ quest: a fragment of the chains you broke. | `slay` the thing wearing it in a deep room, `carry`. | Keep it. It is a usable artifact. | +2 |
| V+3 | **Someone Better** (after three) | *"Perhaps order requires someone better than me."* He gives you his chain and asks you to carry it to whoever should hold it. He does not say who. | `carry` to any major NPC, or to the Forgotten Soldier, or to no one. | There is no "as asked" here. Whoever receives it takes his Reach. Keeping it gives it to you, and the log notes that under *They take*: **You**. | moves |

### Seris, the Ember (The Pyre · Gehenna)

What her quests are about: she needs eyes that are not hers. You are her witness, and a witness who acts is useless to her.

| # | Quest | She asks | You do | Otherwise | They take |
|---|---|---|---|---|---|
| S0 | **Look, and Come Back** | *"Don't burn anything. Don't try to help. Just look and come back."* | `reach` the blight pocket and walk its length. The blighted do not attack unless struck. Terms: `no_harm`, `no_domain` fire. | Strike anything. *"I told you to look. Now I have to figure out what you changed."* The next quest starts harder. | +1 |
| S1 | **What the Vessel Left** | The source is a Pale archivist who does not know what they carry. Learn their history; then be present when she asks their consent. | `listen` on two floors, `witness` the consent, then `hold`: keep what comes out of the archivist off Seris while she works. | Tell the archivist what is in them before she can. They refuse the extraction and the blight stays in the run. | +2 |
| S2 | **Ash Where You Slept** | Nothing. She burns the floor's vault before you reach it because the blight got there first. Afterwards she offers help, *"not as restitution"*. | Accept: she walks one floor with you and burns corruption off you (healing). Decline: *"That's fair."* | Either is as asked. This one has no terms, only a loss and an offer. | +1 |
| S3 | **Tell Me If I Stop Being Careful** | *"I need someone who will tell me honestly if they see me stop being careful."* | `witness` three burnings on one floor. Two are pointed at something. One may not be. Then `report`. | Miss a burning. At the boss door she says *"tell me what I burned that I shouldn't have. Specifically."* You can only name it if you were there. | +2 |

### Mira, the Veil (The Veil · Mirror Halls)

What her quests are about: you carry stories between people. She never asks you to lie outright until she does.

| # | Quest | She asks | You do | Otherwise | They take |
|---|---|---|---|---|---|
| M0 | **Just Listen** | *"Don't correct them. Don't help. Don't tell them I sent you. Just listen."* | `reach` the soul, `listen`, then `report`: she asks three questions about what they said and how. Terms: `no_tell`. | Correct them, or say her name. She thanks you just as warmly, and the log notes that she asked a fourth question. | +1 |
| M1 | **The Useful Middle** | Two souls remember the same ending differently and each is coming apart on the other's version. Carry one account to each. She wrote both. | `carry` (words, not items) ×2. Both souls hold. | Give either one the other's account. One of them is gone on the next floor. | +2 |
| M2 | **A Small Adjustment** | Nothing. She edits one entry in your log on this floor so that you avoid a room. It was the right call. | You find out from another soul; the log shows the struck-through line. Then `report` to her: *"Does it matter?"* | Go back to the room she steered you from. It was exactly as dangerous as she judged. | +1 |
| M3 | **Where the Story Doesn't Fit** | *"I can see the story it's been telling about itself and the places where that story is wrong."* Press three seams. | `reach` ×3 rooms where the geometry is wrong. Each press changes the floor: a wall is gone, a shortcut opens. | Leave one unpressed. The floor is less convenient and she has less. | +2 |

### Kael, the Root (The Canopy · Moss)

What his quests are about: you are a measuring tool. He wants accurate readings and no noise.

| # | Quest | He asks | You do | Otherwise | They take |
|---|---|---|---|---|---|
| K0 | **Extent** | *"If it's invasive, don't touch it. Come back."* | `reach` three growths of a bloom and `report` native or invasive. The invasive kind grows toward light, so the floor's braziers give it away. Terms: `no_touch`. | Step in it, or report wrongly. He does not penalise; *"He notes this."* The log notes it too. | +1 |
| K1 | **Firebreak** | Watch three points while his burn finishes. Report if the spread crosses the line. | `hold` ×3 in sequence. Between them a displaced soul asks: *"Does he understand what this place was to us?"* | Leave a point early; the bloom crosses and one room of the floor is lost to it. | +2 |
| K2 | **Correct Weighting** | Nothing. He prunes the floor's resting spot. *"I gave the ecology precedence over your preference."* | Opens *Show Me* below. | — | +1 |
| K3 | **The System Is Listening** | He gives you three markers. Set them on what he has assessed as growing. Whatever is unmarked on that floor withers. | `reach` ×3 named rooms. | Mark something else. It lives; one of his does not. He recalculates. | +2 |

### Between them

One act, two people asking for opposite things. Completing one stamps the other "Otherwise".

| # | Quest | The claim | They take |
|---|---|---|---|
| X1 | **The Right to Know** (Varn against Mira) | A soul you have spoken with is stable because Mira rewrote how their world ended. Varn: tell them. Mira: don't. Tell them, and they are gone within two floors, as happened once before. Keep silent, and they thank you for nothing in particular. | Varn +2 or Mira +2 |
| X2 | **Show Me** (the pruned soul against Kael) | Kael is withdrawing the Moss from a soul he judges a drain. *"Show me. What are they growing toward? What does it produce? When?"* Find what the soul has been making (it is in a dead-end room) and `report` it specifically, or do not. | Kael +1 either way. He is the only one who gains from being corrected. |
| X3 | **Source and Fire** (Seris with Kael) | The one arrangement that works: Kael identifies, Seris burns, Kael tends. You carry the mark from him to her. The mark is on a room where someone lives. | Seris +1 and Kael +1 |
| X4 | **You Have Dressed It Differently** (Seris to Varn) | She asks you to repeat one sentence to him. He does not answer. The quest closes. Nobody receives anything and nobody takes anything. The record line is: *He did not respond.* | none |

### The minor souls

Small, one step, no Reach. Available in any run where the soul appears.

| # | Quest | The ask | You do |
|---|---|---|---|
| N1 | **Relief** (Forgotten Soldier) | *"I have not been relieved."* | Stand his post (`hold` at the intersection against what comes from the interior). He takes one step off it and stops. He tells you how The Bound was organised. He lets you past, which matters for V0. |
| N2 | **The Third Observance** (Hollow Monk) | The observance needs a second body and has not had one since the archive. | Stand at three marks in order, each when he finishes a line. No combat. He shares a record. It may be one of the wrong ones. |
| N3 | **—** (Weeping Shade) | She does not speak. The quest has no title until it ends. | `witness`: stay near her without acting. Fragments of a life in The Veil surface as lore. If you fight within her room, they sink. The title fills in with whatever surfaced last. |
| N4 | **Be Specific** (Scavenger) | *"What's it worth to you? Be specific."* | Each run they want one thing you are actually carrying, for one portion of how The Endless ended. Five portions across runs. The last costs an equipped artifact. |
| N5 | **The Eighteenth Paper** (Mad Scholar) | He tells you three things about this floor. One is wrong and he cannot tell which. | Check them (`reach`) and `report`. The two true ones are real help: a vault's direction, an elite's weakness. He will not remember your answer. |

### Unasked

Nobody gives these. They appear in the *Unasked* tab only after the fact.

| # | Quest | What happens |
|---|---|---|
| U1 | **Go Back Before the Floor Forgets You** | An inscription from an earlier cycler. Returning to the floor's first room before taking the exit finds what they left there. |
| U2 | **Assessed** | A room with weight in it (Azazel's sediment). Doing nothing in it is the only pass. The log records only: *You were assessed.* |
| U3 | **What Was It For** | After the boss, the log has one more page: a question, no objectives, no rewards. It is the hook for Abaddon in plan `10B`. |

## Scope

**In:** the `src/quest` engine and its tests; quest data files; the game-layer events and room/spot placement; the dialogue actions and conditions; the quest log and HUD tracker; Reach and `SelectBoss`; Varn's quests rebuilt as V0–V3 and V+1–V+3; the five minor-soul quests; X4 and U1.

**Out, authored here but delivered with other plans:** every quest that needs Seris, Mira or Kael (S, M, K, X1–X3) ships with `10A`, which becomes mostly data once this engine exists. U2 needs the deep biomes (`10C`). U3 needs Abaddon (`10B`). World marks from Reach are the last phase and can slip.

**Out entirely:** a morality or alignment meter; quest-giver map icons beyond the tracker arrow; voice.

## File envelope

**Touched:** new `src/quest/` (engine, tests); new `src/data/quests/*.json`; `src/embed.go` (the new data directory); new `src/game/quests.game.go`, `quest_places.game.go`; `src/game/npc.game.go` (new actions and conditions), `npc_data.go`, `boss_selection.go`, `progression.game.go` (retire `activeQuestItems`), `runstate.go`, `runsave.go`, `metasave.go`, `vault.game.go` (`levelSide`, for per-level quest spots), `autoplay.go` (the bot must accept and close the log); `src/dialogue/types.go`, `loader.go`; `src/dialogues/varn_*.json` and the five minor-soul trees; new `src/ui/quest_log.go`; `src/hud/` (tracker); `src/controls/` (two bindings); `src/game/camp.game.go` (thrones read the ledger); `design-docs/quest-system.md` (replace the old template with this design).

**Forbidden:** `src/combat/`, `src/entities/` AI and bosses, `src/levels/` generation, `src/coords/`.

## Test cases (to be approved before implementation)

1. Every quest file loads; ids are unique; every objective and term kind is known; every `rival` and `offer` reference resolves; every giver exists.
2. Each objective kind advances on its event and on nothing else; steps complete in order.
3. Breaking a term changes the stamp to Otherwise and never blocks completion.
4. Completing a quest with a rival stamps the rival Otherwise and pays only one side's Reach.
5. Leaving the floor with an `in_time` quest open stamps it Left undone.
6. Reach totals pick the boss; a tie goes to higher trust; zero Reach gives the generic boss.
7. Quest state survives a mid-run save and load, including which steps are done and which terms are broken.
8. Stamps and counts persist in the meta save through `src/storage`; an NG+ quest is offered only after the stamp it depends on.
9. Quest places are the same for the same seed and never sit on a door, the spawn, the exit or a blocked tile.
10. `report` choices are offered only for things the player did (not listening to a soul removes that account).
11. No more than three quests open and two offered per floor.
12. The world is paused while the log is open; the bot can open, read and close it.

## Phases

### Phase 1: Engine
- [ ] 1.1 `src/quest`: definitions, state, events, stamps, Reach. Tests 1–6, 10, 11.
- [ ] 1.2 Save and meta-save fields. Tests 7, 8.

### Phase 2: Game wiring
- [ ] 2.1 Raise events from the game layer; quest places by seed. Test 9.
- [ ] 2.2 Dialogue actions and conditions; `SelectBoss` reads Reach.

### Phase 3: The log
- [ ] 3.1 `ui/quest_log.go` to the mockup; HUD tracker and edge arrow; bindings. Test 12.
- [ ] 3.2 Stamps, strike-through, new-quest pulse, domain tints.

### Phase 4: Quests that work today
- [ ] 4.1 Varn V0–V3 replacing the two loot fetches; Varn's trees updated.
- [ ] 4.2 Minor souls N1–N5.
- [ ] 4.3 X4, U1; Varn V+1–V+3.
- [ ] 4.4 Bot run of seven floors; screenshots of the log and tracker.

### Phase 5: World marks from Reach (can slip)
- [ ] 5.1 Varn's marks; hooks for the other three.

### Phase 6: Cleanup
- [ ] 6.1 Hub ledger and Empty Thrones.
- [ ] 6.2 Update `CLAUDE.md`, `_QUEUE.md`, `design-docs/roadmap.md`, `design-docs/quest-system.md`; note in `10A` that its quests are authored here.

## Acceptance criteria

- [ ] A run offers at least four quests and no floor offers more than two (bot log).
- [ ] Varn's arc is playable end to end through V0–V3 and he ascends on Reach, not on a single flag.
- [ ] The log matches the mockup's layout and shows both payouts for every quest.
- [ ] Each of the three stamps is reachable in at least one implemented quest.
- [ ] Tests 1–12, `go build ./...`, `go test ./...`, the wasm build and `benchmarker --check` pass.
- [ ] Human playtest: the tracker is readable in a fight and the log does not need explaining.

## Open questions (Matthew)

1. **Does Reach replace trust, or sit beside it?** Recommendation: beside it. Trust stays as how an NPC talks to you; Reach is what you gave them. They can disagree (a Varn you fed and insulted), and that is interesting.
2. **Show "They take" before the player accepts?** Recommendation: yes. The honesty is the point, and it is what makes helping feel like complicity instead of a surprise twist.
3. **Varn's two existing fetches (the Grips, the Chaos Emblem):** replace with V0–V2, or keep the items as what V0 and V+2 hand over? Recommendation: replace the quests, keep the items as rewards.
4. **The Scavenger as the thief in V2.** It makes the lore's "someone the player knows" concrete with a soul already in the game. It also means Varn's law can cost the player their trader for a floor. Agree?
5. **Mira editing the log (M2).** It is the strongest idea here and the riskiest: a player may read it as a bug. The reveal has to be unmissable. Keep, soften, or cut?
6. **Should the three other arcs wait for `10A`,** or should `10A` be pulled forward once the engine exists (it becomes mostly data plus three boss fights)? Recommendation: wait; ship Varn and the minor souls first and playtest the system on them.
7. **The names** *Reach* and *Asked of You*. Yours to change.
8. **Who writes the final lines?** Recommendation: as in LR1. The agent drafts every `ask` and `record` line in one reviewable file from the lore docs; Matthew approves or rewrites before any ship.

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-05 | Draft | awaiting review | Written from `design-docs/lore/` (characters, relationships, cosmology, the hub, the player, minor NPCs, glyph warnings), the current quest flags, `SelectBoss`, and plans `10A` and `LR1`. Nothing implemented. |

## What was NOT changed (intentional)

- `design-docs/quest-system.md` was left as it is. It is an older template that disagrees with the lore files ("The Gilded Lie", sanity decay). It is replaced only when this plan is approved.
- No code, data or dialogue was touched.
