package engine

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/lean"
)

func catalog(t *testing.T) *curriculum.Catalog {
	t.Helper()
	root, err := curriculum.FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := curriculum.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

// until reads messages until one satisfies f.
func until(t *testing.T, e *Engine, what string, f func(any) bool) {
	t.Helper()
	limit := time.After(40 * time.Second)
	for {
		select {
		case m, ok := <-e.Out():
			if !ok {
				t.Fatalf("engine closed before %s", what)
			}
			if f(m) {
				return
			}
		case <-limit:
			t.Fatalf("no %s", what)
		}
	}
}

const proof = "theorem t (p q : Prop) (hp : p) : p ∨ q := by\n  left\n  exact hp\n"

func TestGoalsFollowTheLatestText(t *testing.T) {
	cat := catalog(t)
	pack := cat.Course("intro").Pack
	if _, err := lean.Resolve(context.Background(), pack.Dir); err != nil {
		t.Skip(err)
	}
	e := New()
	defer e.Close()
	e.Show(pack, "a", proof)
	e.Ask("a", lean.Pos{Line: 1, Col: 6})
	until(t, e, "goal after left", func(m any) bool {
		g, ok := m.(GoalAt)
		return ok && g.Doc == "a" && len(g.Goals.Goals) == 1 && g.Goals.Goals[0].Target == "p"
	})
	// Many quick edits: the last one must win.
	var last string
	for i := range 40 {
		last = strings.Replace(proof, "left", "left"+strings.Repeat(" ", i%7), 1) + "-- " + strings.Repeat("x", i)
		e.Show(pack, "a", last)
		e.Ask("a", lean.Pos{Line: 2, Col: 10})
	}
	until(t, e, "answer for the last edit", func(m any) bool {
		g, ok := m.(GoalAt)
		return ok && g.Text == last && g.InProof && len(g.Goals.Goals) == 0
	})
	e.Show(pack, "a", strings.Replace(proof, "exact hp", "exact hq", 1))
	until(t, e, "error report", func(m any) bool {
		r, ok := m.(Report)
		return ok && len(r.Items) > 0 && strings.Contains(r.Items[0].Message, "hq")
	})
	e.Trace(pack, "b", proof)
	until(t, e, "trace", func(m any) bool {
		r, ok := m.(Traced)
		return ok && r.Err == nil && len(r.Steps) == 2 && len(r.Steps[1].After) == 0
	})
}

func TestEngineRestartsAfterACrash(t *testing.T) {
	cat := catalog(t)
	pack := cat.Course("intro").Pack
	if _, err := lean.Resolve(context.Background(), pack.Dir); err != nil {
		t.Skip(err)
	}
	e := New()
	defer e.Close()
	var srv *lean.Server
	begin := e.start
	e.start = func(ctx context.Context, p *curriculum.Pack) (*lean.Server, error) {
		s, err := begin(ctx, p)
		srv = s
		return s, err
	}
	e.Show(pack, "a", proof)
	until(t, e, "ready", func(m any) bool { s, ok := m.(Status); return ok && s.Phase == Ready })
	_ = syscall.Kill(srv.PID(), syscall.SIGKILL)
	e.Ask("a", lean.Pos{Line: 1, Col: 6})
	until(t, e, "goal after the restart", func(m any) bool {
		g, ok := m.(GoalAt)
		return ok && len(g.Goals.Goals) == 1
	})
}

func TestCloseLeavesNoProcess(t *testing.T) {
	cat := catalog(t)
	pack := cat.Course("intro").Pack
	if _, err := lean.Resolve(context.Background(), pack.Dir); err != nil {
		t.Skip(err)
	}
	e := New()
	var pid int
	begin := e.start
	e.start = func(ctx context.Context, p *curriculum.Pack) (*lean.Server, error) {
		s, err := begin(ctx, p)
		if err == nil {
			pid = s.PID()
		}
		return s, err
	}
	e.Show(pack, "a", proof)
	until(t, e, "ready", func(m any) bool { s, ok := m.(Status); return ok && s.Phase == Ready })
	e.Close()
	e.Close()
	if out, _ := exec.Command("ps", "-o", "pid=", "-g", strconv.Itoa(pid)).Output(); strings.TrimSpace(string(out)) != "" {
		t.Errorf("still running: %s", out)
	}
}

func TestMissingPackIsReported(t *testing.T) {
	e := New()
	defer e.Close()
	e.Show(&curriculum.Pack{ID: "none", Dir: t.TempDir()}, "a", proof)
	until(t, e, "failure", func(m any) bool { s, ok := m.(Status); return ok && s.Phase == Failed && s.Err != nil })
}
