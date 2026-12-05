package hud

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"dungeoneer/constants"
	"dungeoneer/items"
	"dungeoneer/ui/skin"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// StatusEffectDisplay is the display model for one active effect.
type StatusEffectDisplay struct {
	TypeChar string // single char abbreviation
	Color    color.NRGBA
	Duration float64
}

// SkillSlot represents a single skill slot in the HUD.
type SkillSlot struct {
	Icon        *ebiten.Image
	Cooldown    float64
	MaxCooldown float64 // set on activation; used for radial sweep fraction
	ManaCost    int
	Active      bool // true if this slot has an ability assigned
	Enabled     bool // false if player lacks mana to cast
	Name        string
	Locked      bool // true if sealed/chained

	// Casino-style engagement animation timers (all count down to 0).
	FlashTimer float64 // activation glow (starts at 0.35 on skill fire)
	ReadyFlash float64 // gold ready-pulse (starts at 0.5 when cd expires)

	// Active buff duration bar (shadow, root, taunt, burn).
	DurationTimer float64
	MaxDuration   float64
	DurationColor color.NRGBA
}

// HUD renders a bottom-screen interface similar to classic action RPGs.
type HUD struct {
	HealthPercent float64
	ManaPercent   float64
	PlayerMana    int
	// Current and maximum life and mana, shown as numbers over the orbs.
	// Zero maximums hide the numbers.
	Health, HealthMax int
	ManaMax           int
	DashCharges       int
	DashCooldown      float64
	DashEnabled       bool // true if player has dash ability
	GrappleEnabled    bool // true if player has grapple ability
	ExpCurrent        int
	ExpNeeded         int
	Gold              int
	SkillSlots        [6]SkillSlot
	ActiveSkill       int

	// Kill streak counter and pulse animation.
	KillStreak  int
	StreakPulse float64 // counts down from 0.3 on each new kill

	// ActiveSets holds the current set bonus state for display in the equipment screen.
	// Updated by the game layer whenever equipment changes.
	ActiveSets []items.ActiveSetBonus

	OrbFrame      *ebiten.Image
	HUDBackground *ebiten.Image

	orbSize    int
	orbs       *orbArt       // pre-rendered orb layers, built on first draw
	whitePixel *ebiten.Image // 1×1 white; reused for DrawTriangles fills
	animT      float64       // seconds, drives the low-life pulse

	// Scratch buffers so drawing an orb does not allocate.
	orbV [4]ebiten.Vertex
	orbI [6]uint16

	// 9D fields
	Minimap       *Minimap
	CurrentFloor  int
	TotalFloors   int
	BiomeName     string // e.g. "Crypt", "Moss"
	StatusEffects []StatusEffectDisplay
}

// New creates a HUD with default sizes.
func New() *HUD {
	h := &HUD{
		orbSize:       96,
		Minimap:       &Minimap{},
		StatusEffects: make([]StatusEffectDisplay, 0, 8),
	}
	h.initOrbResources()
	return h
}

func (h *HUD) initOrbResources() {
	if h.whitePixel == nil {
		h.whitePixel = ebiten.NewImage(1, 1)
		h.whitePixel.Fill(color.White)
	}
}

// SyncSkillCooldown sets the cooldown for slot i and triggers a ready-flash
// when the cooldown transitions from active to zero (the GW2 "ding" moment).
func (h *HUD) SyncSkillCooldown(i int, cd float64) {
	if i < 0 || i >= len(h.SkillSlots) {
		return
	}
	prev := h.SkillSlots[i].Cooldown
	h.SkillSlots[i].Cooldown = cd
	if prev > 0.02 && cd <= 0.02 && h.SkillSlots[i].Active {
		h.SkillSlots[i].ReadyFlash = 0.5
	}
}

