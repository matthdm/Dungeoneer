# Handoff: quest system (QS1), 2026-12-05, after the conflicts were resolved on paper

Read `CLAUDE.md`, then `plans/_HANDOFF.md` (hard limits and the state of the other plans), then `plans/QS1-quest-system.md`. The plan now holds everything; this file only says where things stand.

## Where this stands

Nothing is built. Two design sessions have produced a plan, a mockup and a set of rulings.

| Part | State |
|---|---|
| Quest log layout | Matthew: "I like the quest log." Layout unchanged since. |
| The first 31 quests, the Reach meter | Rejected by Matthew; removed from the plan (still in `git show HEAD:plans/QS1-quest-system.md`). |
| Every open conflict from the first handoff | **Ruled on by the agent** after Matthew said "resolve the conflicts… I really need the quests to capture the true spirit of the philosophy of the game." The rulings are in the plan under "Rulings on the open conflicts". **Matthew has not read them.** |
| The new quest set (Varn V1–V7, five minor souls, U1; the other three on paper) | In the plan. Not approved. |
| The log's wording (Handed over / Carried, Standing tab, no pips, no terms, small marks, a throne shown only after an ascension is seen) | In the plan and the mockup. Not approved. |
| Engine (`src/quest`) | Designed in the plan for the new shape. Not reviewed in detail. |

## The rulings in one paragraph

The lore folder wins over the game's text; the game's contradicting lore becomes the Mad Scholar's unreliable accounts. The major quests are the arcs already written in `characters/*.md`, in five beats: the ask, the use, what it left, the absence after the giver is felled, and the return, when they ask again. Entries never close. Everyone reaches for power and nobody names it, so no number or meter appears anywhere. The player's dialogue choices are acts, never opinions. Plan `10B`'s alignment score is cut in favour of the ledger of what the player did.

## What the next session does

1. **Get Matthew's answer to the plan's seven open questions**, the first above all (do the rulings stand).
2. If yes: write the one draft file of every line (Phase 0.2). Quote the lore where a line exists; mark every new line as new; invent no facts. He approves or rewrites.
3. The engine, wiring and log (Phases 1–3) can start as soon as he approves the rulings; they do not need the text. Propose the plan's 13 test cases to him first (project rule).
4. No quest content, dialogue rewrite or lore-file change goes into the game before his approval of the text.

## Things a cold reader would get wrong

- `design-docs/lore/` is Matthew's. Propose edits; do not make them.
- The Varn trees are to be rewritten, not extended. Their flags and actions (`advance_phase`, `set_betrayed`, trust) are reused.
- The combat system's six domains are not the lore's six domains. Open question 5.
- A quest's later-run consequences must depend only on the floor seed and the meta save at run start.
- Per-level quest state goes in `levelSide` and `swapVaultSide` (`src/game/vault.game.go`).
- A testimony or a page is delivered as a lore object: an `entities.NPC` with `OnInteract` (`src/game/lore_objects.game.go`, `src/ui/lore_reader.go`).
- UI text uses `basicfont.Face7x13`. `Tab` is inventory, `L` is used in the hub, `J` was free in a search of the bindings, `T` was not checked.
- Only Varn and the five minor souls exist in the game, in five biomes (crypt, moss, gallery, brick, catacomb).

## Code to reuse

`src/game/npc_phases.go`, `npc_data.go`, `npc.game.go` (conditions near line 210, actions near line 294, `SelectTree`); `boss_selection.go` (`SelectBoss` is one flag check today); `progression.game.go` `activeQuestItems` (to retire); `event_room.go` (room-entry trigger and a choice panel); `camp.game.go` (the Empty Thrones).

## Verified and not verified this session

- Read in full: `cosmology.md`, `the-player.md`, `the-hub.md`, `the-severance-accounts.md`, `npc-relationships.md`, `lore-fragments.md`, `bestiary.md`, `domains.md`, `minor-npcs.md`, `characters/varn.md`; `varn_phase0.json`, `varn_phase2.json`, `lore.json`, the two flavor files, the five minor-soul files, `npc_data.go`.
- Read in part only (arc and defeat sections): `characters/seris.md`, `mira.md`, `kael.md`, `artifacts.md`. Not read: `glyph-language.md` beyond the warnings heading, `abaddon.md`, `azazel.md`, `biomes.md`, the other eleven Varn trees. The outline rows for Seris, Mira and Kael should be checked against their full files before `10A` uses them.
- The mockup's script was run headlessly and produced its panels without error. It was not opened in a browser.
- No code, data, dialogue or lore file was changed. Nothing was built or tested.

## End of session

Update the plan's progress log, `plans/_QUEUE.md` and `CLAUDE.md` so they agree, rewrite or delete this file, and report what was verified and what was not. Never commit.
