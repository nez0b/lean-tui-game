// Command voyage starts the game.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/content"
	"leanvoyage/internal/app"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/engine"
	"leanvoyage/internal/game"
)

func main() {
	root := flag.String("root", "", "project folder (default: found from the current folder or the program's place)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Lean Voyage: learn Lean 4 in your terminal.\n\nusage: voyage [-root DIR]")
	}
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "voyage:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	if root == "" {
		found, err := curriculum.FindRoot()
		if err != nil {
			return err
		}
		root = found
	}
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
	defer eng.Close()
	_, err = tea.NewProgram(app.New(cat, lib, st, save, note, eng)).Run()
	return err
}
