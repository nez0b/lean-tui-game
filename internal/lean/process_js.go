//go:build js

package lean

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall/js"
	"time"
)

// In a browser there are no processes: the page runs one Lean, and the live
// goals and the checks share it. The link below sits between Server and that
// Lean. It puts the helpers above the player's text, moves line numbers both
// ways, and lends Lean to a check without Server noticing.

// Resolve reads the pack's helpers. Lean itself is started by the page.
func Resolve(_ context.Context, dir string) (*Env, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "helpers.json"))
	if err != nil {
		return nil, err
	}
	page.mu.Lock()
	defer page.mu.Unlock()
	if err := json.Unmarshal(raw, &page.helpers); err != nil {
		return nil, fmt.Errorf("helpers.json: %w", err)
	}
	return &Env{Dir: dir, Timeout: 90 * time.Second}, nil
}

// Start connects the live goals to the page's Lean.
func (e *Env) Start(ctx context.Context) (*Server, error) {
	r, w := io.Pipe()
	page.attach(w)
	gone := make(chan struct{})
	var once sync.Once
	kill := func() {
		once.Do(func() {
			page.detach(w)
			w.Close()
			close(gone)
		})
	}
	return connect(ctx, toPage{}, r, func() error { <-gone; return nil }, kill, nil)
}

// toPage takes the framed messages that Server writes, one per call.
type toPage struct{}

func (toPage) Write(p []byte) (int, error) {
	_, body, _ := bytes.Cut(p, []byte("\r\n\r\n"))
	page.fromServer(bytes.Clone(body))
	return len(p), nil
}
func (toPage) Close() error { return nil }

const wireURI = "file:///voyage/Mission.lean" // Lean only ever sees one file

// sheet is a text as Lean sees it.
type sheet struct {
	full   string // helpers and text
	shift  int    // lines the helpers take
	axioms []string
}

type link struct {
	mu      sync.Mutex
	helpers Helpers
	ready   bool // the first message went out

	out     *io.PipeWriter // to the Server, if there is one
	uri     string         // what the Server calls its file
	version int
	text    string
	has     bool // the Server has a file open

	wire    sheet // what Lean has now
	wireVer int   // counts across all files and checks
	lent    bool  // to a check
	held    []map[string]any
	diags   json.RawMessage // the newest messages about wire
	waiting map[string]chan error
	nextID  int

	inbox  []string // from Lean, not handled yet
	signal chan struct{}

	checking sync.Mutex
}

var page = newLink()

func newLink() *link {
	l := &link{waiting: map[string]chan error{}, signal: make(chan struct{}, 1)}
	// The page calls this for each message. It must return at once.
	js.Global().Set("voyageFromLean", js.FuncOf(func(_ js.Value, args []js.Value) any {
		text := args[0].String()
		l.mu.Lock()
		l.inbox = append(l.inbox, text)
		l.mu.Unlock()
		select {
		case l.signal <- struct{}{}:
		default:
		}
		return nil
	}))
	go l.pump()
	return l
}

func (l *link) pump() {
	for range l.signal {
		for {
			l.mu.Lock()
			if len(l.inbox) == 0 {
				l.mu.Unlock()
				break
			}
			text := l.inbox[0]
			l.inbox = l.inbox[1:]
			l.mu.Unlock()
			l.fromLean([]byte(text))
		}
	}
}

func (l *link) attach(w *io.PipeWriter) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.out, l.has, l.held = w, false, nil
}

func (l *link) detach(w *io.PipeWriter) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.out == w {
		l.out, l.has, l.held = nil, false, nil
	}
}

// post sends one message to Lean. Callers hold mu.
func (l *link) post(m map[string]any) {
	m["jsonrpc"] = "2.0"
	body, _ := json.Marshal(m)
	js.Global().Get("voyageLean").Call("send", string(body))
}

func (l *link) prepare(text string) sheet {
	above, rest, axioms := l.helpers.Above(text)
	return sheet{full: above + rest, shift: strings.Count(above, "\n"), axioms: axioms}
}

// show makes Lean look at a sheet. Callers hold mu.
func (l *link) show(s sheet) {
	l.wireVer++
	l.wire, l.diags = s, nil
	if !l.ready {
		l.ready = true
		l.post(map[string]any{"id": "page-hello", "method": "initialize", "params": map[string]any{
			"processId": nil, "rootUri": nil, "capabilities": map[string]any{},
		}})
		l.post(map[string]any{"method": "initialized", "params": map[string]any{}})
		l.post(map[string]any{"method": "textDocument/didOpen", "params": map[string]any{"textDocument": map[string]any{
			"uri": wireURI, "languageId": "lean4", "version": l.wireVer, "text": s.full,
		}}})
		return
	}
	l.post(map[string]any{"method": "textDocument/didChange", "params": map[string]any{
		"textDocument":   map[string]any{"uri": wireURI, "version": l.wireVer},
		"contentChanges": []any{map[string]any{"text": s.full}},
	}})
}

