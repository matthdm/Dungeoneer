package ui

import (
	"dungeoneer/items"
	"dungeoneer/ui/skin"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ArtifactLoadout is the pre-run screen where the player selects which
// artifacts to bring. All 6 slots are equivalent — an elite artifact
// competes for a slot the same as any other; there is no reserved slot.
type ArtifactLoadout struct {
	Visible    bool
	Loadout    [6]string       // current loadout (artifact IDs, "" = empty)
	Collection []string        // all owned artifact IDs
	ActiveSlot int             // which slot is being filled (-1 = none)
	PickerOpen bool            // true when slot picker browser is open
	PickerIdx  int             // selected index in picker list
	OnConfirm  func([6]string) // called when player clicks "Begin Run"
	OnCancel   func()          // called when player cancels

	screenW       int
	screenH       int
	pickerEntries []pickerEntry // filtered list shown in picker
	pickerScroll  int
}

// pickerEntry is one artifact shown in the picker list.
type pickerEntry struct {
	tmpl *items.ItemTemplate
}

// NewArtifactLoadout creates a closed loadout selector.
func NewArtifactLoadout(w, h int) *ArtifactLoadout {
	return &ArtifactLoadout{
		screenW:    w,
		screenH:    h,
		ActiveSlot: -1,
	}
}

// Resize updates screen dimensions.
func (al *ArtifactLoadout) Resize(w, h int) { al.screenW = w; al.screenH = h }

// Open prepopulates Loadout from the saved loadout and Collection from MetaSave.
func (al *ArtifactLoadout) Open(savedLoadout [6]string, collection []string) {
	al.Loadout = savedLoadout
	al.Collection = collection
	al.Visible = true
	al.ActiveSlot = -1
	al.PickerOpen = false
	al.PickerIdx = 0
	al.pickerScroll = 0
}

// Close hides the loadout screen without confirming.
func (al *ArtifactLoadout) Close() {
	al.Visible = false
	al.PickerOpen = false
	al.ActiveSlot = -1
}

// openPicker populates pickerEntries for the given slot and shows the picker.
func (al *ArtifactLoadout) openPicker(slot int) {
	al.ActiveSlot = slot
	al.PickerOpen = true
	al.PickerIdx = 0
	al.pickerScroll = 0

	al.pickerEntries = al.pickerEntries[:0]

	// Build a fast set of already-used IDs (to prevent double-equipping).
	used := map[string]bool{}
	for i, id := range al.Loadout {
		if id != "" && i != slot {
			used[id] = true
		}
	}

	for _, id := range al.Collection {
		tmpl, ok := items.Registry[id]
		if !ok || !tmpl.IsArtifact {
			continue
		}
		if used[id] {
			continue
		}
		al.pickerEntries = append(al.pickerEntries, pickerEntry{tmpl: tmpl})
	}
}

// Update handles input. Returns true if consumed.
func (al *ArtifactLoadout) Update() bool {
	if !al.Visible {
		return false
	}

	mx, my := ebiten.CursorPosition()

	// --- Picker mode ---
	if al.PickerOpen {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			al.PickerOpen = false
			al.ActiveSlot = -1
			return true
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
			if al.PickerIdx < len(al.pickerEntries)-1 {
				al.PickerIdx++
				al.clampPickerScroll()
			}
			return true
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
			if al.PickerIdx > 0 {
				al.PickerIdx--
				al.clampPickerScroll()
			}
			return true
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			al.confirmPickerSelection()
			return true
		}

		// Mouse click in picker.
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			px, _, pw, _ := al.pickerBounds()
			if mx >= px && mx <= px+pw {
				for i := range al.pickerEntries {
					if image.Pt(mx, my).In(al.pickerRow(i)) {
						al.PickerIdx = i
						al.confirmPickerSelection()
						return true
					}
				}
			} else {
				// Click outside picker closes it.
				al.PickerOpen = false
				al.ActiveSlot = -1
			}
			return true
		}
		return true
	}

	// --- Main loadout mode ---
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		al.Visible = false
		if al.OnCancel != nil {
			al.OnCancel()
		}
		return true
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		// "Begin Run" button.
		bx, by, bw, bh := al.beginRunButtonBounds()
		if mx >= bx && mx <= bx+bw && my >= by && my <= by+bh {
			if al.OnConfirm != nil {
				al.OnConfirm(al.Loadout)
			}
			al.Visible = false
			return true
		}

		// "Back" button.
		cx, cy, cw, ch := al.backButtonBounds()
		if mx >= cx && mx <= cx+cw && my >= cy && my <= cy+ch {
			al.Visible = false
			if al.OnCancel != nil {
				al.OnCancel()
			}
			return true
		}

		// Slot clicks.
		for i := 0; i < 6; i++ {
			sx, sy, sw, sh := al.slotBounds(i)
			if mx >= sx && mx <= sx+sw && my >= sy && my <= sy+sh {
				al.openPicker(i)
				return true
			}
		}
	}

	// Right-click a slot to clear it.
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		for i := 0; i < 6; i++ {
			sx, sy, sw, sh := al.slotBounds(i)
			if mx >= sx && mx <= sx+sw && my >= sy && my <= sy+sh {
				al.Loadout[i] = ""
				return true
			}
		}
	}

	return true
}

