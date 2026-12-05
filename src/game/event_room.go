package game

import (
	"image"
	"dungeoneer/ui/skin"
	"dungeoneer/gamedata"
	"dungeoneer/items"
	"dungeoneer/levels"
	"encoding/json"
	"image/color"
	"math/rand/v2"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

// EventEffect describes a single mechanical consequence of an event choice.
type EventEffect struct {
	Type  string `json:"type"`  // "lose_hp", "gain_remnants", "give_item", "set_flag", "curse_item"
	Value int    `json:"value"` // HP amount, remnant amount, etc.
	ID    string `json:"id"`    // item ID for give_item; flag key for set_flag
}

// EventChoice is one option the player may select in an event panel.
type EventChoice struct {
	Label   string        `json:"label"`
	Preview string        `json:"preview"`
	Effects []EventEffect `json:"effects"`
}

// EventDef is the data definition for a single event loaded from events.json.
type EventDef struct {
	ID      string        `json:"id"`
	Title   string        `json:"title"`
	Trigger string        `json:"trigger"` // "entry" only in v1
	Text    string        `json:"text"`
	Choices []EventChoice `json:"choices"`
}

// ---------------------------------------------------------------------------
// Registry
// ---------------------------------------------------------------------------

// EventDefs holds all loaded event definitions.
var EventDefs []EventDef

// LoadEventDefs reads and parses events.json into EventDefs.
func LoadEventDefs(path string) error {
	data, err := gamedata.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &EventDefs)
}

// ---------------------------------------------------------------------------
// Panel state (package-level; acceptable for single-instance game)
// ---------------------------------------------------------------------------

var eventPanelOpen bool
var eventPanelSelectedIdx int

// ---------------------------------------------------------------------------
// assignEventRoom — called by hub.go after floor generation
// ---------------------------------------------------------------------------

// assignEventRoom picks an unseen event, arms it on the event-tagged room, and
// marks it seen immediately so it will not repeat even if the player skips it.
// g.ActiveEvent is set here but the panel only opens when the player enters the
// room (checkEventRoomEntry sets eventPanelOpen).
func (g *Game) assignEventRoom() {
	g.EventRoom = nil
	g.ActiveEvent = nil
	eventPanelOpen = false

	if len(EventDefs) == 0 || g.RunState == nil || g.currentLevel == nil {
		return
	}

	// Pick the first unseen event.
	var chosen *EventDef
	for i := range EventDefs {
		seen := false
		for _, id := range g.RunState.EventsSeen {
			if id == EventDefs[i].ID {
				seen = true
				break
			}
		}
		if !seen {
			chosen = &EventDefs[i]
			break
		}
	}
	if chosen == nil {
		return
	}

	// Find the event-tagged room in the current level.
	for i := range g.currentLevel.Rooms {
		if g.currentLevel.Rooms[i].HasTag(levels.TagEvent) {
			g.EventRoom = &g.currentLevel.Rooms[i]
			defCopy := *chosen
			g.ActiveEvent = &defCopy
			// Mark as seen immediately — the event is consumed even if skipped.
			g.RunState.EventsSeen = append(g.RunState.EventsSeen, chosen.ID)
			return
		}
	}
}

// ---------------------------------------------------------------------------
// checkEventRoomEntry — called from game.go update loop
// ---------------------------------------------------------------------------

// checkEventRoomEntry opens the event panel when the player steps into the
// event room. Safe to call every tick; exits early if already open.
func (g *Game) checkEventRoomEntry() {
	if g.EventRoom == nil || g.ActiveEvent == nil || eventPanelOpen {
		return
	}
	if g.player == nil {
		return
	}
	if g.EventRoom.Contains(g.player.TileX, g.player.TileY) {
		eventPanelOpen = true
		eventPanelSelectedIdx = 0
	}
}

// ---------------------------------------------------------------------------
// executeEventEffect — applies a single EventEffect to the game state
// ---------------------------------------------------------------------------

func (g *Game) executeEventEffect(e EventEffect) {
	switch e.Type {
	case "lose_hp":
		if g.player != nil {
			dmg := e.Value
			if dmg >= g.player.HP {
				dmg = g.player.HP - 1 // cannot kill
			}
			if dmg > 0 {
				g.player.HP -= dmg
			}
		}
	case "gain_remnants":
		if g.RunState != nil {
			g.RunState.RemnantEarned += e.Value
		}
	case "give_item":
		if e.ID != "" {
			tmpl, ok := items.Registry[e.ID]
			if ok {
				it := &items.Item{ItemTemplate: tmpl, Count: 1}
				g.AddItemToPlayer(it)
			}
		}
	case "set_flag":
		if g.RunState != nil && e.ID != "" {
			g.RunState.QuestFlags[e.ID] = 1
		}
	case "curse_item":
		g.curseRandomEquippedItem()
	}
}

// curseRandomEquippedItem downgrades the Quality of one randomly chosen
// equipped item by one tier (legendary → rare → uncommon → common).
func (g *Game) curseRandomEquippedItem() {
	if g.player == nil || len(g.player.Equipment) == 0 {
		return
	}
	downgrades := map[string]string{
		items.RarityLegendary: items.RarityRare,
		items.RarityRare:      items.RarityUncommon,
		items.RarityUncommon:  items.RarityCommon,
	}
	// Collect equipped items that have a downgradeable quality.
	var candidates []*items.ItemTemplate
	for _, it := range g.player.Equipment {
		if it == nil || it.ItemTemplate == nil {
			continue
		}
		if _, ok := downgrades[it.Quality]; ok {
			candidates = append(candidates, it.ItemTemplate)
		}
	}
	if len(candidates) == 0 {
		return
	}
	target := candidates[rand.IntN(len(candidates))]
	target.Quality = downgrades[target.Quality]
}

