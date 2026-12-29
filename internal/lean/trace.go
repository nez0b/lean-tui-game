package lean

import (
	"context"
	"strings"
	"unicode/utf8"
)

// TraceStep is one tactic with the goals around it, as Lean displays them.
type TraceStep struct {
	Line          int    // zero-based
	Text          string // more than one line when the tactic goes on below
	Before, After []string
}

// Trace walks through the proofs in the open file and records the goals before
// and after every tactic. code is the text with comments blanked out.
func (s *Server) Trace(ctx context.Context, text, code string) ([]TraceStep, error) {
	lines, raw := strings.Split(code, "\n"), strings.Split(text, "\n")
	before := make([][]string, len(lines)) // nil where no tactic starts
	for n, line := range lines {
		start, end := tacticSpan(line)
		if start == end {
			continue
		}
		g, err := s.Goal(ctx, Pos{n, start})
		if err != nil {
			return nil, err
		}
		if g.InProof && len(g.Goals) > 0 {
			before[n] = raws(g)
		}
	}
	var out []TraceStep
	for n := range lines {
		if before[n] == nil {
			continue
		}
		last := lastLine(lines, before, n)
		_, end := tacticSpan(lines[last])
		g, err := s.Goal(ctx, Pos{last, end})
		if err != nil {
			return out, err
		}
		step := TraceStep{Line: n, Text: strings.TrimSpace(strings.Join(raw[n:last+1], "\n")), Before: before[n], After: []string{}}
		if inner := opened(lines, before, n, last); inner != nil {
			step.After = inner
		} else if g.InProof && len(g.Goals) > 0 {
			step.After = raws(g)
		} else if next := sibling(lines, before, n, last); next != nil {
			step.After = next // the cursor was inside "have h : p := by tac"
		}
		out = append(out, step)
	}
	return out, nil
}

// lastLine finds where the tactic that starts on line n ends: deeper lines
// that hold no tactic of their own belong to it, as in a calc chain.
func lastLine(lines []string, before [][]string, n int) int {
	start, _ := tacticSpan(lines[n])
	last := n
	for i := n + 1; i < len(lines) && before[i] == nil; i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		if indent(lines[i]) <= start || isArm(lines[i]) {
			break
		}
		last = i
	}
	return last
}

// opened returns the goals that a tactic hands to the lines nested in it: one
// for each "| case =>" below it, or the first inner goal of a block. Asked at
// the end of such a line, Lean would show the goal from before it, or none.
func opened(lines []string, before [][]string, n, last int) []string {
	start, _ := tacticSpan(lines[n])
	var goals []string
	arms := -1 // the column of the cases
	for i := last + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		in := indent(lines[i])
		if in < start || in == start && !isArm(lines[i]) {
			break
		}
		if arms < 0 && !isArm(lines[i]) {
			if before[i] == nil {
				return nil
			}
			return before[i]
		}
		if isArm(lines[i]) && (arms < 0 || in == arms) {
			arms = in
			for k := i; k < len(lines) && (k == i || !isArm(lines[k])); k++ {
				if before[k] != nil {
					goals = append(goals, before[k][0])
					break
				}
			}
		}
	}
	return goals
}

// sibling returns the goals at the next line of the same block, if any.
func sibling(lines []string, before [][]string, n, last int) []string {
	start, _ := tacticSpan(lines[n])
	for i := last + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		if indent(lines[i]) == start && !isArm(lines[i]) {
			return before[i]
		}
		break
	}
	return nil
}

func indent(line string) int { return len(line) - len(strings.TrimLeft(line, " ")) }

func isArm(line string) bool { return strings.HasPrefix(strings.TrimLeft(line, " "), "|") }

func raws(g Goals) []string {
	out := []string{}
	for _, goal := range g.Goals {
		out = append(out, goal.Raw)
	}
	return out
}

// tacticSpan finds the columns where the tactic on a line starts and ends,
// skipping bullets and "| zero =>".
func tacticSpan(line string) (int, int) {
	rest := strings.TrimRight(line, " ")
	end := utf8.RuneCountInString(rest)
	for {
		trimmed := strings.TrimLeft(rest, " ")
		if t, ok := strings.CutPrefix(trimmed, "·"); ok {
			rest = t
			continue
		}
		if strings.HasPrefix(trimmed, "|") || strings.HasPrefix(trimmed, "case ") || strings.HasPrefix(trimmed, "next ") {
			if _, t, ok := strings.Cut(trimmed, "=>"); ok {
				rest = t
				continue
			}
		}
		return end - utf8.RuneCountInString(trimmed), end
	}
}
