package lean

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Server is one running Lean language server with at most one open file.
//
// Everything it learns arrives on Events. Goal and Hover block until Lean
// answers, so call them away from the UI loop.
type Server struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	events chan Event
	done   chan struct{}

	writeMu sync.Mutex // one message at a time on the wire

	mu      sync.Mutex
	nextID  int
	waiting map[string]chan reply
	uri     string
	version int
	lines   []string // the current text, to convert columns
	err     error
	closing bool
}

// Event is something the server reports by itself.
type Event interface{ event() }

// Diagnosed carries every message for the current version of the file.
type Diagnosed struct {
	URI     string
	Version int
	Items   []Diagnostic
}

// Progress says which lines Lean is still working on. Done means none.
type Progress struct {
	URI     string
	Version int
	From    int // first line still being processed
	Done    bool
	Crashed bool // Lean gave up on this file; it restarts at the next edit
}

// Exited is the last event. Err is nil after Close.
type Exited struct{ Err error }

func (Diagnosed) event() {}
func (Progress) event()  {}
func (Exited) event()    {}

// ErrStale means the file changed while Lean was working out an answer.
var ErrStale = errors.New("the file changed")

type reply struct {
	result json.RawMessage
	err    error
}

type message struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Start launches a language server for this pack.
func (e *Env) Start(ctx context.Context) (*Server, error) {
	return start(ctx, e.command(context.Background(), "--server"), 2*e.MemoryMB)
}

func start(ctx context.Context, cmd *exec.Cmd, limitMB int) (*Server, error) {
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &Server{cmd: cmd, in: in, events: make(chan Event, 64), done: make(chan struct{}), waiting: map[string]chan reply{}}
	go s.read(bufio.NewReaderSize(out, 1<<16))
	go guard(cmd.Process.Pid, limitMB, 2*time.Second, s.done, func(mb int) {
		s.fail(fmt.Errorf("the live goal engine was using %.1f GB of memory, so I stopped it", float64(mb)/1024))
		_ = killGroup(cmd.Process.Pid)
	})
	if _, err := s.request(ctx, "initialize", map[string]any{
		"processId": nil, "rootUri": nil, "capabilities": map[string]any{},
	}); err != nil {
		s.Close()
		return nil, fmt.Errorf("the Lean language server did not start: %w", err)
	}
	if err := s.notify("initialized", map[string]any{}); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// Events delivers reports in order. It is closed after Exited.
func (s *Server) Events() <-chan Event { return s.events }

// Open shows Lean a file, replacing the one that was open. The name only needs
// to be unique; nothing is read from disk. An "untitled:" address also stops
// Lean asking Lake how to build the file, which would cost half a second.
func (s *Server) Open(name, text string) (uri string, err error) {
	s.mu.Lock()
	old := s.uri
	s.uri, s.version, s.lines = "untitled:"+name+".lean", 1, strings.Split(text, "\n")
	uri = s.uri
	s.mu.Unlock()
	if old == uri {
		return uri, s.Change(text)
	}
	if old != "" {
		if err := s.notify("textDocument/didClose", map[string]any{"textDocument": map[string]any{"uri": old}}); err != nil {
			return uri, err
		}
	}
	return uri, s.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
		"uri": uri, "languageId": "lean4", "version": 1, "text": text,
	}})
}

// Change sends the whole new text. Lean itself works out what to redo.
func (s *Server) Change(text string) error {
	s.mu.Lock()
	s.version++
	s.lines = strings.Split(text, "\n")
	uri, version := s.uri, s.version
	s.mu.Unlock()
	return s.notify("textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": uri, "version": version},
		"contentChanges": []any{map[string]any{"text": text}},
	})
}

// Version is the version of the text last sent.
func (s *Server) Version() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version
}

func (s *Server) at(p Pos) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	line := ""
	if p.Line >= 0 && p.Line < len(s.lines) {
		line = s.lines[p.Line]
	}
	return map[string]any{
		"textDocument": map[string]any{"uri": s.uri},
		"position":     map[string]any{"line": p.Line, "character": toUTF16(line, p.Col)},
	}
}

// Goals is what Lean says about one place in a file.
type Goals struct {
	InProof bool   // the cursor is inside a tactic proof
	Goals   []Goal // empty and InProof: nothing left to prove here
}

// Goal reports the goals at a position: tactic goals inside a proof, or the
// expected type inside a term.
func (s *Server) Goal(ctx context.Context, p Pos) (Goals, error) {
	raw, err := s.request(ctx, "$/lean/plainGoal", s.at(p))
	if err != nil {
		return Goals{}, err
	}
	var tactic *struct{ Goals []string }
	if err := json.Unmarshal(raw, &tactic); err != nil {
		return Goals{}, err
	}
	if tactic != nil {
		g := Goals{InProof: true}
		for _, t := range tactic.Goals {
			g.Goals = append(g.Goals, ParseGoal(t))
		}
		return g, nil
	}
	if raw, err = s.request(ctx, "$/lean/plainTermGoal", s.at(p)); err != nil {
		return Goals{}, err
	}
	var term *struct{ Goal string }
	if err := json.Unmarshal(raw, &term); err != nil || term == nil {
		return Goals{}, err
	}
	return Goals{Goals: []Goal{ParseGoal(term.Goal)}}, nil
}

// Hover returns the type and documentation of the name at a position.
func (s *Server) Hover(ctx context.Context, p Pos) (string, error) {
	raw, err := s.request(ctx, "textDocument/hover", s.at(p))
	if err != nil {
		return "", err
	}
	var h *struct{ Contents struct{ Value string } }
	if err := json.Unmarshal(raw, &h); err != nil || h == nil {
		return "", err
	}
	return h.Contents.Value, nil
}

