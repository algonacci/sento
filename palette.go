package main

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The command palette (Primary+K), as go-mygo-starter/specification asks of
// every app. commands (commands.go) is the catalog; each entry runs the same
// guarded handler as its button, menu item and shortcut.

type command struct {
	id, label, hint string
	enabled         bool
	run             func()
}

type paletteState struct {
	open   bool
	query  string
	choice int
	moved  bool // an arrow key moved choice: scroll to it once
}

func fullScreenHint() string {
	if runtime.GOOS == "darwin" {
		return "⌃⌘F"
	}
	return "F11"
}

func (a *app) toggleFullScreen() {
	if a.fullScreen != nil {
		a.fullScreen()
	}
}

// fullScreenKey is F11 off macOS, where the View menu's role has Ctrl+Cmd+F.
func (a *app) fullScreenKey(c *ui.Context) {
	if runtime.GOOS != "darwin" {
		c.OnShortcut(0, ui.KeyF11, a.toggleFullScreen)
	}
}

func (a *app) openCommands() {
	if !a.blocked() {
		a.palette = paletteState{open: true}
	}
}

func (a *app) execute(id string) {
	if a.blocked() {
		return
	}
	for _, cmd := range a.commands() {
		if cmd.id == id && cmd.enabled {
			cmd.run()
			return
		}
	}
}

func (a *app) matchingCommands() []command {
	var result []command
	query := strings.ToLower(strings.TrimSpace(a.palette.query))
	for _, cmd := range a.commands() {
		if cmd.enabled && strings.Contains(strings.ToLower(cmd.label), query) {
			result = append(result, cmd)
		}
	}
	return result
}

func (a *app) paletteDialog(c *ui.Context) {
	p := &a.palette
	ui.DialogBase(c, &p.open, func(backdrop, panel ui.Element) {
		width, height := c.Size()
		backdrop.Background(ui.RGBA(0, 0, 0, 0.45))
		panel.Width(min(520, float32(width)-32)).Padding(16).Gap(10).Radius(12).Border(1, colLine).Background(colPane)
		input := ui.TextInput(c, &p.query).Label("Search commands").Placeholder("Search commands").FillWidth().AutoFocus()
		if input.Changed() {
			p.choice = 0
		}
		matches := a.matchingCommands()
		p.choice = min(p.choice, max(0, len(matches)-1))
		choose := func(id string) { p.open = false; a.execute(id) }
		input.OnTextKey(func(k ui.TextKey) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyDown:
				p.choice, p.moved = min(p.choice+1, max(0, len(matches)-1)), true
			case ui.KeyUp:
				p.choice, p.moved = max(0, p.choice-1), true
			case ui.KeyEnter:
				if len(matches) > 0 {
					choose(matches[p.choice].id)
				}
			default:
				return false
			}
			return true
		})
		ui.Scroll(c).FillWidth().MaxHeight(min(380, float32(height)-170)).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for i, cmd := range matches {
					c.Key(cmd.id)
					b := ui.ButtonBase(c).FillWidth().Height(32).Shrink(0).Padding(0, 10).Gap(10).Radius(6).
						Justify(ui.Start).Label("Run: " + cmd.label).TextColor(colText)
					if i == p.choice {
						b.Background(colAccent.Alpha(0.16))
						if p.moved {
							b.ScrollIntoView()
							p.moved = false
						}
					} else if b.Hovered() {
						b.Background(colHover)
					}
					b.OnClick(func() { choose(cmd.id) }).Children(func() {
						ui.Text(c, cmd.label).FontSize(12.5).SingleLine().Grow(1).Basis(0).MinWidth(0)
						if cmd.hint != "" {
							ui.Text(c, cmd.hint).FontSize(11).TextColor(colMuted).Shrink(0)
						}
					})
				}
				if len(matches) == 0 {
					ui.Text(c, "No matching commands").FontSize(12).TextColor(colMuted).Padding(10)
				}
			})
		})
		ui.Text(c, "↑↓ select · Enter run · Esc close").FontSize(11.5).TextColor(colMuted)
	})
}
