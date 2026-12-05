package ui

import (
	"dungeoneer/entities"
	"dungeoneer/items"
	"dungeoneer/progression"
	"dungeoneer/ui/skin"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// InventoryScreen is the character screen: one window with the hero (portrait,
// level, attributes to spend points on), the equipment worn and the pack.
// It replaced the separate hero panel and inventory overlay.
type InventoryScreen struct {
	Active bool

	HoverGridX   int
	HoverGridY   int
	hoverSlot    string // equipment slot under the cursor, "" if none
	Dragging     bool
	DragItem     *items.Item
	DragFromX    int
	DragFromY    int
	DragFromSlot string

	menuActive  bool
	menuPos     image.Point
	menuOpts    []string
	menuTargetX int
	menuTargetY int
	menuSlot    string
	menuHover   int

	confirmActive  bool
	confirmItem    *items.Item
	confirmTargetX int
	confirmTargetY int
	confirmSlot    string
	confirmHover   int

	// Screen size, taken from the last Draw; Update lays out against it.
	sw, sh int
}

// Layout of the character window. Everything Update hit-tests and Draw draws
// comes from these, so the two cannot disagree.
const (
	charW, charH = 944, 566
	charSlot     = 68 // a socket: a 64 px icon inside a 2 px rim
	charGap      = 4  // between pack cells
	charHeroW    = 270
	charDollW    = 250
	charPaneGap  = 14
	charTop      = skin.TitleBarH + 6 // window top to the pane labels
	charLabelH   = 24
	charAttrRowH = 36
	charBtn      = 18 // attribute + / - buttons
)

// charAttrs is the order attributes are listed in.
var charAttrs = [...]struct{ key, name string }{
	{"str", "Strength"}, {"int", "Intelligence"}, {"vit", "Vitality"}, {"dex", "Dexterity"}, {"luck", "Luck"},
}

// dollCell places each equipment slot on a 3x3 paper doll.
var dollCell = map[string]image.Point{
	"Head":    {1, 0},
	"Weapon":  {0, 1},
	"Chest":   {1, 1},
	"Offhand": {2, 1},
	"Ring1":   {0, 2},
	"Feet":    {1, 2},
	"Ring2":   {2, 2},
}

var dollLabel = map[string]string{
	"Head": "Head", "Weapon": "Weapon", "Chest": "Chest", "Offhand": "Offhand",
	"Ring1": "Ring", "Feet": "Feet", "Ring2": "Ring",
}

// NewInventoryScreen creates the character screen, closed.
func NewInventoryScreen() *InventoryScreen {
	return &InventoryScreen{
		HoverGridX: -1, HoverGridY: -1,
		DragFromX: -1, DragFromY: -1,
		menuHover:      -1,
		confirmTargetX: -1, confirmTargetY: -1,
		sw: 1280, sh: 720,
	}
}

func (s *InventoryScreen) Open() { s.Active = true }

// Close shuts the screen. Call CanClose first when the close comes from a
// hotkey: an item in hand has to be put down before the screen can go.
func (s *InventoryScreen) Close() {
	s.Active = false
	s.menuActive = false
	s.clearConfirm()
}

// CanClose reports whether nothing is in progress that a close would lose.
func (s *InventoryScreen) CanClose() bool {
	return !s.Dragging && !s.menuActive && !s.confirmActive
}

func (s *InventoryScreen) window() image.Rectangle {
	x, y := (s.sw-charW)/2, (s.sh-charH)/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	return image.Rect(x, y, x+charW, y+charH)
}

func (s *InventoryScreen) heroPane() image.Rectangle {
	w := s.window()
	return image.Rect(w.Min.X+20, w.Min.Y+charTop, w.Min.X+20+charHeroW, w.Max.Y-44)
}

func (s *InventoryScreen) dollPane() image.Rectangle {
	h := s.heroPane()
	return image.Rect(h.Max.X+charPaneGap, h.Min.Y, h.Max.X+charPaneGap+charDollW, h.Max.Y)
}

func (s *InventoryScreen) packPane() image.Rectangle {
	d := s.dollPane()
	return image.Rect(d.Max.X+charPaneGap, d.Min.Y, s.window().Max.X-20, d.Max.Y)
}

// slotRect is the socket of an equipment slot.
func (s *InventoryScreen) slotRect(slot string) image.Rectangle {
	c, ok := dollCell[slot]
	if !ok {
		return image.Rectangle{}
	}
	d := s.dollPane()
	const gap = 14
	dollW := 3*charSlot + 2*gap
	x := d.Min.X + (d.Dx()-dollW)/2 + c.X*(charSlot+gap)
	y := d.Min.Y + charLabelH + 22 + c.Y*(charSlot+gap+10)
	return image.Rect(x, y, x+charSlot, y+charSlot)
}

// cellRect is the socket of a pack cell.
func (s *InventoryScreen) cellRect(gx, gy int) image.Rectangle {
	p := s.packPane()
	x := p.Min.X + gx*(charSlot+charGap)
	y := p.Min.Y + charLabelH + gy*(charSlot+charGap)
	return image.Rect(x, y, x+charSlot, y+charSlot)
}

// attrRow is the row of attribute i; plus and minus are its buttons.
func (s *InventoryScreen) attrRow(i int) (row, plus, minus image.Rectangle) {
	h := s.heroPane()
	y := h.Min.Y + charLabelH + 96 + 12 + 52 + 26 + i*charAttrRowH
	row = image.Rect(h.Min.X, y, h.Max.X, y+charAttrRowH)
	plus = image.Rect(h.Max.X-charBtn, y+1, h.Max.X, y+1+charBtn)
	minus = plus.Sub(image.Pt(charBtn+4, 0))
	return row, plus, minus
}

func (s *InventoryScreen) menuRow(i int) image.Rectangle {
	return image.Rect(s.menuPos.X, s.menuPos.Y+4+i*24, s.menuPos.X+120, s.menuPos.Y+4+(i+1)*24)
}

func (s *InventoryScreen) confirmLines() []string {
	name := ""
	if s.confirmItem != nil {
		name = s.confirmItem.Name
	}
	return skin.Wrap(fmt.Sprintf("Destroy %s? It cannot be recovered.", name), skin.Body, 260)
}

// confirmRects is the destroy dialog and its two buttons, centred on the window.
func (s *InventoryScreen) confirmRects() (box, yes, no image.Rectangle) {
	lines := s.confirmLines()
	w, h := 300, 78+len(lines)*skin.LineHeight(skin.Body)
	win := s.window()
	x, y := win.Min.X+(win.Dx()-w)/2, win.Min.Y+(win.Dy()-h)/2
	box = image.Rect(x, y, x+w, y+h)
	yes = image.Rect(x+40, box.Max.Y-44, x+130, box.Max.Y-16)
	no = image.Rect(box.Max.X-130, box.Max.Y-44, box.Max.X-40, box.Max.Y-16)
	return box, yes, no
}

func (s *InventoryScreen) clearConfirm() {
	s.confirmActive = false
	s.confirmItem = nil
	s.confirmSlot = ""
	s.confirmTargetX, s.confirmTargetY = -1, -1
}

// returnDragged puts the item in hand back where it was picked up.
func (s *InventoryScreen) returnDragged(p *entities.Player) {
	if s.DragItem != nil {
		if s.DragFromSlot != "" {
			s.wear(p, s.DragFromSlot, s.DragItem)
		} else {
			p.Inventory.Grid[s.DragFromY][s.DragFromX] = s.DragItem
		}
	}
	s.Dragging = false
	s.DragItem = nil
	s.DragFromSlot = ""
}

// wear puts an item straight into an equipment slot.
func (s *InventoryScreen) wear(p *entities.Player, slot string, it *items.Item) {
	p.Equipment[slot] = it
	if it.OnEquip != nil {
		it.OnEquip(p)
	}
	p.RecalculateStats()
	p.RefreshAbilities()
}

// Update handles mouse and keyboard input while the screen is open.
func (s *InventoryScreen) Update(p *entities.Player, hint func(string), drop func(*items.Item)) {
	if !s.Active || p == nil || p.Inventory == nil {
		return
	}
	mx, my := ebiten.CursorPosition()
	pt := image.Pt(mx, my)
	leftClick := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	rightClick := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	escape := inpututil.IsKeyJustPressed(ebiten.KeyEscape)

	if s.confirmActive {
		_, yes, no := s.confirmRects()
		s.confirmHover = -1
		switch {
		case pt.In(yes):
			s.confirmHover = 0
		case pt.In(no):
			s.confirmHover = 1
		}
		if leftClick && s.confirmHover == 0 {
			if s.confirmSlot != "" {
				p.DropEquipped(s.confirmSlot)
			} else if s.confirmTargetY >= 0 {
				p.Inventory.Grid[s.confirmTargetY][s.confirmTargetX] = nil
			}
			s.clearConfirm()
		} else if (leftClick && s.confirmHover == 1) || rightClick || escape {
			s.clearConfirm()
		}
		return
	}

	if s.menuActive {
		s.menuHover = -1
		for i, opt := range s.menuOpts {
			if !pt.In(s.menuRow(i)) {
				continue
			}
			s.menuHover = i
			if !leftClick {
				continue
			}
			switch opt {
			case "Equip":
				it := p.Inventory.Grid[s.menuTargetY][s.menuTargetX]
				slot := autoSlot(p, it)
				if (slot == "" || !p.Equip(slot, s.menuTargetX, s.menuTargetY)) && hint != nil {
					hint("Cannot equip")
				}
			case "Drop":
				var it *items.Item
				if s.menuSlot != "" {
					it = p.DropEquipped(s.menuSlot)
				} else {
					it = p.DropFromInventory(s.menuTargetX, s.menuTargetY, 1)
				}
				if it != nil && drop != nil {
					drop(it)
				}
			case "Destroy":
				if s.menuSlot != "" {
					s.confirmItem = p.Equipment[s.menuSlot]
					s.confirmSlot = s.menuSlot
					s.confirmTargetX, s.confirmTargetY = -1, -1
				} else {
					s.confirmItem = p.Inventory.Grid[s.menuTargetY][s.menuTargetX]
					s.confirmTargetX, s.confirmTargetY = s.menuTargetX, s.menuTargetY
					s.confirmSlot = ""
				}
				s.confirmActive = s.confirmItem != nil
			case "Unequip":
				if !p.Unequip(s.menuSlot) && hint != nil {
					hint("Inventory full")
				}
			}
			s.menuActive = false
			return
		}
		if leftClick || rightClick || escape {
			s.menuActive = false
		}
		return
	}

	// What is under the cursor.
	s.HoverGridX, s.HoverGridY = -1, -1
	for gy := 0; gy < p.Inventory.Height; gy++ {
		for gx := 0; gx < p.Inventory.Width; gx++ {
			if pt.In(s.cellRect(gx, gy)) {
				s.HoverGridX, s.HoverGridY = gx, gy
			}
		}
	}
	s.hoverSlot = ""
	for _, slot := range entities.EquipmentSlotOrder {
		if pt.In(s.slotRect(slot)) {
			s.hoverSlot = slot
		}
	}

	if s.Dragging {
		switch {
		case inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft):
			s.dropDragged(p, hint)
		case rightClick || escape:
			s.returnDragged(p)
		}
		return
	}

	if s.HoverGridX >= 0 && inpututil.IsKeyJustPressed(ebiten.KeyD) {
		if it := p.DropFromInventory(s.HoverGridX, s.HoverGridY, 1); it != nil && drop != nil {
			drop(it)
		}
	}

	if leftClick {
		if s.updateAttributes(p, pt) {
			return
		}
		if s.HoverGridX >= 0 {
			if it := p.Inventory.Grid[s.HoverGridY][s.HoverGridX]; it != nil {
				s.Dragging, s.DragItem = true, it
				s.DragFromX, s.DragFromY = s.HoverGridX, s.HoverGridY
				s.DragFromSlot = ""
				p.Inventory.Grid[s.DragFromY][s.DragFromX] = nil
			}
		} else if s.hoverSlot != "" {
			if it := p.Equipment[s.hoverSlot]; it != nil {
				s.Dragging, s.DragItem = true, it
				s.DragFromX, s.DragFromY = -1, -1
				s.DragFromSlot = s.hoverSlot
				p.Equipment[s.hoverSlot] = nil
				if it.OnUnequip != nil {
					it.OnUnequip(p)
				}
				p.RecalculateStats()
				p.RefreshAbilities()
			}
		}
	}

	if rightClick {
		if s.HoverGridX >= 0 {
			if it := p.Inventory.Grid[s.HoverGridY][s.HoverGridX]; it != nil {
				s.openMenu(mx, my)
				s.menuTargetX, s.menuTargetY = s.HoverGridX, s.HoverGridY
				s.menuSlot = ""
				s.menuOpts = s.menuOpts[:0]
				if it.Equippable {
					s.menuOpts = append(s.menuOpts, "Equip")
				}
				s.menuOpts = append(s.menuOpts, "Drop", "Destroy")
			}
		} else if s.hoverSlot != "" && p.Equipment[s.hoverSlot] != nil {
			s.openMenu(mx, my)
			s.menuSlot = s.hoverSlot
			s.menuTargetX, s.menuTargetY = -1, -1
			s.menuOpts = append(s.menuOpts[:0], "Unequip", "Drop", "Destroy")
		}
	}

	if escape {
		s.Close()
	}
}