func (l *link) fromServer(body []byte) {
	var m map[string]any
	if json.Unmarshal(body, &m) != nil {
		return
	}
	method, _ := m["method"].(string)
	params, _ := m["params"].(map[string]any)
	l.mu.Lock()
	defer l.mu.Unlock()
	switch method {
	case "initialize": // Lean was greeted already, or will be with the first file
		if w := l.out; w != nil {
			go deliver(w, map[string]any{"id": m["id"], "result": map[string]any{}})
		}
	case "textDocument/didOpen", "textDocument/didChange":
		doc, _ := params["textDocument"].(map[string]any)
		l.uri, _ = doc["uri"].(string)
		v, _ := doc["version"].(float64)
		l.version, l.has = int(v), true
		if method == "textDocument/didOpen" {
			l.text, _ = doc["text"].(string)
		} else if c, ok := params["contentChanges"].([]any); ok && len(c) == 1 {
			change, _ := c[0].(map[string]any)
			l.text, _ = change["text"].(string)
		}
		if !l.lent {
			l.show(l.prepare(l.text))
		}
	case "initialized", "textDocument/didClose", "":
	default:
		if l.lent && m["id"] != nil {
			l.held = append(l.held, m) // answered once Lean has the player's text back
			return
		}
		l.forward(m)
	}
}

// forward passes on a question about a place in the Server's file.
func (l *link) forward(m map[string]any) {
	params, _ := m["params"].(map[string]any)
	if doc, ok := params["textDocument"].(map[string]any); ok {
		doc["uri"] = wireURI
	}
	if pos, ok := params["position"].(map[string]any); ok {
		line, _ := pos["line"].(float64)
		pos["line"] = int(line) + l.wire.shift
	}
	l.post(m)
}

func (l *link) fromLean(body []byte) {
	var m message
	if json.Unmarshal(body, &m) != nil {
		return
	}
	l.mu.Lock()
	if m.Method != "" && m.ID != nil { // Lean asks us something; decline politely
		l.post(map[string]any{"id": m.ID, "result": nil})
		l.mu.Unlock()
		return
	}
	if m.Method == "" {
		var id string
		_ = json.Unmarshal(m.ID, &id)
		if ch := l.waiting[id]; ch != nil {
			delete(l.waiting, id)
			var err error
			if m.Error != nil {
				err = errors.New(m.Error.Message)
			}
			ch <- err
			l.mu.Unlock()
			return
		}
		w := l.out
		l.mu.Unlock()
		if w != nil && strings.HasPrefix(id, "voyage-") {
			deliverRaw(w, body)
		}
		return
	}
	var about struct {
		Version      *int
		TextDocument struct{ Version *int }
	}
	_ = json.Unmarshal(m.Params, &about)
	v := about.Version
	if v == nil {
		v = about.TextDocument.Version
	}
	if v != nil && *v != l.wireVer {
		l.mu.Unlock()
		return // about a text that Lean no longer has
	}
	if m.Method == "textDocument/publishDiagnostics" {
		l.diags = m.Params
	}
	w, uri, version, shift := l.out, l.uri, l.version, l.wire.shift
	quiet := l.lent || !l.has
	l.mu.Unlock()
	if w == nil || quiet {
		return
	}
	if p := moved(m.Method, m.Params, uri, version, shift); p != nil {
		deliver(w, map[string]any{"method": m.Method, "params": p})
	}
}

func deliver(w *io.PipeWriter, m map[string]any) {
	m["jsonrpc"] = "2.0"
	body, _ := json.Marshal(m)
	deliverRaw(w, body)
}

func deliverRaw(w *io.PipeWriter, body []byte) {
	_, _ = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
}

// moved rewrites a report for someone who knows nothing of the helpers.
func moved(method string, params json.RawMessage, uri string, version, shift int) map[string]any {
	var p map[string]any
	if json.Unmarshal(params, &p) != nil {
		return nil
	}
	// up moves a range and says whether any of it is in the player's text.
	up := func(v any) bool {
		r, _ := v.(map[string]any)
		visible := false
		for _, end := range []string{"start", "end"} {
			pos, _ := r[end].(map[string]any)
			line, _ := pos["line"].(float64)
			if n := int(line) - shift; n >= 0 {
				pos["line"], visible = n, true
			} else if pos != nil {
				pos["line"], pos["character"] = 0, 0
			}
		}
		return visible
	}
	switch method {
	case "textDocument/publishDiagnostics":
		p["uri"], p["version"] = uri, version
		list, _ := p["diagnostics"].([]any)
		kept := []any{}
		for _, x := range list {
			d, _ := x.(map[string]any)
			visible := up(d["range"])
			if full, ok := d["fullRange"]; ok {
				up(full)
			}
			severity, _ := d["severity"].(float64)
			if visible || severity == 1 { // an error up there is a fault of ours: show it
				d["message"] = explained(d["message"])
				kept = append(kept, d)
			}
		}
		p["diagnostics"] = kept
	case "$/lean/fileProgress":
		p["textDocument"] = map[string]any{"uri": uri, "version": version}
		list, _ := p["processing"].([]any)
		for _, x := range list {
			part, _ := x.(map[string]any)
			up(part["range"])
		}
	default:
		return nil
	}
	return p
}

