package levels

import "testing"

// A resumed run regenerates its floor from the saved seed, so the same
// parameters must always build the same floor.
func TestGenerate64x64_SameSeedSameFloor(t *testing.T) {
	p := GenParams{
		Seed: 5, Width: 64, Height: 64, RoomCountMin: 6, RoomCountMax: 10,
		RoomWMin: 8, RoomWMax: 14, RoomHMin: 8, RoomHMax: 14,
		CorridorWidth: 1, DashLaneMinLen: 7, GrappleRange: 10, Extras: 1,
	}
	a := Generate64x64(p)
	for run := 0; run < 4; run++ {
		b := Generate64x64(p)
		if len(a.Rooms) != len(b.Rooms) {
			t.Fatalf("run %d: %d rooms, first floor had %d", run, len(b.Rooms), len(a.Rooms))
		}
		for y := 0; y < a.H; y++ {
			for x := 0; x < a.W; x++ {
				ta, tb := a.Tiles[y][x], b.Tiles[y][x]
				if ta.IsWalkable != tb.IsWalkable || ta.Tags != tb.Tags || ta.DoorState != tb.DoorState || len(ta.Sprites) != len(tb.Sprites) {
					t.Fatalf("run %d: tile (%d,%d) differs from the first floor built with the same seed", run, x, y)
				}
			}
		}
	}
}