func (s *InventoryScreen) openMenu(mx, my int) {
	s.menuActive = true
	s.menuHover = -1
	// Keep the menu on screen.
	if mx+124 > s.sw {
		mx = s.sw - 124
	}
	if my+84 > s.sh {
		my = s.sh - 84
	}
	s.menuPos = image.Pt(mx, my)
}

// dropDragged places the item in hand on whatever is under the cursor, or
// puts it back if that is nowhere it can go.
func (s *InventoryScreen) dropDragged(p *entities.Player, hint func(string)) {
	it := s.DragItem
	fromSlot := s.DragFromSlot
	switch {
	case s.HoverGridX >= 0:
		dest := p.Inventory.Grid[s.HoverGridY][s.HoverGridX]
		switch {
		case dest == nil:
			p.Inventory.Grid[s.HoverGridY][s.HoverGridX] = it
		case fromSlot != "":
			// Worn item dropped on an occupied cell: it goes back on.
			s.wear(p, fromSlot, it)
		case dest.ID == it.ID && dest.Stackable && dest.Count < dest.MaxStack:
			space := dest.MaxStack - dest.Count
			if it.Count <= space {
				dest.Count += it.Count
			} else {
				dest.Count = dest.MaxStack
				it.Count -= space
				p.Inventory.Grid[s.DragFromY][s.DragFromX] = it
			}
		default:
			p.Inventory.Grid[s.DragFromY][s.DragFromX] = dest
			p.Inventory.Grid[s.HoverGridY][s.HoverGridX] = it
		}
	case s.hoverSlot != "" && fromSlot != "":
		if s.hoverSlot == fromSlot || p.Equipment[s.hoverSlot] == nil {
			s.wear(p, s.hoverSlot, it)
		} else {
			s.wear(p, fromSlot, it)
		}
	case s.hoverSlot != "":
		p.Inventory.Grid[s.DragFromY][s.DragFromX] = it
		if !p.Equip(s.hoverSlot, s.DragFromX, s.DragFromY) && hint != nil {
			hint("Cannot equip")
		}
	default:
		s.returnDragged(p)
		return
	}
	s.Dragging = false
	s.DragItem = nil
	s.DragFromSlot = ""
}

