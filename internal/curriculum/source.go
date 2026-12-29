package curriculum

import "strings"

// Source is a mission file in two parts. The game shows Lesson beside the
// editor, so the editor only needs Body; Prefix+Body is the whole file.
type Source struct {
	Prefix string // everything up to and including the lesson comment
	Lesson string // the lesson's text, without comment marks or indentation
	Body   string
}

// Split separates the lesson from the code. The lesson is the first block
// comment that is not a docstring; if there is none, everything is body.
func Split(src string) Source {
	start := 0
	for {
		i := strings.Index(src[start:], "/-")
		if i < 0 {
			return Source{Body: src}
		}
		start += i
		if strings.HasPrefix(src[start:], "/--") {
			return Source{Body: src} // code has begun
		}
		break
	}
	end := commentEnd(src, start)
	if end < 0 || strings.Contains(stripLineComments(src[:start]), "theorem ") || strings.Contains(stripLineComments(src[:start]), "def ") {
		return Source{Body: src}
	}
	text := strings.TrimPrefix(strings.TrimPrefix(src[start:end-2], "/-"), "!")
	cut := end
	for cut < len(src) && (src[cut] == '\n' || src[cut] == ' ') {
		cut++
	}
	// Keep the indentation of the first line of code.
	if nl := strings.LastIndexByte(src[end:cut], '\n'); nl >= 0 {
		cut = end + nl + 1
	}
	return Source{Prefix: src[:cut], Lesson: dedent(text), Body: src[cut:]}
}

// commentEnd finds the end of the block comment at start. Lean comments nest.
func commentEnd(src string, start int) int {
	depth := 0
	for i := start; i+1 < len(src); i++ {
		switch src[i : i+2] {
		case "/-":
			depth++
			i++
		case "-/":
			depth--
			i++
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

func stripLineComments(src string) string {
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		line, _, _ = strings.Cut(line, "--")
		b.WriteString(line + "\n")
	}
	return b.String()
}

// dedent removes the indentation shared by all lines after the first, which
// sits next to the comment mark.
func dedent(text string) string {
	lines := strings.Split(text, "\n")
	shared := -1
	for _, l := range lines[1:] {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if n := len(l) - len(strings.TrimLeft(l, " ")); shared < 0 || n < shared {
			shared = n
		}
	}
	lines[0] = strings.TrimSpace(lines[0])
	for i := 1; i < len(lines); i++ {
		lines[i] = strings.TrimRight(lines[i], " ")
		if shared > 0 && len(lines[i]) >= shared {
			lines[i] = lines[i][shared:]
		}
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// Code blanks out comments and strings but keeps every line and column, so
// that searches for words such as sorry find only real code.
func Code(src string) string {
	out := []rune(src)
	blank := func(i int) {
		if out[i] != '\n' {
			out[i] = ' '
		}
	}
	for i := 0; i < len(out); {
		rest := func(k int) rune {
			if i+k < len(out) {
				return out[i+k]
			}
			return 0
		}
		switch {
		case out[i] == '/' && rest(1) == '-':
			depth := 0
			for i < len(out) {
				if out[i] == '/' && rest(1) == '-' {
					depth++
					blank(i)
					blank(i + 1)
					i += 2
				} else if out[i] == '-' && rest(1) == '/' {
					depth--
					blank(i)
					blank(i + 1)
					i += 2
					if depth == 0 {
						break
					}
				} else {
					blank(i)
					i++
				}
			}
		case out[i] == '-' && rest(1) == '-':
			for i < len(out) && out[i] != '\n' {
				blank(i)
				i++
			}
		case out[i] == '"':
			i++
			for i < len(out) && out[i] != '"' {
				if out[i] == '\\' && i+1 < len(out) {
					blank(i)
					i++
				}
				blank(i)
				i++
			}
			i++
		default:
			i++
		}
	}
	return string(out)
}

// Hole is one place where the player still has to write something.
type Hole struct{ Line, Col int }

// Holes finds every sorry in the code.
func Holes(src string) []Hole {
	var out []Hole
	for y, line := range strings.Split(Code(src), "\n") {
		runes := []rune(line)
		for x := 0; x+5 <= len(runes); x++ {
			if string(runes[x:x+5]) == "sorry" && (x == 0 || !wordRune(runes[x-1])) && (x+5 == len(runes) || !wordRune(runes[x+5])) {
				out = append(out, Hole{y, x})
			}
		}
	}
	return out
}

func wordRune(r rune) bool {
	return r == '_' || r == '\'' || r == '.' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 0x7f
}