// TickAnimations decrements animation-only timers (flash, pulse, streak).
// Call this from the game Update loop — NOT from Draw.
func (h *HUD) TickAnimations(dt float64) {
	h.animT += dt
	for i := range h.SkillSlots {
		if h.SkillSlots[i].FlashTimer > 0 {
			h.SkillSlots[i].FlashTimer -= dt
			if h.SkillSlots[i].FlashTimer < 0 {
				h.SkillSlots[i].FlashTimer = 0
			}
		}
		if h.SkillSlots[i].ReadyFlash > 0 {
			h.SkillSlots[i].ReadyFlash -= dt
			if h.SkillSlots[i].ReadyFlash < 0 {
				h.SkillSlots[i].ReadyFlash = 0
			}
		}
	}
	if h.StreakPulse > 0 {
		h.StreakPulse -= dt
		if h.StreakPulse < 0 {
			h.StreakPulse = 0
		}
	}
}

// Update decrements any cooldown timers and handles minimap toggle.
func (h *HUD) Update(dt float64) {
	if h.DashCooldown > 0 {
		h.DashCooldown -= dt
		if h.DashCooldown < 0 {
			h.DashCooldown = 0
		}
	}
	for i := range h.SkillSlots {
		if h.SkillSlots[i].Cooldown > 0 {
			h.SkillSlots[i].Cooldown -= dt
			if h.SkillSlots[i].Cooldown < 0 {
				h.SkillSlots[i].Cooldown = 0
			}
		}
	}
	if h.Minimap != nil {
		h.Minimap.ToggleOnKeyPress()
	}
}

// Layout of the bottom bar.
const (
	hudMargin  = 14
	hudSlot    = 64
	hudSlotGap = 8
	hudBeltPad = 12
)

// Draw renders the HUD anchored to the bottom of the screen.
func (h *HUD) Draw(screen *ebiten.Image, w, hgt int) {
	if h.orbs == nil || h.orbs.size != h.orbSize {
		h.orbs = newOrbArt(h.orbSize)
	}

	if h.HUDBackground != nil {
		bw, bh := h.HUDBackground.Size()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64((w-bw)/2), float64(hgt-bh))
		screen.DrawImage(h.HUDBackground, op)
	}

	y := hgt - h.orbSize - hudMargin
	lifeX, manaX := hudMargin, w-h.orbSize-hudMargin
	h.drawOrb(screen, lifeX, y, h.HealthPercent, h.orbs.life, h.HealthPercent < 0.3 && h.HealthPercent > 0)
	h.drawOrb(screen, manaX, y, h.ManaPercent, h.orbs.mana, false)
	if h.HealthMax > 0 {
		skin.TextCentered(screen, fmt.Sprintf("%d / %d", h.Health, h.HealthMax), skin.Small, lifeX+h.orbSize/2, y-20, skin.Parchment)
	}
	if h.ManaMax > 0 {
		skin.TextCentered(screen, fmt.Sprintf("%d / %d", h.PlayerMana, h.ManaMax), skin.Small, manaX+h.orbSize/2, y-20, skin.Parchment)
	}

	h.drawGold(screen, w, hgt)
	h.drawSkillBar(screen, w, hgt)

	// Floor indicator (top-left, below the debug FPS line).
	if h.CurrentFloor > 0 {
		biome := h.BiomeName
		if biome == "" {
			biome = "Dungeon"
		}
		floor := fmt.Sprintf("Floor %d / %d", h.CurrentFloor, h.TotalFloors)
		skin.Text(screen, floor, skin.Label, 14, 22, skin.Gold)
		skin.Text(screen, biome, skin.Small, 14+skin.Width(floor, skin.Label)+10, 25, skin.Dim)
	}

	// Status effects: a row of chips under the floor indicator.
	if len(h.StatusEffects) > 0 {
		ex, ey := 14, 46
		for _, eff := range h.StatusEffects {
			label := eff.TypeChar
			if eff.Duration > 0 {
				label = fmt.Sprintf("%s %.1f", eff.TypeChar, eff.Duration)
			}
			cw := skin.Width(label, skin.Small) + 14
			clr := color.NRGBA{eff.Color.R, eff.Color.G, eff.Color.B, 255}
			skin.PanelLite(screen, image.Rect(ex, ey, ex+cw, ey+20), clr)
			skin.Text(screen, label, skin.Small, ex+7, ey+3, skin.Mix(clr, skin.Parchment, 0.5))
			ex += cw + 6
		}
	}
}

