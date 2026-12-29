package lean

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Task is what the checker needs to know about a mission.
type Task struct {
	Source         string  // the player's file
	Tests          string  // behaviour checks such as #guard
	Contracts      string  // generated checks that the theorem statements are unchanged
	ExpectedOutput *string // for programs: exactly what they must print
	Template       string  // the original file, whose own axioms are allowed
}

type Outcome int

const (
	Passed      Outcome = iota
	Unfinished          // compiles, but a sorry remains
	Broken              // the player's file has errors
	OffTask             // compiles, but fails the tests or changed the statement
	WrongOutput         // compiles, but prints something else
	Smuggled            // proved with an axiom that assumes the answer
	Stopped             // ran out of time or memory
)

func (o Outcome) String() string {
	return [...]string{"passed", "unfinished", "broken", "off task", "wrong output", "smuggled axiom", "stopped"}[o]
}

// Result is the verdict on one check.
type Result struct {
	Outcome          Outcome
	Diagnostics      []Diagnostic // in the player's file
	CheckDiagnostics []Diagnostic // from the checks added after it
	Expected, Actual string       // for WrongOutput
	Axioms           []string     // for Smuggled
	Detail           string       // for Stopped, or a program that failed
	Took             time.Duration
}

var (
	axiomLine = regexp.MustCompile(`(?s)depends on axioms: \[([^\]]*)\]`)
	axiomDecl = regexp.MustCompile(`(?m)^\s*(?:@\[[^\]]*\]\s*)?(?:(?:private|protected|noncomputable|unsafe)\s+)*axiom\s+(\S+)`)
)

var standardAxioms = []string{"propext", "Classical.choice", "Quot.sound"}

// Check judges a mission in the same three phases as leanlings:
//
//  1. compile the player's file alone, so errors point at the right lines;
//  2. compile it again with the tests and theorem contracts added below;
//  3. for programs, run it and compare what it prints.
//
// One rule is stricter than leanlings: a proof may not rest on an axiom that
// the mission did not supply, which also rules out native_decide.
func (e *Env) Check(ctx context.Context, t Task) Result {
	began := time.Now()
	finish := func(r Result) Result { r.Took = time.Since(began); return r }

	first := e.compile(ctx, t.Source)
	if first.stopped != "" {
		return finish(Result{Outcome: Stopped, Detail: first.stopped, Diagnostics: first.diags})
	}
	if first.failed {
		return finish(Result{Outcome: Broken, Diagnostics: first.diags, Detail: first.extra})
	}
	if first.sorry {
		return finish(Result{Outcome: Unfinished, Diagnostics: first.diags})
	}
	res := Result{Outcome: Passed, Diagnostics: first.diags}

	if checks := t.Tests + "\n" + t.Contracts; strings.TrimSpace(checks) != "" {
		second := e.compile(ctx, t.Source+"\n\n"+checks)
		added := strings.Count(t.Source, "\n") + 2 // first line of the checks
		for _, d := range second.diags {
			if d.Start.Line >= added && d.Severity == Error {
				d.Start.Line -= added
				d.End.Line -= added
				res.CheckDiagnostics = append(res.CheckDiagnostics, d)
			}
		}
		switch {
		case second.stopped != "":
			res.Outcome, res.Detail = Stopped, second.stopped
		case second.failed:
			res.Outcome, res.Detail = OffTask, second.extra
		case second.sorry:
			res.Outcome = Unfinished
		default:
			if bad := t.smuggled(second.axioms); len(bad) > 0 {
				res.Outcome, res.Axioms = Smuggled, bad
			}
		}
		if res.Outcome != Passed {
			return finish(res)
		}
	}

	if t.ExpectedOutput != nil {
		out, code, stopped := e.runProgram(ctx, t.Source)
		want := strings.ReplaceAll(*t.ExpectedOutput, "\r\n", "\n")
		switch {
		case stopped != "":
			res.Outcome, res.Detail = Stopped, stopped
		case code != 0:
			res.Outcome, res.Detail = WrongOutput, "The program compiles, but it failed while running:\n"+out
		case strings.ReplaceAll(out, "\r\n", "\n") != want:
			res.Outcome, res.Expected, res.Actual = WrongOutput, want, out
		}
	}
	return finish(res)
}

