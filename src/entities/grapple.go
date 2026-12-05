package entities

// Grapple represents the player's grappling hook state.
type Grapple struct {
	Active      bool
	HookPos     Vec2 // current hook head position
	StartPos    Vec2 // starting position of the hook
	TargetTile  Vec2 // target tile in world coords
	Hooking     bool // true when extending
	Pulling     bool // true when pulling player
	MaxDistance float64
	Speed       float64
	Delay       float64 // delay before pull starts

	// For drawing only.
	Age         float64 // seconds since the hook was thrown
	LatchAge    float64 // seconds since the hook bit into a wall; 0 while it flies
	JustLatched bool    // set when the hook bites; the game clears it once it has reacted
}

// Vec2 is a simple 2D vector in tile coordinates.
type Vec2 struct {
	X, Y float64
}
