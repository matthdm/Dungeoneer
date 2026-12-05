package game

import (
	"dungeoneer/dialogue"
	"dungeoneer/entities"
	"dungeoneer/items"
	"dungeoneer/levels"
	"dungeoneer/ui"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// updateNPCHints shows "[E] Talk" hints for nearby interactable NPCs.
func (g *Game) updateNPCHints() {
	if g.player == nil || g.player.IsDead {
		return
	}
	// Don't show hints while dialogue is open
	if g.DialoguePanel != nil && g.DialoguePanel.Active {
		return
	}
	for _, npc := range g.NPCs {
		if !npc.Interactable {
			continue
		}
		if !npc.IsPlayerInRangeAt(g.player.MoveController.InterpX, g.player.MoveController.InterpY) {
			continue
		}
		isoX, isoY := g.cartesianToIso(npc.InterpX, npc.InterpY)
		msg := "[E] Talk"
		if npc.HintText != "" {
			msg = npc.HintText
		}
		// The iso anchor is the sprite's top-left. Offset to center:
		// +tileSize/2 horizontally centers on the tile diamond,
		// then subtract half the text pixel width to center the text itself.
		ts := float64(g.currentLevel.TileSize)
		sprCenterX := (isoX + ts/2 - g.camX) * g.camScale
		hx := int(sprCenterX+float64(g.w/2)) - len(msg)*3
		hy := int((isoY+g.camY)*g.camScale+float64(g.h/2)) - 16
		g.ShowHintAt(msg, hx, hy)
		break // only show one hint at a time
	}
}

// findNearbyChest returns the first unopened chest in range of the player, or nil.
func (g *Game) findNearbyChest() *entities.Chest {
	if g.player == nil {
		return nil
	}
	px, py := g.player.MoveController.InterpX, g.player.MoveController.InterpY
	for _, c := range g.Chests {
		if !c.Opened && c.IsPlayerInRange(px, py) {
			return c
		}
	}
	return nil
}

// updateChestHints shows "[E] Open" hints for nearby unopened chests.
func (g *Game) updateChestHints() {
	if g.player == nil || g.player.IsDead {
		return
	}
	px, py := g.player.MoveController.InterpX, g.player.MoveController.InterpY
	playerHasKey := g.player.HasItemAnywhere("iron_key")
	for _, c := range g.Chests {
		if c.Opened || !c.IsPlayerInRange(px, py) {
			continue
		}
		isoX, isoY := g.cartesianToIso(float64(c.TileX), float64(c.TileY))
		msg := "[E] Open"
		if c.Locked {
			if playerHasKey {
				msg = "[E] Open (Iron Key)"
			} else {
				msg = "[E] Open (Iron Key required)"
			}
		}
		ts := float64(g.currentLevel.TileSize)
		sprCenterX := (isoX + ts/2 - g.camX) * g.camScale
		hx := int(sprCenterX+float64(g.w/2)) - len(msg)*3
		hy := int((isoY+g.camY)*g.camScale+float64(g.h/2)) - 16
		g.ShowHintAt(msg, hx, hy)
		break
	}
}

// findNearbyNPC returns the first interactable NPC in range of the player, or nil.
func (g *Game) findNearbyNPC() *entities.NPC {
	if g.player == nil {
		return nil
	}
	for _, npc := range g.NPCs {
		if npc.Interactable && npc.IsPlayerInRangeAt(g.player.MoveController.InterpX, g.player.MoveController.InterpY) {
			return npc
		}
	}
	return nil
}

// initDialoguePanel creates the dialogue panel and wires its callbacks.
func (g *Game) initDialoguePanel() {
	dp := ui.NewDialoguePanel(g.w, g.h)
	dp.OnClose = func() {}
	dp.EvalCondition = g.evalDialogueCondition
	dp.ExecAction = g.execDialogueAction
	g.DialoguePanel = dp
}

// openDialogue starts a dialogue with the given NPC.
func (g *Game) openDialogue(npc *entities.NPC) {
	if g.DialoguePanel == nil {
		g.initDialoguePanel()
	}

	// MemoryFragment NPCs: build a simple dialogue tree from literal lines.
	if len(npc.DialogueLines) > 0 {
		sd := &dialogue.SimpleDialogue{Speaker: npc.Name, Lines: npc.DialogueLines}
		tree := sd.ToTree(npc.ID + "_memory")
		g.DialoguePanel.Open(tree, nil)
		return
	}

	treeID := npc.DialogueID
	if treeID == "" && npc.IsMajor {
		flags := make(map[string]int)
		if g.RunState != nil {
			flags = g.RunState.QuestFlags
		}

		// If the phase advanced on this floor the player should have to move
		// on before new quest content unlocks. Serve the revisit tree instead
		// so they can't chain phase transitions in one sitting.
		advancedFloor := flags[npc.ID+"_phase_advanced_floor"]
		currentFloor := 0
		if g.RunState != nil {
			currentFloor = g.RunState.CurrentFloor
		}
		if advancedFloor > 0 && advancedFloor == currentFloor {
			treeID = npc.ID + "_revisit"
		} else {
			// Enrich flags with cross-run MetaSave state for SelectTree.
			if g.Meta != nil {
				if state := g.Meta.NPCMeta[npc.ID]; state != nil {
					if state.Betrayed {
						flags[npc.ID+"_betrayed"] = 1
					}
				}
			}
			treeID = dialogue.SelectTree(npc.ID, flags)
		}
	}

	tree := dialogue.Registry[treeID]
	// Fallback chain for major NPCs when the exact phase tree isn't loaded yet:
	// 1. Try {id}_revisit  — a within-run "nothing new" conversation
	// 2. Walk back through lower phase numbers
	if tree == nil && npc.IsMajor {
		if t, ok := dialogue.Registry[npc.ID+"_revisit"]; ok {
			tree = t
		} else {
			flags := make(map[string]int)
			if g.RunState != nil {
				flags = g.RunState.QuestFlags
			}
			for phase := flags[npc.ID+"_phase"] - 1; phase >= 0; phase-- {
				fallbackID := fmt.Sprintf("%s_phase%d", npc.ID, phase)
				if t, ok := dialogue.Registry[fallbackID]; ok {
					tree = t
					break
				}
			}
		}
	}
	if tree == nil {
		return
	}

	// Mark NPC as met in persistent meta (enables hub spawning).
	if g.Meta != nil && npc.ID != "" {
		if g.Meta.NPCMeta[npc.ID] == nil {
			g.Meta.NPCMeta[npc.ID] = &NPCMetaState{}
		}
		if !g.Meta.NPCMeta[npc.ID].Met {
			g.Meta.NPCMeta[npc.ID].Met = true
			SaveMeta(g.Meta)
		}
	}

	portrait := g.resolvePortrait(npc.PortraitID)
	g.DialoguePanel.Open(tree, portrait)
}

// evalDialogueCondition checks whether a dialogue condition is met.
func (g *Game) evalDialogueCondition(c *dialogue.DialogueCondition) bool {
	if c == nil {
		return true
	}
	flags := make(map[string]int)
	if g.RunState != nil {
		flags = g.RunState.QuestFlags
	}

	switch c.Type {
	case "flag_equals":
		return flags[c.Flag] == c.Value
	case "flag_gte":
		return flags[c.Flag] >= c.Value
	case "flag_lte":
		return flags[c.Flag] <= c.Value
	case "not_flag":
		return flags[c.Flag] == 0
	case "has_item":
		// Checks inventory grid and all equipped slots.
		if g.player != nil {
			return g.player.HasItemAnywhere(c.ItemID)
		}
		return false
	case "has_ability":
		// c.Flag holds the ability ID (reuses Flag field to avoid schema change).
		if g.player != nil {
			return g.player.HasAbility(c.Flag)
		}
		return false
	case "has_gold":
		if g.player != nil {
			return g.player.Gold >= c.Value
		}
		return false
	case "trust_gte":
		// c.Flag = NPC id, c.Value = minimum trust threshold.
		return flags[c.Flag+"_trust"] >= c.Value
	case "trust_lte":
		return flags[c.Flag+"_trust"] <= c.Value
	case "phase_equals":
		return flags[c.Flag+"_phase"] == c.Value
	case "phase_gte":
		return flags[c.Flag+"_phase"] >= c.Value
	case "meta_defeat_gte":
		// c.Flag = NPC id; reads DefeatCount from MetaSave (cross-run).
		if g.Meta != nil {
			if state := g.Meta.NPCMeta[c.Flag]; state != nil {
				return state.DefeatCount >= c.Value
			}
		}
		return false
	case "meta_flag_gte":
		// c.Flag = NPC id, c.Field = "defeat_count"|"total_trust"|"highest_phase"
		if g.Meta != nil {
			if state := g.Meta.NPCMeta[c.Flag]; state != nil {
				return metaFieldValue(state, c.Field) >= c.Value
			}
		}
		return false
	case "meta_flag_equals":
		if g.Meta != nil {
			if state := g.Meta.NPCMeta[c.Flag]; state != nil {
				return metaFieldValue(state, c.Field) == c.Value
			}
		}
		return false
	case "floor_cleared":
		// True when every monster on the current floor is dead (or none remain).
		for _, m := range g.Monsters {
			if !m.IsDead {
				return false
			}
		}
		return true
	case "current_floor_gte":
		// c.Value = minimum floor number (inclusive).
		if g.RunState != nil {
			return g.RunState.CurrentFloor >= c.Value
		}
		return false
	case "current_floor_lte":
		// c.Value = maximum floor number (inclusive).
		if g.RunState != nil {
			return g.RunState.CurrentFloor <= c.Value
		}
		return false
	}
	return true
}

// execDialogueAction performs a dialogue action's side effect.
func (g *Game) execDialogueAction(a dialogue.DialogueAction) {
	switch a.Type {
	case "set_flag":
		if g.RunState != nil {
			g.RunState.QuestFlags[a.Flag] = a.Value
		}
	case "add_flag":
		if g.RunState != nil {
			g.RunState.QuestFlags[a.Flag] += a.Value
		}
	case "give_exp":
		if g.player != nil && a.Amount > 0 {
			g.player.EXP += a.Amount
		}
	case "give_item":
		if g.player != nil && a.ItemID != "" {
			if _, ok := items.Registry[a.ItemID]; ok {
				it := items.NewItem(a.ItemID)
				g.player.AddToInventory(it)
				g.player.RefreshAbilities()
			}
		}
	case "take_item":
		if g.player != nil && a.ItemID != "" {
			g.player.RemoveItemByID(a.ItemID)
		}
	case "give_gold":
		if g.player != nil && a.Amount > 0 {
			g.player.Gold += a.Amount
		}
	case "take_gold":
		if g.player != nil && a.Amount > 0 {
			g.player.Gold -= a.Amount
			if g.player.Gold < 0 {
				g.player.Gold = 0
			}
		}
	case "advance_phase":
		// a.Flag = NPC id. Increments {id}_phase in QuestFlags and persists
		// HighestPhase + accumulated trust to MetaSave immediately.
		// Also records the floor the advance happened on so openDialogue can
		// route repeat interactions on the same floor to the revisit tree.
		if g.RunState == nil || a.Flag == "" {
			return
		}
		npcID := a.Flag
		g.RunState.QuestFlags[npcID+"_phase"]++
		g.RunState.QuestFlags[npcID+"_phase_advanced_floor"] = g.RunState.CurrentFloor
		newPhase := g.RunState.QuestFlags[npcID+"_phase"]
		if g.Meta != nil {
			if g.Meta.NPCMeta[npcID] == nil {
				g.Meta.NPCMeta[npcID] = &NPCMetaState{}
			}
			state := g.Meta.NPCMeta[npcID]
			if newPhase > state.HighestPhase {
				state.HighestPhase = newPhase
			}
			// Flush accumulated run trust into persistent total.
			state.TotalTrust += g.RunState.QuestFlags[npcID+"_trust"]
			SaveMeta(g.Meta)
		}
	case "add_trust":
		// a.Flag = NPC id, a.Value = trust delta. Trust is clamped to [0, 100].
		if g.RunState != nil && a.Flag != "" {
			key := a.Flag + "_trust"
			g.RunState.QuestFlags[key] = clampTrust(g.RunState.QuestFlags[key] + a.Value)
		}
	case "trust_decay":
		// a.Flag = NPC id, a.Value = amount to subtract. Floored at 0.
		if g.RunState != nil && a.Flag != "" {
			key := a.Flag + "_trust"
			g.RunState.QuestFlags[key] = clampTrust(g.RunState.QuestFlags[key] - a.Value)
		}
	case "set_betrayed":
		// Convenience action: sets {id}_betrayed = 1 in QuestFlags.
		if g.RunState != nil && a.Flag != "" {
			g.RunState.QuestFlags[a.Flag+"_betrayed"] = 1
		}
		// Persist betrayal to MetaSave so it survives across runs.
		if g.Meta != nil && a.Flag != "" {
			npcID := a.Flag
			if g.Meta.NPCMeta[npcID] == nil {
				g.Meta.NPCMeta[npcID] = &NPCMetaState{}
			}
			g.Meta.NPCMeta[npcID].Betrayed = true
			SaveMeta(g.Meta)
		}
	case "unlock_lore":
		if g.Meta != nil && a.LoreID != "" {
			if UnlockLore(g.Meta, a.LoreID) {
				for _, def := range LoreRegistry {
					if def.ID == a.LoreID {
						g.pendingToasts = append(g.pendingToasts, "Lore unlocked: "+def.Title)
						break
					}
				}
				SaveMeta(g.Meta)
				g.offerLore(a.LoreID)
			}
		}
	}
}

// metaFieldValue reads a named field from NPCMetaState for meta_flag conditions.
func metaFieldValue(s *NPCMetaState, field string) int {
	switch field {
	case "defeat_count":
		return s.DefeatCount
	case "total_trust":
		return s.TotalTrust
	case "highest_phase":
		return s.HighestPhase
	}
	return 0
}

// resolvePortrait maps a portrait ID to a sprite image from the sprite map.
func (g *Game) resolvePortrait(id string) *ebiten.Image {
	if id == "" {
		return nil
	}
	if img, ok := g.SpriteMap[id]; ok {
		return img
	}
	return nil
}

// checkMajorNPCPhaseAdvancement evaluates auto-advance conditions for all major NPCs
// at floor entry and increments phases where conditions are met. This is a fallback
// for cases where the advance_phase dialogue action was not triggered — e.g., the
// player skipped a conversation but still fulfilled the quest conditions.
func (g *Game) checkMajorNPCPhaseAdvancement() {
	if g.RunState == nil {
		return
	}
	for i := range majorNPCDefs {
		tracker := majorNPCDefs[i].BuildPhaseTracker()
		if tracker.ShouldAdvance(g.RunState) {
			tracker.Advance(g.RunState)
			// Persist the new highest phase to MetaSave immediately.
			npcID := majorNPCDefs[i].ID
			if g.Meta != nil {
				if g.Meta.NPCMeta[npcID] == nil {
					g.Meta.NPCMeta[npcID] = &NPCMetaState{}
				}
				newPhase := g.RunState.QuestFlags[npcID+"_phase"]
				if newPhase > g.Meta.NPCMeta[npcID].HighestPhase {
					g.Meta.NPCMeta[npcID].HighestPhase = newPhase
					SaveMeta(g.Meta)
				}
			}
		}
	}
}

// spawnMajorNPCs places major NPCs on the current floor based on their
// cross-run phase. Each major NPC spawns at most once per run.
func (g *Game) spawnMajorNPCs(ctx FloorContext) {
	if g.RunState == nil {
		return
	}
	avoid := map[[2]int]bool{
		{g.player.TileX, g.player.TileY}: true,
	}
	if g.ExitEntity != nil {
		avoid[[2]int{g.ExitEntity.TileX, g.ExitEntity.TileY}] = true
	}

	for _, def := range majorNPCDefs {
		phase := g.RunState.QuestFlags[def.ID+"_phase"]

		var rule *MajorNPCPhaseRule
		for i := range def.PhaseRules {
			if def.PhaseRules[i].Phase == phase {
				rule = &def.PhaseRules[i]
				break
			}
		}
		if rule == nil {
			continue // no NPC spawn rule for this phase (boss phase, etc.)
		}
		if ctx.FloorNumber < rule.MinFloor {
			continue
		}
		if rule.MaxFloor > 0 && ctx.FloorNumber > rule.MaxFloor {
			continue
		}

		x, y := g.findNPCPlacement(def.Placement, avoid)
		if x < 0 {
			continue
		}
		avoid[[2]int{x, y}] = true

		// NG+: if the NPC has been defeated before, use TorturedSoul sprite
		// for phases where they are still restrained (not yet Sentinel).
		spriteID := rule.SpriteID
		portraitID := rule.PortraitID
		if spriteID == "GreyKnight" && g.Meta != nil {
			if state := g.Meta.NPCMeta[def.ID]; state != nil && state.DefeatCount > 0 {
				spriteID = "TorturedSoul"
				portraitID = "TorturedSoul"
			}
		}

		tmpl := NPCTemplate{
			ID:         def.ID,
			Name:       def.Name,
			Title:      def.Title,
			IsMajor:    true,
			SpriteID:   spriteID,
			PortraitID: portraitID,
			Placement:  def.Placement,
		}
		npc := g.createNPCFromTemplate(tmpl, x, y)
		g.NPCs = append(g.NPCs, npc)
	}
}

// spawnFloorNPCs places NPCs on a dungeon floor using tag-based placement.
func (g *Game) spawnFloorNPCs(ctx FloorContext) {
	pool := filterNPCsByBiome(minorNPCPool, ctx.Biome)
	if len(pool) == 0 {
		return
	}

	// Filter by floor range and roll spawn chance.
	var eligible []NPCTemplate
	for _, t := range pool {
		if t.SpawnMinFloor > 0 && ctx.FloorNumber < t.SpawnMinFloor {
			continue
		}
		if t.SpawnMaxFloor > 0 && ctx.FloorNumber > t.SpawnMaxFloor {
			continue
		}
		if t.SpawnChance > 0 && rand.Float64() > t.SpawnChance {
			continue
		}
		eligible = append(eligible, t)
	}
	if len(eligible) == 0 {
		return
	}

	// Sort by placement priority (quest first, hidden last).
	sort.Slice(eligible, func(i, j int) bool {
		return placementPriority(eligible[i].effectivePlacement()) <
			placementPriority(eligible[j].effectivePlacement())
	})

	// Cap at 2 NPCs per floor.
	maxNPCs := 2
	if len(eligible) > maxNPCs {
		eligible = eligible[:maxNPCs]
	}

	avoid := map[[2]int]bool{
		{g.player.TileX, g.player.TileY}: true,
	}
	if g.ExitEntity != nil {
		avoid[[2]int{g.ExitEntity.TileX, g.ExitEntity.TileY}] = true
	}

	for _, tmpl := range eligible {
		x, y := g.findNPCPlacement(tmpl.effectivePlacement(), avoid)
		if x < 0 {
			continue
		}
		avoid[[2]int{x, y}] = true
		npc := g.createNPCFromTemplate(tmpl, x, y)
		g.NPCs = append(g.NPCs, npc)
	}
}

// findNPCPlacement finds a tile for the given spawn strategy.
func (g *Game) findNPCPlacement(strategy SpawnStrategy, avoid map[[2]int]bool) (int, int) {
	lvl := g.currentLevel
	switch strategy {
	case SpawnQuest:
		// Prefer sanctuary rooms, fall back to largest common room.
		if rooms := levels.RoomsByTag(lvl.Rooms, levels.TagSanctuary); len(rooms) > 0 {
			return findWalkableInRoom(lvl, rooms[0], avoid)
		}
		if rooms := levels.RoomsByTag(lvl.Rooms, levels.TagCommon); len(rooms) > 0 {
			return findWalkableInRoom(lvl, rooms[0], avoid)
		}

	case SpawnAmbient:
		// Common or crossroads rooms.
		candidates := levels.RoomsByTag(lvl.Rooms, levels.TagCommon)
		candidates = append(candidates, levels.RoomsByTag(lvl.Rooms, levels.TagCrossroads)...)
		rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
		for _, r := range candidates {
			if r.HasTag(levels.TagCleared) || r.HasTag(levels.TagBossArena) {
				continue
			}
			x, y := findWalkableInRoom(lvl, r, avoid)
			if x >= 0 {
				return x, y
			}
		}

	case SpawnWandering:
		// Corridor tile not inside any room.
		return findCorridorTile(lvl, avoid)

	case SpawnHidden:
		// Dead-end rooms or dead-end corridor tiles.
		return findDeadEndTile(lvl, avoid)

	case SpawnEntrance:
		// Near spawn room.
		if rooms := levels.RoomsByTag(lvl.Rooms, levels.TagSpawn); len(rooms) > 0 {
			return findWalkableInRoom(lvl, rooms[0], avoid)
		}

	case SpawnExit:
		// Near exit room.
		if rooms := levels.RoomsByTag(lvl.Rooms, levels.TagExit); len(rooms) > 0 {
			return findWalkableInRoom(lvl, rooms[0], avoid)
		}

	case SpawnBossAdjacent:
		// Room nearest to boss arena.
		arenas := levels.RoomsByTag(lvl.Rooms, levels.TagBossArena)
		if len(arenas) == 0 {
			return -1, -1
		}
		nearest := nearestRoom(lvl.Rooms, arenas[0])
		if nearest != nil {
			return findWalkableInRoom(lvl, nearest, avoid)
		}
	}
	return -1, -1
}

// findWalkableInRoom finds a walkable tile in the room that isn't in the avoid set.
func findWalkableInRoom(lvl *levels.Level, r *levels.Room, avoid map[[2]int]bool) (int, int) {
	// Try center first.
	if lvl.IsWalkable(r.CenterX, r.CenterY) && !avoid[[2]int{r.CenterX, r.CenterY}] {
		return r.CenterX, r.CenterY
	}
	// BFS outward from center within the room.
	type pt struct{ x, y int }
	visited := map[pt]bool{{r.CenterX, r.CenterY}: true}
	queue := []pt{{r.CenterX, r.CenterY}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := cur.x+d[0], cur.y+d[1]
			p := pt{nx, ny}
			if visited[p] || !r.Contains(nx, ny) {
				continue
			}
			visited[p] = true
			if lvl.IsWalkable(nx, ny) && !avoid[[2]int{nx, ny}] {
				return nx, ny
			}
			queue = append(queue, p)
		}
	}
	return -1, -1
}