func (h *HUD) drawSkillBar(screen *ebiten.Image, w, hgt int) {
	slot := hudSlot
	pad := hudSlotGap
	barW := slot*6 + pad*5
	x := (w - barW) / 2
	y := hgt - slot - hudMargin - hudBeltPad

	// The belt the sockets sit in.
	belt := image.Rect(x-hudBeltPad, y-hudBeltPad, x+barW+hudBeltPad, y+slot+hudBeltPad)
	skin.Panel(screen, belt)

	for i := 0; i < 6; i++ {
		sx := x + i*(slot+pad)
		s := h.SkillSlots[i]
		socket := image.Rect(sx-2, y-2, sx+slot+2, y+slot+2)
		keyLabel := string(rune('1' + i))

		if !s.Active {
			skin.Slot(screen, socket, skin.Alpha(skin.GoldDim, 0.5), false)
			skin.Text(screen, keyLabel, skin.Small, sx+4, y+2, skin.Faint)
			continue
		}

		rim := skin.Bronze
		switch {
		case i == h.ActiveSkill:
			rim = skin.GoldBright
		case s.Cooldown > 0:
			rim = skin.GoldDim
		}
		skin.Slot(screen, socket, rim, false)

		// Icon.
		if ic := s.Icon; ic != nil {
			var cs ebiten.ColorScale
			if !s.Enabled {
				// Not enough mana: drained of colour toward blue.
				cs.Scale(0.32, 0.36, 0.55, 1)
			}
			if s.Locked {
				cs.Scale(0.3, 0.3, 0.3, 1)
			}
			skin.IconTinted(screen, ic, image.Rect(sx, y, sx+slot, y+slot).Inset(6), cs)
		}

		// Radial clock-sweep cooldown overlay.
		if s.Cooldown > 0 && s.MaxCooldown > 0 {
			frac := s.Cooldown / s.MaxCooldown
			if frac > 1 {
				frac = 1
			}
			h.drawCooldownSweep(screen, sx, y, slot, frac)
			skin.TextCentered(screen, fmt.Sprintf("%.1f", s.Cooldown), skin.Bold, sx+slot/2, y+slot/2-9, skin.Parchment)
		}

		// Near-miss throb: last 0.5 s → pulsing amber border (slot machine "almost").
		if s.Cooldown > 0 && s.Cooldown < 0.5 {
			phase := s.Cooldown / 0.5 // 1→0 as we approach ready
			pulse := 0.5 + 0.5*math.Sin(phase*math.Pi*10)
			a8 := uint8(120 + int(135*pulse))
			g8 := uint8(100 + int(120*float64(1-phase)))
			skin.Outline(screen, socket, 2, color.NRGBA{255, g8, 0, a8})
		}

		// Ready-flash: gold burst for 0.5 s after skill comes off cooldown.
		if s.ReadyFlash > 0 {
			t := s.ReadyFlash / 0.5
			skin.Outline(screen, socket.Inset(-2), 3, skin.Alpha(skin.GoldBright, 0.5+0.5*t))
			skin.Fill(screen, image.Rect(sx, y, sx+slot, y+slot), skin.Alpha(skin.GoldBright, 0.25*t))
		}

		// Activation flash: warm gold overlay for 0.35 s after the skill fires.
		if s.FlashTimer > 0 {
			skin.Fill(screen, image.Rect(sx, y, sx+slot, y+slot), color.NRGBA{255, 210, 50, uint8(160 * (s.FlashTimer / 0.35))})
		}

		// Duration bar: thin coloured strip at bottom of icon for active buffs.
		if s.DurationTimer > 0 && s.MaxDuration > 0 {
			frac := s.DurationTimer / s.MaxDuration
			if frac > 1 {
				frac = 1
			}
			skin.Bar(screen, image.Rect(sx, y+slot-6, sx+slot, y+slot), frac, s.DurationColor)
		}

		// Locked: red diagonal cross.
		if s.Locked {
			skin.Fill(screen, image.Rect(sx, y, sx+slot, y+slot), color.NRGBA{50, 0, 0, 120})
			vector.StrokeLine(screen, float32(sx+6), float32(y+6), float32(sx+slot-6), float32(y+slot-6), 3, color.RGBA{220, 40, 40, 220}, true)
			vector.StrokeLine(screen, float32(sx+slot-6), float32(y+6), float32(sx+6), float32(y+slot-6), 3, color.RGBA{220, 40, 40, 220}, true)
		}

		// Key, top left; mana cost, bottom right.
		skin.Text(screen, keyLabel, skin.Small, sx+4, y+2, skin.GoldBright)
		if s.ManaCost > 0 {
			costClr := skin.Mana
			if !s.Enabled {
				costClr = skin.Bad
			}
			skin.TextRight(screen, fmt.Sprintf("%d", s.ManaCost), skin.Small, sx+slot-4, y+slot-16, costClr)
		}
	}

	h.drawEXPBar(screen, belt)
	above := belt.Min.Y - 12
	if h.DashEnabled {
		h.drawDashCharges(screen, w/2, above-12)
		above -= 26
	}
	if h.KillStreak > 0 {
		h.drawKillStreak(screen, w/2, above-20)
	}
}

