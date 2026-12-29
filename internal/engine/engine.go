// Package engine keeps Lean running behind the interface. The interface says
// what it wants to see and never waits; answers arrive as messages.
package engine

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/lean"
)

// Phase is what the engine is doing.
type Phase int

const (
	Off     Phase = iota
	Warming       // starting, or loading the imports
	Busy          // working through the file
	Ready
	Failed
)

// Messages sent on Out. Doc names the document they are about.
type (
	Status struct {
		Doc   string
		Phase Phase
		From  int // while busy: the first line not processed yet
		Err   error
	}
	Report struct {
		Doc   string
		Text  string // the text the messages are about
		Items []lean.Diagnostic
	}
	GoalAt struct {
		Doc  string
		Text string
		Pos  lean.Pos
		lean.Goals
	}
	Traced struct {
		Doc   string
		Steps []lean.TraceStep
		Err   error
	}
)

type document struct {
	pack      *curriculum.Pack
	id, text  string
	goal      *lean.Pos
	goalCount int
	trace     bool
}

// Engine owns at most one Lean server at a time.
type Engine struct {
	out  chan any
	wake chan struct{}
	stop context.CancelFunc
	ctx  context.Context
	done chan struct{}

	mu     sync.Mutex
	want   document
	closed bool

	envMu sync.Mutex
	envs  map[string]*lean.Env

	start func(ctx context.Context, p *curriculum.Pack) (*lean.Server, error) // replaced in tests
}

// New makes an engine. Nothing runs until Show is called.
func New() *Engine {
	e := &Engine{out: make(chan any, 256), wake: make(chan struct{}, 1), done: make(chan struct{}), envs: map[string]*lean.Env{}}
	e.ctx, e.stop = context.WithCancel(context.Background())
	e.start = func(ctx context.Context, p *curriculum.Pack) (*lean.Server, error) {
		env, err := e.Env(ctx, p)
		if err != nil {
			return nil, err
		}
		return env.Start(ctx)
	}
	go e.run()
	return e
}

// Out delivers messages in order. It is closed after Close.
func (e *Engine) Out() <-chan any { return e.out }

// Env finds the Lean installation of a pack, once.
func (e *Engine) Env(ctx context.Context, p *curriculum.Pack) (*lean.Env, error) {
	e.envMu.Lock()
	defer e.envMu.Unlock()
	if env := e.envs[p.Dir]; env != nil {
		return env, nil
	}
	env, err := lean.Resolve(ctx, p.Dir)
	if err == nil {
		e.envs[p.Dir] = env
	}
	return env, err
}

func (e *Engine) update(f func(*document)) {
	e.mu.Lock()
	f(&e.want)
	e.mu.Unlock()
	select {
	case e.wake <- struct{}{}:
	default: // already awake
	}
}

// Show switches to a document, or sends its new text.
func (e *Engine) Show(p *curriculum.Pack, id, text string) {
	e.update(func(d *document) {
		if d.id != id || d.pack != p {
			*d = document{pack: p, id: id, goalCount: d.goalCount}
		}
		d.text = text
	})
}

// Ask requests the goal at a place in the document shown.
func (e *Engine) Ask(id string, p lean.Pos) {
	e.update(func(d *document) {
		if d.id == id {
			d.goal = &p
			d.goalCount++
		}
	})
}

// Trace opens a document and records its proofs step by step.
func (e *Engine) Trace(p *curriculum.Pack, id, text string) {
	e.update(func(d *document) { *d = document{pack: p, id: id, text: text, goalCount: d.goalCount, trace: true} })
}

// Rest stops the server until the next Show.
func (e *Engine) Rest() { e.update(func(d *document) { *d = document{goalCount: d.goalCount} }) }

// Close stops everything and waits for it.
func (e *Engine) Close() {
	e.mu.Lock()
	first := !e.closed
	e.closed = true
	e.mu.Unlock()
	if first {
		e.stop()
		go func() { // whoever listened to Out may be gone
			for range e.out {
			}
		}()
	}
	<-e.done
}

func (e *Engine) send(m any) {
	select {
	case e.out <- m:
	case <-e.ctx.Done():
	}
}

