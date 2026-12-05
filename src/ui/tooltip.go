package ui

import (
	"dungeoneer/items"
	"fmt"
	"image/color"

	"dungeoneer/ui/skin"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// QualityColor returns the display color for a given quality tier.
func QualityColor(quality string) color.RGBA {
	switch quality {
	case items.RarityUncommon:
		return color.RGBA{80, 220, 80, 255}
	case items.RarityRare:
		return color.RGBA{80, 140, 255, 255}
	case items.RarityLegendary:
		return color.RGBA{255, 160, 0, 255}
	default: // common or empty
		return color.RGBA{196, 184, 164, 255}
	}
}

// tipLine is one line of a tooltip.
type tipLine struct {
	text string
	clr  color.NRGBA
	rule bool // a divider instead of text
}

// DrawItemTooltip renders an item tooltip anchored at (x, y), clamped to the
// screen so it never overflows the window bounds.
func DrawItemTooltip(dst *ebiten.Image, it *items.Item, x, y int) {
	const (
		padX  = 12
		padY  = 10
		wrapW = 280
	)
	q := QualityColor(it.Quality)
	nameClr := color.NRGBA{q.R, q.G, q.B, 255}

	var lines []tipLine
	add := func(txt string, clr color.NRGBA) {
		for _, ln := range skin.Wrap(txt, skin.Body, wrapW) {
			lines = append(lines, tipLine{text: ln, clr: clr})
		}
	}
	rule := func() { lines = append(lines, tipLine{rule: true}) }

	typeStr := string(it.Type)
	if it.Quality != "" {
		typeStr = it.Quality + " " + typeStr
	}
	if typeStr != "" {
		add(typeStr, skin.Dim)
	}
	if it.GrantsAbility != "" {
		add("Grants "+it.GrantsAbility, skin.GoldBright)
	}

	if it.Description != "" {
		rule()
		add(it.Description, skin.Parchment)
	}

	if len(it.Stats) > 0 {
		rule()
		for _, stat := range [...]string{"Strength", "Dexterity", "Vitality", "Intelligence", "Luck"} {
			if v, ok := it.Stats[stat]; ok {
				clr := skin.Good
				if v < 0 {
					clr = skin.Bad
				}
				add(fmt.Sprintf("%+d %s", v, stat), clr)
			}
		}
	}

	if it.Effect != nil {
		eff := it.Effect
		var effectDesc string
		if eff.MagnitudePct != 0 {
			effectDesc = fmt.Sprintf("%d%% %s", eff.MagnitudePct, formatEffectType(eff.Type))
		} else if eff.MagnitudeFlat != 0 {
			effectDesc = fmt.Sprintf("%+d %s", eff.MagnitudeFlat, formatEffectType(eff.Type))
		} else {
			effectDesc = formatEffectType(eff.Type)
		}

		if eff.Element != "" {
			effectDesc += fmt.Sprintf(" (%s)", eff.Element)
		}

		triggerDesc := formatTrigger(eff.Trigger)
		if eff.Trigger == "on_low_hp" {
			threshold := eff.ThresholdPct
			if threshold <= 0 {
				threshold = 20
			}
			triggerDesc = fmt.Sprintf("At <%d%% HP", threshold)
		}

		txt := fmt.Sprintf("%s: %s", triggerDesc, effectDesc)
		if eff.ChancePct != 0 {
			txt += fmt.Sprintf(" (%d%% chance)", eff.ChancePct)
		}
		if eff.DurationSec != 0 {
			txt += fmt.Sprintf(" for %.1fs", eff.DurationSec)
		}
		if eff.IntervalSec != 0 {
			txt += fmt.Sprintf(" every %.1fs", eff.IntervalSec)
		}
		if eff.CooldownSec != 0 {
			txt += fmt.Sprintf(" (cooldown %.1fs)", eff.CooldownSec)
		}

		add(txt, color.NRGBA{200, 180, 255, 255})
	}

	if syn := SynergyLine(it.ID, it.GrantsAbility); syn != "" {
		add(syn, color.NRGBA{255, 190, 110, 255})
	}

	// Show set membership if this item belongs to a set.
	for _, set := range items.SetRegistry {
		for _, mid := range set.MemberIDs {
			if mid == it.ID {
				add(fmt.Sprintf("Set: %s (%d pieces)", set.Name, len(set.MemberIDs)), skin.Gold)
				break
			}
		}
	}

	if it.FlavorText != "" {
		rule()
		add(it.FlavorText, color.NRGBA{160, 140, 120, 255})
	}

	// Measure.
	lineH := skin.LineHeight(skin.Body)
	nameH := skin.LineHeight(skin.Label) + 4
	w := skin.Width(it.Name, skin.Label)
	h := padY*2 + nameH
	for _, ln := range lines {
		if ln.rule {
			h += 9
			continue
		}
		h += lineH
		if lw := skin.Width(ln.text, skin.Body); lw > w {
			w = lw
		}
	}
	w += padX * 2
	if w < 150 {
		w = 150
	}

	// Clamp to screen edges.
	sw, sh := dst.Bounds().Dx(), dst.Bounds().Dy()
	if x+w > sw-4 {
		x = sw - w - 4
	}
	if y+h > sh-4 {
		y = sh - h - 4
	}
	if x < 4 {
		x = 4
	}
	if y < 4 {
		y = 4
	}

	skin.PanelLite(dst, image.Rect(x, y, x+w, y+h), nameClr)
	skin.Text(dst, it.Name, skin.Label, x+padX, y+padY-2, nameClr)
	cy := y + padY + nameH
	for _, ln := range lines {
		if ln.rule {
			skin.RulePlain(dst, x+padX, cy+4, w-padX*2)
			cy += 9
			continue
		}
		skin.Text(dst, ln.text, skin.Body, x+padX, cy, ln.clr)
		cy += lineH
	}
}

func formatEffectType(t string) string {
	switch t {
	case "damage_reduction":
		return "Damage Reduction"
	case "all_resistance":
		return "All Resistance"
	case "lifesteal":
		return "Lifesteal"
	case "crit_multiplier":
		return "Crit Multiplier"
	case "gold_find":
		return "Gold Find"
	case "mana_cost_reduction":
		return "Mana Cost Reduction"
	case "cooldown_reduction":
		return "Cooldown Reduction"
	case "regen_hp":
		return "HP Regen"
	case "heal":
		return "Heal"
	case "bonus_healing":
		return "Bonus Healing"
	case "counterpulse":
		return "Counterpulse"
	case "damage_reduction_buff":
		return "Damage Reduction Buff"
	default:
		return t
	}
}

func formatTrigger(t string) string {
	switch t {
	case "passive":
		return "Passive"
	case "on_kill":
		return "On Kill"
	case "on_hit":
		return "On Hit"
	case "on_low_hp":
		return "On Low HP"
	case "on_block":
		return "On Block"
	case "on_potion_use":
		return "On Potion Use"
	case "regen_hp":
		return "Regen HP"
	default:
		return t
	}
}
