package game

import "dungeoneer/entities"

// checkEnemyIntros fires a flavor toast the first time the player encounters
// a given role+biome combination this run. Called once per frame after monster updates.
func (g *Game) checkEnemyIntros() {
	if g.RunState == nil || g.FloorCtx == nil {
		return
	}
	biome := string(g.FloorCtx.Biome)
	for _, m := range g.Monsters {
		if m == nil || m.IsDead || m.IsEcho || m.IntroFired || m.Role == "" {
			continue
		}
		// Only fire once the monster has engaged the player. A path alone no
		// longer means that: patrol routes and the walk home have one too.
		if m.Awareness.State != entities.AlertEngaged {
			continue
		}
		key := m.Role + "_" + biome
		if g.RunState.EnemyIntrosSeen[key] {
			m.IntroFired = true
			continue
		}
		line := GetEnemyFlavorLine(m.Role, biome)
		if line != "" {
			g.pendingToasts = append(g.pendingToasts, line)
		}
		g.RunState.EnemyIntrosSeen[key] = true
		m.IntroFired = true
	}
}
