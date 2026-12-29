package editor

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"
)

//go:embed abbreviations.json
var abbreviationData []byte

const cursorMark = "$CURSOR"

type table struct {
	symbols map[string]string
	sorted  []string          // every abbreviation, in order
	typed   map[string]string // symbol to its handiest abbreviation
}

// handy are the ones worth teaching, where the table offers several.
var handy = map[string]string{
	"→": "to", "←": "l", "↔": "iff", "∀": "all", "∃": "ex", "∧": "and", "∨": "or", "¬": "not", "≤": "le", "≥": "ge", "≠": "ne",
	"⟨": "<", "⟩": ">", "‖": "||", "ℝ": "R", "ℕ": "N", "ℤ": "Z", "ℚ": "Q", "λ": "lam", "α": "a", "β": "b", "γ": "g", "ε": "e", "∈": "in",
	"∉": "notin", "∑": "sum", "∏": "prod", "⁻": "-", "¹": "1", "₀": "0", "₁": "1", "₂": "2", "²": "^2", "·": ".", "×": "x", "∘": "o", "⊢": "|-",
	"▸": "t", "∅": "empty", "⊆": "sub", "∩": "i", "∪": "un", "∣": "|", "≡": "==", "↦": "mapsto", "∞": "inf", "∂": "pd", "⦃": "{{", "⦄": "}}",
	"η": "eta", "μ": "mu", "σ": "s", "∇": "grad", "𝓝": "nhds",
	"δ": "delta", "ζ": "zeta", "θ": "theta", "ι": "iota", "κ": "kappa", "ν": "nu", "ξ": "xi", "ρ": "rho", "τ": "tau", "φ": "phi", "χ": "chi",
	"ψ": "psi", "ω": "omega", "Δ": "Delta", "Θ": "Theta", "Λ": "Lambda", "Σ": "Sigma", "Φ": "Phi", "Ψ": "Psi", "Ω": "Omega",
}

var load = sync.OnceValue(func() *table {
	t := &table{symbols: map[string]string{}, typed: map[string]string{}}
	if err := json.Unmarshal(abbreviationData, &t.symbols); err != nil {
		panic(err)
	}
	for k := range t.symbols {
		t.sorted = append(t.sorted, k)
	}
	sort.Strings(t.sorted)
	for _, k := range t.sorted {
		s := t.symbols[k]
		if old, ok := t.typed[s]; !ok || len(k) < len(old) {
			t.typed[s] = k
		}
	}
	for s, k := range handy {
		if t.symbols[k] == s {
			t.typed[s] = k
		}
	}
	return t
})

// HowToType tells how a symbol is entered, such as "\to" for "→". It returns ""
// for symbols on the keyboard.
func HowToType(symbol string) string {
	if symbol == "" || symbol[0] < 0x80 {
		return ""
	}
	if k, ok := load().typed[symbol]; ok {
		return `\` + k
	}
	return ""
}

// Suggestion is an abbreviation that fits what has been typed.
type Suggestion struct{ Abbreviation, Symbol string }

func (t *table) with(prefix string) []string {
	i := sort.SearchStrings(t.sorted, prefix)
	j := i
	for j < len(t.sorted) && strings.HasPrefix(t.sorted[j], prefix) {
		j++
	}
	return t.sorted[i:j]
}

// shortest is the abbreviation meant by an unfinished one: "al" means "all".
func (t *table) shortest(prefix string) (string, bool) {
	best := ""
	for _, k := range t.with(prefix) {
		if best == "" || len(k) < len(best) {
			best = k
		}
	}
	return best, best != ""
}

// expand turns typed text into its symbol. What cannot be used is appended, so
// "le5" gives "≤5".
func (t *table) expand(typed string) (string, bool) {
	for n := len(typed); n > 0; n-- {
		if k, ok := t.shortest(typed[:n]); ok && (n == len(typed) || t.symbols[typed[:n]] != "") {
			if s, exact := t.symbols[typed[:n]]; exact {
				return s + typed[n:], true
			}
			return t.symbols[k] + typed[n:], true
		}
	}
	return "", false
}
