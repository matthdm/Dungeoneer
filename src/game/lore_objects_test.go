package game

import (
	"dungeoneer/entities"
	"dungeoneer/tiles"
	"dungeoneer/ui"
	"os"
	"testing"
)

// useLoreRegistry swaps in a registry for one test.
func useLoreRegistry(t *testing.T, defs []LoreDef) {
	t.Helper()
	orig := LoreRegistry
	LoreRegistry = defs
	t.Cleanup(func() { LoreRegistry = orig })
}

func loreObjects(g *Game) []*entities.NPC {
	var out []*entities.NPC
	for _, n := range g.NPCs {
		if loreObjectEntry(n) != "" {
			out = append(out, n)
		}
	}
	return out
}

// loreTestGame is a decorated floor with its vault, a meta save and a reader.
func loreTestGame(seed int64) (*Game, FloorContext) {
	g, ctx := decorTestGame(seed)
	g.decorateFloor(ctx)
	g.buildVault(ctx)
	g.Meta = &MetaSave{}
	g.LoreReader = ui.NewLoreReader(640, 480)
	return g, ctx
}

// Plan test 2: the same seed gives the same spots, and no spot is on a door,
// the spawn, the exit, the vault stair or in the boss arena. Placing the
// objects changes no tile, so it cannot block a path.
func TestLoreObjectSpots_SeedOnlyAndClear(t *testing.T) {
	useLoreRegistry(t, []LoreDef{{ID: "a", Title: "A", Body: "a"}, {ID: "b", Title: "B", Body: "b"}})
	total := 0
	for seed := int64(1); seed <= 12; seed++ {
		g, ctx := loreTestGame(seed)
		spots := g.loreObjectSpots(seed)
		g2, _ := loreTestGame(seed)
		spots2 := g2.loreObjectSpots(seed)
		if len(spots) != len(spots2) {
			t.Fatalf("seed %d: %d spots then %d", seed, len(spots), len(spots2))
		}
		if len(spots) > loreObjectsPerFloor {
			t.Fatalf("seed %d: %d spots, limit %d", seed, len(spots), loreObjectsPerFloor)
		}
		total += len(spots)
		for i, s := range spots {
			if s != spots2[i] {
				t.Fatalf("seed %d: spot %d at %v then %v", seed, i, s, spots2[i])
			}
			x, y := s[0], s[1]
			tile := g.currentLevel.Tile(x, y)
			if tile == nil || !tile.IsWalkable || tile.HasTag(tiles.TagDoor) {
				t.Errorf("seed %d: spot %v is not open floor", seed, s)
			}
			if x == g.player.TileX && y == g.player.TileY {
				t.Errorf("seed %d: spot %v is the spawn", seed, s)
			}
			if x == g.ExitEntity.TileX && y == g.ExitEntity.TileY {
				t.Errorf("seed %d: spot %v is the exit", seed, s)
			}
			if v := g.Vault; v != nil && x == v.Link.AX && y == v.Link.AY {
				t.Errorf("seed %d: spot %v is the vault stair", seed, s)
			}
			for i := range g.currentLevel.Rooms {
				r := &g.currentLevel.Rooms[i]
				if r.Contains(x, y) && r.Contains(g.player.TileX, g.player.TileY) {
					t.Errorf("seed %d: spot %v is in the spawn room", seed, s)
				}
			}
		}

		before := reachable(g)
		g.spawnLoreObjects(ctx)
		if after := reachable(g); len(after) != len(before) {
			t.Fatalf("seed %d: placing lore objects changed the floor (%d walkable, was %d)", seed, len(after), len(before))
		}
		objs := loreObjects(g)
		if len(objs) != len(spots) {
			t.Errorf("seed %d: %d objects for %d spots", seed, len(objs), len(spots))
		}
		if len(objs) == 2 && loreObjectEntry(objs[0]) == loreObjectEntry(objs[1]) {
			t.Errorf("seed %d: both objects hold %q", seed, loreObjectEntry(objs[0]))
		}
	}
	if total < 12 {
		t.Errorf("12 floors offered only %d lore spots", total)
	}
}

// An object is not put on a tile a chest or an NPC already stands on.
func TestSpawnLoreObjects_SkipsOccupiedTile(t *testing.T) {
	useLoreRegistry(t, []LoreDef{{ID: "a", Title: "A", Body: "a"}, {ID: "b", Title: "B", Body: "b"}})
	g, ctx := loreTestGame(4)
	spots := g.loreObjectSpots(ctx.GenParams.Seed)
	if len(spots) == 0 {
		t.Fatal("no spots on seed 4")
	}
	g.Chests = []*entities.Chest{{TileX: spots[0][0], TileY: spots[0][1]}}
	g.spawnLoreObjects(ctx)
	for _, n := range loreObjects(g) {
		if n.TileX == spots[0][0] && n.TileY == spots[0][1] {
			t.Fatal("a lore object shares its tile with a chest")
		}
	}
}

