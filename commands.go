package main

func (a *app) commands() []command {
	k := primaryKey()
	idle := !a.fileBusy
	_, request := a.doc.FindRequest(a.selected)
	return []command{
		{"send", "Send request", k + "Enter", idle && !a.ai.open && !a.busy && (request != nil || a.sourceMode), a.cmdSend},
		{"cancel", "Cancel request", k + ".", a.busy, a.cmdCancel},
		{"new", "New request", k + "N", idle, a.cmdNewRequest},
		{"url", "Go to URL", k + "L", request != nil && !a.ai.open && !a.sourceMode, a.cmdFocusURL},
		{"filter", "Filter requests", k + "F", true, a.cmdFilter},
		{"import", "Import .http or JSON", k + "O", idle, a.cmdImport},
		{"save-as", "Save as", k + "Shift+S", idle, a.cmdSaveAs},
		{"source", "Edit workspace source", k + "Shift+E", idle, a.cmdSource},
		{"ai", "Generate with AI", k + "Shift+G", true, a.cmdAI},
		{"sidebar", "Show or hide the sidebar", k + "B", true, a.cmdSidebar},
		{"fullscreen", "Enter or exit full screen", fullScreenHint(), true, a.toggleFullScreen},
		{"help", "Keyboard shortcuts", k + "/", true, a.cmdShortcuts},
		{"close", "Close Sento", closeKey(), true, a.requestQuit},
	}
}
