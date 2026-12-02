package main

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// One catalog drives the shortcuts, the palette, the shortcut list and the
// native menu (UI-004). Each entry runs the same guarded handler as its
// button, menu item and key (NAV-003).
type cmd struct {
	id, label string
	mods      ui.Modifiers
	key       ui.Key
	keyName   string // accelerator suffix for the native menu: CmdOrCtrl+<keyName>
	enabled   bool
	run       func()
}

func (a *app) commands() []cmd {
	idle := !a.fileBusy
	_, request := a.doc.FindRequest(a.selected)
	fsMods, fsKey := fullScreenKey()
	list := []cmd{
		{"send", "Send request", ui.Cmd, ui.KeyEnter, "Enter", idle && !a.ai.open && !a.busy && (request != nil || a.sourceMode), a.cmdSend},
		{"cancel", "Cancel request", ui.Cmd, ui.KeyPeriod, ".", a.busy, a.cmdCancel},
		{"new", "New request", ui.Cmd, ui.KeyN, "N", idle, a.cmdNewRequest},
		{"url", "Go to URL", ui.Cmd, ui.KeyL, "L", request != nil && !a.ai.open && !a.sourceMode, a.cmdFocusURL},
		{"filter", "Filter requests", ui.Cmd, ui.KeyF, "F", true, a.cmdFilter},
		{"import", "Import .http or JSON…", ui.Cmd, ui.KeyO, "O", idle, a.cmdImport},
		{"save-as", "Save as…", ui.Cmd | ui.Shift, ui.KeyS, "Shift+S", idle, a.cmdSaveAs},
		{"source", "Edit workspace source", ui.Cmd | ui.Shift, ui.KeyE, "Shift+E", idle, a.cmdSource},
		{"ai", "Generate with AI", ui.Cmd | ui.Shift, ui.KeyG, "Shift+G", true, a.cmdAI},
		{"sidebar", "Show or hide the sidebar", ui.Cmd, ui.KeyB, "B", true, a.cmdSidebar},
		{"fullscreen", "Enter or exit full screen", fsMods, fsKey, "", true, a.toggleFullScreen},
		{"help", "Keyboard shortcuts", ui.Cmd, ui.KeySlash, "/", true, a.cmdShortcuts},
		{"close", "Close Sento", ui.Cmd, ui.KeyW, "W", true, a.closeInner},
	}
	for _, t := range themeChoices {
		list = append(list, cmd{"theme." + t.id, "Appearance: " + t.label, 0, ui.KeyUnknown, "",
			a.prefs.Theme != t.id, func() { a.setTheme(t.id) }})
	}
	return list
}

// fullScreenKey is the native role's key: Ctrl+Cmd+F on a Mac, F11 elsewhere.
func fullScreenKey() (ui.Modifiers, ui.Key) {
	if runtime.GOOS == "darwin" {
		return ui.Ctrl | ui.Cmd, ui.KeyF
	}
	return 0, ui.KeyF11
}

func (a *app) toggleFullScreen() {
	if a.fullScreen != nil {
		a.fullScreen()
	}
}

func (a *app) openCommands() {
	if !a.blocked() {
		a.palette.Open = true
	}
}

func (a *app) execute(id string) {
	if a.blocked() {
		return
	}
	for _, k := range a.commands() {
		if k.id == id && k.enabled {
			k.run()
			return
		}
	}
}

// shortcuts binds the catalog's keys. Send and Go to URL leave the AI
// generator's fields alone, as they always have.
func (a *app) shortcuts(c *ui.Context) {
	if a.blocked() {
		return
	}
	c.OnShortcut(ui.Cmd, ui.KeyK, a.openCommands)
	for _, k := range a.commands() {
		// On macOS the menu's full screen role has the key. Elsewhere the
		// view takes F11 before the role would, so it works without a menu.
		if k.key == ui.KeyUnknown || (k.id == "fullscreen" && runtime.GOOS == "darwin") ||
			(a.ai.open && (k.id == "send" || k.id == "url")) {
			continue
		}
		c.OnShortcut(k.mods, k.key, func() { a.execute(k.id) })
	}
}

// commandDialogs draws the palette (Primary+K) and the shortcut list
// (Primary+/), both from the catalog.
func (a *app) commandDialogs(c *ui.Context) {
	var items []command.Item
	for _, k := range a.commands() {
		items = append(items, command.Item{ID: k.id, Title: k.label,
			Shortcut: command.Shortcut{Mods: k.mods, Key: k.key}, Disabled: !k.enabled})
	}
	if id, ok := command.Palette(c, &a.palette, items); ok {
		a.execute(id)
	}

	dialog(c, &a.shortcutsOpen, formWidth, "Keyboard shortcuts", func() {
		row := func(label, keys string) {
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				ui.Text(c, label).FontSize(12.5).Wrap().Grow(1).Shrink(1).MinWidth(0)
				ui.Text(c, keys).TextColor(colMuted).FontSize(hintFontSize).SingleLine().Shrink(0)
			})
		}
		_, height := c.Size()
		ui.Scroll(c).FillWidth().MaxHeight(max(120, float32(height)-170)).Children(func() {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				row("Commands", ui.ShortcutText(ui.Cmd, ui.KeyK))
				for _, k := range a.commands() {
					if k.key != ui.KeyUnknown {
						row(k.label, ui.ShortcutText(k.mods, k.key))
					}
				}
				row("Send from the URL field", ui.ShortcutText(0, ui.KeyEnter))
				row("Move focus", "Tab / Shift+Tab")
				row("Close dialog", "Esc")
			})
		})
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			ui.Button(c, "Close shortcuts").AutoFocus().OnClick(func() { a.shortcutsOpen = false })
		})
	})
}

// menu is installed on every OS (UI-011). Its items go through execute, so
// a dialog holds them as it holds shortcuts (NAV-003, NAV-004).
func (a *app) menu() *mygo.Menu {
	item := func(id, label string) *mygo.MenuItem {
		for _, k := range a.commands() {
			if k.id == id {
				m := &mygo.MenuItem{ID: id, Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { a.host.Update(func() { a.execute(id) }) }}
				if k.keyName != "" {
					m.Accelerator = "CmdOrCtrl+" + k.keyName
				}
				return m
			}
		}
		panic("menu: unknown command " + id)
	}
	commands := &mygo.MenuItem{ID: "commands", Label: "Commands…", Accelerator: "CmdOrCtrl+K",
		Click: func(*mygo.MenuItem, *mygo.Window) { a.host.Update(a.openCommands) }}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "File", Submenu: []*mygo.MenuItem{
			item("new", "New Request"), item("import", "Import…"), item("save-as", "Save As…"),
			mygo.Separator(), item("close", "Close"),
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "Request", Submenu: []*mygo.MenuItem{
			item("send", "Send"), item("cancel", "Cancel"),
			mygo.Separator(), item("url", "Go to URL"), item("filter", "Filter Requests"),
		}},
		{Label: "View", Submenu: []*mygo.MenuItem{
			commands, item("sidebar", "Show or Hide Sidebar"), {Role: mygo.RoleToggleFullScreen},
			mygo.Separator(), item("source", "Workspace Source"), item("ai", "Generate with AI"),
		}},
		{Role: mygo.RoleWindowMenu},
		{Label: "Help", Submenu: []*mygo.MenuItem{item("help", "Keyboard Shortcuts")}},
	})
}
