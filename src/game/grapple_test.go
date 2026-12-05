package game

import (
	"math"
	"testing"

	"dungeoneer/entities"
)

// The rope always starts in the player's hands and ends on the hook, hangs
// slack while it flies, and is straight within a second of the hook biting.
func TestGrappleRopeOffset_EndsFixedSlackThenTaut(t *testing.T) {
	for _, flying := range []bool{true, false} {
		for _, age := range []float64{0, 0.07, 0.3} {
			for _, end := range []float64{0, 1} {
				side, down := grappleRopeOffset(end, flying, age, age)
				if math.Abs(side) > 1e-9 || math.Abs(down) > 1e-9 {
					t.Errorf("flying=%v age=%g: rope is (%g, %g) off its end at t=%g", flying, age, side, down, end)
				}
			}
		}
	}
	if _, down := grappleRopeOffset(0.5, true, 0.1, 0); down < grappleSagPx*0.99 {
		t.Errorf("a flying rope hangs %g px at its middle, want %g", down, grappleSagPx)
	}
	for _, mid := range []float64{0.25, 0.5, 0.75} {
		side, down := grappleRopeOffset(mid, false, 1.4, 1)
		if math.Abs(side) > 0.05 || math.Abs(down) > 0.05 {
			t.Errorf("a second after the bite the rope is still (%g, %g) off the line at t=%g", side, down, mid)
		}
	}
}

// The bite lights the floor for a moment and then stops; the game reacts to
// it once.
func TestGrappleLatch_GlowAndOneReaction(t *testing.T) {
	g := &Game{player: &entities.Player{}, ScreenShake: &ScreenShake{}}
	gr := &g.player.Grapple
	if n := len(g.appendGrappleGlow(nil)); n != 0 {
		t.Fatalf("%d glows with no grapple out", n)
	}
	gr.Active, gr.Hooking = true, true
	if n := len(g.appendGrappleGlow(nil)); n != 0 {
		t.Fatalf("%d glows while the hook is still flying", n)
	}
	gr.Hooking, gr.Pulling, gr.JustLatched = false, true, true
	gr.HookPos = entities.Vec2{X: 7, Y: 3}
	glows := g.appendGrappleGlow(nil)
	if len(glows) != 1 || glows[0].X != 7.5 || glows[0].Y != 3.5 || glows[0].Strength <= 0 {
		t.Fatalf("glow at the bite: %+v, want one at the middle of the wall cell", glows)
	}
	g.noteGrappleLatch()
	if gr.JustLatched {
		t.Error("the latch was not consumed")
	}
	gr.LatchAge = grappleLatchFlash
	if n := len(g.appendGrappleGlow(nil)); n != 0 {
		t.Errorf("%d glows after the flash is over", n)
	}
}
