// Package content holds the words and pictures of the game: story, concept
// diagrams, tactic cards and error explanations. Files are plain data so they
// can be edited without touching code; docs/content-formats.md describes them.
package content

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
)

//go:embed all:story all:diagrams all:cards errors.json
var files embed.FS

// Story is the narration for one course.
type Story struct {
	Course  string               `json:"course"`
	Galaxy  Galaxy               `json:"galaxy"`
	Opening []string             `json:"opening"`
	Ending  []string             `json:"ending"`
	Units   map[string]UnitStory `json:"units"`
}

type Galaxy struct {
	Name    string `json:"name"`
	Tagline string `json:"tagline"`
	Palette string `json:"palette"`
}

type UnitStory struct {
	Title  string   `json:"title"`
	Planet string   `json:"planet"`
	Biome  string   `json:"biome"`
	Arrive []string `json:"arrive"`
	Clear  []string `json:"clear"`
}

// Diagram is a short sequence of ASCII pictures explaining one idea.
type Diagram struct {
	Course, Unit, Title string
	Paint               map[string]string // word -> colour role
	Frames              []Frame
}

type Frame struct {
	Caption string
	Lines   []string
}

// Card teaches one tactic with a small proof. The goal pictures are captured
// from Lean by cmd/capture and stored next to the card, never typed by hand.
type Card struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Family   string   `json:"family"`
	Pack     string   `json:"pack"`
	Tagline  string   `json:"tagline"`
	Use      string   `json:"use"`
	Shape    []string `json:"shape"`
	Pitfalls []string `json:"pitfalls"`
	Related  []string `json:"related"`
	Source   string   `json:"source"`
	Steps    []Step   `json:"-"`
}

// Step is one line of a proof with the goals Lean reports around it.
type Step struct {
	Line   int      `json:"line"` // zero-based line in the source
	Text   string   `json:"text"`
	Before []string `json:"before"`
	After  []string `json:"after"`
}

// ErrorNote explains a family of Lean messages in plain language.
type ErrorNote struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Match   string   `json:"match"`
	Plain   string   `json:"plain"`
	Picture []string `json:"picture"`
	Try     []string `json:"try"`
	Pack    string   `json:"pack"`
	Sample  string   `json:"sample"`
	re      *regexp.Regexp
}

// Library is everything, loaded and indexed.
type Library struct {
	Stories  map[string]Story
	Diagrams []Diagram
	Cards    []Card
	Errors   []ErrorNote
}

// Load reads the embedded files.
func Load() (*Library, error) { return LoadFS(files) }

// LoadFS reads content from any file system, so the linter can check files on
// disk before they are compiled in.
func LoadFS(fsys fs.FS) (*Library, error) {
	lib := &Library{Stories: map[string]Story{}}
	storyFiles, _ := fs.Glob(fsys, "story/*.json")
	for _, name := range storyFiles {
		var s Story
		if err := readJSON(fsys, name, &s); err != nil {
			return nil, err
		}
		if want := strings.TrimSuffix(path.Base(name), ".json"); s.Course != want {
			return nil, fmt.Errorf("%s: course is %q, want %q", name, s.Course, want)
		}
		lib.Stories[s.Course] = s
	}
	diagrams, _ := fs.Glob(fsys, "diagrams/*/*.txt")
	sort.Strings(diagrams)
	for _, name := range diagrams {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		unit := strings.TrimSuffix(path.Base(name), ".txt")
		unit, _, _ = strings.Cut(unit, "~")
		d, err := ParseDiagram(string(raw))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		d.Course, d.Unit = path.Base(path.Dir(name)), unit
		lib.Diagrams = append(lib.Diagrams, d)
	}
	if err := readJSON(fsys, "cards/cards.json", &lib.Cards); err != nil {
		return nil, err
	}
	captured := map[string][]Step{}
	if err := readJSON(fsys, "cards/captured.json", &captured); err != nil {
		return nil, err
	}
	for i := range lib.Cards {
		lib.Cards[i].Steps = captured[lib.Cards[i].ID]
	}
	if err := readJSON(fsys, "errors.json", &lib.Errors); err != nil {
		return nil, err
	}
	for i := range lib.Errors {
		re, err := regexp.Compile(lib.Errors[i].Match)
		if err != nil {
			return nil, fmt.Errorf("errors.json: %s: %w", lib.Errors[i].ID, err)
		}
		lib.Errors[i].re = re
	}
	return lib, nil
}

func readJSON(fsys fs.FS, name string, into any) error {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// ParseDiagram reads the text format: "key: value" headers, then frames that
// each start with "=== caption".
func ParseDiagram(raw string) (Diagram, error) {
	d := Diagram{Paint: map[string]string{}}
	inFrames := false
	for n, line := range strings.Split(strings.TrimRight(raw, "\n"), "\n") {
		if caption, ok := strings.CutPrefix(line, "==="); ok {
			inFrames = true
			d.Frames = append(d.Frames, Frame{Caption: strings.TrimSpace(caption)})
			continue
		}
		if inFrames {
			f := &d.Frames[len(d.Frames)-1]
			f.Lines = append(f.Lines, strings.TrimRight(line, " "))
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return d, fmt.Errorf("line %d: expected \"key: value\" or \"=== caption\"", n+1)
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "title":
			d.Title = value
		case "paint":
			for _, group := range strings.Split(value, ";") {
				role, words, ok := strings.Cut(group, "=")
				if !ok {
					return d, fmt.Errorf("line %d: paint needs \"role = words\"", n+1)
				}
				for _, w := range strings.Fields(words) {
					d.Paint[w] = strings.TrimSpace(role)
				}
			}
		default:
			return d, fmt.Errorf("line %d: unknown header %q", n+1, key)
		}
	}
	for i := range d.Frames {
		d.Frames[i].Lines = trimBlank(d.Frames[i].Lines)
	}
	return d, nil
}

func trimBlank(lines []string) []string {
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// DiagramsFor returns the diagrams of one unit in file order.
func (l *Library) DiagramsFor(course, unit string) []Diagram {
	var out []Diagram
	for _, d := range l.Diagrams {
		if d.Course == course && d.Unit == unit {
			out = append(out, d)
		}
	}
	return out
}

// Explain returns the first note whose pattern matches a Lean message. Notes
// are ordered from most to least specific.
func (l *Library) Explain(message string) *ErrorNote {
	for i := range l.Errors {
		if l.Errors[i].re.MatchString(message) {
			return &l.Errors[i]
		}
	}
	return nil
}
