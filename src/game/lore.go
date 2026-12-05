package game

import (
	"dungeoneer/gamedata"
	"encoding/json"
)

// LoreCategory classifies a lore entry for the library UI tabs.
type LoreCategory string

const (
	LoreCategoryCharacter LoreCategory = "character"
	LoreCategoryCosmology LoreCategory = "cosmology"
	LoreCategoryHistory   LoreCategory = "history"
	LoreCategoryFragment  LoreCategory = "fragment"
)

// LoreDef is a single lore entry.
type LoreDef struct {
	ID       string       `json:"id"`
	Title    string       `json:"title"`
	Category LoreCategory `json:"category"`
	Body     string       `json:"body"`
	// Biomes names the biomes this entry belongs to. An object on a floor of
	// one of them offers it first. Empty: the entry belongs anywhere.
	Biomes []string `json:"biomes,omitempty"`
}

// loreByID returns the registry entry with the given ID, or nil.
func loreByID(id string) *LoreDef {
	for i := range LoreRegistry {
		if LoreRegistry[i].ID == id {
			return &LoreRegistry[i]
		}
	}
	return nil
}

// pickLoreEntry chooses the entry a lore object on a floor of the given biome
// holds: an entry the player has not found that is tagged with the biome if
// there is one, otherwise any entry not found. Entries in taken are already
// held by another object on the floor. It returns "" when nothing is left to
// find. intn is rand.IntN, passed in so the choice can be tested.
func pickLoreEntry(meta *MetaSave, biome string, taken map[string]bool, intn func(int) int) string {
	if meta == nil {
		return ""
	}
	var ofBiome, any []string
	for _, def := range LoreRegistry {
		if taken[def.ID] || IsLoreUnlocked(meta, def.ID) {
			continue
		}
		any = append(any, def.ID)
		for _, b := range def.Biomes {
			if b == biome {
				ofBiome = append(ofBiome, def.ID)
				break
			}
		}
	}
	if len(ofBiome) > 0 {
		return ofBiome[intn(len(ofBiome))]
	}
	if len(any) > 0 {
		return any[intn(len(any))]
	}
	return ""
}

// LoreRegistry is the loaded set of all lore definitions.
var LoreRegistry []LoreDef

// LoadLoreRegistry reads lore entries from path and caches them in LoreRegistry.
func LoadLoreRegistry(path string) ([]LoreDef, error) {
	data, err := gamedata.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var defs []LoreDef
	if err := json.Unmarshal(data, &defs); err != nil {
		return nil, err
	}
	LoreRegistry = defs
	return defs, nil
}

// IsLoreUnlocked returns true if the given lore ID is in MetaSave.LoreUnlocked.
func IsLoreUnlocked(meta *MetaSave, id string) bool {
	for _, uid := range meta.LoreUnlocked {
		if uid == id {
			return true
		}
	}
	return false
}

// UnlockLore adds a lore ID to MetaSave.LoreUnlocked (idempotent). Returns true if newly added.
func UnlockLore(meta *MetaSave, id string) bool {
	if IsLoreUnlocked(meta, id) {
		return false
	}
	meta.LoreUnlocked = append(meta.LoreUnlocked, id)
	return true
}
