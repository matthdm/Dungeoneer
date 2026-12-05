package ui

import (
	"image"
	"testing"

	"dungeoneer/controls"
	"dungeoneer/entities"
)

// Escape inside the pause menu steps back one level at a time; only on the
// main list does it fall through to the caller, which then closes the menu.
func TestPauseMenuBack_StepsOneLevel(t *testing.T) {
	pm := NewPauseMenu(1280, 720, controls.New(), PauseMenuCallbacks{})
	pm.Show()

	if pm.Back() {
		t.Fatal("Back on the main list = true, want false so the caller closes the menu")
	}

	pm.SwitchToSettings()
	if !pm.Back() {
		t.Fatal("Back in Settings = false, want true")
	}
	if pm.currentState != PauseStateMain {
		t.Errorf("state after Back in Settings = %v, want the main list", pm.currentState)
	}
	if !pm.IsVisible() {
		t.Error("pause menu closed by Back in Settings, want it still open")
	}

	pm.SwitchToControls()
	if !pm.Back() {
		t.Error("Back in Controls = false, want true (the controls menu reads Escape itself)")
	}
}

// Every socket of the character screen must lie inside the window and none
// may overlap another: a click has to mean one slot.
func TestCharacterScreen_SocketsAreDistinctAndInside(t *testing.T) {
	s := NewInventoryScreen()
	win := s.window()

	var rects []image.Rectangle
	for _, slot := range entities.EquipmentSlotOrder {
		r := s.slotRect(slot)
		if r.Empty() {
			t.Errorf("slot %q has no socket on the character screen", slot)
			continue
		}
		rects = append(rects, r)
	}
	for gy := 0; gy < 4; gy++ {
		for gx := 0; gx < 5; gx++ {
			rects = append(rects, s.cellRect(gx, gy))
		}
	}
	for i := 0; i < 5; i++ {
		_, plus, minus := s.attrRow(i)
		rects = append(rects, plus, minus)
	}

	for i, r := range rects {
		if !r.In(win) {
			t.Errorf("rect %d %v lies outside the window %v", i, r, win)
		}
		for j := i + 1; j < len(rects); j++ {
			if r.Overlaps(rects[j]) {
				t.Errorf("rects %d %v and %d %v overlap", i, r, j, rects[j])
			}
		}
	}
}

// A closing hotkey must not lose an item held on the cursor.
func TestCharacterScreen_CanCloseOnlyWhenIdle(t *testing.T) {
	s := NewInventoryScreen()
	s.Open()
	if !s.CanClose() {
		t.Fatal("CanClose on an idle screen = false, want true")
	}
	s.Dragging = true
	if s.CanClose() {
		t.Error("CanClose while dragging an item = true, want false")
	}
}
