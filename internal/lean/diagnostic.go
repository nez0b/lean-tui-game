package lean

import "unicode/utf16"

// Pos is a zero-based place in a file. Col counts characters (runes), whatever
// the program at the other end counts.
type Pos struct{ Line, Col int }

// Before reports whether p comes earlier in the file than q.
func (p Pos) Before(q Pos) bool { return p.Line < q.Line || p.Line == q.Line && p.Col < q.Col }

type Severity int

const (
	Error Severity = iota + 1
	Warning
	Info
)

// Diagnostic is one message from Lean.
type Diagnostic struct {
	Start, End Pos
	Severity   Severity
	Kind       string // Lean's own name for the message, when it has one
	Message    string
}

// toUTF16 converts a character column to the UTF-16 column the language
// server protocol uses. Lean code is full of symbols, and some (such as 𝒞) take
// two units.
func toUTF16(line string, col int) int {
	n := 0
	for _, r := range line {
		if col == 0 {
			break
		}
		n += utf16.RuneLen(r)
		col--
	}
	return n
}

func fromUTF16(line string, units int) int {
	col := 0
	for _, r := range line {
		if units <= 0 {
			break
		}
		units -= utf16.RuneLen(r)
		col++
	}
	return col
}