// drawCooldownSweep renders a GW2-style radial dark overlay over a skill icon.
// frac=1 means just activated (full sweep); frac=0 means ready (no overlay).
// The arc starts at 12 o'clock and sweeps clockwise.
func (h *HUD) drawCooldownSweep(screen *ebiten.Image, x, y, size int, frac float64) {
	if frac <= 0 {
		return
	}
	if frac > 1 {
		frac = 1
	}
	cx := float32(x + size/2)
	cy := float32(y + size/2)
	r := float32(size) // large enough to reach the corners; clipped below

	startAngle := float32(-math.Pi / 2) // 12 o'clock
	endAngle := startAngle + float32(frac*2*math.Pi)

	var path vector.Path
	path.MoveTo(cx, cy)
	path.LineTo(cx, cy-r) // start at 12 o'clock
	path.Arc(cx, cy, r, startAngle, endAngle, vector.Clockwise)
	path.Close()

	vs, is := path.AppendVerticesAndIndicesForFilling(nil, nil)
	for i := range vs {
		vs[i].SrcX = 1
		vs[i].SrcY = 1
		vs[i].ColorR = 0
		vs[i].ColorG = 0
		vs[i].ColorB = 0
		vs[i].ColorA = 0.68
	}
	if h.whitePixel == nil {
		h.whitePixel = ebiten.NewImage(1, 1)
		h.whitePixel.Fill(color.White)
	}
	op := &ebiten.DrawTrianglesOptions{}
	op.FillRule = ebiten.FillRuleNonZero
	// Clip the wedge to the icon so the sweep fills the square socket.
	clip := screen.SubImage(image.Rect(x, y, x+size, y+size)).(*ebiten.Image)
	clip.DrawTriangles(vs, is, h.whitePixel, op)
}

// drawKillStreak renders a kill-streak counter above the skill bar.
// Color and scale escalate to reward sustained pressure (Vampire Survivors-style combo).
func (h *HUD) drawKillStreak(screen *ebiten.Image, cx, y int) {
	var clr color.NRGBA
	switch {
	case h.KillStreak >= 10:
		clr = color.NRGBA{255, 60, 50, 255} // red: carnage tier
	case h.KillStreak >= 5:
		clr = color.NRGBA{255, 130, 20, 255} // orange: rampage
	case h.KillStreak >= 3:
		clr = color.NRGBA{255, 214, 60, 255} // gold: on fire
	default:
		clr = skin.Parchment
	}

	label := fmt.Sprintf("x%d Streak", h.KillStreak)
	tw := skin.Width(label, skin.Label)
	if h.KillStreak >= 3 {
		skin.PanelLite(screen, image.Rect(cx-tw/2-10, y-3, cx+tw/2+10, y+21), skin.Alpha(clr, 0.6))
	}
	// Flash toward white on a new kill.
	if h.StreakPulse > 0 {
		clr = skin.Mix(clr, color.NRGBA{255, 255, 255, 255}, h.StreakPulse/0.3)
	}
	skin.TextCentered(screen, label, skin.Label, cx, y, clr)
}

