package tui

import "math/bits"

// plain maps drawing symbols to ASCII. Lean's own symbols are not here: code
// must stay exactly as written.
var plain = map[rune]byte{
	'─': '-', '━': '-', '═': '=', '╌': '-', '┄': '-', '╴': '-', '╶': '-', '│': '|', '┃': '|', '║': '|', '┊': ':', '┆': ':', '╎': ':',
	'▀': '"', '▄': '_', '█': '#', '▌': '|', '▐': '|', '░': '.', '▒': ':', '▓': '%',
	'▏': '|', '▎': '|', '▍': '|', '▋': '#', '▊': '#', '▉': '#', '▁': '_', '▂': '_', '▃': '_', '▅': '#', '▆': '#', '▇': '#',
	'▖': '.', '▗': '.', '▘': '\'', '▝': '\'', '▙': '#', '▚': '%', '▛': '#', '▜': '#', '▞': '%', '▟': '#',
	'●': '*', '○': 'o', '◉': '@', '◌': 'o', '◍': '@', '◐': 'o', '◑': 'o', '◒': 'o', '◓': 'o', '◆': '#', '◇': 'o', '■': '#', '□': 'o', '▪': '.', '▫': '.',
	'▲': '^', '△': '^', '▶': '>', '▷': '>', '▼': 'v', '▽': 'v', '◀': '<', '◁': '<', '★': '*', '☆': '.', '✦': '*', '✧': '+', '⋆': '.', '✓': '+', '✗': 'x',
	'·': '.', '•': '*', '…': '~', '⋮': ':', '⋯': '.', '›': '>', '‹': '<', '⏎': '<', '⌁': '~',
}

// plainCell is how one cell looks in plain mode. Code stays as it is written,
// and the half blocks of pictures become one cell of the average colour.
func plainCell(text string, s Style) (string, Style) {
	if s.Attr&Exact != 0 {
		return text, s
	}
	if (text == "▀" || text == "▄") && s.FG != 0 && s.BG != 0 {
		return " ", Style{BG: Mix(s.FG, s.BG, 0.5)}
	}
	return toASCII(text), s
}

func toASCII(text string) string {
	for i, r := range text {
		if i > 0 || r < 0x80 {
			return text
		}
		if b, ok := plain[r]; ok {
			return string(rune(b))
		}
		if r >= 0x2500 && r <= 0x257f {
			return "+" // every corner and crossing
		}
		if r >= 0x2800 && r <= 0x28ff {
			return string(" .:*#"[(bits.OnesCount(uint(r-0x2800))+1)/2])
		}
	}
	return text
}