// attrPtr returns the stored (unmodified) value of an attribute.
func attrPtr(p *entities.Player, key string) *int {
	switch key {
	case "str":
		return &p.Stats.Strength
	case "int":
		return &p.Stats.Intelligence
	case "vit":
		return &p.Stats.Vitality
	case "dex":
		return &p.Stats.Dexterity
	case "luck":
		return &p.Stats.Luck
	}
	return nil
}

// updateAttributes handles a click on an attribute's + or - button.
func (s *InventoryScreen) updateAttributes(p *entities.Player, pt image.Point) bool {
	for i, a := range charAttrs {
		_, plus, minus := s.attrRow(i)
		v := attrPtr(p, a.key)
		switch {
		case pt.In(plus):
			if p.UnspentPoints > 0 {
				*v++
				p.UnspentPoints--
				p.RecalculateStats()
			}
			return true
		case pt.In(minus):
			if *v > 1 {
				*v--
				p.UnspentPoints++
				p.RecalculateStats()
			}
			return true
		}
	}
	return false
}

func attrEffect(key string, eff entities.BaseStats) string {
	switch key {
	case "str":
		return fmt.Sprintf("+%d melee damage", eff.Strength*2)
	case "int":
		return fmt.Sprintf("+%d spell power, +%d mana", eff.Intelligence/2, eff.Intelligence*5)
	case "vit":
		return fmt.Sprintf("+%d life, %.1f%% armor", eff.Vitality*5, min(40.0, float64(eff.Vitality)*0.5))
	case "dex":
		return fmt.Sprintf("%d%% faster cooldowns", min(30, eff.Dexterity))
	case "luck":
		return fmt.Sprintf("+%d%% drop quality", eff.Luck*3)
	}
	return ""
}

