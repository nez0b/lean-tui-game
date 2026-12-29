package editor

import (
	"strings"
	"unicode"
)

// Kind says what a piece of code is, for colouring.
type Kind uint8

const (
	Plain   Kind = iota
	Keyword      // theorem, by, fun
	Tactic       // intro, rw
	Type         // Nat, Prop
	Literal      // 42, "text"
	Comment
	Symbol // → ∀ :=
	Hole   // sorry
	Name   // the name being declared
	Command
)

// Token is a run of characters of one kind.
type Token struct {
	From, To int
	Kind     Kind
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var (
	keywords = words(`theorem lemma def abbrev example instance structure class inductive axiom opaque where extends deriving
		import open export namespace section end universe variable variables mutual private protected noncomputable partial unsafe
		macro syntax macro_rules elab notation infix infixl infixr prefix postfix local scoped attribute set_option in
		by fun λ let have show from match with do if then else return for while repeat unless try catch finally termination_by decreasing_by
		at using calc mut nomatch nofun this suffices obtain only generalizing`)
	declares = words(`theorem lemma def abbrev structure class inductive axiom opaque namespace section instance`)
	// Words that are tactics only where a tactic can stand.
	tactics = words(`intro intros exact apply refine refine' rfl rw rwa simp simpa simp_all simp_arith dsimp simp_rw cases rcases rintro obtain
		induction constructor left right exists use exfalso contradiction absurd assumption trivial decide omega norm_num ring ring_nf
		linarith nlinarith positivity gcongr field_simp push_neg push_cast norm_cast exact_mod_cast ext funext congr conv unfold change
		specialize generalize subst symm trans split split_ifs by_cases by_contra contrapose contrapose! next case rename_i revert clear
		aesop tauto grind bound fun_prop measurability continuity calc have let show suffices set injection injections native_decide
		all_goals any_goals first iterate repeat skip done nth_rewrite rotate_left swap interval_cases choose infer_instance exact? apply? rw? simp? hint
		subsingleton nofun nomatch match_scalars module abel group noncomm_ring linear_combination filter_upwards convert lift zify qify mod_cases sorry_tac and_intros ac_rfl exacts eapply rel wlog replace erw order`)
	holes = words(`sorry admit`)
)

func identStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) && r != 'λ' && r != 'Π' && r != 'Σ'
}

func identPart(r rune) bool {
	return identStart(r) || unicode.IsDigit(r) || r == '\'' || r == '!' || r == '?' ||
		r >= '₀' && r <= '₉' || r >= 'ₐ' && r <= 'ₜ' || r >= 'ᵢ' && r <= 'ᵪ' || r == 'ⁿ'
}

// Highlight splits every line into tokens. Characters without a token are
// plain.
func Highlight(lines [][]rune) [][]Token {
	out := make([][]Token, len(lines))
	depth := 0        // of nested block comments
	inString := false // a string may run over several lines
	var last string   // the word before, to spot declared names
	for n, line := range lines {
		add := func(from, to int, k Kind) { out[n] = append(out[n], Token{from, to, k}) }
		start := true // nothing but bullets so far: a tactic may stand here
		for i := 0; i < len(line); {
			r := line[i]
			next := rune(0)
			if i+1 < len(line) {
				next = line[i+1]
			}
			from := i
			switch {
			case depth > 0:
				for i < len(line) && depth > 0 {
					switch {
					case line[i] == '-' && i+1 < len(line) && line[i+1] == '/':
						depth, i = depth-1, i+2
					case line[i] == '/' && i+1 < len(line) && line[i+1] == '-':
						depth, i = depth+1, i+2
					default:
						i++
					}
				}
				add(from, i, Comment)
			case inString || r == '"':
				if !inString {
					i++
				}
				inString = true
				for i < len(line) && inString {
					if line[i] == '\\' {
						i++
					} else if line[i] == '"' {
						inString = false
					}
					i++
				}
				i = min(i, len(line))
				add(from, i, Literal)
				start = false
			case r == '/' && next == '-':
				depth, i = 1, i+2
				add(from, i, Comment)
			case r == '-' && next == '-':
				i = len(line)
				add(from, i, Comment)
			case unicode.IsSpace(r):
				i++
			case r == '\'' && (i+2 < len(line) && line[i+2] == '\'' || next == '\\'):
				for i++; i < len(line) && line[i] != '\''; i++ {
					if line[i] == '\\' {
						i++
					}
				}
				i = min(i+1, len(line))
				add(from, i, Literal)
				start = false
			case r == '#' && unicode.IsLower(next), r == '@' && next == '[':
				for i++; i < len(line) && (identPart(line[i]) || line[i] == '['); i++ {
				}
				add(from, i, Command)
				start = false
			case unicode.IsDigit(r):
				for i < len(line) && (identPart(line[i]) || line[i] == '.' && i+1 < len(line) && unicode.IsDigit(line[i+1])) {
					i++
				}
				add(from, i, Literal)
				start = false
			case identStart(r) || r == '«':
				for i < len(line) && (identPart(line[i]) || line[i] == '«' || line[i] == '»' || line[i] == '.' && i+1 < len(line) && identStart(line[i+1])) {
					i++
				}
				word := string(line[from:i])
				field := from > 0 && line[from-1] == '.'
				kind := Plain
				switch {
				case field:
				case holes[word]:
					kind = Hole
				case declares[last] && !keywords[word]:
					kind = Name
				case start && tactics[word]:
					kind = Tactic
				case keywords[word]:
					kind = Keyword
				case tactics[word] && (last == "by" || last == "<;>" || last == ";" || last == "=>" || last == "|" || last == "("):
					kind = Tactic
				case unicode.IsUpper(r) || r == 'ℝ' || r == 'ℕ' || r == 'ℤ' || r == 'ℚ' || r == 'ℂ':
					kind = Type
				}
				if kind != Plain {
					add(from, i, kind)
				}
				last = word
				// "have h := by simp": what follows "by" is found through last.
				start = false
				continue
			default:
				if r == '<' && i+2 < len(line) && next == ';' && line[i+2] == '>' {
					i += 3
				} else if r == ':' && next == '=' || r == '=' && next == '>' || r == '-' && next == '>' || r == '<' && next == '-' {
					i += 2
				} else {
					i++
				}
				last = string(line[from:i])
				if r != '·' && r != '.' || !start {
					start = false
				}
				if !strings.ContainsRune("()[]{},.⦃⦄", r) {
					add(from, i, Symbol)
				}
			}
		}
		if depth == 0 && !inString && !declares[last] {
			last = ""
		}
	}
	return out
}