// nearestRoom returns the room closest to target (by center distance), excluding
// the target itself and rooms tagged boss_arena.
func nearestRoom(rooms []levels.Room, target *levels.Room) *levels.Room {
	var best *levels.Room
	bestDist := math.MaxFloat64
	for i := range rooms {
		r := &rooms[i]
		if r.Index == target.Index || r.HasTag(levels.TagBossArena) {
			continue
		}
		dx := float64(r.CenterX - target.CenterX)
		dy := float64(r.CenterY - target.CenterY)
		d := dx*dx + dy*dy
		if d < bestDist {
			bestDist = d
			best = r
		}
	}
	return best
}

// triggerPostFightDialogue opens a post-fight dialogue tree for an NPC boss.
// onDone is called once the dialogue closes (used to finalise the defeat).
func (g *Game) triggerPostFightDialogue(treeID string, onDone func()) {
	tree := dialogue.Registry[treeID]
	if tree == nil {
		onDone()
		return
	}
	if g.DialoguePanel == nil {
		g.initDialoguePanel()
	}
	// Portrait: Sentinel if betrayed, GreyKnight otherwise. The JSON nodes can
	// override per-node portrait as usual.
	portraitID := "GreyKnight"
	if g.RunState != nil && g.CurrentBoss != nil {
		if g.RunState.QuestFlags[g.CurrentBoss.NPCID+"_betrayed"] > 0 {
			portraitID = "Sentinel"
		}
	}
	portrait := g.resolvePortrait(portraitID)
	g.DialoguePanel.Open(tree, portrait)
	g.DialoguePanel.OnClose = onDone
}