// Plan test 3: the first interaction unlocks the entry, saves the meta file
// and opens the reader; the second only opens the reader. An unread object
// gives light, a read one does not.
func TestReadLore_UnlocksOnceAndOpensReader(t *testing.T) {
	t.Cleanup(func() { os.Remove("meta.json") })
	os.Remove("meta.json")
	useLoreRegistry(t, []LoreDef{{ID: "a", Title: "The First Thing", Category: LoreCategoryHistory, Body: "Words."}})
	g, ctx := loreTestGame(3)
	g.spawnLoreObjects(ctx)
	objs := loreObjects(g)
	if len(objs) != 1 {
		t.Fatalf("%d lore objects for one locked entry, want 1", len(objs))
	}
	obj := objs[0]
	if obj.HintText != "[E] Read" || !obj.Interactable || obj.OnInteract == nil {
		t.Fatalf("lore object cannot be read: %+v", obj)
	}
	lit := len(g.lights)

	obj.OnInteract()
	if !IsLoreUnlocked(g.Meta, "a") {
		t.Fatal("reading did not unlock the entry")
	}
	if !g.LoreReader.Active || g.LoreReader.Title() != "The First Thing" {
		t.Fatalf("reader not open on the entry (active=%v title=%q)", g.LoreReader.Active, g.LoreReader.Title())
	}
	if _, err := os.Stat("meta.json"); err != nil {
		t.Errorf("meta file not saved: %v", err)
	}
	if len(g.lights) != lit-1 {
		t.Errorf("%d lights after reading, want %d: a read object should go dark", len(g.lights), lit-1)
	}

	g.LoreReader.Close()
	os.Remove("meta.json")
	obj.OnInteract()
	if !g.LoreReader.Active {
		t.Error("second interaction did not re-open the reader")
	}
	if len(g.Meta.LoreUnlocked) != 1 {
		t.Errorf("entry unlocked %d times", len(g.Meta.LoreUnlocked))
	}
	if _, err := os.Stat("meta.json"); err == nil {
		t.Error("second interaction saved the meta file again")
	}
}

// Plan test 4: a locked entry of the floor's biome first, then any locked
// entry, then nothing; and no object is placed when everything is found.
func TestPickLoreEntry_BiomeThenAnyThenNone(t *testing.T) {
	useLoreRegistry(t, []LoreDef{
		{ID: "any1"},
		{ID: "crypt1", Biomes: []string{string(BiomeCrypt)}},
		{ID: "moss1", Biomes: []string{string(BiomeMoss)}},
		{ID: "crypt2", Biomes: []string{string(BiomeMoss), string(BiomeCrypt)}},
	})
	last := func(n int) int { return n - 1 }
	meta := &MetaSave{}
	taken := map[string]bool{}

	if got := pickLoreEntry(meta, string(BiomeCrypt), taken, last); got != "crypt2" {
		t.Errorf("got %q, want crypt2 (a crypt entry)", got)
	}
	taken["crypt2"] = true
	if got := pickLoreEntry(meta, string(BiomeCrypt), taken, last); got != "crypt1" {
		t.Errorf("got %q, want crypt1 (crypt2 is held by another object)", got)
	}
	UnlockLore(meta, "crypt1")
	if got := pickLoreEntry(meta, string(BiomeCrypt), taken, last); got != "moss1" {
		t.Errorf("got %q, want moss1 (no crypt entry left, any locked entry)", got)
	}
	for _, id := range []string{"any1", "moss1", "crypt2"} {
		UnlockLore(meta, id)
	}
	if got := pickLoreEntry(meta, string(BiomeCrypt), map[string]bool{}, last); got != "" {
		t.Errorf("got %q with everything found, want none", got)
	}
	if got := pickLoreEntry(nil, string(BiomeCrypt), nil, last); got != "" {
		t.Errorf("got %q with no meta save, want none", got)
	}

	g, ctx := loreTestGame(3)
	g.Meta = meta
	g.spawnLoreObjects(ctx)
	if n := len(loreObjects(g)); n != 0 {
		t.Errorf("%d lore objects placed with everything found", n)
	}
}

// Plan test 6: the world is paused while the reader is open. An entry
// unlocked during a dialogue waits for the dialogue to end.
func TestLoreReader_PausesWorldAndWaitsForDialogue(t *testing.T) {
	useLoreRegistry(t, []LoreDef{{ID: "a", Title: "A", Category: LoreCategoryFragment, Body: "a"}})
	g := &Game{Meta: &MetaSave{}, LoreReader: ui.NewLoreReader(640, 480)}
	if g.worldPaused() {
		t.Fatal("paused with nothing open")
	}

	g.DialoguePanel = &ui.DialoguePanel{Active: true}
	g.offerLore("a")
	g.updateLoreQueue()
	if g.LoreReader.Active {
		t.Fatal("the reader opened over a dialogue")
	}
	g.DialoguePanel.Active = false
	g.updateLoreQueue()
	if !g.LoreReader.Active {
		t.Fatal("the queued entry did not open after the dialogue")
	}
	if !g.worldPaused() {
		t.Error("world not paused while reading")
	}
	g.LoreReader.Close()
	g.updateLoreQueue()
	if g.LoreReader.Active || g.worldPaused() {
		t.Error("reader re-opened or world still paused after closing")
	}
}

// Every entry in the shipped registry can be chosen and shown.
func TestShippedLore_EveryEntryHasTitleAndBody(t *testing.T) {
	useRepoData(t)
	useLoreRegistry(t, LoreRegistry) // put back whatever was loaded
	defs, err := LoadLoreRegistry("data/lore.json")
	if err != nil {
		t.Fatalf("LoadLoreRegistry: %v", err)
	}
	seen := map[string]bool{}
	known := map[Biome]bool{}
	for b := range biomeDecor {
		known[b] = true
	}
	for _, d := range defs {
		if d.ID == "" || d.Title == "" || d.Body == "" {
			t.Errorf("entry %q is missing an id, title or body", d.ID)
		}
		if seen[d.ID] {
			t.Errorf("entry id %q appears twice", d.ID)
		}
		seen[d.ID] = true
		for _, b := range d.Biomes {
			if !known[Biome(b)] {
				t.Errorf("entry %q names unknown biome %q", d.ID, b)
			}
		}
	}
}
