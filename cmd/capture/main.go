// Capture records what Lean shows at every step of the tactic cards' proofs,
// so that no goal picture in the game is typed by hand.
//
//	go run ./cmd/capture          write content/cards/captured.json
//	go run ./cmd/capture -check   compare with what is stored, change nothing
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"leanvoyage/content"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/lean"
)

func main() {
	root := flag.String("root", ".", "the project folder")
	check := flag.Bool("check", false, "compare instead of writing")
	flag.Parse()
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, "capture:", err)
		os.Exit(1)
	}
}

func run(root string, check bool) error {
	raw, err := os.ReadFile(filepath.Join(root, "content/cards/cards.json"))
	if err != nil {
		return err
	}
	var cards []content.Card
	if err := json.Unmarshal(raw, &cards); err != nil {
		return err
	}
	byPack := map[string][]content.Card{}
	for _, c := range cards {
		byPack[c.Pack] = append(byPack[c.Pack], c)
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		all   = map[string][]content.Step{}
		wrong []string
	)
	for pack, cards := range byPack {
		servers := 1
		if pack == "tcs" { // every card there loads Mathlib again
			servers = 3
		}
		for part := range slices.Chunk(cards, (len(cards)+servers-1)/servers) {
			wg.Go(func() {
				steps, problems := capture(filepath.Join(root, "packs", pack), part)
				mu.Lock()
				defer mu.Unlock()
				maps.Copy(all, steps)
				wrong = append(wrong, problems...)
			})
		}
	}
	wg.Wait()
	if len(wrong) > 0 {
		return fmt.Errorf("%d problems:\n  %s", len(wrong), strings.Join(wrong, "\n  "))
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out) // map keys come out sorted
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(all); err != nil {
		return err
	}
	file := filepath.Join(root, "content/cards/captured.json")
	n := 0
	for _, s := range all {
		n += len(s)
	}
	if check {
		stored, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if !bytes.Equal(stored, out.Bytes()) {
			return fmt.Errorf("%s differs from what Lean shows now: run go run ./cmd/capture", file)
		}
		fmt.Printf("%d cards, %d steps: as stored\n", len(all), n)
		return nil
	}
	fmt.Printf("%d cards, %d steps\n", len(all), n)
	return os.WriteFile(file, out.Bytes(), 0o644)
}

func capture(dir string, cards []content.Card) (map[string][]content.Step, []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	env, err := lean.Resolve(ctx, dir)
	if err != nil {
		return nil, []string{err.Error()}
	}
	srv, err := env.Start(ctx)
	if err != nil {
		return nil, []string{err.Error()}
	}
	defer srv.Close()
	go func() { // nobody reads the reports, but they must not pile up
		for range srv.Events() {
		}
	}()
	out, wrong := map[string][]content.Step{}, []string(nil)
	for _, c := range cards {
		if _, err := srv.Open(c.ID, c.Source); err != nil {
			return out, append(wrong, c.ID+": "+err.Error())
		}
		trace, err := srv.Trace(ctx, c.Source, curriculum.Code(c.Source))
		if err != nil {
			wrong = append(wrong, c.ID+": "+err.Error())
			continue
		}
		for _, s := range trace {
			out[c.ID] = append(out[c.ID], content.Step(s))
		}
		if len(trace) == 0 {
			wrong = append(wrong, c.ID+": no steps")
		} else if last := trace[len(trace)-1]; len(last.After) > 0 {
			wrong = append(wrong, fmt.Sprintf("%s: goals are left after the last line: %q", c.ID, last.After))
		}
	}
	return out, wrong
}