// triggerBossEncounter is called when the player steps into the boss room.
// If the boss has an unshown pre-fight dialogue, it opens the panel and defers
// activation until the dialogue closes. Otherwise the boss activates immediately.
func (g *Game) triggerBossEncounter() {
	b := g.CurrentBoss
	if b == nil {
		return
	}
	if b.PreFightDialogueID != "" && !b.PreFightShown {
		b.PreFightShown = true
		tree := dialogue.Registry[b.PreFightDialogueID]
		if tree != nil {
			if g.DialoguePanel == nil {
				g.initDialoguePanel()
			}
			// Opening portrait: Sentinel if betrayed, GreyKnight otherwise.
			portraitID := "GreyKnight"
			if g.RunState != nil && g.RunState.QuestFlags[b.NPCID+"_betrayed"] > 0 {
				portraitID = "Sentinel"
			}
			portrait := g.resolvePortrait(portraitID)
			g.DialoguePanel.Open(tree, portrait)
			g.DialoguePanel.OnClose = func() {
				g.sealBossRoom()
				g.startBossIntroPan()
			}
			return
		}
	}
	// No pre-fight dialogue, or tree not found — pan then activate immediately.
	g.sealBossRoom()
	g.startBossIntroPan()
}

// openChest marks the chest as opened and spawns its loot as item drops.
func (g *Game) openChest(c *entities.Chest) {
	if c == nil || c.Opened {
		return
	}
	// Locked chests require an Iron Key.
	if c.Locked {
		if g.player == nil || !g.player.HasItemAnywhere("iron_key") {
			return
		}
		g.player.RemoveItemByID("iron_key")
	}
	c.Opened = true

	if g.FloorCtx == nil {
		return
	}
	table := items.BuildDefaultLootTable(string(g.FloorCtx.Biome))
	if g.FloorCtx.BiomeConfig != nil && g.FloorCtx.BiomeConfig.LootTable != nil {
		table.Entries = append(table.Entries, g.FloorCtx.BiomeConfig.LootTable.Entries...)
	}
	lootVariant := c.Variant
	if c.Locked {
		// Locked chests use premium loot regardless of visual tier.
		lootVariant = "locked"
	}
	luck := 0
	if g.player != nil {
		luck = g.player.EffectiveStats().Luck
	}
	results := items.RollChestLoot(table, lootVariant, g.FloorCtx.FloorNumber, luck)
	for _, r := range results {
		tmpl, ok := items.Registry[r.ItemID]
		if !ok {
			continue
		}
		it := &items.Item{ItemTemplate: tmpl, Count: r.Count}
		g.spawnItemDrop(it, c.TileX, c.TileY)
	}
}

