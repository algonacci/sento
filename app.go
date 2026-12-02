package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/algonacci/sento/internal/httpfile"
	"github.com/algonacci/sento/internal/request"
	"github.com/algonacci/sento/internal/workspace"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type host interface {
	Update(func())
	OpenFile() (string, error)
	SaveFile(string) (string, error)
	// Close closes the window, which quits the app. Call it only once
	// allowClose is set, or the window holds the close and asks again.
	Close()
}

type app struct {
	palette                        command.State
	fullScreen                     func() // enters or leaves full screen; main sets it
	shortcutsOpen                  bool
	host                           host
	source, path, format, selected string
	doc                            *workspace.Document
	message, response, resultLabel string
	// err is a failure the user has not dismissed yet (UI-006); toast is
	// a success the next frame shows once.
	err, toast             string
	busy, fileBusy, closed bool
	cancel                 context.CancelFunc
	generation             int
	ai                     aiState
	sourceMode             bool
	requestTab             string

	// The last response, apart from its body (response): resultLabel says
	// it in words for the status bar and screen readers, these show it.
	// respCode is 0 for a call that failed (respErr) or never ran.
	respCode      int
	respErr       string
	respTime      string
	respSize      string
	respTruncated bool
	respHeaders   []workspace.Pair
	responseTab   string

	// View state: the request filter, the panes' split and the fields the
	// shortcuts focus; prefs are Sento's settings (the appearance).
	filter, envPick       string
	prefs                 settings
	sideSplit, stackSplit float32
	urlField, filterField ui.Handle

	// savedDoc is the workspace as last opened or saved, and sourceBase
	// the source text the workspace was last parsed from or shown as; the
	// workspace has unsaved changes while either differs (unsaved).
	savedDoc, sourceBase string
	// allowClose lets the window close: set once nothing would be lost,
	// or the user agreed to lose it.
	allowClose bool
	// A confirmation is open while confirmAction is set; confirmCancel is
	// its Cancel button, which takes the keyboard as it opens.
	confirmTitle, confirmMessage, confirmLabel string
	confirmAction                              func()
}

func newApp(h host) *app {
	a := &app{host: h, format: ".json", requestTab: "Params", responseTab: "Body", sideSplit: 50, stackSplit: 45}
	a.prefs = loadSettings()
	a.palette = command.State{Label: "Commands", Placeholder: "Search commands", EmptyText: "No matching commands"}
	a.ai.baseURL = os.Getenv("SENTO_AI_BASE_URL")
	a.ai.model = os.Getenv("SENTO_AI_MODEL")
	a.ai.key = os.Getenv("SENTO_AI_API_KEY")
	a.doc = &workspace.Document{Version: workspace.Version, Active: "workspace", Projects: []workspace.Project{{
		ID: "workspace", Name: "My workspace", HTTP: workspace.HTTPOptions{TimeoutSeconds: 30},
		Folders: []workspace.Folder{{ID: "requests", Name: "Requests"}},
	}}}
	a.newRequest()
	// An empty new request is nothing to save.
	a.markSaved()
	return a
}

func (a *app) parse() bool {
	var d *workspace.Document
	var err error
	if a.format == ".json" {
		d, err = workspace.Decode([]byte(a.source))
	} else {
		d, err = httpfile.Parse(a.source)
	}
	if err != nil {
		a.err, a.message = err.Error(), ""
		return false
	}
	a.err = ""
	a.doc = d
	a.sourceBase = a.source
	if _, r := d.FindRequest(a.selected); r == nil {
		a.selected = ""
		for _, p := range d.Projects {
			for _, f := range p.Folders {
				if len(f.Requests) > 0 && a.selected == "" {
					a.selected = f.Requests[0].ID
				}
			}
		}
	}
	a.message = "Valid " + a.format + " · changes stay in the editor until saved"
	return true
}

func (a *app) toggleSource() {
	if a.sourceMode {
		if a.parse() {
			a.sourceMode = false
		}
		return
	}
	// JSON preserves all builder settings, including auth, forms and environments.
	data, err := json.MarshalIndent(a.doc, "", "  ")
	if err != nil {
		a.err = err.Error()
		return
	}
	a.source, a.format, a.sourceMode = string(data), ".json", true
	a.sourceBase = a.source
	a.message = "Advanced workspace source · .http files can be opened with Import"
}

func (a *app) stop() {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.generation++
	a.busy = false
}

func (a *app) shutdown() {
	a.closed = true
	a.stop()
	a.stopAI()
}

func (a *app) send() {
	if a.busy || (a.sourceMode && !a.parse()) {
		return
	}
	p, r := a.doc.FindRequest(a.selected)
	if r == nil {
		a.message = "Select a request first"
		return
	}
	req, opts, err := workspace.Prepare(*p, *r, "", filepath.Dir(a.path), os.LookupEnv)
	if err != nil {
		a.err = err.Error()
		return
	}
	client, err := request.Build(opts, nil)
	if err != nil {
		a.err = err.Error()
		return
	}
	a.err = ""
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel, a.busy = cancel, true
	a.generation++
	gen := a.generation
	a.clearResponse()
	a.resultLabel = "Sending " + r.Name + "…"
	go func() {
		defer cancel()
		defer client.CloseIdleConnections()
		result := request.Send(ctx, req, workspace.Auth{}, nil, client)
		// Formatting is also work: keep it off the UI thread.
		body, truncated := previewBody(request.BodyPreview(result.Body))
		a.host.Update(func() {
			if a.closed || gen != a.generation {
				return
			}
			a.busy, a.cancel = false, nil
			a.response, a.respTruncated, a.respHeaders = body, truncated, result.Headers
			a.respCode, a.respErr = result.Code, result.Err
			a.respTime, a.respSize = request.FormatDuration(result.Duration), request.FormatSize(len(result.Body))
			a.resultLabel = request.StatusLabel(result.Code, result.Status) + " · " + a.respTime + " · " + a.respSize
			if result.Err != "" {
				a.respCode = 0
				a.resultLabel = result.Err
			}
		})
	}()
}

// previewLimit is how much of a body the GUI shows; the engine reads up to
// 64 MiB, and the CLI prints all of it.
const previewLimit = 256 << 10

// previewBody cuts a body to previewLimit, at a character boundary, and
// says whether it did.
func previewBody(body string) (string, bool) {
	if len(body) <= previewLimit {
		return body, false
	}
	cut := previewLimit
	for cut > 0 && !utf8.RuneStart(body[cut]) {
		cut--
	}
	return body[:cut], true
}

// clearResponse forgets the last response, as a new send or another
// request does.
func (a *app) clearResponse() {
	a.response, a.resultLabel, a.respErr, a.respTime, a.respSize = "", "", "", "", ""
	a.respCode, a.respTruncated, a.respHeaders = 0, false, nil
}

// cancelSend stops a running request, keeping what the user sees honest.
func (a *app) cancelSend() {
	if a.busy {
		a.stop()
		a.resultLabel = "Canceled"
	}
}
