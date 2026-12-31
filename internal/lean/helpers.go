package lean

import (
	"regexp"
	"strings"
)

// Helpers are the course files that missions import, prepared for a Lean that
// has no compiled course libraries, such as the one in a browser. A mission's
// helpers are placed above the player's text instead.
//
// web/helpers makes this file: proofs are left out, so every helper theorem is
// an axiom with the same statement. The real proofs are checked by "lake build".
type Helpers struct {
	Modules map[string]Module `json:"modules"`
}

// Module is one course file.
type Module struct {
	Imports []string `json:"imports,omitempty"`
	Parts   []Part   `json:"parts"`
	Axioms  []string `json:"axioms,omitempty"` // full names of the theorems left without proof
}

// Part is a stretch of a file. Grammar parts add notation, which Lean must see
// before it can read what follows.
type Part struct {
	Text    string `json:"text"`
	Grammar bool   `json:"grammar,omitempty"`
}

// Lean treats every command of a file one level deeper than the one before.
// A browser's stack is full after about 200, so all helpers become one command
// that runs the others in a loop.
const groupCommand = `syntax "voyage_block" command* "voyage_done" : command
macro_rules | ` + "`(voyage_block $cs* voyage_done) => return Lean.mkNullNode cs" + `
`

var importLine = regexp.MustCompile(`(?m)^[ \t]*import[ \t]+([^\s]+)[ \t]*$`)

// Above returns the helpers for a text, the text with its import lines
// blanked, and the axioms the helpers bring. Lines keep their numbers. An
// import that no course provides stays, so that Lean can complain about it.
func (h *Helpers) Above(text string) (above, rest string, axioms []string) {
	var order []Module
	seen := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		m := h.Modules[name]
		for _, dep := range m.Imports {
			visit(dep)
		}
		order = append(order, m)
	}
	unknown := false
	rest = importLine.ReplaceAllStringFunc(text, func(line string) string {
		name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "import"))
		if _, ok := h.Modules[name]; !ok {
			unknown = true
			return line
		}
		visit(name)
		return ""
	})
	if len(order) == 0 {
		if unknown { // something must come before it, or Lean goes looking for the file
			return groupCommand, rest, nil
		}
		return "", text, nil
	}
	var b strings.Builder
	b.WriteString(groupCommand)
	open := false
	for _, m := range order {
		axioms = append(axioms, m.Axioms...)
		for _, p := range m.Parts {
			if p.Grammar == open { // a group must close before grammar, and open after it
				if open {
					b.WriteString("voyage_done\n")
				} else {
					b.WriteString("voyage_block\n")
				}
				open = !open
			}
			b.WriteString(p.Text)
			b.WriteByte('\n')
		}
	}
	if open {
		b.WriteString("voyage_done\n")
	}
	return b.String(), rest, axioms
}
