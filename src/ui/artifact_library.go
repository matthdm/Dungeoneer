package ui

import (
	"dungeoneer/items"
	"dungeoneer/ui/skin"
	"image"
	"image/color"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// domainColor returns the badge color for an artifact domain.
func domainColor(domain string) color.RGBA {
	switch domain {
	case "iron":
		return color.RGBA{180, 160, 120, 255}
	case "shadow":
		return color.RGBA{100, 80, 180, 255}
	case "flame":
		return color.RGBA{220, 80, 40, 255}
	case "void":
		return color.RGBA{150, 70, 220, 255}
	case "nature":
		return color.RGBA{60, 160, 80, 255}
	case "arcane":
		return color.RGBA{80, 140, 255, 255}
	default:
		return color.RGBA{120, 120, 120, 255}
	}
}

var artifactDomains = []string{"all", "iron", "shadow", "flame", "void", "nature", "arcane"}
var artifactDomainLabels = []string{"All", "Iron", "Shadow", "Flame", "Void", "Nature", "Arcane"}

// artifactEntry is an internal display model for one artifact row.
type artifactEntry struct {
	tmpl    *items.ItemTemplate
	owned   bool
}

// ArtifactLibrary displays all artifacts the player owns, with domain filtering.
type ArtifactLibrary struct {
	Visible      bool
	Collection   []string // artifact IDs from MetaSave.ArtifactCollection
	SelectedIdx  int
	FilterDomain string // "" / "all" = all, "shadow", "flame", etc.
	ScrollOffset int

	screenW  int
	screenH  int
	entries  []artifactEntry // filtered+sorted view
	owned    map[string]bool // fast lookup
}

// NewArtifactLibrary creates a closed library.
func NewArtifactLibrary(w, h int) *ArtifactLibrary {
	return &ArtifactLibrary{
		screenW:      w,
		screenH:      h,
		FilterDomain: "all",
	}
}

// Resize updates screen dimensions.
func (al *ArtifactLibrary) Resize(w, h int) { al.screenW = w; al.screenH = h }

// Open populates Collection from MetaSave and makes the library visible.
func (al *ArtifactLibrary) Open(collection []string) {
	al.Collection = collection
	al.Visible = true
	al.SelectedIdx = 0
	al.ScrollOffset = 0
	al.rebuildEntries()
}

// Close hides the library.
func (al *ArtifactLibrary) Close() { al.Visible = false }

// rebuildEntries refreshes the filtered+sorted entry list.
func (al *ArtifactLibrary) rebuildEntries() {
	al.owned = make(map[string]bool, len(al.Collection))
	for _, id := range al.Collection {
		al.owned[id] = true
	}

	al.entries = al.entries[:0]
	for _, tmpl := range items.Registry {
		if !tmpl.IsArtifact {
			continue
		}
		if al.FilterDomain != "all" && al.FilterDomain != "" && tmpl.ArtifactDomain != al.FilterDomain {
			continue
		}
		al.entries = append(al.entries, artifactEntry{
			tmpl:  tmpl,
			owned: al.owned[tmpl.ID],
		})
	}

	// Sort: owned first, then alphabetically by name.
	sort.Slice(al.entries, func(i, j int) bool {
		oi, oj := al.entries[i].owned, al.entries[j].owned
		if oi != oj {
			return oi
		}
		return al.entries[i].tmpl.Name < al.entries[j].tmpl.Name
	})

	if al.SelectedIdx >= len(al.entries) {
		al.SelectedIdx = 0
	}
}

// Update handles mouse/keyboard input. Returns true if input was consumed.
func (al *ArtifactLibrary) Update() bool {
	if !al.Visible {
		return false
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		al.Close()
		return true
	}

	// Domain filter keys 1-7.
	for i, dom := range artifactDomains {
		key := ebiten.Key(int(ebiten.Key1) + i)
		if inpututil.IsKeyJustPressed(key) {
			al.FilterDomain = dom
			al.ScrollOffset = 0
			al.SelectedIdx = 0
			al.rebuildEntries()
			return true
		}
	}

	// Arrow navigation.
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		if al.SelectedIdx < len(al.entries)-1 {
			al.SelectedIdx++
			al.clampScroll()
		}
		return true
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		if al.SelectedIdx > 0 {
			al.SelectedIdx--
			al.clampScroll()
		}
		return true
	}

	// Mouse click on list rows.
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		panelX, _, panelW, _ := al.panelBounds()
		for i := range al.entries {
			if image.Pt(mx, my).In(al.entryRect(i)) {
				al.SelectedIdx = i
				return true
			}
		}

		if mx < panelX || mx > panelX+panelW {
			al.Close()
			return true
		}
		return true
	}

	return true // consume all input while open
}

