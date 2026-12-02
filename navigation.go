package main

import "github.com/egoist/mygo/ui"

// Commands are what the toolbar menu, the native menu bar and the keyboard
// share, so each guard lives in one place.

// blocked reports whether a dialog holds the window, or it is going.
func (a *app) blocked() bool {
	return a.palette.Open || a.shortcutsOpen || a.closed || a.confirmAction != nil
}

func (a *app) cmdNewRequest() {
	if a.blocked() || a.fileBusy {
		return
	}
	a.ai.open = false
	a.newRequest()
	a.urlField.Focus()
}

func (a *app) cmdImport() {
	if a.blocked() || a.fileBusy {
		return
	}
	a.ai.open = false
	a.openFile()
}

func (a *app) cmdSaveAs() {
	if a.blocked() || a.fileBusy {
		return
	}
	a.saveFile(false)
}

func (a *app) cmdSource() {
	if a.blocked() || a.fileBusy {
		return
	}
	a.ai.open = false
	a.toggleSource()
}

func (a *app) cmdAI() {
	if a.blocked() {
		return
	}
	a.ai.open = !a.ai.open
}

func (a *app) cmdSend() {
	if a.blocked() || a.fileBusy || a.ai.open || a.busy {
		return
	}
	a.send()
}

func (a *app) cmdCancel() {
	if !a.blocked() {
		a.cancelSend()
	}
}

func (a *app) cmdFocusURL() {
	if !a.blocked() && !a.ai.open && !a.sourceMode {
		a.urlField.Focus()
	}
}

func (a *app) cmdFilter() {
	if !a.blocked() {
		if a.prefs.SidebarHidden {
			a.setSidebarHidden(false)
		}
		a.filterField.Focus()
	}
}

func (a *app) cmdSidebar() {
	if !a.blocked() {
		a.setSidebarHidden(!a.prefs.SidebarHidden)
	}
}

func (a *app) cmdShortcuts() {
	if !a.blocked() {
		a.shortcutsOpen = true
	}
}

func (a *app) navigation(c *ui.Context) {
	a.confirmDialog(c)
	a.commandDialogs(c)
	a.shortcuts(c)
}
