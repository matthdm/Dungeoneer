package ui

import "dungeoneer/combat"

// SynergyLine describes an artifact's part in the skill synergies (combat/
// synergy.go) in one line: the mark its skill leaves and the mark it
// detonates. It returns "" for an artifact that takes no part. itemID is the
// item's ID and ability the ability it grants; the engine knows an artifact by
// one or the other.
func SynergyLine(itemID, ability string) string {
	eff, ok := combat.ArtifactEffects[itemID]
	if !ok {
		if eff, ok = combat.ArtifactEffects[ability]; !ok {
			return ""
		}
	}
	left := combat.MarkLeftBy(eff)
	if eff.IsBlinkStrike {
		left = combat.MarkExposed // it strikes from shadow form
	}
	mark, det := combat.MarkDetonatedBy(eff)
	line := ""
	if left != "" {
		line = "Leaves " + combat.MarkLabel(left)
	}
	if mark != "" {
		if line != "" {
			line += ". "
		}
		line += "Detonates " + combat.MarkLabel(mark) + " (" + combat.DetonationLabel(det) + ")"
	}
	return line
}