// drawDashCharges draws one diamond per dash charge, centred on cx.
func (h *HUD) drawDashCharges(screen *ebiten.Image, cx, y int) {
	const pitch = 20
	total := constants.MaxDashCharges
	start := cx - (total-1)*pitch/2
	for i := 0; i < total; i++ {
		px := float32(start + i*pitch)
		skin.Diamond(screen, px, float32(y), 8, color.NRGBA{0, 0, 0, 220})
		if i < h.DashCharges {
			skin.Diamond(screen, px, float32(y), 6, color.NRGBA{176, 96, 255, 255})
		} else {
			skin.Diamond(screen, px, float32(y), 6, color.NRGBA{40, 30, 52, 255})
		}
	}
	if h.DashCharges < total {
		skin.Text(screen, fmt.Sprintf("%.1fs", h.DashCooldown), skin.Small, start+(total-1)*pitch+14, y-8, skin.Dim)
	}
}

// drawEXPBar draws the experience bar along the top edge of the belt.
func (h *HUD) drawEXPBar(screen *ebiten.Image, belt image.Rectangle) {
	if h.ExpNeeded <= 0 {
		return
	}
	bar := image.Rect(belt.Min.X+10, belt.Min.Y-5, belt.Max.X-10, belt.Min.Y+3)
	skin.Bar(screen, bar, float64(h.ExpCurrent)/float64(h.ExpNeeded), skin.Gold)
	// Tenth marks.
	for i := 1; i < 10; i++ {
		tx := bar.Min.X + bar.Dx()*i/10
		skin.Fill(screen, image.Rect(tx, bar.Min.Y+1, tx+1, bar.Max.Y-1), color.NRGBA{0, 0, 0, 150})
	}
}

func (h *HUD) drawGold(screen *ebiten.Image, w, hgt int) {
	txt := fmt.Sprintf("%d", h.Gold)
	tw := skin.Width(txt, skin.Bold)
	// Left of the mana orb, on the floor line.
	right := w - h.orbSize - hudMargin - 16
	y := hgt - hudMargin - 22
	skin.TextRight(screen, txt, skin.Bold, right, y, skin.GoldBright)
	cx := float32(right - tw - 12)
	skin.Circle(screen, cx, float32(y+10), 7, skin.BronzeDark)
	skin.Circle(screen, cx, float32(y+9), 6, skin.Gold)
	skin.Circle(screen, cx-2, float32(y+7), 2, skin.GoldBright)
}

// DrawSetBonusPanel renders an overlay panel listing active (and partial) set bonuses.
// Call this when the inventory/equipment screen is open, passing the screen top-left
// anchor (sx, sy) for where the panel should appear.
func (h *HUD) DrawSetBonusPanel(screen *ebiten.Image, sx, sy int) {
	if len(h.ActiveSets) == 0 {
		return
	}
	const (
		lineH  = 18
		padX   = 10
		padY   = 8
		panelW = 240
	)

	panelH := padY*2 + lineH + len(h.ActiveSets)*lineH*2
	skin.PanelLite(screen, image.Rect(sx, sy, sx+panelW, sy+panelH), skin.Bronze)

	cy := sy + padY
	skin.Text(screen, "Set Bonuses", skin.Label, sx+padX, cy-2, skin.Gold)
	cy += lineH

	for _, s := range h.ActiveSets {
		pip := fmt.Sprintf("%s (%d/%d)", s.SetName, s.PiecesOwned, s.PiecesTotal)
		pipClr := skin.Dim
		var statusLine string
		if s.Tier.PiecesRequired > 0 {
			pipClr = skin.Good
			if s.Tier.BonusAbility != "" {
				statusLine = "+" + s.Tier.BonusAbility
			}
		} else {
			// Find the next tier requirement from the registry.
			for _, set := range items.SetRegistry {
				if set.ID == s.SetID {
					for _, b := range set.Bonuses {
						if s.PiecesOwned < b.PiecesRequired {
							statusLine = fmt.Sprintf("Need %d/%d pieces", b.PiecesRequired, s.PiecesTotal)
							break
						}
					}
					break
				}
			}
		}
		skin.Text(screen, pip, skin.Body, sx+padX, cy, pipClr)
		cy += lineH
		if statusLine != "" {
			skin.Text(screen, statusLine, skin.Small, sx+padX+10, cy, skin.Dim)
		}
		cy += lineH
	}
}

