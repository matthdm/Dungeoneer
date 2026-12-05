package skin

import (
	"strings"
	"testing"
)

func TestWrap_KeepsEveryLineWithinWidth(t *testing.T) {
	const maxW = 160
	text := "Varn was not always the Chainkeeper. He chose the chains after the Sealing."
	lines := Wrap(text, Body, maxW)
	if len(lines) < 2 {
		t.Fatalf("Wrap gave %d line(s), want the text broken up", len(lines))
	}
	for _, ln := range lines {
		if w := Width(ln, Body); w > maxW {
			t.Errorf("line %q is %d px wide, want at most %d", ln, w, maxW)
		}
	}
	if got := strings.Join(lines, " "); got != text {
		t.Errorf("rejoined text = %q, want the original words in order", got)
	}
}

func TestWrap_KeepsParagraphBreaks(t *testing.T) {
	lines := Wrap("one\n\ntwo", Body, 400)
	if len(lines) != 3 || lines[0] != "one" || lines[1] != "" || lines[2] != "two" {
		t.Errorf("Wrap = %q, want [one, empty, two]", lines)
	}
}

func TestWrap_LongWordStaysWhole(t *testing.T) {
	lines := Wrap("a Supercalifragilistic b", Body, 30)
	if len(lines) != 3 || lines[1] != "Supercalifragilistic" {
		t.Errorf("Wrap = %q, want the long word alone on its own line", lines)
	}
}

func TestFit(t *testing.T) {
	if got := Fit("Hat", Small, 200); got != "Hat" {
		t.Errorf("Fit of a short name = %q, want it unchanged", got)
	}
	got := Fit("Ashbound Reliquary of the Ninth Vigil", Small, 70)
	if Width(got, Small) > 70 {
		t.Errorf("Fit result %q is %d px wide, want at most 70", got, Width(got, Small))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("Fit result %q, want it to end in an ellipsis", got)
	}
}

func TestHintsWidth_MatchesPairs(t *testing.T) {
	one := HintsWidth("Esc", "Close")
	two := HintsWidth("Esc", "Close", "E", "Buy")
	if one <= 0 || two <= one {
		t.Errorf("HintsWidth one pair = %d, two pairs = %d; want both positive and growing", one, two)
	}
}