// Close stops the server and waits for it to go.
func (s *Server) Close() {
	s.mu.Lock()
	s.closing = true
	s.mu.Unlock()
	_ = s.in.Close()
	_ = killGroup(s.cmd.Process.Pid)
	<-s.done
}

func (s *Server) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		s.err = err
	}
}

func (s *Server) write(m map[string]any) error {
	m["jsonrpc"] = "2.0"
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err = fmt.Fprintf(s.in, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func (s *Server) notify(method string, params any) error {
	return s.write(map[string]any{"method": method, "params": params})
}

func (s *Server) request(ctx context.Context, method string, params any) (json.RawMessage, error) {
	ch := make(chan reply, 1)
	s.mu.Lock()
	s.nextID++
	// Lean numbers its own requests to us from zero. Text ids keep the two
	// kinds of answers apart.
	id := "voyage-" + strconv.Itoa(s.nextID)
	s.waiting[id] = ch
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.waiting, id)
		s.mu.Unlock()
	}()
	if err := s.write(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		return r.result, r.err
	case <-ctx.Done():
		_ = s.notify("$/cancelRequest", map[string]any{"id": id})
		return nil, ctx.Err()
	case <-s.done:
		return nil, s.exitError()
	}
}

func (s *Server) exitError() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	return errors.New("the Lean language server stopped")
}

// read handles everything the server sends, until it stops.
func (s *Server) read(r *bufio.Reader) {
	for {
		m, err := readMessage(r)
		if err != nil {
			break
		}
		switch {
		case m.Method != "" && m.ID != nil: // Lean asks us something; decline politely
			_ = s.write(map[string]any{"id": m.ID, "result": nil})
		case m.Method != "":
			if ev := s.translate(m); ev != nil {
				s.events <- ev
			}
		default:
			s.answer(m)
		}
	}
	waitErr := s.cmd.Wait()
	_ = killGroup(s.cmd.Process.Pid)
	s.mu.Lock()
	if s.err == nil && !s.closing {
		s.err = fmt.Errorf("the Lean language server stopped unexpectedly (%v)", waitErr)
	}
	err := s.err
	if s.closing {
		err = nil
	}
	s.mu.Unlock()
	close(s.done)
	s.events <- Exited{Err: err}
	close(s.events)
}

func readMessage(r *bufio.Reader) (message, error) {
	var m message
	head, err := textproto.NewReader(r).ReadMIMEHeader()
	if err != nil {
		return m, err
	}
	n, err := strconv.Atoi(head.Get("Content-Length"))
	if err != nil || n < 0 || n > 256<<20 {
		return m, fmt.Errorf("bad message length %q", head.Get("Content-Length"))
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return m, err
	}
	return m, json.Unmarshal(body, &m)
}

func (s *Server) answer(m message) {
	var id string
	if json.Unmarshal(m.ID, &id) != nil {
		return
	}
	s.mu.Lock()
	ch := s.waiting[id]
	s.mu.Unlock()
	if ch == nil {
		return // cancelled meanwhile
	}
	r := reply{result: m.Result}
	if m.Error != nil {
		switch m.Error.Code {
		case -32801, -32800, -32802: // content modified, cancelled
			r.err = ErrStale
		default:
			r.err = errors.New(m.Error.Message)
		}
	}
	ch <- r
}

func (s *Server) translate(m message) Event {
	type lspPos struct{ Line, Character int }
	type lspRange struct{ Start, End lspPos }
	switch m.Method {
	case "textDocument/publishDiagnostics":
		var p struct {
			URI         string
			Version     *int
			Diagnostics []struct {
				Range     lspRange
				FullRange *lspRange
				Severity  Severity
				Message   string
				Code      json.RawMessage
			}
		}
		if json.Unmarshal(m.Params, &p) != nil {
			return nil
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if p.URI != s.uri || (p.Version != nil && *p.Version != s.version) {
			return nil // about text we no longer have
		}
		conv := func(q lspPos) Pos {
			if q.Line < len(s.lines) {
				return Pos{q.Line, fromUTF16(s.lines[q.Line], q.Character)}
			}
			return Pos{q.Line, q.Character}
		}
		ev := Diagnosed{URI: p.URI, Version: s.version}
		for _, d := range p.Diagnostics {
			ev.Items = append(ev.Items, Diagnostic{Start: conv(d.Range.Start), End: conv(d.Range.End), Severity: d.Severity, Message: d.Message})
		}
		return ev
	case "$/lean/fileProgress":
		var p struct {
			TextDocument struct {
				URI     string
				Version *int
			}
			Processing []struct {
				Range lspRange
				Kind  int
			}
		}
		if json.Unmarshal(m.Params, &p) != nil {
			return nil
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if p.TextDocument.URI != s.uri || (p.TextDocument.Version != nil && *p.TextDocument.Version != s.version) {
			return nil
		}
		ev := Progress{URI: s.uri, Version: s.version, Done: len(p.Processing) == 0}
		for i, x := range p.Processing {
			if i == 0 || x.Range.Start.Line < ev.From {
				ev.From = x.Range.Start.Line
			}
			ev.Crashed = ev.Crashed || x.Kind == 2
		}
		return ev
	}
	return nil
}

// PID is the server's process, which leads its own process group.
func (s *Server) PID() int { return s.cmd.Process.Pid }