// ---------------------------------------------------------------------------
// closeEventPanel
// ---------------------------------------------------------------------------

func (g *Game) closeEventPanel() {
	eventPanelOpen = false
	g.ActiveEvent = nil
	g.EventRoom = nil
}

// ---------------------------------------------------------------------------
// drawEventPanel — modal overlay rendered when eventPanelOpen is true
// ---------------------------------------------------------------------------

// drawEventPanel renders the event choice panel and handles keyboard input.
// It is called from Draw (draw.game.go) only when eventPanelOpen && ActiveEvent != nil.
func (g *Game) drawEventPanel(screen *ebiten.Image) {
	// --- Input ---
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		if eventPanelSelectedIdx > 0 {
			eventPanelSelectedIdx--
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		if eventPanelSelectedIdx < len(g.ActiveEvent.Choices)-1 {
			eventPanelSelectedIdx++
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		// Escape selects the last choice (walk away).
		eventPanelSelectedIdx = len(g.ActiveEvent.Choices) - 1
		g.commitEventChoice()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.commitEventChoice()
		return
	}

	// --- Layout ---
	sw, sh := g.w, g.h
	skin.Veil(screen, 0.6)

	const (
		panelW = 560
		padX   = 30
	)
	lineH := skin.LineHeight(skin.Body)
	rowH := lineH + 10
	previewH := skin.LineHeight(skin.Small) + 2

	bodyLines := skin.Wrap(g.ActiveEvent.Text, skin.Body, panelW-padX*2)
	panelH := skin.TitleBarH + 8 + len(bodyLines)*lineH + 22 +
		len(g.ActiveEvent.Choices)*rowH + previewH + 52
	panel := skin.Centered(sw, sh, panelW, panelH)
	skin.PanelTitled(screen, panel, g.ActiveEvent.Title)

	// --- Body text ---
	curY := panel.Min.Y + skin.TitleBarH + 6
	for _, line := range bodyLines {
		skin.Text(screen, line, skin.Body, panel.Min.X+padX, curY, skin.Parchment)
		curY += lineH
	}
	curY += 8
	skin.RulePlain(screen, panel.Min.X+padX, curY, panel.Dx()-padX*2)
	curY += 12

	// --- Choices ---
	for i, ch := range g.ActiveEvent.Choices {
		selected := i == eventPanelSelectedIdx
		row := image.Rect(panel.Min.X+padX-8, curY, panel.Max.X-padX+8, curY+rowH-2)
		clr := skin.Dim
		if selected {
			skin.SelectRow(screen, row)
			clr = skin.GoldBright
		}
		skin.Text(screen, ch.Label, skin.Body, row.Min.X+12, curY+4, clr)
		curY += rowH
		// What the selected choice would do, under it.
		if ch.Preview != "" && selected {
			skin.Text(screen, ch.Preview, skin.Small, row.Min.X+24, curY, skin.Dim)
			curY += previewH
		}
	}

	// --- Footer hint ---
	skin.HintsCentered(screen, (panel.Min.X+panel.Max.X)/2, panel.Max.Y-32, "W/S", "Choose", "Enter", "Confirm", "Esc", "Walk away")
}

// commitEventChoice executes the currently selected choice and closes the panel.
func (g *Game) commitEventChoice() {
	if g.ActiveEvent == nil || eventPanelSelectedIdx >= len(g.ActiveEvent.Choices) {
		g.closeEventPanel()
		return
	}
	chosen := g.ActiveEvent.Choices[eventPanelSelectedIdx]
	for _, eff := range chosen.Effects {
		g.executeEventEffect(eff)
	}
	g.closeEventPanel()
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// wrapText wraps s into lines of at most maxChars characters, breaking on
// word boundaries.
func wrapText(s string, maxChars int) []string {
	words := strings.Fields(s)
	var lines []string
	var current strings.Builder
	for _, w := range words {
		if current.Len() == 0 {
			current.WriteString(w)
		} else if current.Len()+1+len(w) <= maxChars {
			current.WriteByte(' ')
			current.WriteString(w)
		} else {
			lines = append(lines, current.String())
			current.Reset()
			current.WriteString(w)
		}
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

// drawBorderRect draws a 1-pixel border rectangle around (x,y,w,h).
func drawBorderRect(screen *ebiten.Image, x, y, w, h int, col color.NRGBA) {
	// Top
	vector.StrokeLine(screen, float32(x), float32(y), float32(x+w), float32(y), 1, col, false)
	// Bottom
	vector.StrokeLine(screen, float32(x), float32(y+h), float32(x+w), float32(y+h), 1, col, false)
	// Left
	vector.StrokeLine(screen, float32(x), float32(y), float32(x), float32(y+h), 1, col, false)
	// Right
	vector.StrokeLine(screen, float32(x+w), float32(y), float32(x+w), float32(y+h), 1, col, false)
}