// spawnFloorChests places chests in treasure rooms on the current floor.
// One chest per treasure room; variant scales with floor depth.
func (g *Game) spawnFloorChests(ctx FloorContext) {
	rooms := levels.RoomsByTag(g.currentLevel.Rooms, levels.TagTreasure)
	if len(rooms) == 0 {
		return
	}
	avoid := map[[2]int]bool{
		{g.player.TileX, g.player.TileY}: true,
	}
	if g.ExitEntity != nil {
		avoid[[2]int{g.ExitEntity.TileX, g.ExitEntity.TileY}] = true
	}
	if g.Vault != nil {
		avoid[[2]int{g.Vault.Link.AX, g.Vault.Link.AY}] = true
	}
	for _, room := range rooms {
		x, y := findWalkableInRoom(g.currentLevel, room, avoid)
		if x < 0 {
			continue
		}
		avoid[[2]int{x, y}] = true
		variant := chestVariantForFloor(ctx.FloorNumber, ctx.TotalFloors)
		locked := false
		switch variant {
		case entities.ChestIron:
			locked = rand.Float64() < entities.ChestLockedChanceIron
		case entities.ChestGold:
			locked = rand.Float64() < entities.ChestLockedChanceGold
		}
		chest := &entities.Chest{
			TileX:   x,
			TileY:   y,
			Variant: variant,
			Locked:  locked,
			Sprite:  g.spriteSheet.GrandChest,
		}
		g.Chests = append(g.Chests, chest)
	}
}

