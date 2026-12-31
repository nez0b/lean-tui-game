// Command helpers prepares the course files for the web version, whose Lean
// has no compiled course libraries: see lean.Helpers.
//
//	go run ./web/helpers -o web/dist/packs/core/helpers.json
//	go run ./web/helpers -check DIR   also writes every mission as one plain Lean file
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/lean"
)

func main() {
	out := flag.String("o", "", "where to write the helpers")
	check := flag.String("check", "", "folder for one self-contained Lean file per mission, to test with normal Lean")
	flag.Parse()
	h, err := collect("packs/core/courses")
	if err == nil && *out != "" {
		var raw []byte
		if raw, err = json.Marshal(h); err == nil {
			err = os.WriteFile(*out, raw, 0o644)
		}
	}
	if err == nil && *check != "" {
		err = writeChecks(h, *check)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "helpers:", err)
		os.Exit(1)
	}
}

var importLine = regexp.MustCompile(`(?m)^import[ \t]+(\S+)[ \t]*$`)

// collect reads the solution files of every course: missions import those.
func collect(courses string) (*lean.Helpers, error) {
	h := &lean.Helpers{Modules: map[string]lean.Module{}}
	from := map[string]string{}
	roots, _ := filepath.Glob(filepath.Join(courses, "*", "solutions"))
	for _, root := range roots {
		if filepath.Base(filepath.Dir(root)) == "intro" { // its missions import nothing
			continue
		}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".lean" {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			name := strings.ReplaceAll(strings.TrimSuffix(rel, ".lean"), string(filepath.Separator), ".")
			if from[name] != "" {
				return fmt.Errorf("two courses have a file called %s: %s and %s", name, from[name], path)
			}
			from[name] = path
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			m, err := prepare(string(raw))
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			h.Modules[name] = m
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for name, m := range h.Modules {
		for _, dep := range m.Imports {
			if _, ok := h.Modules[dep]; !ok {
				return nil, fmt.Errorf("%s imports %s, which is not a course file", name, dep)
			}
		}
	}
	return h, nil
}

var (
	// A command starts at the left margin, or indented by a namespace's style.
	commandStart = regexp.MustCompile(`^\s*(@\[|theorem\b|lemma\b|def\b|abbrev\b|instance\b|structure\b|class\b|inductive\b|namespace\b|section\b|end\b|open\b|variable\b|universe\b|axiom\b|opaque\b|notation\b|macro\b|macro_rules\b|syntax\b|infix[lr]?\b|prefix\b|postfix\b|attribute\b|export\b|initialize\b|local\b|scoped\b|unsafe\b|partial\b|deriving\b|set_option\b|noncomputable\b|private\b|protected\b|example\b|mutual\b|#)`)
	theoremStart = regexp.MustCompile(`^(\s*(?:@\[[^\]]*\]\s*)*(?:protected\s+|private\s+)*)(theorem|lemma)(\s+)(\S+)`)
	axiomStart   = regexp.MustCompile(`^\s*axiom\s+(\S+)`)
	grammarStart = regexp.MustCompile(`^\s*(?:@\[[^\]]*\]\s*)*(?:local\s+|scoped\s+)?(?:notation|macro|macro_rules|syntax|infix[lr]?|prefix|postfix)\b`)
	continues    = regexp.MustCompile(`^\s*(\||by\b|where\b|termination_by\b|decreasing_by\b|[)\]}⟩])`)
	scopeStart   = regexp.MustCompile(`^\s*(namespace|section|end)\b[ \t]*(\S*)`)
	onlyAttr     = regexp.MustCompile(`^\s*@\[[^\]]*\]\s*$`)
)

// prepare leaves the proofs out of a file and splits it where the grammar changes.
func prepare(src string) (lean.Module, error) {
	var m lean.Module
	for _, x := range importLine.FindAllStringSubmatch(src, -1) {
		m.Imports = append(m.Imports, x[1])
	}
	// Comments go: the player never sees this text, and shorter is faster.
	// Strings must stay, so they are copied back from the source.
	clean := withoutComments(importLine.ReplaceAllString(src, ""))
	var commands [][]string
	for _, line := range strings.Split(clean, "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		n := len(commands)
		attrFirst := n > 0 && len(commands[n-1]) == 1 && onlyAttr.MatchString(commands[n-1][0])
		deeper := n > 0 && indent(line) > indent(commands[n-1][0])
		if n > 0 && (attrFirst || deeper || !commandStart.MatchString(line)) {
			commands[n-1] = append(commands[n-1], line)
			if !deeper && !attrFirst && n > 0 && !continues.MatchString(line) {
				return m, fmt.Errorf("unknown kind of line at the margin: %q", line)
			}
		} else {
			commands = append(commands, []string{line})
		}
	}
	type scope struct{ word, name string }
	var scopes []scope
	full := func(name string) string {
		if rest, ok := strings.CutPrefix(name, "_root_."); ok {
			return rest
		}
		var parts []string
		for _, s := range scopes {
			if s.word == "namespace" {
				parts = append(parts, s.name)
			}
		}
		return strings.Join(append(parts, name), ".")
	}
	add := func(text string, grammar bool) {
		if n := len(m.Parts); n > 0 && m.Parts[n-1].Grammar == grammar {
			m.Parts[n-1].Text += "\n" + text
			return
		}
		m.Parts = append(m.Parts, lean.Part{Text: text, Grammar: grammar})
	}
	add("section", false) // what a file opens must not reach the next one
	for _, lines := range commands {
		text := strings.Join(lines, "\n")
		if x := scopeStart.FindStringSubmatch(text); x != nil {
			if x[1] != "end" {
				scopes = append(scopes, scope{x[1], x[2]})
			} else if len(scopes) == 0 {
				return m, fmt.Errorf("an end too many")
			} else {
				scopes = scopes[:len(scopes)-1]
			}
		}
		if x := theoremStart.FindStringSubmatch(text); x != nil {
			head, err := statement(text)
			if err != nil {
				return m, err
			}
			text = x[1] + "axiom" + head[len(x[1])+len(x[2]):]
			m.Axioms = append(m.Axioms, full(x[4]))
		}
		add(text, grammarStart.MatchString(text))
	}
	if len(scopes) != 0 {
		return m, fmt.Errorf("%d scopes are left open", len(scopes))
	}
	add("end", false)
	return m, nil
}

// statement is a theorem up to its proof: the first := or | that is not
// inside brackets.
func statement(text string) (string, error) {
	depth := 0
	runes := []rune(text)
	for i, r := range runes {
		switch r {
		case '(', '[', '{', '⟨', '⦃':
			depth++
		case ')', ']', '}', '⟩', '⦄':
			depth--
		case ':':
			if depth == 0 && i+1 < len(runes) && runes[i+1] == '=' {
				return strings.TrimRight(string(runes[:i]), " \n"), nil
			}
		case '\n':
			rest := strings.TrimLeft(string(runes[i:]), " \n")
			if depth == 0 && strings.HasPrefix(rest, "| ") && strings.Contains(rest, "=>") {
				return strings.TrimRight(string(runes[:i]), " \n"), nil
			}
		}
	}
	return "", fmt.Errorf("no proof found in %.60q", text)
}

func withoutComments(src string) string {
	code, orig := []rune(curriculum.Code(src)), []rune(src)
	inString := false
	for i, r := range code {
		if r == '"' {
			inString = !inString
		} else if inString {
			code[i] = orig[i]
		}
	}
	return string(code)
}

func indent(line string) int { return len(line) - len(strings.TrimLeft(line, " ")) }

// writeChecks writes what the browser's Lean will read for each mission, with
// a line for each helper axiom that fails if its name is wrong.
func writeChecks(h *lean.Helpers, dir string) error {
	cat, err := curriculum.Load(".")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, m := range cat.Missions() {
		if m.Unit.Course.Pack.Mathlib {
			continue
		}
		above, rest, axioms := h.Above(m.Solution)
		text := above + rest + "\n" + m.Tests + "\n" + m.Contracts + "\n"
		for _, a := range axioms {
			text += "#check @" + a + "\n"
		}
		name := strings.ReplaceAll(m.Key(), "/", "__") + ".lean"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return nil
}
