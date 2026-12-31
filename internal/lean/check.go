package lean

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Task is what the checker needs to know about a mission.
type Task struct {
	Source         string   // the player's file
	Tests          string   // behaviour checks such as #guard
	Contracts      string   // generated checks that the theorem statements are unchanged
	ExpectedOutput *string  // for programs: exactly what they must print
	Axioms         []string // full names of axioms the course itself supplies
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

var axiomLine = regexp.MustCompile(`(?s)depends on axioms: \[([^\]]*)\]`)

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

// smuggled lists axioms that neither Lean nor the course provides.
func (t Task) smuggled(used []string) []string {
	var bad []string
	for _, a := range used {
		if !slices.Contains(standardAxioms, a) && !slices.Contains(t.Axioms, a) && !slices.Contains(bad, a) {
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

// note keeps one message and what it says about the proof.
func (c *compiled) note(d Diagnostic) {
	if d.Kind == "hasSorry" || strings.Contains(d.Message, "declaration uses `sorry`") {
		c.sorry = true
	}
	for _, ax := range axiomLine.FindAllStringSubmatch(d.Message, -1) {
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
