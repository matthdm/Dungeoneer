package game

import (
	"dungeoneer/storage"
	"encoding/json"
	"os"
)

// NPCMetaState tracks persistent cross-run state for a single NPC.
type NPCMetaState struct {
	Met          bool `json:"met"`
	DefeatCount  int  `json:"defeat_count"`
	HighestPhase int  `json:"highest_phase"`
	TotalTrust   int  `json:"total_trust"`
	Betrayed     bool `json:"betrayed,omitempty"`
}

// MetaSave holds persistent cross-run progression data.
type MetaSave struct {
	// v0 fields
	Remnants   int                      `json:"remnants"`
	RunCount   int                      `json:"run_count"`
	BestFloor  int                      `json:"best_floor"`
	TotalKills int                      `json:"total_kills"`
	NPCMeta    map[string]*NPCMetaState `json:"npc_meta,omitempty"`

	// v1 fields — all zero-safe on old saves
	Version       int             `json:"version"`
	CompletedRuns int             `json:"completed_runs"`
	TotalDeaths   int             `json:"total_deaths"`
	TotalRemnants int             `json:"total_remnants"`
	LoreUnlocked  []string        `json:"lore_unlocked,omitempty"`
	HubState      map[string]bool `json:"hub_state,omitempty"`
	Upgrades       map[string]int  `json:"upgrades,omitempty"`
	ShopPurchases  []string        `json:"shop_purchases,omitempty"` // items purchased in hub shop this run; reset on run start
	EchoFiles      []string        `json:"echo_files,omitempty"`

	// v2 fields — Phase 7B Living Dungeon AI
	RecentBehavior []BehaviorRecord `json:"recent_behavior,omitempty"`
	CurrentProfile PlayerProfile    `json:"current_profile,omitempty"`
	CurrentMood    int              `json:"current_mood,omitempty"` // DungeonMood as int

	// v3 fields — Artifact library (combat redesign)
	ArtifactCollection []string  `json:"artifact_collection,omitempty"` // all artifact IDs owned across runs
	ArtifactLoadout    [6]string `json:"artifact_loadout,omitempty"`    // equipped loadout: 6 picks, no reserved elite slot
}

const metaSavePath = "meta.json"

// migrateMetaSave initialises nil maps and advances the version to 1.
// Safe to call on both new and old saves.
func migrateMetaSave(m *MetaSave) {
	if m.NPCMeta == nil {
		m.NPCMeta = make(map[string]*NPCMetaState)
	}
	if m.HubState == nil {
		m.HubState = make(map[string]bool)
	}
	if m.Upgrades == nil {
		m.Upgrades = make(map[string]int)
	}
	if m.Version < 1 {
		m.Version = 1
	}
	for _, id := range StarterArtifacts {
		m.UnlockArtifact(id)
	}
	m.fillEmptyLoadout()
	m.EchoFiles = dedupeStrings(m.EchoFiles)
}

// StarterArtifacts are the artifacts every save owns from the first run: the
// mage's basic attack, channel and blink, and one real spell. Without them a
// new player's collection is empty, the loadout screen has nothing to offer,
// and the run starts with no abilities at all.
var StarterArtifacts = []string{
	"item_2_44", // Grey Wizard Hat → arcane_bolt (basic attack)
	"item_0_2",  // Arcane Emblem → arcane_spray
	"item_0_9",  // Sapphire Amulet → blink
	"item_2_24", // Fireball Emblem → fireball
}

// HasArtifact reports whether the artifact is in the collection.
func (m *MetaSave) HasArtifact(id string) bool {
	for _, owned := range m.ArtifactCollection {
		if owned == id {
			return true
		}
	}
	return false
}

// UnlockArtifact adds an artifact to the permanent collection. It reports
// whether the artifact was new.
func (m *MetaSave) UnlockArtifact(id string) bool {
	if id == "" || m.HasArtifact(id) {
		return false
	}
	m.ArtifactCollection = append(m.ArtifactCollection, id)
	return true
}

// fillEmptyLoadout gives a save that has never chosen a loadout the starter
// artifacts, so pressing Begin Run without touching the screen still starts a
// playable build. A loadout the player has edited is left alone.
func (m *MetaSave) fillEmptyLoadout() {
	for _, id := range m.ArtifactLoadout {
		if id != "" {
			return
		}
	}
	for i, id := range StarterArtifacts {
		if i < len(m.ArtifactLoadout) {
			m.ArtifactLoadout[i] = id
		}
	}
}

// dedupeStrings removes repeated entries, keeping the first of each.
func dedupeStrings(in []string) []string {
	if len(in) < 2 {
		return in
	}
	seen := make(map[string]bool, len(in))
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// LoadMeta reads the meta save file, returning defaults if it doesn't exist.
func LoadMeta() *MetaSave {
	data, err := storage.ReadFile(metaSavePath)
	if err != nil {
		m := &MetaSave{}
		migrateMetaSave(m)
		return m
	}
	var m MetaSave
	if err := json.Unmarshal(data, &m); err != nil {
		m2 := &MetaSave{}
		migrateMetaSave(m2)
		return m2
	}
	migrateMetaSave(&m)
	return &m
}

// LoadMetaSaveWithError reads the meta save file. Returns nil, os.ErrNotExist if the
// file is absent. Returns nil, err if the file is present but unreadable or corrupt.
func LoadMetaSaveWithError() (*MetaSave, error) {
	data, err := storage.ReadFile(metaSavePath)
	if os.IsNotExist(err) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	var m MetaSave
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	migrateMetaSave(&m)
	return &m, nil
}

// SaveMeta writes the meta save to disk.
func SaveMeta(m *MetaSave) {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return
	}
	_ = storage.WriteFile(metaSavePath, data)
}
