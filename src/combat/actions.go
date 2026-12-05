package combat

// Action is an intent applied to CombatState for one tick.
// Actions come from player input, AI, or simulation scripts — making the
// engine testable and simulation-friendly without real input.
type Action struct {
	Type    ActionType
	SlotIdx int     // ActionActivateSkill: which artifact slot (0-indexed)
	TargetX float64 // ActionSelectTarget: world X of click
	TargetY float64 // ActionSelectTarget: world Y of click
	Tag     string  // ActionExternalHit: artifact ID of the skill that hit
	Value   int     // ActionExternalHit: damage the hit dealt
}

// ActionType classifies an action.
type ActionType string

const (
	ActionSelectTarget  ActionType = "select_target"
	ActionClearTarget   ActionType = "clear_target"
	ActionTargetNearest ActionType = "target_nearest"
	ActionMoveToAttack  ActionType = "move_to_attack"
	ActionActivateSkill ActionType = "activate_skill"
	// ActionExternalHit: a skill the game layer runs outside the engine (a
	// channelled spell) hit the current target. The engine applies the mark
	// rules for it: it detonates the target's mark or leaves its own.
	ActionExternalHit ActionType = "external_hit"
)
