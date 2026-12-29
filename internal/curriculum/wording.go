package curriculum

import "strings"

// wording replaces upstream's command-line instructions with what the player
// does in this game. The course files themselves stay untouched. A test checks
// that every entry is still needed and that no command slips through.
var wording = []struct{ old, new string }{
	{"Welcome to Leanlings!\n\nLeanlings teaches Lean 4 through small, hands-on exercises.\n\nHere's how it works:\n1. Each exercise is a Lean file with something to fix\n2. Open the file in your editor and read its header comment\n3. Run `lake exe leanlings run` to check your solution\n4. Run `lake exe leanlings next` to advance\n\nUseful commands:\n  lake exe leanlings watch       -- auto-check on save\n  lake exe leanlings hint        -- get a hint for the current exercise\n  lake exe leanlings hint --more -- show extra detail when available\n  lake exe leanlings guide       -- open the course guide",
		"Lean 4 through small, hands-on missions.\n\n1. Read the lesson on the left.\n2. Replace each `sorry` in the editor. The goal panel follows your cursor.\n3. Press `ctrl+s` to save and check.\n\nStuck? `F1` gives a hint, and a second press gives a stronger one."},
	{"Run commands from the Leanlings directory after `lake build`. Open that same\ndirectory in a Lean-enabled editor so it finds the pinned toolchain and\ncourse libraries. In VS Code, the Lean 4 extension provides an Infoview:\nplace the cursor after a tactic to see the assumptions and remaining goals.\nThe terminal checker reports completed proofs and errors; it does not show\neach intermediate proof state.",
		"The goal panel follows your cursor: place it after a tactic to see the\nassumptions and the goals that remain. Prefer your own editor? `ctrl+e` opens\nthe file there and brings your changes back."},
	{"save, and run `lake exe leanlings run`", "and press `ctrl+s`"},
	{"When the exercise passes, run `lake exe leanlings next`. In `watch` mode,\n   saving triggers the check and passing advances automatically.", "When the mission passes, `enter` takes you to the next one."},
	{"a value. In a terminal, `lake env lean path/to/exercise.lean` also displays\ntheir output.", "a value. Put the cursor on the line to see its output."},
	{"Use `hint` for a next step (`hint --more` for extra detail when available)\nand `solution` for a reference answer.", "Use `F1` for a next step (press it again for more detail when available)\nand `F4` for a reference answer."},
	{"Run `lake exe leanlings run` to check your work.", "Press `ctrl+s` to check your work."},
	{"then run `lake exe leanlings run` (or use watch mode)", "then press `ctrl+s`"},
	{"run `lake exe leanlings hint` if you need a nudge", "press `F1` if you need a nudge"},
	{"`lake exe leanlings guide` for context", "`F6` (the guide) for context"},
	{"(`lake exe leanlings course intro`)", "(it is the first galaxy)"},
	{"`lake exe leanlings hint` gives a\nlight nudge (add `--more` for detailed steps and exact lemmas)", "`F1` gives a\nlight nudge (press it again for detailed steps and exact lemmas)"},
	{"`lake exe leanlings hint` gives a next step when you are stuck (pass\n`--more` for specific lemmas and detailed steps)", "`F1` gives a next step when you are stuck (press it again\nfor specific lemmas and detailed steps)"},
	{"`lake exe leanlings guide` shows only the current unit's notes, use\n`lake exe leanlings guide <earlier-exercise>` to revisit a previous unit's\ntoolkit.", "`F6` shows only the current unit's notes, use the codex to revisit a\nprevious unit's toolkit."},
	{"(`lake exe leanlings guide`)", "(`F6`)"},
	{"(`lake exe leanlings guide Rat/add_laws`)", "(its guide is in the codex)"},
	{"and your editor (or\n`lake env lean path/to/file.lean`) prints `5`", "and put the cursor on it: the panel shows `5`"},
	{"in your editor (or `lake env lean <file>`) to compute", "in the editor to compute"},
}

// InGame rewrites a course text for display.
func InGame(text string) string {
	for _, w := range wording {
		text = strings.ReplaceAll(text, w.old, w.new)
	}
	return text
}