func attrValue(key string, st entities.BaseStats) int {
	switch key {
	case "str":
		return st.Strength
	case "int":
		return st.Intelligence
	case "vit":
		return st.Vitality
	case "dex":
		return st.Dexterity
	case "luck":
		return st.Luck
	}
	return 0
}

// Draw renders the character screen.
func (s *InventoryScreen) Draw(dst *ebiten.Image, p *entities.Player) {
	if !s.Active || p == nil || p.Inventory == nil {
		return
	}
	s.sw, s.sh = dst.Bounds().Dx(), dst.Bounds().Dy()
	mx, my := ebiten.CursorPosition()
	pt := image.Pt(mx, my)

	skin.Veil(dst, 0.5)
	win := s.window()
	skin.PanelTitled(dst, win, "Character")

	s.drawHero(dst, p, pt)
	s.drawDoll(dst, p)
	s.drawPack(dst, p)

	skin.RulePlain(dst, win.Min.X+18, win.Max.Y-40, win.Dx()-36)
	skin.HintsCentered(dst, (win.Min.X+win.Max.X)/2, win.Max.Y-30,
		"Drag", "Move or equip", "Right-click", "Options", "D", "Drop", "Esc", "Close")

	// Tooltip for whatever is under the cursor.
	if !s.menuActive && !s.confirmActive && !s.Dragging {
		var it *items.Item
		if s.HoverGridX >= 0 && s.HoverGridY >= 0 {
			it = p.Inventory.Grid[s.HoverGridY][s.HoverGridX]
		} else if s.hoverSlot != "" {
			it = p.Equipment[s.hoverSlot]
		}
		if it != nil {
			DrawItemTooltip(dst, it, mx+18, my+18)
		}
	}

	if s.Dragging && s.DragItem != nil {
		drawItemIcon(dst, s.DragItem, image.Rect(mx-34, my-34, mx+34, my+34), 0.9)
	}

	if s.menuActive {
		box := image.Rect(s.menuPos.X, s.menuPos.Y, s.menuPos.X+120, s.menuPos.Y+8+len(s.menuOpts)*24)
		skin.PanelLite(dst, box, skin.Bronze)
		for i, opt := range s.menuOpts {
			r := s.menuRow(i)
			clr := skin.Parchment
			if opt == "Destroy" {
				clr = skin.Bad
			}
			if i == s.menuHover {
				skin.SelectRow(dst, r.Inset(2))
				if opt != "Destroy" {
					clr = skin.GoldBright
				}
			}
			skin.Text(dst, opt, skin.Body, r.Min.X+12, r.Min.Y+4, clr)
		}
	}

	if s.confirmActive {
		skin.Veil(dst, 0.35)
		box, yes, no := s.confirmRects()
		skin.Panel(dst, box)
		for i, ln := range s.confirmLines() {
			skin.TextCentered(dst, ln, skin.Body, (box.Min.X+box.Max.X)/2, box.Min.Y+20+i*skin.LineHeight(skin.Body), skin.Parchment)
		}
		skin.Button(dst, yes, "Destroy", s.confirmHover == 0, false)
		skin.Button(dst, no, "Keep", s.confirmHover == 1, false)
	}
}