func (al *ArtifactLoadout) confirmPickerSelection() {
	if al.PickerIdx >= 0 && al.PickerIdx < len(al.pickerEntries) {
		al.Loadout[al.ActiveSlot] = al.pickerEntries[al.PickerIdx].tmpl.ID
	}
	al.PickerOpen = false
	al.ActiveSlot = -1
}

const (
	loadoutPickerRows = 9
	loadoutPickerRowH = 26
	loadoutSlotW      = 190
	loadoutSlotH      = 96
	loadoutSlotGap    = 14
)

func (al *ArtifactLoadout) clampPickerScroll() {
	if al.PickerIdx < al.pickerScroll {
		al.pickerScroll = al.PickerIdx
	}
	if al.PickerIdx >= al.pickerScroll+loadoutPickerRows {
		al.pickerScroll = al.PickerIdx - loadoutPickerRows + 1
	}
}

func (al *ArtifactLoadout) window() image.Rectangle {
	return skin.Centered(al.screenW, al.screenH, 3*loadoutSlotW+2*loadoutSlotGap+64, 2*loadoutSlotH+loadoutSlotGap+190)
}

// slotBounds returns the screen rect for slot index 0–5: two rows of three.
func (al *ArtifactLoadout) slotBounds(slot int) (x, y, w, h int) {
	win := al.window()
	gx := win.Min.X + 32
	gy := win.Min.Y + skin.TitleBarH + 36
	col, row := slot%3, slot/3
	return gx + col*(loadoutSlotW+loadoutSlotGap), gy + row*(loadoutSlotH+loadoutSlotGap), loadoutSlotW, loadoutSlotH
}

func (al *ArtifactLoadout) beginRunButtonBounds() (x, y, w, h int) {
	win := al.window()
	return win.Max.X - 32 - 170, win.Max.Y - 62, 170, 36
}

func (al *ArtifactLoadout) backButtonBounds() (x, y, w, h int) {
	win := al.window()
	return win.Min.X + 32, win.Max.Y - 62, 110, 36
}

func (al *ArtifactLoadout) pickerBounds() (x, y, w, h int) {
	r := skin.Centered(al.screenW, al.screenH, 380, skin.TitleBarH+loadoutPickerRows*loadoutPickerRowH+54)
	return r.Min.X, r.Min.Y, r.Dx(), r.Dy()
}

// pickerRow is where picker entry i is drawn, or an empty rectangle if it is
// scrolled out of view. Update and Draw both use it.
func (al *ArtifactLoadout) pickerRow(i int) image.Rectangle {
	vis := i - al.pickerScroll
	if vis < 0 || vis >= loadoutPickerRows {
		return image.Rectangle{}
	}
	px, py, pw, _ := al.pickerBounds()
	y := py + skin.TitleBarH + 4 + vis*loadoutPickerRowH
	return image.Rect(px+14, y, px+pw-20, y+loadoutPickerRowH-2)
}

// Draw renders the loadout screen.
func (al *ArtifactLoadout) Draw(screen *ebiten.Image) {
	if !al.Visible {
		return
	}
	mx, my := ebiten.CursorPosition()
	pt := image.Pt(mx, my)

	skin.Veil(screen, 0.72)
	win := al.window()
	skin.PanelTitled(screen, win, "Prepare Your Arsenal")
	skin.TextCentered(screen, "Choose up to six artifacts to carry into the dungeon.", skin.Small,
		(win.Min.X+win.Max.X)/2, win.Min.Y+skin.TitleBarH+6, skin.Dim)

	for i := 0; i < 6; i++ {
		al.drawSlot(screen, i, pt)
	}

	_, by, _, _ := al.backButtonBounds()
	skin.RulePlain(screen, win.Min.X+18, by-16, win.Dx()-36)
	skin.HintsCentered(screen, (win.Min.X+win.Max.X)/2, by+9, "Click", "Assign", "Right-click", "Clear")

	bx, by, bw, bh := al.beginRunButtonBounds()
	begin := image.Rect(bx, by, bx+bw, by+bh)
	skin.Button(screen, begin, "Begin Run", !al.PickerOpen && pt.In(begin), false)
	cx, cy, cw, ch := al.backButtonBounds()
	back := image.Rect(cx, cy, cx+cw, cy+ch)
	skin.Button(screen, back, "Back", !al.PickerOpen && pt.In(back), false)

	if al.PickerOpen {
		al.drawPicker(screen, pt)
	}
}

