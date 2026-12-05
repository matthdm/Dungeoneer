package game

import (
	"dungeoneer/audio"
	"dungeoneer/combat"
	"dungeoneer/entities"
	"dungeoneer/items"
	"dungeoneer/progression"
	"fmt"
	"math/rand/v2"
)

// echoRemnantRand is a package-level source for echo remnant drops.
var echoRemnantRand = rand.New(rand.NewPCG(0, 0))

// rollGoldDrop returns the gold amount for killing a monster of the given role on a given floor.
func rollGoldDrop(role string, floor int) int {
	base := 3 + floor*2
	switch role {
	case "swarm":
		return base / 2
	case "elite":
		return base * 3
	case "boss":
		return base * 8
	default:
		return base
	}
}

// awardGold adds gold to the player and tracks it in the run state.
// Equipped "gold_find" item effects multiply the base drop amount.
func (g *Game) awardGold(m *entities.Monster) {
	if g.player == nil || g.FloorCtx == nil {
		return
	}
	amount := rollGoldDrop(m.Role, g.FloorCtx.FloorNumber)
	// Apply gold_find passive bonus from equipped items.
	goldBonus := items.EvalPassiveGoldFind(g.player.Equipment)
	amount = int(float64(amount) * (1.0 + goldBonus))
	if amount < 1 {
		amount = 1
	}
	g.player.Gold += amount
	if g.RunState != nil {
		g.RunState.GoldEarned += amount
	}
}

// levelUpHealPct is the share of max HP restored on gaining a level.
const levelUpHealPct = combat.LevelUpHealPct

func (g *Game) awardEXP(m *entities.Monster) {
	if g.player == nil || m == nil {
		return
	}
	exp := progression.CalculateEXPReward(m.Level, g.player.Level)
	before := g.player.Level
	g.player.AddEXP(exp)
	if g.player.Level > before {
		// A level is a reward the player should feel: restore some health,
		// refill mana, and point at the stat points, which were easy to never
		// notice.
		g.player.Heal(g.player.MaxHP * levelUpHealPct / 100)
		g.player.Mana = g.player.MaxMana
		g.pendingToasts = append(g.pendingToasts,
			fmt.Sprintf("Level %d! %d stat points to spend (H)", g.player.Level, g.player.UnspentPoints))
	}
}

// handleMonsterDeath handles all consequences of a monster dying:
// EXP, gold, kill count, on_kill item effects, and loot drop.
func (g *Game) handleMonsterDeath(m *entities.Monster) {
	// Echo entities skip normal XP/gold/loot. WickedEcho drops Remnants instead.
	if m.IsEcho {
		if m.Name == "Wicked Echo" && g.Meta != nil {
			drop := 5 + echoRemnantRand.IntN(11) // 5–15 Remnants
			g.Meta.Remnants += drop
			g.Meta.TotalRemnants += drop
			SaveMeta(g.Meta)
			if g.Audio != nil {
				g.Audio.PlaySFX(audio.SFXEnemyDeath)
			}
		}
		return
	}

	g.awardEXP(m)
	g.awardGold(m)
	if g.RunState != nil && g.RunState.Active {
		g.RunState.KillCount++
	}
	if g.BehaviorTracker != nil {
		isRanged := m.Role == "ranged" || m.Role == "caster"
		g.BehaviorTracker.RecordKill(isRanged)
	}
	if g.Audio != nil {
		g.Audio.PlaySFX(audio.SFXEnemyDeath)
	}

	// Lifesteal: on_kill effects restore a percentage of MaxHP.
	if g.player != nil && !g.player.IsDead {
		if lifestealPct := items.EvalOnKillLifesteal(g.player.Equipment); lifestealPct > 0 {
			healAmt := int(float64(g.player.MaxHP) * lifestealPct)
			if healAmt > 0 {
				g.player.Heal(healAmt)
				g.HealNumbers = append(g.HealNumbers, entities.DamageNumber{
					X:        m.BodyX(),
					Y:        m.BodyY(),
					Value:    healAmt,
					MaxTicks: 40,
				})
			}
		}
	}

	g.rollAndDropLoot(m)

	// Check if the killed monster is the boss.
	if g.CurrentBoss != nil && g.CurrentBoss.Monster == m {
		g.onBossDefeated()
	}
}