const (
	artLibCols = 2
	artLibRows = 9
	artLibRowH = 26
)

func (al *ArtifactLibrary) clampScroll() {
	row := al.SelectedIdx / artLibCols // which row the selection is in
	if row < al.ScrollOffset {
		al.ScrollOffset = row
	}
	if row >= al.ScrollOffset+artLibRows {
		al.ScrollOffset = row - artLibRows + 1
	}
}

func (al *ArtifactLibrary) maxVisible() int { return artLibCols * artLibRows }

func (al *ArtifactLibrary) panelBounds() (int, int, int, int) {
	r := skin.Centered(al.screenW, al.screenH, 820, 470)
	return r.Min.X, r.Min.Y, r.Dx(), r.Dy()
}

// listArea is the left half of the panel, where the entries are listed.
func (al *ArtifactLibrary) listArea() image.Rectangle {
	px, py, pw, ph := al.panelBounds()
	return image.Rect(px+18, py+skin.TitleBarH+40, px+pw/2-10, py+ph-44)
}

// entryRect is where entry i is drawn, or an empty rectangle if it is
// scrolled out of view. Update and Draw both use it.
func (al *ArtifactLibrary) entryRect(i int) image.Rectangle {
	vis := i - al.ScrollOffset*artLibCols
	if vis < 0 || vis >= al.maxVisible() {
		return image.Rectangle{}
	}
	la := al.listArea()
	colW := la.Dx() / artLibCols
	x := la.Min.X + (vis%artLibCols)*colW
	y := la.Min.Y + (vis/artLibCols)*artLibRowH
	return image.Rect(x, y, x+colW-4, y+artLibRowH-2)
}

// domainPip draws the small coloured diamond that marks an artifact's domain.
func domainPip(screen *ebiten.Image, x, y int, c color.RGBA) {
	skin.Diamond(screen, float32(x), float32(y), 6, color.NRGBA{0, 0, 0, 255})
	skin.Diamond(screen, float32(x), float32(y), 4.5, color.NRGBA{c.R, c.G, c.B, c.A})
}

// Draw renders the library overlay.
func (al *ArtifactLibrary) Draw(screen *ebiten.Image) {
	if !al.Visible {
		return
	}
	skin.Veil(screen, 0.6)

	px, py, pw, ph := al.panelBounds()
	win := image.Rect(px, py, px+pw, py+ph)
	skin.PanelTitled(screen, win, "Artifact Library")

	// Domain filter tabs.
	tabY := py + skin.TitleBarH + 2
	tabW := (pw - 36) / len(artifactDomainLabels)
	for i, lbl := range artifactDomainLabels {
		tab := image.Rect(px+18+i*tabW, tabY, px+18+(i+1)*tabW-4, tabY+26)
		clr := skin.Dim
		if artifactDomains[i] == al.FilterDomain {
			skin.Inset(screen, tab)
			skin.Fill(screen, image.Rect(tab.Min.X+1, tab.Max.Y-3, tab.Max.X-1, tab.Max.Y-1), skin.Gold)
			clr = skin.GoldBright
		}
		skin.Text(screen, itoa(i+1), skin.Small, tab.Min.X+6, tab.Min.Y+6, skin.Faint)
		skin.TextCentered(screen, lbl, skin.Label, (tab.Min.X+tab.Max.X)/2+4, tab.Min.Y+4, clr)
	}

	// Entry list (left half).
	la := al.listArea()
	for i, e := range al.entries {
		r := al.entryRect(i)
		if r.Empty() {
			continue
		}
		if i == al.SelectedIdx {
			skin.SelectRow(screen, r)
		}
		if !e.owned {
			domainPip(screen, r.Min.X+12, r.Min.Y+r.Dy()/2, color.RGBA{50, 46, 44, 255})
			skin.Text(screen, "Undiscovered", skin.Body, r.Min.X+26, r.Min.Y+3, skin.Faint)
			continue
		}
		domainPip(screen, r.Min.X+12, r.Min.Y+r.Dy()/2, domainColor(e.tmpl.ArtifactDomain))
		nameClr := skin.Parchment
		if e.tmpl.IsElite {
			nameClr = skin.GoldBright
		}
		skin.Text(screen, skin.Fit(e.tmpl.Name, skin.Body, r.Dx()-32), skin.Body, r.Min.X+26, r.Min.Y+3, nameClr)
	}
	rowsTotal := (len(al.entries) + artLibCols - 1) / artLibCols
	if rowsTotal > artLibRows {
		track := image.Rect(la.Max.X+2, la.Min.Y, la.Max.X+7, la.Min.Y+artLibRows*artLibRowH)
		skin.Scrollbar(screen, track, float64(al.ScrollOffset)/float64(rowsTotal-artLibRows), float64(artLibRows)/float64(rowsTotal))
	}

	// Detail (right half), in a recessed page.
	page := image.Rect(px+pw/2+12, la.Min.Y-4, px+pw-18, py+ph-44)
	skin.Inset(screen, page)
	al.drawDetail(screen, page.Min.X+14, page.Min.Y+12, page.Dx()-28, page.Dy()-24)

	skin.RulePlain(screen, px+18, py+ph-40, pw-36)
	skin.HintsCentered(screen, px+pw/2, py+ph-30, "Up/Down", "Browse", "1-7", "Domain", "Esc", "Close")
}