// orbArt holds the layers an orb is built from. They are computed once, pixel
// by pixel, so the sphere, its glass and its rim are smooth at any size.
type orbArt struct {
	size  int
	rim   int           // width of the metal ring around the glass, in pixels
	back  *ebiten.Image // the empty glass
	life  *ebiten.Image // the liquid, a shaded sphere
	mana  *ebiten.Image
	glass *ebiten.Image // highlight and inner shadow over the liquid
	ring  *ebiten.Image // the metal ring; (size+2*rim) square
	glow  *ebiten.Image // soft red halo for low life; same size as ring
}

func newOrbArt(size int) *orbArt {
	a := &orbArt{size: size, rim: 7}
	r := float64(size) / 2

	sphere := func(shade func(dx, dy, d, z float64) (cr, cg, cb, ca float64)) *ebiten.Image {
		pix := make([]byte, size*size*4)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				dx, dy := (float64(x)+0.5-r)/r, (float64(y)+0.5-r)/r
				d := math.Hypot(dx, dy)
				edge := (1 - d) * r // pixels inside the edge
				if edge <= 0 {
					continue
				}
				if edge > 1 {
					edge = 1
				}
				z := math.Sqrt(math.Max(0, 1-d*d))
				cr, cg, cb, ca := shade(dx, dy, d, z)
				ca *= edge
				i := (y*size + x) * 4
				pix[i] = to8(cr * ca)
				pix[i+1] = to8(cg * ca)
				pix[i+2] = to8(cb * ca)
				pix[i+3] = to8(ca)
			}
		}
		img := ebiten.NewImage(size, size)
		img.WritePixels(pix)
		return img
	}
	liquid := func(base, bright [3]float64) *ebiten.Image {
		return sphere(func(dx, dy, d, z float64) (float64, float64, float64, float64) {
			// Dark at the rim, glowing toward the middle, lit from the top left.
			body := 0.22 + 0.60*z
			light := math.Max(0, -dx*0.45-dy*0.55+z*0.55)
			light = light * light * 0.55
			// A little depth: darker toward the bottom.
			body *= 1 - 0.22*math.Max(0, dy)
			return base[0]*body + bright[0]*light,
				base[1]*body + bright[1]*light,
				base[2]*body + bright[2]*light, 1
		})
	}
	a.life = liquid([3]float64{0.80, 0.05, 0.04}, [3]float64{1.0, 0.45, 0.35})
	a.mana = liquid([3]float64{0.08, 0.20, 0.86}, [3]float64{0.50, 0.70, 1.0})
	a.back = sphere(func(dx, dy, d, z float64) (float64, float64, float64, float64) {
		v := 0.03 + 0.05*z
		return v * 1.1, v, v * 1.2, 0.93
	})
	a.glass = sphere(func(dx, dy, d, z float64) (float64, float64, float64, float64) {
		// A soft highlight top left, a faint bounce bottom right, and a
		// shadow hugging the rim.
		hx, hy := dx+0.36, dy+0.44
		spec := 0.62 * math.Exp(-(hx*hx*1.0+hy*hy*2.2)/0.050)
		bx, by := dx-0.42, dy-0.50
		spec += 0.10 * math.Exp(-(bx*bx+by*by)/0.060)
		shadow := 0.0
		if d > 0.72 {
			t := (d - 0.72) / 0.28
			shadow = t * t * 0.62
		}
		alpha := spec + shadow*(1-spec)
		if alpha <= 0 {
			return 0, 0, 0, 0
		}
		c := spec / alpha // white share of the result
		return c, c, c * 0.98, alpha
	})

	// Ring and glow share a larger canvas.
	full := size + 2*a.rim
	fr := float64(full) / 2
	ringPix := make([]byte, full*full*4)
	glowPix := make([]byte, full*full*4)
	inner, outer := r-0.5, r+float64(a.rim)-1
	for y := 0; y < full; y++ {
		for x := 0; x < full; x++ {
			dx, dy := float64(x)+0.5-fr, float64(y)+0.5-fr
			d := math.Hypot(dx, dy)
			i := (y*full + x) * 4
			// Ring.
			if d > inner-1 && d < outer+1 {
				cov := math.Min(1, d-(inner-1)) * math.Min(1, (outer+1)-d)
				t := (d - inner) / (outer - inner) // 0 inside .. 1 outside
				// Rounded profile: bright along the crest, dark at both edges.
				crest := math.Sin(math.Max(0, math.Min(1, t)) * math.Pi)
				// Lit from the top left.
				lit := 0.5 + 0.5*(-dx-dy)/(math.Sqrt2*math.Max(d, 1))
				v := 0.18 + 0.82*crest*(0.35+0.65*lit)
				cr, cg, cb := 0.30+0.66*v, 0.21+0.56*v, 0.10+0.34*v
				if crest < 0.25 {
					k := crest / 0.25
					cr, cg, cb = cr*k, cg*k, cb*k
				}
				ringPix[i] = to8(cr * cov)
				ringPix[i+1] = to8(cg * cov)
				ringPix[i+2] = to8(cb * cov)
				ringPix[i+3] = to8(cov)
			}
			// Glow: strongest at the glass edge, fading inward and outward.
			g := math.Exp(-math.Pow((d-r)/(float64(a.rim)*0.9), 2))
			glowPix[i] = to8(g)
			glowPix[i+1] = to8(g * 0.12)
			glowPix[i+2] = to8(g * 0.08)
			glowPix[i+3] = to8(g * 0.35) // mostly additive
		}
	}
	a.ring = ebiten.NewImage(full, full)
	a.ring.WritePixels(ringPix)
	a.glow = ebiten.NewImage(full, full)
	a.glow.WritePixels(glowPix)
	return a
}