// smuggled lists axioms that neither Lean nor the mission's template provides.
func (t Task) smuggled(used []string) []string {
	allowed := slices.Clone(standardAxioms)
	for _, m := range axiomDecl.FindAllStringSubmatch(t.Template, -1) {
		allowed = append(allowed, m[1])
	}
	var bad []string
	for _, a := range used {
		ok := slices.ContainsFunc(allowed, func(s string) bool { return a == s || strings.HasSuffix(a, "."+s) })
		if !ok && !slices.Contains(bad, a) {
			bad = append(bad, a)
		}
	}
	return bad
}

type compiled struct {
	failed, sorry  bool
	stopped, extra string
	diags          []Diagnostic
	axioms         []string
}

func (e *Env) compile(ctx context.Context, source string) compiled {
	out, stderr, code, stopped := e.run(ctx, source, "--json")
	c := compiled{failed: code != 0, stopped: stopped}
	var extra []string
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		var m struct {
			Severity string `json:"severity"`
			Data     string `json:"data"`
			Kind     string `json:"kind"`
			Pos      struct{ Line, Column int }
			EndPos   *struct{ Line, Column int }
		}
		if json.Unmarshal([]byte(line), &m) != nil || m.Severity == "" {
			extra = append(extra, line) // printed by the player's own program
			continue
		}
		d := Diagnostic{Start: Pos{m.Pos.Line - 1, m.Pos.Column}, Message: m.Data, Kind: m.Kind}
		d.End = d.Start
		if m.EndPos != nil {
			d.End = Pos{m.EndPos.Line - 1, m.EndPos.Column}
		}
		switch m.Severity {
		case "error":
			d.Severity = Error
		case "warning":
			d.Severity = Warning
		default:
			d.Severity = Info
		}
		if m.Kind == "hasSorry" || strings.Contains(m.Data, "declaration uses `sorry`") {
			c.sorry = true
		}
		for _, ax := range axiomLine.FindAllStringSubmatch(m.Data, -1) {
			for _, a := range strings.Split(ax[1], ",") {
				if a = strings.TrimSpace(a); a == "sorryAx" {
					c.sorry = true
				} else if a != "" {
					c.axioms = append(c.axioms, a)
				}
			}
		}
		c.diags = append(c.diags, d)
	}
	if stderr != "" {
		extra = append(extra, stderr)
	}
	c.extra = strings.TrimSpace(strings.Join(extra, "\n"))
	return c
}

func (e *Env) runProgram(ctx context.Context, source string) (out string, code int, stopped string) {
	stdout, stderr, code, stopped := e.run(ctx, source, "--run")
	if code != 0 {
		stdout += stderr
	}
	return stdout, code, stopped
}

// maxOutput keeps a program that prints forever from filling memory.
const maxOutput = 4 << 20

type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := maxOutput - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// run compiles source from a throwaway folder, under a time and memory limit.
func (e *Env) run(ctx context.Context, source, mode string) (stdout, stderr string, code int, stopped string) {
	dir, err := os.MkdirTemp("", "voyage-")
	if err != nil {
		return "", "", 1, err.Error()
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "Mission.lean")
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		return "", "", 1, err.Error()
	}
	ctx, cancel := context.WithTimeout(ctx, e.Timeout)
	defer cancel()
	cmd := e.command(ctx, "--root="+dir, mode, file)
	var outBuf, errBuf limitedBuffer
	cmd.Stdout, cmd.Stderr = &outBuf, &errBuf
	if err := cmd.Start(); err != nil {
		return "", "", 1, err.Error()
	}
	done, tooBig := make(chan struct{}), make(chan int, 1)
	go guard(cmd.Process.Pid, e.MemoryMB, 250*time.Millisecond, done, func(mb int) {
		tooBig <- mb
		_ = killGroup(cmd.Process.Pid)
	})
	err = cmd.Wait()
	close(done)
	stdout, stderr = outBuf.String(), errBuf.String()
	select {
	case mb := <-tooBig:
		return stdout, stderr, 1, fmt.Sprintf("Lean was using %.1f GB of memory, so I stopped it. Look for a computation that never ends or grows without limit.", float64(mb)/1024)
	default:
	}
	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return stdout, stderr, 1, fmt.Sprintf("Lean was still working after %s, so I stopped it. Look for a loop, or a tactic with too much to search.", e.Timeout)
		}
		return stdout, stderr, 1, "cancelled"
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout, stderr, exit.ExitCode(), ""
	}
	if err != nil {
		return stdout, stderr, 1, err.Error()
	}
	return stdout, stderr, 0, ""
}
