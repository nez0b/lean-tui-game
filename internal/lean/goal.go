package lean

import (
	"strings"
	"unicode"
)

// Goal is one thing left to prove, with what is known so far.
type Goal struct {
	Case   string
	Hyps   []Hyp
	Target string
	Raw    string
}

// Hyp is one or more names sharing a type, such as "m n : Nat".
type Hyp struct {
	Names string
	Type  string
	Value string // for let-bound names
}

// ParseGoal reads Lean's plain text goal display.
func ParseGoal(raw string) Goal {
	g := Goal{Raw: raw}
	var entries []string
	inTarget := false
	for _, line := range strings.Split(raw, "\n") {
		switch {
		case inTarget:
			g.Target += "\n" + line
		case strings.HasPrefix(line, "⊢"):
			g.Target, inTarget = strings.TrimSpace(strings.TrimPrefix(line, "⊢")), true
		case strings.HasPrefix(line, "case ") && len(entries) == 0:
			g.Case = strings.TrimPrefix(line, "case ")
		case line != "" && unicode.IsSpace([]rune(line)[0]) && len(entries) > 0:
			entries[len(entries)-1] += "\n" + line // a long type, continued
		case line != "":
			entries = append(entries, line)
		}
	}
	for _, e := range entries {
		names, typ, ok := strings.Cut(e, " : ")
		if !ok {
			names, typ, ok = strings.Cut(e, " :\n") // the type starts on its own line
		}
		if !ok {
			g.Hyps = append(g.Hyps, Hyp{Type: e})
			continue
		}
		h := Hyp{Names: names, Type: strings.TrimSpace(typ)}
		if t, v, ok := strings.Cut(h.Type, " := "); ok {
			h.Type, h.Value = t, v
		}
		g.Hyps = append(g.Hyps, h)
	}
	return g
}