func to8(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return byte(v*255 + 0.5)
}

// drawOrb draws a glass orb at (x, y) filled to percent with the given liquid.
func (h *HUD) drawOrb(dst *ebiten.Image, x, y int, percent float64, liquid *ebiten.Image, pulse bool) {
	if percent < 0 {
		percent = 0
	}
	if percent > 1 {
		percent = 1
	}
	a := h.orbs
	size := float32(a.size)
	fx, fy := float32(x), float32(y)

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(a.back, &op)

	// The liquid: the lower part of the sphere, from the level down. Drawn as
	// one textured quad so no sub-image is created each frame.
	top := size * float32(1-percent)
	if percent > 0 {
		v := &h.orbV
		v[0] = ebiten.Vertex{DstX: fx, DstY: fy + top, SrcX: 0, SrcY: top}
		v[1] = ebiten.Vertex{DstX: fx + size, DstY: fy + top, SrcX: size, SrcY: top}
		v[2] = ebiten.Vertex{DstX: fx + size, DstY: fy + size, SrcX: size, SrcY: size}
		v[3] = ebiten.Vertex{DstX: fx, DstY: fy + size, SrcX: 0, SrcY: size}
		for i := range v {
			v[i].ColorR, v[i].ColorG, v[i].ColorB, v[i].ColorA = 1, 1, 1, 1
		}
		h.orbI = [6]uint16{0, 1, 2, 0, 2, 3}
		dst.DrawTriangles(v[:], h.orbI[:], liquid, nil)

		// The surface: a bright line across the chord at the level.
		if percent < 0.985 {
			r := size / 2
			dy := top - r
			if half := float32(math.Sqrt(float64(r*r - dy*dy))); half > 3 {
				vector.StrokeLine(dst, fx+r-half+2, fy+top+0.5, fx+r+half-2, fy+top+0.5, 1.5, color.NRGBA{255, 255, 255, 70}, true)
			}
		}
	}

	dst.DrawImage(a.glass, &op)

	var rop ebiten.DrawImageOptions
	rop.GeoM.Translate(float64(x-a.rim), float64(y-a.rim))
	dst.DrawImage(a.ring, &rop)

	if pulse {
		k := float32(0.45 + 0.55*math.Sin(h.animT*6))
		if k > 0 {
			rop.ColorScale.ScaleAlpha(k)
			dst.DrawImage(a.glow, &rop)
		}
	}
}
