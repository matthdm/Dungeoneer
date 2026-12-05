# KN1: Characters that move, a knight worth playing, and a blink that works

**Status: implemented 2026-12-05, human playtest open.** Seen in bot screenshots only: nothing here has been watched in motion by anyone.

Matthew's request, 2026-12-05, after playing the redrawn spells: fix blink (it sometimes puts the player in a wall and fights with click movement), raise the look of blink and dash, reimagine melee so a knight is as much fun as a mage, and make the sprites less like chess pieces.

## What was built

### 1. Blink fixes

- **Root cause of both reports:** `teleportPlayerBodyTo` stopped the movement controller but left its click-to-move path in place (`MovementController.Stop` does not clear `Path`). The next update resumed that path from the new spot, sliding the player in a straight line to the old path's next node, through walls. The teleport now drops the path and resets the step (`src/game/spell_visuals.go`).
- A blink no longer slips through the crack between two walls that touch only at a corner (`spells.FindBlinkTarget`).
- A blink with nowhere to go no longer spends its cooldown (`handleBlink` reports whether the player moved).
- Tests: `src/game/blink_test.go`.
- **Not changed:** if the player is auto-attacking and blinks out of range, the combat adapter still walks them back into range. That may be part of "competes with click movement"; it was left alone because a mage kiting at range wants to keep attacking. Ask Matthew.

### 2. Characters in motion (`src/entities/anim.go`, `src/game/pose.game.go`)

Every sprite is one still image. `entities.Anim` (a field on `Player`, `Monster`, `NPC`) gives it:

- a walk: a hop per step, a squash as the foot lands, a rock from foot to foot, a lean the way it is going;
- breathing when it stands, out of step with its neighbours;
- a turn that passes through edge-on (about 0.15 s) instead of a one-frame mirror;
- a wind-up pose for monsters (crouch, draw back from the player, tremble near the end), then a lunge at the strike;
- a recoil and a bright flash when struck (monsters and the player), and a dying monster tips over as it fades;
- a rise and brightening when the player casts.

It is drawing only. `Pose()` is applied in `render_collect.game.go` (`applyPose`, about the feet at 50% / 75% of the sprite) and to the blob shadow, and to nothing else: no position, hit test or timer reads it. The old constant up-and-down bob is no longer drawn for the player, monsters and people; things that use the NPC type but are not people (lore stones, the pedestal) keep it (`npcIsAlive`). The game drives it from `updateAnims`, which detects a hit from `FlashTicksLeft` rising, a strike from `WindupProgress` dropping from above 0.8 to 0, and a hit on the player from HP falling.

Afterimages (`ghost` in `pose.game.go`): a dash sheds a tinted copy of the sprite every other update; a blink leaves one where it began and two along the way. Capped at 24.

### 3. Blink and dash visuals (`src/spells/blink.spells.go`)

- Blink: a ring closing where the caster left, a thread of light across with motes, a flash, ring and column of light where they arrive, afterimages, and the cast pose on arrival.
- Dash: `spells.DashBurst` (dust ring kicked back, streaks of air), afterimages, and the sprite stretched low along the dash.

### 4. Melee (`src/game/melee.game.go`, `src/spells/slash.spells.go`, `entities.Monster.Stagger`)

The combo's damage numbers are unchanged. What changed:

- **Every swing is seen.** The combat engine's automatic melee attacks used to deal damage with nothing drawn. Each now draws a sweep at the target with a cut on it (`autoSwing`, from `EventAutoAttack`), alternating the two sweeps.
- **Swings are physical.** The knight's sprite lunges into each swing and turns to face it; a swing that connects holds the world for 2 updates (4 for the finisher, 3 for the dash strike, 1 more on a kill, capped at 6; `g.hitStop`), shakes the view a little, and throws steel-coloured sparks; the struck enemy flashes and is thrown back (the animation above).
- **The finisher breaks attacks.** The third hit knocks every enemy it strikes out of the attack it is winding up (`Monster.Stagger`: the attack is lost and the monster spends its recovery). Elites, bosses and echoes are not staggered. "STAGGER" floats up.
- **Dash strike (new).** A swing thrown during a dash, or within 0.25 s after one, is a thrust: 2.8 tiles long, 30 degrees wide, 1.6 x damage, staggers, and opens the combo at its second hit. One per dash. "DASH STRIKE" floats up.

Tests: `src/entities/anim_test.go`, `src/game/melee_test.go`.

## Decisions the agent made without asking (for Matthew to confirm or change)

1. **No rule changes in `src/combat`.** The benchmarker and its baseline are untouched; everything is in the game layer. The benchmarker therefore does not know about stagger or the dash strike.
2. **Enemies are not really pushed.** The knock-back is drawn (up to 0.22 tiles, then back). Moving a tile-based monster for real means touching its pathing and was left out.
3. **Stagger is real** and makes the knight stronger. Difficulty was already thought too low.
4. **The lunge is drawn, not walked.** The knight does not step forward with a swing.
5. **Hit-stop lengths, shake and lunge distance** are first guesses (constants at the top of `melee.game.go`).
6. **Not built:** a block or parry against the telegraphed attacks. It is the obvious next thing for a knight and needs a key and a decision from Matthew.

## Known gaps

- The knight can only be chosen from the dev menu ("Play as Knight"); a normal run starts as the mage. Nothing here changes that.
- No real frame animation: the sprites are still single images. This is procedural motion only. Real walk and attack frames need art.
- Frame cost: one bot run that reached floor 2 drew in 0.71 ms a frame; earlier runs that stayed on floor 1 drew in 0.49-0.57 ms. Not isolated: it may be the floor, not this work.
- The world freezes entirely during hit-stop, including the player. Input pressed during it is still read.

## Progress log

| Date | What | State |
|---|---|---|
| 2026-12-05 | All four parts | Implemented. `go build ./...`, `go test ./...`, the wasm build and `benchmarker --check` pass. A scripted bot showcase as the knight shot the blink, the dash, the three combo hits on a monster, the dash strike and enemy wind-ups (hook removed afterwards). An ordinary 14,000-tick bot run reached floor 2 with no stall. Nothing watched in motion. |
