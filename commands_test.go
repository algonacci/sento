package main

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPaletteRunsGuardedCommands(t *testing.T) {
	a, h, tt := newCloseFixture(t)
	tt.Key(ui.Cmd, ui.KeyK)
	if !a.palette.open || !tt.Focused("Search commands") {
		t.Fatal("palette did not take the keyboard")
	}
	// Nothing runs behind the palette, from the keyboard or the menu.
	tt.Key(ui.Cmd, ui.KeyB)
	a.cmdSidebar()
	a.cmdShortcuts()
	a.closeInner()
	if a.sidebarHidden || a.shortcutsOpen || h.closed || !a.palette.open {
		t.Fatal("acted behind the palette")
	}
	tt.Type("no such command")
	tt.Key(0, ui.KeyEnter)
	if !a.palette.open || !tt.HasText("No matching commands") {
		t.Fatal("empty results ran something")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.palette.open {
		t.Fatal("Escape left the palette open")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("keyboard")
	tt.Key(0, ui.KeyEnter)
	if a.palette.open || !a.shortcutsOpen {
		t.Fatal("Enter did not run the chosen command")
	}
	a.openCommands()
	if a.palette.open {
		t.Fatal("palette opened over a dialog")
	}
}

func TestSidebarFilterAndFullScreenKeys(t *testing.T) {
	a, _, tt := newCloseFixture(t)
	selected := a.selected
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Frame()
	if !a.sidebarHidden || tt.HasText("REQUESTS") {
		t.Fatal("sidebar still shown")
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if a.sidebarHidden || !tt.Focused("Filter requests") || a.selected != selected {
		t.Fatal("find did not bring back and focus the filter")
	}
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Key(ui.Cmd, ui.KeyB)
	if a.sidebarHidden || a.selected != selected {
		t.Fatal("sidebar did not come back as it was")
	}
	n, want := 0, 1
	a.fullScreen = func() { n++ }
	if runtime.GOOS == "darwin" {
		want = 0 // the native menu's role has the key
	}
	tt.Key(0, ui.KeyF11)
	if n != want {
		t.Fatalf("F11 toggled full screen %d times, want %d", n, want)
	}
	have := map[string]bool{}
	for _, row := range shortcutRows() {
		have[row[0]] = true
	}
	for _, key := range []string{primaryKey() + "K", primaryKey() + "B", primaryKey() + "F", primaryKey() + "/", closeKey(), fullScreenHint(), "Esc"} {
		if !have[key] {
			t.Errorf("help does not list %s", key)
		}
	}
}
