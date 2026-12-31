//go:build js

// Command voyage-web is the game for a browser page. It plays the missions
// that need no Mathlib; cmd/voyage is the full game. The page (web/src)
// supplies the files, the screen and Lean.
package main

import (
	"fmt"
	"io"
	"os"
	"syscall/js"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"leanvoyage/content"
	"leanvoyage/internal/app"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/engine"
	"leanvoyage/internal/game"
)

// forTests is set in the build that scripts/web_test.py uses.
var forTests func(*curriculum.Catalog, *engine.Engine)

func main() {
	if err := run(); err != nil {
		js.Global().Get("voyageScreen").Call("failed", err.Error())
		os.Exit(1)
	}
}

// screen draws on the page's terminal.
type screen struct{ page js.Value }

func (s screen) Write(p []byte) (int, error) {
	buf := js.Global().Get("Uint8Array").New(len(p))
	js.CopyBytesToJS(buf, p)
	s.page.Call("write", buf)
	return len(p), nil
}

func run() error {
	root := os.Getenv("VOYAGE_ROOT")
	cat, err := curriculum.Load(root)
	if err != nil {
		return err
	}
	lib, err := content.Load()
	if err != nil {
		return err
	}
	save := game.SavePath(root)
	st, note, err := game.LoadState(save)
	if err != nil {
		return err
	}
	eng := engine.New()

	if forTests != nil {
		forTests(cat, eng)
	}

	page := js.Global().Get("voyageScreen")
	keys, typed := io.Pipe()
	queue := make(chan []byte, 1024)
	go func() { // the page must never wait for the game
		for b := range queue {
			_, _ = typed.Write(b)
		}
	}()
	p := tea.NewProgram(app.New(cat, lib, st, save, note, eng),
		tea.WithInput(keys), tea.WithOutput(screen{page}),
		tea.WithWindowSize(page.Get("cols").Int(), page.Get("rows").Int()),
		tea.WithColorProfile(colorprofile.TrueColor),
		tea.WithEnvironment([]string{"TERM=xterm-256color", "COLORTERM=truecolor"}),
		tea.WithoutSignalHandler())
	js.Global().Set("voyageKeys", js.FuncOf(func(_ js.Value, args []js.Value) any {
		b := make([]byte, args[0].Length())
		js.CopyBytesToGo(b, args[0])
		select {
		case queue <- b:
		default: // a thousand keys behind: drop rather than freeze the page
		}
		return nil
	}))
	js.Global().Set("voyageResize", js.FuncOf(func(_ js.Value, args []js.Value) any {
		size := tea.WindowSizeMsg{Width: args[0].Int(), Height: args[1].Int()}
		go p.Send(size)
		return nil
	}))
	page.Call("started")
	if _, err = p.Run(); err != nil {
		return fmt.Errorf("the game stopped: %w", err)
	}
	eng.Close()
	page.Call("ended")
	select {} // leaving would make timers that are still running fail in the page
}
