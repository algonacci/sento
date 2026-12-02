package main

import (
	"go/scanner"
	"go/token"
	"image"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// TestMain keeps every test away from the user's real config, on every OS
// (UI-015).
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sento-test-home")
	if err != nil {
		panic(err)
	}
	os.Unsetenv("SENTO_CONFIG_DIR")
	os.Setenv("HOME", dir)
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	// Windows resolves os.UserHomeDir, UserConfigDir and UserCacheDir from
	// these instead of HOME and XDG_*.
	os.Setenv("USERPROFILE", dir)
	os.Setenv("APPDATA", filepath.Join(dir, "AppData", "Roaming"))
	os.Setenv("LOCALAPPDATA", filepath.Join(dir, "AppData", "Local"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// UI-012: the sidebar stays hidden after a restart.
func TestSidebarStatePersists(t *testing.T) {
	t.Setenv("SENTO_CONFIG_DIR", t.TempDir())
	a, _, tt := newCloseFixture(t)
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Frame()
	if tt.HasText("REQUESTS") {
		t.Fatal("Primary+B did not hide the sidebar")
	}
	again := newApp(&queuedHost{updates: make(chan func(), 4)})
	defer again.shutdown()
	tt2 := ui.NewTester(again.view, 1120, 760)
	if tt2.HasText("REQUESTS") || !again.prefs.SidebarHidden {
		t.Fatal("sidebar came back after a restart")
	}
	// Filter brings it back, and that is kept too.
	a.cmdFilter()
	if loadSettings().SidebarHidden {
		t.Fatal("filter showed the sidebar but did not keep it")
	}
}

// UI-002: the palette offers the appearances, and a choice is kept.
func TestAppearanceFromPalette(t *testing.T) {
	t.Setenv("SENTO_CONFIG_DIR", t.TempDir())
	var applied string
	defer func(old func(string)) { applyThemeSource = old }(applyThemeSource)
	applyThemeSource = func(mode string) { applied = mode }
	a, _, tt := newCloseFixture(t)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("appearance dark")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.prefs.Theme != themeDark || applied != themeDark || loadSettings().Theme != themeDark {
		t.Fatalf("theme %q, applied %q, saved %q", a.prefs.Theme, applied, loadSettings().Theme)
	}
}

// UI-007: under Reduce Motion a running request shows a still icon: two
// frames a while apart are the same.
func TestBusyIsStillUnderReduceMotion(t *testing.T) {
	started := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-r.Context().Done()
	}))
	defer srv.Close()
	a := newApp(&queuedHost{updates: make(chan func(), 4)})
	defer a.shutdown()
	_, r := a.doc.FindRequest(a.selected)
	r.URL = srv.URL
	tt := ui.NewTesterWith(a.view, 1120, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	a.send()
	<-started
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	first := tt.Image()
	tt.Advance(370 * time.Millisecond)
	tt.Frame()
	if !sameImage(first, tt.Image()) {
		t.Fatal("something moves under Reduce Motion while sending")
	}
	if hoverFade.Duration != 0 {
		t.Fatalf("transitions take %v under Reduce Motion", hoverFade.Duration)
	}
}

func sameImage(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}

// UI-006: an error stays until it is dismissed.
func TestErrorStaysUntilDismissed(t *testing.T) {
	a, _, tt := newCloseFixture(t)
	a.toggleSource()
	a.source = "{not json"
	a.parse()
	tt.Frame()
	tt.Advance(11 * time.Second)
	tt.Frame()
	if _, ok := tt.Find("Error"); !ok || a.err == "" {
		t.Fatal("the error went away by itself")
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Error"); ok {
		t.Fatal("Dismiss left the error")
	}
}

// UI-008: the shared tokens.
func TestSharedTokens(t *testing.T) {
	if radius != 8 || dialogRadius != 12 || controlHeight != 32 || iconButtonSize != 28 ||
		fontSize != 13 || hintFontSize != 12 || dialogPad != 20 || confirmWidth != 420 || formWidth != 520 {
		t.Fatal("tokens differ from go-mygo-starter's")
	}
	if appTheme(true).Radius != radius || appTheme(false).FontSize != fontSize {
		t.Fatal("theme does not use the tokens")
	}
}

// UI-011: the menu bar is the same on every OS and carries Commands and
// the shortcut list; its items keep Sento's keys (NAV-006).
func TestMenuHasCommandsAndHelp(t *testing.T) {
	a := newApp(&queuedHost{updates: make(chan func(), 4)})
	defer a.shutdown()
	found := map[string]string{}
	var roles []mygo.MenuRole
	for _, top := range a.menu().Items() {
		for _, it := range top.Submenu {
			found[it.Label] = it.Accelerator
			roles = append(roles, it.Role)
		}
	}
	for label, acc := range map[string]string{
		"Commands…": "CmdOrCtrl+K", "Keyboard Shortcuts": "CmdOrCtrl+/", "Send": "CmdOrCtrl+Enter",
		"Cancel": "CmdOrCtrl+.", "Go to URL": "CmdOrCtrl+L", "Save As…": "CmdOrCtrl+Shift+S",
		"Close": "CmdOrCtrl+W", "Show or Hide Sidebar": "CmdOrCtrl+B",
	} {
		if found[label] != acc {
			t.Errorf("menu %q has %q, want %q", label, found[label], acc)
		}
	}
	full := false
	for _, r := range roles {
		full = full || r == mygo.RoleToggleFullScreen
	}
	if !full {
		t.Error("View menu has no full screen role")
	}
}

// UI-004, NAV-007: every catalog shortcut is listed, in the OS's key names.
func TestHelpListsEveryShortcut(t *testing.T) {
	a, _, tt := newCloseFixture(t)
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !tt.HasText("Commands") || !tt.HasText(ui.ShortcutText(ui.Cmd, ui.KeyK)) {
		t.Fatal("help does not list the palette")
	}
	for _, k := range a.commands() {
		if k.key != ui.KeyUnknown && (!tt.HasText(k.label) || !tt.HasText(ui.ShortcutText(k.mods, k.key))) {
			t.Errorf("help misses %s", k.label)
		}
	}
}

// UI-013: key names come from ui.ShortcutText, never a hand-written Mac
// glyph or "Cmd" that Linux and Windows would show as is. UI-009: no
// control turns its focus ring off.
func TestNoHandWrittenMacKeyNames(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), "FocusRing(false)") {
			t.Errorf("%s turns a focus ring off", name)
		}
		fset := token.NewFileSet()
		var s scanner.Scanner
		s.Init(fset.AddFile(name, -1, len(src)), src, nil, 0)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.STRING && (strings.ContainsAny(lit, "⌘⌃⌥⇧") || strings.Contains(lit, "Cmd+")) {
				t.Errorf("%s: hand-written key name %s", fset.Position(pos), lit)
			}
		}
	}
}