// browserLimit is what the player reads when Lean ran out of stack.
const browserLimit = "Lean ran out of room in this browser tab. That is a limit of the web version, not a mistake found in your proof, but the proof is not checked. Try splitting it into smaller steps, or use the full game."

func stackFull(message string) bool {
	return strings.Contains(message, "stack is exhausted") || strings.Contains(message, "ran out of the browser's stack")
}

func explained(message any) string {
	text, _ := message.(string)
	switch {
	case stackFull(text):
		return browserLimit
	case strings.HasPrefix(text, "invalid 'import' command"):
		return "The web version has no such module. It offers plain Lean and the course files; Mathlib is in the full game."
	}
	return text
}

// check lends Lean to one text and returns everything Lean says about it.
func (l *link) check(ctx context.Context, text string, limit time.Duration) (diags []Diagnostic, axioms []string, stopped string) {
	l.checking.Lock()
	defer l.checking.Unlock()
	l.mu.Lock()
	l.lent = true
	want := l.prepare(text)
	l.mu.Unlock()
	defer l.giveBack()

	for tries := 1; ; tries++ {
		l.mu.Lock()
		if tries > 1 || l.wire.full != want.full {
			l.show(want)
		}
		l.nextID++
		id, answer := fmt.Sprintf("page-%d", l.nextID), make(chan error, 1)
		l.waiting[id] = answer
		l.post(map[string]any{"id": id, "method": "textDocument/waitForDiagnostics", "params": map[string]any{"uri": wireURI, "version": l.wireVer}})
		l.mu.Unlock()

		clock := time.NewTimer(limit)
		var err error
		select {
		case err = <-answer:
			clock.Stop()
		case <-clock.C:
			l.restart()
			return nil, nil, fmt.Sprintf("Lean was still working after %s, so I stopped it. Look for a loop, or a tactic with too much to search.", limit)
		case <-ctx.Done():
			clock.Stop()
			return nil, nil, "cancelled"
		}

		var what trouble
		failed := err != nil
		if failed {
			what = crashed
		} else {
			diags = l.read(text, want.shift)
			for _, d := range diags {
				if d.Severity == Error && d.Message == browserLimit {
					what, failed = outOfStack, true
				}
			}
		}
		if !failed {
			return diags, want.axioms, ""
		}
		switch recoverFrom(what, tries) {
		case giveUp:
			if what == crashed {
				return diags, nil, "Lean stopped several times on this file. It may need more memory or room than a browser tab has. Look for a computation that never ends, or use the full game."
			}
			return diags, nil, browserLimit
		case restart:
			l.restart()
		}
	}
}

// read turns the newest report into diagnostics, just as Server does.
func (l *link) read(text string, shift int) []Diagnostic {
	l.mu.Lock()
	raw := l.diags
	l.mu.Unlock()
	if raw == nil {
		return nil
	}
	const uri = "check"
	params, _ := json.Marshal(moved("textDocument/publishDiagnostics", raw, uri, 1, shift))
	reader := &Server{uri: uri, version: 1, lines: strings.Split(text, "\n")}
	if ev, ok := reader.translate(message{Method: "textDocument/publishDiagnostics", Params: params}).(Diagnosed); ok {
		return ev.Items
	}
	return nil
}

func (l *link) restart() { js.Global().Get("voyageLean").Call("restart") }

// giveBack shows Lean the player's text again and asks what had to wait.
func (l *link) giveBack() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lent = false
	if !l.has {
		return
	}
	// Even an unchanged text is sent again: its reports went to the check.
	l.show(l.prepare(l.text))
	for _, m := range l.held {
		l.forward(m)
	}
	l.held = nil
}

func (e *Env) compile(ctx context.Context, source string) compiled {
	diags, brought, stopped := page.check(ctx, source, e.Timeout)
	c := compiled{stopped: stopped}
	for _, d := range diags {
		c.note(d)
		c.failed = c.failed || d.Severity == Error
	}
	// The helpers' theorems are axioms only here. Their proofs are real.
	own := map[string]bool{}
	for _, a := range brought {
		own[a] = true
	}
	kept := c.axioms[:0]
	for _, a := range c.axioms {
		if !own[a] {
			kept = append(kept, a)
		}
	}
	c.axioms = kept
	return c
}

// runProgram lets Lean run main while it reads the file.
func (e *Env) runProgram(ctx context.Context, source string) (out string, code int, stopped string) {
	diags, _, stopped := page.check(ctx, source+"\n\n#eval main\n", e.Timeout)
	added := strings.Count(source, "\n") + 2
	for _, d := range diags {
		if d.Start.Line < added {
			continue
		}
		out += d.Message
		if d.Severity == Error {
			code = 1
		}
	}
	return out, code, stopped
}