func paneLabel(dst *ebiten.Image, r image.Rectangle, label string) {
	skin.Text(dst, label, skin.Label, r.Min.X, r.Min.Y, skin.Gold)
	lw := skin.Width(label, skin.Label)
	skin.GradientH(dst, image.Rect(r.Min.X+lw+10, r.Min.Y+10, r.Max.X, r.Min.Y+11), skin.GoldDim, skin.Alpha(skin.GoldDim, 0))
}

func (s *InventoryScreen) drawHero(dst *ebiten.Image, p *entities.Player, pt image.Point) {
	h := s.heroPane()
	paneLabel(dst, h, "Hero")
	y := h.Min.Y + charLabelH

	// Portrait.
	portrait := image.Rect(h.Min.X, y, h.Min.X+96, y+96)
	skin.Inset(dst, portrait)
	skin.GradientV(dst, portrait.Inset(1), color.NRGBA{60, 44, 30, 120}, color.NRGBA{10, 8, 10, 0})
	if p.Sprite != nil {
		b := p.Sprite.Bounds()
		scale := float64(portrait.Dx()-8) / float64(max(b.Dx(), b.Dy()))
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(portrait.Min.X)+(float64(portrait.Dx())-float64(b.Dx())*scale)/2,
			float64(portrait.Min.Y)+(float64(portrait.Dy())-float64(b.Dy())*scale)/2)
		dst.DrawImage(p.Sprite, &op)
	}

	// Name, level, experience.
	tx := portrait.Max.X + 14
	name := p.Name
	if name == "" {
		name = "Wanderer"
	}
	skin.Text(dst, skin.Fit(name, skin.Heading, h.Max.X-tx), skin.Heading, tx, y-2, skin.GoldBright)
	skin.Text(dst, fmt.Sprintf("Level %d", p.Level), skin.Body, tx, y+26, skin.Parchment)
	need := progression.EXPToLevel(p.Level)
	frac := 0.0
	if need > 0 {
		frac = float64(p.EXP) / float64(need)
	}
	skin.Text(dst, "Experience", skin.Small, tx, y+52, skin.Dim)
	skin.TextRight(dst, fmt.Sprintf("%d / %d", p.EXP, need), skin.Small, h.Max.X, y+52, skin.Dim)
	skin.Bar(dst, image.Rect(tx, y+70, h.Max.X, y+80), frac, skin.Gold)

	// Life and mana.
	y += 96 + 12
	vital := func(label string, cur, maxV int, fill color.NRGBA) {
		skin.Text(dst, label, skin.Small, h.Min.X, y, skin.Dim)
		f := 0.0
		if maxV > 0 {
			f = float64(cur) / float64(maxV)
		}
		bar := image.Rect(h.Min.X+44, y+1, h.Max.X, y+15)
		skin.Bar(dst, bar, f, fill)
		skin.TextCentered(dst, fmt.Sprintf("%d / %d", cur, maxV), skin.Small, (bar.Min.X+bar.Max.X)/2, y, skin.Parchment)
		y += 22
	}
	vital("Life", p.HP, p.MaxHP, color.NRGBA{176, 30, 26, 255})
	vital("Mana", p.Mana, p.MaxMana, color.NRGBA{40, 84, 190, 255})
	y += 8

	// Attributes.
	skin.Text(dst, "Attributes", skin.Label, h.Min.X, y, skin.Gold)
	if p.UnspentPoints > 0 {
		word := "points"
		if p.UnspentPoints == 1 {
			word = "point"
		}
		skin.TextRight(dst, fmt.Sprintf("%d %s to spend", p.UnspentPoints, word), skin.Small, h.Max.X, y+3, skin.GoldBright)
	}
	eff := p.EffectiveStats()
	for i, a := range charAttrs {
		row, plus, minus := s.attrRow(i)
		base, total := attrValue(a.key, p.Stats), attrValue(a.key, eff)
		skin.Text(dst, a.name, skin.Body, row.Min.X, row.Min.Y, skin.Parchment)
		valClr := skin.Parchment
		if total > base {
			valClr = skin.Good
		} else if total < base {
			valClr = skin.Bad
		}
		skin.TextRight(dst, fmt.Sprintf("%d", total), skin.Bold, minus.Min.X-10, row.Min.Y, valClr)
		skin.Text(dst, attrEffect(a.key, eff), skin.Small, row.Min.X, row.Min.Y+17, skin.Dim)
		skin.Button(dst, minus, "-", pt.In(minus), base <= 1)
		skin.Button(dst, plus, "+", pt.In(plus), p.UnspentPoints <= 0)
	}
}

