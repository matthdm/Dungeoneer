package ui

import "testing"

func TestSynergyLine(t *testing.T) {
	cases := []struct{ item, ability, want string }{
		{"item_2_24", "fireball", "Leaves Burning. Detonates Rooted (Wildfire)"},
		{"item_0_26", "lightning", "Leaves Charged. Detonates Burning (Overload)"},
		{"ironbreaker_gauntlets", "ironbreaker_slam", "Leaves Staggered. Detonates Hexed (Rend)"},
		{"ashbound_chain", "", "Leaves Rooted. Detonates Charged (Collapse)"},
		{"shroud_cloak", "", "Leaves Exposed"},
		{"item_2_63", "fractal_bloom", "Detonates Staggered (Entangle)"},
		{"stone_skin_idol", "", ""},
		{"ember_mantle", "", "Leaves Burning"},
		{"item_0_9", "blink", ""},
		{"no_such_item", "", ""},
	}
	for _, c := range cases {
		if got := SynergyLine(c.item, c.ability); got != c.want {
			t.Errorf("SynergyLine(%q, %q) = %q, want %q", c.item, c.ability, got, c.want)
		}
	}
}