func (e *Engine) run() {
	defer close(e.done)
	defer close(e.out)
	var (
		srv      *lean.Server
		events   <-chan lean.Event
		pack     *curriculum.Pack
		shown    document
		uri      string
		warm     bool // the document's imports are loaded
		failures int
		lastFail time.Time
		cancel   = func() {}
		asked    int
		pending  sync.WaitGroup
		retry    <-chan time.Time
	)
	halt := func() {
		cancel()
		if srv != nil {
			go func(ch <-chan lean.Event) {
				for range ch {
				}
			}(events)
			srv.Close()
		}
		srv, events, shown, uri, asked = nil, nil, document{}, "", 0
	}
	defer func() { halt(); pending.Wait() }()

	reconcile := func() {
		e.mu.Lock()
		want := e.want
		e.mu.Unlock()
		if want.pack == nil {
			halt()
			return
		}
		if srv != nil && pack != want.pack {
			halt()
		}
		if srv == nil {
			if time.Since(lastFail) > time.Minute {
				failures = 0
			}
			if failures >= 3 && shown.id == want.id && shown.text == want.text {
				return // it keeps dying on this very text; wait for an edit
			}
			e.send(Status{Doc: want.id, Phase: Warming})
			s, err := e.start(e.ctx, want.pack)
			if err != nil {
				if e.ctx.Err() == nil {
					e.send(Status{Doc: want.id, Phase: Failed, Err: err})
				}
				return
			}
			srv, events, pack = s, s.Events(), want.pack
			shown = document{}
		}
		if shown.id != want.id {
			cancel()
			warm = false
			e.send(Status{Doc: want.id, Phase: Warming})
			u, err := srv.Open(want.id, want.text)
			if err != nil {
				return // the Exited event tells why
			}
			uri, asked = u, 0
		} else if shown.text != want.text {
			if err := srv.Change(want.text); err != nil {
				return
			}
			asked = 0
		}
		trace := want.trace && !(shown.trace && shown.id == want.id && shown.text == want.text)
		shown = want
		if trace {
			cancel()
			ctx, c := context.WithCancel(e.ctx)
			cancel = c
			s := srv
			pending.Go(func() {
				steps, err := s.Trace(ctx, want.text, curriculum.Code(want.text))
				if ctx.Err() == nil {
					e.send(Traced{Doc: want.id, Steps: steps, Err: err})
				}
			})
		} else if want.goal != nil && asked != want.goalCount {
			asked = want.goalCount
			cancel()
			ctx, c := context.WithCancel(e.ctx)
			cancel = c
			s := srv
			pending.Go(func() {
				g, err := s.Goal(ctx, *want.goal)
				if err == nil {
					e.send(GoalAt{Doc: want.id, Text: want.text, Pos: *want.goal, Goals: g})
				}
			})
		}
	}

	for {
		select {
		case <-e.ctx.Done():
			return
		case <-retry:
			retry = nil
			reconcile()
		case <-e.wake:
			reconcile()
		case ev, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			switch ev := ev.(type) {
			case lean.Diagnosed:
				if ev.URI == uri && srv != nil && ev.Version == srv.Version() {
					e.send(Report{Doc: shown.id, Text: shown.text, Items: ev.Items})
				}
			case lean.Progress:
				if ev.URI != uri {
					continue
				}
				switch {
				case ev.Crashed:
					e.send(Status{Doc: shown.id, Phase: Failed, Err: errors.New("Lean gave up on this file. It restarts when you change something")})
				case ev.Done:
					warm = true
					e.send(Status{Doc: shown.id, Phase: Ready})
				case warm || ev.From > 0:
					warm = true
					e.send(Status{Doc: shown.id, Phase: Busy, From: ev.From})
				}
			case lean.Exited:
				failed := shown
				halt()
				failures++
				lastFail = time.Now()
				err := ev.Err
				if err == nil {
					err = errors.New("Lean stopped")
				}
				if failures >= 3 {
					shown = failed // remembered, so the same text is not tried again
					e.send(Status{Doc: failed.id, Phase: Failed, Err: err})
				} else {
					e.send(Status{Doc: failed.id, Phase: Warming, Err: err})
					retry = time.After(time.Duration(failures) * 300 * time.Millisecond)
				}
			}
		}
	}
}

// Check judges a mission. It runs apart from the server.
func (e *Engine) Check(ctx context.Context, m *curriculum.Mission, source string) (lean.Result, error) {
	env, err := e.Env(ctx, m.Unit.Course.Pack)
	if err != nil {
		return lean.Result{}, err
	}
	return env.Check(ctx, lean.Task{
		Source: source, Tests: m.Tests, Contracts: m.Contracts,
		ExpectedOutput: m.ExpectedOutput, Axioms: m.Unit.Course.Axioms,
	}), nil
}

// PackDir is where outside editors should start for a mission.
func PackDir(m *curriculum.Mission) string { return filepath.Clean(m.Unit.Course.Pack.Dir) }
