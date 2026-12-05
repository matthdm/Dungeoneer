---
plan-id: LR1-lore-in-game
status: queued
owner: unassigned
branch: none (Matthew commits; work is on main)
depends-on: [FP1-fun-pass]
last-touched: 2026-12-04
---

# Plan: Put the written lore into the game (fun pass, request 5)

**Status: drafted 2026-12-04, not started.**

## Goal

A player who never opens `design-docs/` should meet the world's story by playing: on walls and objects in the dungeon, in what enemies and places are called, and in a library that fills up over many runs and is worth opening.

## What exists already

- `src/data/lore.json`: 15 entries (5 character, 4 cosmology, 4 history, 2 fragments), each a title and one paragraph. `design-docs/lore/` holds about 2,600 lines that are not in the game: bestiary, biomes, artifacts, domains, the hub, the player, the Severance accounts, lore fragments, characters.
- Three ways an entry unlocks today: a dialogue `unlock_lore` action (used twice), a milestone-gated hub pedestal, and a vault (40% of vaults, FP1). A toast names the entry; the text is only readable in the hub's lore library.
- `data/biome_flavor.json`, `enemy_flavor.json`, `items_flavor.json` hold one-line flavour, shown as toasts on first entering a biome and on enemy introductions.

So the gap is not the system, it is (1) very little of the written lore is in the data, (2) what unlocks is not read at the moment it is found, and (3) nothing in a room says "there is something to read here".

## Scope

**In:**
1. **Readable objects on the floor.** Inscription stones, corpses with a journal, murals: a prop the player walks up to and interacts with, which opens the entry's text in a panel on the spot and unlocks it. Placed by seed like other props; which entry it holds is rolled on entering the floor, weighted toward the floor's biome and toward entries not yet found.
2. **Read on find.** Any unlock (vault, dialogue, object) offers the text immediately, not only a toast.
3. **More entries.** Bring roughly 40 more entries into `lore.json` from `design-docs/lore/`, cut to one screen each, tagged by biome and by subject (enemy, artifact, place, person). Matthew's words, edited for length only.
4. **Bestiary and artifact pages.** An enemy's entry unlocks on the first kill, an artifact's on first pickup, so the library records what the player has met.
5. **Library polish.** Categories, a found/total count per category, "new" markers.

**Out:** new story content beyond the design docs, voice or audio, the glyph language (plan 11A), new NPCs (10A), changes to dialogue trees.

## File envelope

**Touched:** `src/data/lore.json`; `src/game/lore.go`, `decor.game.go` (a `prop_lore_` prefix), `vault.game.go` (read on find), `npc.game.go` (the unlock action's panel), a new `src/game/lore_objects.game.go`; `src/ui/lore_library.go`, a new `ui/lore_reader.go`; `src/game/metasave.go` only if "new" markers need a field; `src/game/autoplay.go` (dismiss the panel).

**Forbidden:** `src/combat/`, `src/entities/` AI, `src/levels/`, `src/dialogues/*.json`.

## Test cases (to be approved before implementation)

1. Every entry in `lore.json` has a unique ID, a title, a body under the length limit, and a known category; every biome tag names a real biome.
2. Lore objects are placed the same for the same seed, never block a path, never sit on a door, the spawn or the exit.
3. Interacting unlocks the entry once, saves the meta file through `src/storage`, and opens the reader; a second interaction re-opens the reader without a second unlock.
4. Entry selection prefers locked entries of the floor's biome, falls back to any locked entry, and places no object when everything is found.
5. First kill of an enemy type unlocks its bestiary entry; a second kill does nothing.
6. The world is paused while the reader is open (the same rule PT1 applied to dialogue).

## Acceptance criteria

- [ ] At least 50 entries, all passing test 1.
- [ ] A run of seven floors offers at least five things to read (bot log).
- [ ] Tests 1–6, `go build ./...`, `go test ./...`, the wasm build pass.
- [ ] Human playtest: the text is readable at the game's resolution and the panel does not get in the way of a fight.

## Open questions (Matthew)

1. **Who edits the text?** Recommendation: the agent proposes the 40 cut-down entries in one reviewable file and Matthew approves or rewrites before they ship; nothing new is invented.
2. Should finding lore give anything besides the text (Remnants, a small buff for the floor)? Recommendation: a few Remnants, so lore-hunting feeds the meta loop.
3. How many objects per floor? Recommendation: one or two, plus the vault's.
4. `lore.json` shows damaged characters where dashes should be in at least one terminal; confirm whether the file or the terminal is at fault before editing (a byte check found no U+FFFD in the file, so probably the terminal).

## Progress log

| Date | Phase | Status | Notes |
|------|-------|--------|-------|
| 2026-12-04 | Draft | awaiting review | Written from `data/lore.json`, the unlock call sites and the `design-docs/lore/` file list. Nothing implemented. |
