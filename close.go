package main

import (
	"encoding/json"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

// closeInner is Cmd/Ctrl+W. The request list and builder are the whole
// workspace (Source and AI are modes of it, not views opened from it), so
// it closes the window. Behind a dialog it does nothing (Esc closes it).
func (a *app) closeInner() {
	if a.palette.Open || a.shortcutsOpen || a.confirmAction != nil {
		return
	}
	a.requestQuit()
}

// requestQuit is every way of closing the window: Cmd/Ctrl+W, the window's
// close button, Cmd+Q, the window manager. It asks first while a request or
// an AI generation runs, or the workspace has unsaved changes.
func (a *app) requestQuit() {
	if a.closed || a.allowClose || a.confirmAction != nil {
		return
	}
	if a.fileBusy {
		a.message = "Finish or cancel the file dialog before quitting Sento."
		return
	}
	running := a.running()
	unsaved := a.unsaved()
	switch {
	case running != "" && unsaved:
		a.ask("Discard unsaved changes to "+a.workspaceName()+"?",
			running+". Quitting Sento stops it and discards the changes.", "Discard and quit")
	case running != "":
		a.ask("Quit Sento?", running+". Quitting Sento stops it.", "Quit Sento")
	case unsaved:
		a.ask("Discard unsaved changes to "+a.workspaceName()+"?",
			"Your edits since the last save are lost.", "Discard and quit")
	default:
		a.quit()
	}
}

// running says what background work is in flight, or "" when none is.
func (a *app) running() string {
	switch {
	case a.busy:
		if _, r := a.doc.FindRequest(a.selected); r != nil {
			return "The request " + r.Method + " " + r.Name + " is still running"
		}
		return "A request is still running"
	case a.ai.busy:
		return "AI is still generating requests"
	}
	return ""
}

// workspaceName says where unsaved changes are: the file they came from.
func (a *app) workspaceName() string {
	if a.path == "" {
		return "this workspace"
	}
	return filepath.Base(a.path)
}

// docState is the workspace as it would be saved.
func (a *app) docState() string {
	b, err := json.Marshal(a.doc)
	if err != nil {
		return ""
	}
	return string(b)
}

// markSaved records the workspace as matching what is on disk (or, for a
// new workspace, as having nothing worth saving yet).
func (a *app) markSaved() {
	a.savedDoc, a.sourceBase = a.docState(), a.source
}

// unsaved reports whether quitting would lose edits: to the workspace
// since it was last opened or saved, or to the source not yet parsed.
func (a *app) unsaved() bool {
	return a.docState() != a.savedDoc || (a.sourceMode && a.source != a.sourceBase)
}

// quit closes the window, now that nothing needs asking. Requests are
// stopped as the window goes (shutdown, from OnClosed).
func (a *app) quit() {
	a.allowClose = true
	a.host.Close()
}

// ask opens a confirmation whose action quits; Cancel is the default and
// does nothing.
func (a *app) ask(title, message, label string) {
	a.palette.Open, a.shortcutsOpen = false, false // the window's close button can ask over it
	a.confirmTitle, a.confirmMessage, a.confirmLabel, a.confirmAction = title, message, label, a.quit
}

// confirmDialog asks before something is lost (UI-005): Cancel first, with
// the focus and Enter; the action in the danger color. Esc, Cancel or a
// click outside close it, and MyGo gives the focus back to where it was.
func (a *app) confirmDialog(c *ui.Context) {
	open := a.confirmAction != nil
	chosen := ui.AlertDialogWith(c, &open, a.confirmTitle, a.confirmMessage,
		ui.AlertButton{Label: "Cancel"}, ui.AlertButton{Label: a.confirmLabel, Destructive: true})
	if chosen == 1 {
		fn := a.confirmAction
		a.confirmAction = nil
		if fn != nil {
			fn()
		}
		return
	}
	if !open {
		a.confirmAction = nil
	}
}