// drawDetail renders the selected artifact's stats in the detail pane.
func (al *ArtifactLibrary) drawDetail(screen *ebiten.Image, x, y, w, h int) {
	if len(al.entries) == 0 {
		skin.Text(screen, "No artifacts in this domain.", skin.Body, x, y, skin.Dim)
		return
	}
	if al.SelectedIdx < 0 || al.SelectedIdx >= len(al.entries) {
		return
	}
	e := al.entries[al.SelectedIdx]
	tmpl := e.tmpl
	lineH := skin.LineHeight(skin.Body)
	bottom := y + h

	if !e.owned {
		skin.Text(screen, "Undiscovered", skin.Heading, x, y-4, skin.Faint)
		skin.Text(screen, "Find this artifact in the dungeon to learn what it does.", skin.Small, x, y+26, skin.Dim)
		return
	}

	// Icon, name, domain.
	tx := x
	if tmpl.Icon != nil {
		slot := image.Rect(x, y, x+68, y+68)
		skin.Slot(screen, slot, skin.Bronze, false)
		skin.Icon(screen, tmpl.Icon, slot.Inset(6), 1)
		tx = x + 80
	}
	nameClr := skin.Gold
	if tmpl.IsElite {
		nameClr = skin.GoldBright
	}
	skin.Text(screen, skin.Fit(tmpl.Name, skin.Heading, x+w-tx), skin.Heading, tx, y-2, nameClr)
	dc := domainColor(tmpl.ArtifactDomain)
	domainName := tmpl.ArtifactDomain
	if domainName == "" {
		domainName = "unknown"
	}
	domainPip(screen, tx+6, y+34, dc)
	label := domainName
	if tmpl.IsElite {
		label += "  ·  elite"
	}
	skin.Text(screen, label, skin.Small, tx+18, y+27, skin.Mix(color.NRGBA{dc.R, dc.G, dc.B, 255}, skin.Parchment, 0.45))
	if tmpl.Icon != nil {
		y += 78
	} else {
		y += 50
	}
	skin.RulePlain(screen, x, y, w)
	y += 10

	para := func(txt string, clr color.NRGBA) {
		for _, line := range skin.Wrap(txt, skin.Body, w) {
			if y+lineH > bottom {
				return
			}
			skin.Text(screen, line, skin.Body, x, y, clr)
			y += lineH
		}
		y += 5
	}

	if tmpl.GrantsAbility != "" {
		para("Grants "+tmpl.GrantsAbility, skin.GoldBright)
	}
	if tmpl.Description != "" {
		para(tmpl.Description, skin.Parchment)
	}
	if tmpl.Effect != nil {
		ef := tmpl.Effect
		var effLine string
		if ef.MagnitudePct != 0 {
			effLine = formatEffectType(ef.Type) + ": " + itoa(ef.MagnitudePct) + "%"
		} else if ef.MagnitudeFlat != 0 {
			effLine = formatEffectType(ef.Type) + ": +" + itoa(ef.MagnitudeFlat)
		} else {
			effLine = formatEffectType(ef.Type)
		}
		if ef.Trigger != "" && ef.Trigger != "passive" {
			effLine = formatTrigger(ef.Trigger) + ": " + effLine
		}
		para(effLine, color.NRGBA{200, 180, 255, 255})
	}
	if syn := SynergyLine(tmpl.ID, tmpl.GrantsAbility); syn != "" {
		para(syn, color.NRGBA{255, 190, 110, 255})
	}
	if tmpl.FlavorText != "" && y+lineH+10 <= bottom {
		skin.RulePlain(screen, x, y+2, w)
		y += 10
		para(tmpl.FlavorText, color.NRGBA{160, 140, 120, 255})
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