// drawSlot renders one loadout slot.
func (al *ArtifactLoadout) drawSlot(screen *ebiten.Image, slot int, pt image.Point) {
	sx, sy, sw, sh := al.slotBounds(slot)
	r := image.Rect(sx, sy, sx+sw, sy+sh)
	id := al.Loadout[slot]
	hot := al.ActiveSlot == slot || (!al.PickerOpen && pt.In(r))

	tmpl, ok := items.Registry[id]
	rim := skin.Alpha(skin.GoldDim, 0.8)
	if ok {
		dc := domainColor(tmpl.ArtifactDomain)
		rim = color.NRGBA{dc.R, dc.G, dc.B, 255}
	}
	skin.Slot(screen, r, rim, hot)
	skin.Text(screen, itoa(slot+1), skin.Small, sx+8, sy+6, skin.Faint)

	if id == "" {
		skin.TextCentered(screen, "Empty", skin.Label, sx+sw/2, sy+sh/2-10, skin.Faint)
		return
	}
	if !ok {
		skin.TextCentered(screen, "Unknown artifact", skin.Small, sx+sw/2, sy+sh/2-8, skin.Bad)
		return
	}

	// Icon on the left, name and domain beside it, what it does underneath.
	tx := sx + 22
	if tmpl.Icon != nil {
		skin.Icon(screen, tmpl.Icon, image.Rect(sx+20, sy+10, sx+68, sy+58), 1)
		tx = sx + 76
	}
	nameClr := skin.Parchment
	if tmpl.IsElite {
		nameClr = skin.GoldBright
	}
	lines := skin.Wrap(tmpl.Name, skin.Bold, sx+sw-8-tx)
	for i, ln := range lines {
		if i == 2 {
			break
		}
		skin.Text(screen, ln, skin.Bold, tx, sy+10+i*17, nameClr)
	}
	dc := domainColor(tmpl.ArtifactDomain)
	domainPip(screen, tx+5, sy+56, dc)
	skin.Text(screen, tmpl.ArtifactDomain, skin.Small, tx+16, sy+49, skin.Mix(color.NRGBA{dc.R, dc.G, dc.B, 255}, skin.Parchment, 0.45))

	does := ""
	if tmpl.GrantsAbility != "" {
		does = "Grants " + tmpl.GrantsAbility
	} else if tmpl.Effect != nil {
		does = formatTrigger(tmpl.Effect.Trigger) + ": " + formatEffectType(tmpl.Effect.Type)
	}
	skin.Text(screen, skin.Fit(does, skin.Small, sw-20), skin.Small, sx+10, sy+sh-22, skin.Dim)
}

// drawPicker renders the artifact picker overlay.
func (al *ArtifactLoadout) drawPicker(screen *ebiten.Image, pt image.Point) {
	skin.Veil(screen, 0.35)
	px, py, pw, ph := al.pickerBounds()
	win := image.Rect(px, py, px+pw, py+ph)
	skin.PanelTitled(screen, win, "Select Artifact")
	skin.RulePlain(screen, px+18, py+ph-40, pw-36)
	skin.HintsCentered(screen, px+pw/2, py+ph-30, "Enter", "Select", "Esc", "Cancel")

	if len(al.pickerEntries) == 0 {
		skin.TextCentered(screen, "No other artifacts to choose from.", skin.Body, px+pw/2, py+skin.TitleBarH+30, skin.Dim)
		return
	}

	for i, e := range al.pickerEntries {
		r := al.pickerRow(i)
		if r.Empty() {
			continue
		}
		if i == al.PickerIdx {
			skin.SelectRow(screen, r)
		} else if pt.In(r) {
			skin.HoverRow(screen, r)
		}
		dc := domainColor(e.tmpl.ArtifactDomain)
		domainPip(screen, r.Min.X+12, r.Min.Y+r.Dy()/2, dc)
		nameClr := skin.Parchment
		if e.tmpl.IsElite {
			nameClr = skin.GoldBright
		}
		skin.Text(screen, skin.Fit(e.tmpl.Name, skin.Body, r.Dx()-110), skin.Body, r.Min.X+26, r.Min.Y+3, nameClr)
		skin.TextRight(screen, e.tmpl.ArtifactDomain, skin.Small, r.Max.X-8, r.Min.Y+5, skin.Dim)
	}

	if n := len(al.pickerEntries); n > loadoutPickerRows {
		track := image.Rect(px+pw-17, py+skin.TitleBarH+4, px+pw-12, py+skin.TitleBarH+4+loadoutPickerRows*loadoutPickerRowH)
		skin.Scrollbar(screen, track, float64(al.pickerScroll)/float64(n-loadoutPickerRows), float64(loadoutPickerRows)/float64(n))
	}
}
