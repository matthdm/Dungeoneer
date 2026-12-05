package game

import (
	"math"
	"testing"

	"dungeoneer/coords"
	"dungeoneer/levels"
	"dungeoneer/pathing"
	"dungeoneer/spells"
)

// A blink drops the walk that was under way. Before this was fixed the old
// path stayed in the controller, and the player slid from where they landed
// straight back to its next node, through whatever was in between.
func TestBlink_DropsTheWalkUnderWay(t *testing.T) {
	g, _ := decorTestGame(3)
	p := g.player
	sx, sy := p.TileX, p.TileY
	p.MoveController.SetPath([]pathing.PathNode{{X: sx + 1, Y: sy}, {X: sx + 2, Y: sy}, {X: sx + 3, Y: sy}})
	for i := 0; i < 5; i++ { // mid-step
		p.MoveController.Update(1.0 / 60)
	}

	dest := coords.TileCenter(sx, sy+2)
	g.teleportPlayerBodyTo(dest)
	if len(p.MoveController.Path) != 0 || p.MoveController.Moving {
		t.Fatalf("after a blink the controller still has a path (%d nodes, moving=%v)", len(p.MoveController.Path), p.MoveController.Moving)
	}
	for i := 0; i < 120; i++ {
		p.MoveController.Update(1.0 / 60)
	}
	if got := p.Pos().BodyCenter(); got != dest {
		t.Errorf("two seconds after the blink the player is at %v, want them still at %v", got, dest)
	}
	if p.TileX != sx || p.TileY != sy+2 {
		t.Errorf("player tile is (%d,%d), want (%d,%d)", p.TileX, p.TileY, sx, sy+2)
	}
}

// Wherever a blink is aimed, it ends on the middle of a walkable tile, and
// every tile it crossed to get there is walkable.
func TestBlink_AlwaysLandsOnOpenFloor(t *testing.T) {
	for seed := int64(1); seed <= 8; seed++ {
		g, _ := decorTestGame(seed)
		lvl := g.currentLevel
		// From every tile of the spawn room's neighbourhood, in 32 directions.
		for oy := -3; oy <= 3; oy++ {
			for ox := -3; ox <= 3; ox++ {
				tx, ty := g.player.TileX+ox, g.player.TileY+oy
				if !lvl.IsWalkable(tx, ty) {
					continue
				}
				from := coords.TileCenter(tx, ty)
				for i := 0; i < 32; i++ {
					a := 2 * math.Pi * float64(i) / 32
					toward := coords.WorldPos{X: from.X + math.Cos(a)*9, Y: from.Y + math.Sin(a)*9}
					dest, ok := g.blinkDestination(from, toward)
					if !ok {
						continue
					}
					if !lvl.IsWalkable(dest.TileX(), dest.TileY()) {
						t.Fatalf("seed %d: blink from %v at angle %d lands in a wall at %v", seed, from, i, dest)
					}
					if dest != coords.TileCenter(dest.TileX(), dest.TileY()) {
						t.Fatalf("seed %d: blink lands off-centre at %v", seed, dest)
					}
					if d := dest.DistTo(from); d > spells.BlinkMaxDistance+0.75 {
						t.Fatalf("seed %d: blink went %g tiles, limit %g", seed, d, spells.BlinkMaxDistance)
					}
				}
			}
		}
	}
}

// A blink does not slip through the crack between two walls that touch only
// at a corner.
func TestFindBlinkTarget_StopsAtADiagonalCrack(t *testing.T) {
	lvl := levels.NewEmptyLevel(8, 8)
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			lvl.Tile(x, y).IsWalkable = true
		}
	}
	// Walls at (3,2) and (2,3): the diagonal from (2,2) to (3,3) passes
	// between them.
	lvl.Tile(3, 2).IsWalkable = false
	lvl.Tile(2, 3).IsWalkable = false
	x, y := spells.FindBlinkTarget(lvl, 2.5, 2.5, 5.5, 5.5)
	if int(x) != 2 || int(y) != 2 {
		t.Errorf("blink through a diagonal crack reached (%g, %g); want it held in tile (2,2)", x, y)
	}
	// With one side open it is a real gap and the blink goes through.
	lvl.Tile(3, 2).IsWalkable = true
	lvl.Tile(2, 3).IsWalkable = true
	x, y = spells.FindBlinkTarget(lvl, 2.5, 2.5, 5.5, 5.5)
	if math.Hypot(x-2.5, y-2.5) < 3.9 {
		t.Errorf("blink across open floor stopped at (%g, %g)", x, y)
	}
}