// activeQuestItems returns item IDs that are needed for an in-progress NPC
// quest this floor but not yet in the player's possession. These are injected
// into the loot pool at high weight so the player finds them through normal
// play rather than having them handed over.
func (g *Game) activeQuestItems() []string {
	if g.RunState == nil {
		return nil
	}
	var needed []string
	// Varn phase 1 needs the Grips; phase 2 needs the Chaos Emblem.
	// Only inject if the item isn't already in the player's inventory.
	questItems := map[int]string{
		1: "item_1_12", // Grips of the Buried Flame
		2: "item_0_3",  // Chaos Emblem
	}
	phase := g.RunState.QuestFlags["varn_phase"]
	if itemID, ok := questItems[phase]; ok {
		if g.player != nil && !g.player.HasItemAnywhere(itemID) {
			needed = append(needed, itemID)
		}
	}
	return needed
}

// rollAndDropLoot checks if the monster drops loot and spawns an item drop.
func (g *Game) rollAndDropLoot(m *entities.Monster) {
	if g.FloorCtx == nil || g.FloorCtx.BiomeConfig == nil {
		return
	}

	// Build the effective loot table: default registry items merged with any
	// biome-specific ability item boosts.
	table := items.BuildDefaultLootTable(string(g.FloorCtx.Biome))
	if g.FloorCtx.BiomeConfig.LootTable != nil {
		table.Entries = append(table.Entries, g.FloorCtx.BiomeConfig.LootTable.Entries...)
	}

	// Inject active quest items at high weight so they surface through normal
	// combat. Elites guarantee a quest item on their first kill; regular enemies
	// get a high-chance roll weighted heavily against the rest of the table.
	questItems := g.activeQuestItems()
	for _, id := range questItems {
		table.Entries = append(table.Entries, items.LootEntry{
			ItemID: id,
			Weight: 20.0, // dominates the pool — roughly 80-90% of rolls
			Rarity: items.RarityUncommon,
		})
	}

	// On floor 1, the first elite or boss guarantees an ability item drop so
	// the player always leaves floor 1 with at least one new ability.
	if g.FloorCtx.FloorNumber == 1 && !g.FloorCtx.AbilityDropped &&
		(m.Role == "elite" || m.Role == "boss") {
		luck := 0
		if g.player != nil {
			luck = g.player.EffectiveStats().Luck
		}
		if result := items.RollAbilityItem(table, 1, luck); result != nil {
			if tmpl, ok := items.Registry[result.ItemID]; ok {
				g.spawnDrop(m, tmpl, result.Count)
			}
		}
		g.FloorCtx.AbilityDropped = true
	}

	// Elites guarantee the quest item if it's still needed.
	if len(questItems) > 0 && (m.Role == "elite" || m.Role == "boss") {
		if tmpl, ok := items.Registry[questItems[0]]; ok {
			g.spawnDrop(m, tmpl, 1)
			return
		}
	}

	if !items.ShouldDrop(m.Role, g.FloorCtx.FloorNumber) {
		return
	}
	luck := 0
	if g.player != nil {
		luck = g.player.EffectiveStats().Luck
	}
	result := items.RollLoot(table, g.FloorCtx.FloorNumber, luck)
	if result == nil {
		return
	}
	tmpl, ok := items.Registry[result.ItemID]
	if !ok {
		return
	}
	g.spawnDrop(m, tmpl, result.Count)
}

// spawnDrop places an item drop at the monster's tile.
func (g *Game) spawnDrop(m *entities.Monster, tmpl *items.ItemTemplate, count int) {
	it := &items.Item{ItemTemplate: tmpl, Count: count}
	g.ItemDrops = append(g.ItemDrops, &entities.ItemDrop{
		TileX:    m.TileX,
		TileY:    m.TileY,
		Item:     *it,
		BornTick: g.gameTick,
	})
}
