package lean

import (
	"context"
	"strings"
	"unicode/utf8"
)

// TraceStep is one line of a proof with the goals around it, as Lean displays
// them.
type TraceStep struct {
	Line          int // zero-based
	Text          string
	Before, After []string
}

// Trace walks through the proofs in the open file and records the goals before
// and after every line of tactics. code is the text with comments blanked out.
func (s *Server) Trace(ctx context.Context, text, code string) ([]TraceStep, error) {
	var out []TraceStep
	raw := strings.Split(text, "\n")
	for n, line := range strings.Split(code, "\n") {
		start, end := tacticSpan(line)
		if start == end {
			continue
		}
		before, err := s.Goal(ctx, Pos{n, start})
		if err != nil {
			return out, err
		}
		if !before.InProof || len(before.Goals) == 0 {
			continue // a statement, or something outside any proof
		}
		after, err := s.Goal(ctx, Pos{n, end})
		if err != nil {
			return out, err
		}
		step := TraceStep{Line: n, Text: strings.TrimSpace(raw[n]), Before: raws(before), After: []string{}}
		if after.InProof {
			step.After = raws(after)
		}
		out = append(out, step)
	}
	return out, nil
}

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