func (s *InventoryScreen) drawDoll(dst *ebiten.Image, p *entities.Player) {
	d := s.dollPane()
	paneLabel(dst, d, "Equipment")
	for _, slot := range entities.EquipmentSlotOrder {
		r := s.slotRect(slot)
		if r.Empty() {
			continue
		}
		it := p.Equipment[slot]
		hot := slot == s.hoverSlot && !s.menuActive && !s.confirmActive
		drawSocket(dst, r, it, hot)
		if it == nil {
			skin.TextCentered(dst, dollLabel[slot], skin.Small, (r.Min.X+r.Max.X)/2, r.Min.Y+(r.Dy()-skin.LineHeight(skin.Small))/2, skin.Faint)
		}
	}
}

func (s *InventoryScreen) drawPack(dst *ebiten.Image, p *entities.Player) {
	pane := s.packPane()
	paneLabel(dst, pane, "Pack")
	for gy := 0; gy < p.Inventory.Height; gy++ {
		for gx := 0; gx < p.Inventory.Width; gx++ {
			hot := gx == s.HoverGridX && gy == s.HoverGridY && !s.menuActive && !s.confirmActive
			drawSocket(dst, s.cellRect(gx, gy), p.Inventory.Grid[gy][gx], hot)
		}
	}
	// Gold, under the grid.
	last := s.cellRect(0, p.Inventory.Height-1)
	y := last.Max.Y + 14
	skin.Circle(dst, float32(pane.Min.X+8), float32(y+9), 7, skin.BronzeDark)
	skin.Circle(dst, float32(pane.Min.X+8), float32(y+8), 6, skin.Gold)
	skin.Circle(dst, float32(pane.Min.X+6), float32(y+6), 2, skin.GoldBright)
	skin.Text(dst, fmt.Sprintf("%d", p.Gold), skin.Bold, pane.Min.X+22, y, skin.GoldBright)
	skin.Text(dst, "gold", skin.Small, pane.Min.X+26+skin.Width(fmt.Sprintf("%d", p.Gold), skin.Bold), y+2, skin.Dim)
}

