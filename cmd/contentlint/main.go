// Contentlint checks the pictures, story, cards and error notes on disk.
//
//	go run ./cmd/contentlint [-only substring] [-complete]
//
// -complete also requires a story and a diagram for every unit in the packs.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"leanvoyage/content"
)

func main() {
	only := flag.String("only", "", "report only problems mentioning this text")
	complete := flag.Bool("complete", false, "require content for every unit")
	flag.Parse()
	lib, err := content.LoadFS(os.DirFS("content"))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	var units []string
	if *complete {
		manifests, _ := filepath.Glob("packs/*/manifest.json")
		for _, path := range manifests {
			raw, err := os.ReadFile(path)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			var m struct {
				Courses []struct {
					ID    string
					Units []struct{ ID string }
				}
			}
			if err := json.Unmarshal(raw, &m); err != nil {
				fmt.Println(path, err)
				os.Exit(1)
			}
			for _, c := range m.Courses {
				for _, u := range c.Units {
					units = append(units, c.ID+"/"+u.ID)
				}
			}
		}
	}
	shown := 0
	for _, p := range lib.Lint(units) {
		if strings.Contains(p, *only) {
			fmt.Println(p)
			shown++
		}
	}
	fmt.Printf("%d stories, %d diagrams, %d cards, %d error notes: %d problems\n", len(lib.Stories), len(lib.Diagrams), len(lib.Cards), len(lib.Errors), shown)
	if shown > 0 {
		os.Exit(1)
	}
}