// chestVariantForFloor returns a chest tier appropriate for the given floor.
// Locked state is determined separately in spawnFloorChests.
func chestVariantForFloor(floor, _ int) string {
	switch {
	case floor >= entities.ChestGoldMinFloor:
		return entities.ChestGold
	case floor >= entities.ChestIronMinFloor:
		return entities.ChestIron
	default:
		return entities.ChestWooden
	}
}

// spawnHubNPCs places major NPCs in the hub that the player has previously met.
func (g *Game) spawnHubNPCs() {
	if g.Meta == nil {
		return
	}

	// Major NPCs occupy reserved hub positions near the portal area.
	// Each MajorNPCDef gets its own fixed slot — never shares with minor NPCs.
	majorHubSlots := map[string][2]int{
		"varn": {12, 10},
	}
	for _, def := range majorNPCDefs {
		meta := g.Meta.NPCMeta[def.ID]
		if meta == nil || !meta.Met {
			continue
		}
		pos, ok := majorHubSlots[def.ID]
		if !ok {
			continue
		}
		x, y := g.hubSpot(def.ID, pos[0], pos[1])
		if !g.currentLevel.IsWalkable(x, y) {
			// Try adjacent tiles if exact slot is a wall.
			found := false
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if g.currentLevel.IsWalkable(nx, ny) {
					x, y = nx, ny
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Sprite: TorturedSoul post-defeat, otherwise use phase 0 sprite (GreyKnight).
		spriteID := "GreyKnight"
		portraitID := "GreyKnight"
		if meta.DefeatCount > 0 {
			spriteID = "TorturedSoul"
			portraitID = "TorturedSoul"
		}

		tmpl := NPCTemplate{
			ID:         def.ID,
			Name:       def.Name,
			Title:      def.Title,
			IsMajor:    true,
			DialogueID: def.ID + "_hub", // fixed hub tree, not phase-selected
			SpriteID:   spriteID,
			PortraitID: portraitID,
		}
		npc := g.createNPCFromTemplate(tmpl, x, y)
		g.NPCs = append(g.NPCs, npc)
	}

	// Minor NPCs occupy a separate set of hub slots.
	hubSlots := [][2]int{{8, 8}, {16, 8}, {8, 16}, {16, 16}}
	slotIdx := 0
	for npcID, meta := range g.Meta.NPCMeta {
		if !meta.Met || slotIdx >= len(hubSlots) {
			continue
		}
		var tmpl *NPCTemplate
		for i := range minorNPCPool {
			if minorNPCPool[i].ID == npcID {
				tmpl = &minorNPCPool[i]
				break
			}
		}
		if tmpl == nil {
			continue
		}
		pos := hubSlots[slotIdx]
		x, y := g.hubSpot(campMinorSpots[slotIdx], pos[0], pos[1])
		if !g.currentLevel.IsWalkable(x, y) {
			continue
		}
		npc := g.createNPCFromTemplate(*tmpl, x, y)
		g.NPCs = append(g.NPCs, npc)
		slotIdx++
	}
}
