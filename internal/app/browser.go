package app

import (
	"runtime"
	"slices"
)

// inBrowser is true for the web version (cmd/voyage-web). A page cannot start
// other programs, so the outside editor is left out there.
const inBrowser = runtime.GOOS == "js"

const noOutside = "The web version cannot open another editor. The full game can."

func withoutKey(h []Hint, key string) []Hint {
	return slices.DeleteFunc(h, func(x Hint) bool { return x.Key == key })
}