// drawSocket draws a slot and the item in it.
func drawSocket(dst *ebiten.Image, r image.Rectangle, it *items.Item, hot bool) {
	rim := skin.Alpha(skin.GoldDim, 0.75)
	if it != nil {
		q := QualityColor(it.Quality)
		rim = color.NRGBA{q.R, q.G, q.B, 255}
	}
	skin.Slot(dst, r, rim, hot)
	if it == nil {
		return
	}
	drawItemIcon(dst, it, r, 1)
	if it.Count > 1 {
		skin.TextRight(dst, fmt.Sprintf("%d", it.Count), skin.Small, r.Max.X-5, r.Max.Y-17, skin.Parchment)
	}
}

// drawItemIcon draws an item's icon centred in r, or its name if it has none.
func drawItemIcon(dst *ebiten.Image, it *items.Item, r image.Rectangle, alpha float32) {
	if it.Icon == nil {
		for i, ln := range skin.Wrap(it.Name, skin.Small, r.Dx()-8) {
			if i > 2 {
				break
			}
			skin.Text(dst, ln, skin.Small, r.Min.X+5, r.Min.Y+5+i*14, skin.Parchment)
		}
		return
	}
	skin.Icon(dst, it.Icon, r.Inset(6), alpha)
}

func autoSlot(p *entities.Player, it *items.Item) string {
	switch it.Type {
	case items.ItemWeapon:
		return "Weapon"
	case items.ItemArmor:
		return "Chest"
	}
	for _, slot := range entities.EquipmentSlotOrder {
		if p.Equipment[slot] == nil {
			return slot
		}
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
