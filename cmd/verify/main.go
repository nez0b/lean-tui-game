// Verify runs the game's own checker over the courses: every untouched
// template must be rejected and every reference solution accepted.
//
//	go run ./cmd/verify [-j workers] [course[/unit[/mission]]]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/lean"
)

func main() {
	workers := flag.Int("j", 4, "missions checked at once")
	flag.Parse()
	root, err := curriculum.FindRoot()
	exitOn(err)
	cat, err := curriculum.Load(root)
	exitOn(err)
	want := flag.Arg(0)
	envs := map[*curriculum.Pack]*lean.Env{}
	var jobs []*curriculum.Mission
	for _, m := range cat.Missions() {
		if want != "" && m.Key() != want && !strings.HasPrefix(m.Key(), want+"/") {
			continue
		}
		if p := m.Unit.Course.Pack; envs[p] == nil {
			envs[p], err = lean.Resolve(context.Background(), p.Dir)
			exitOn(err)
		}
		jobs = append(jobs, m)
	}
	if len(jobs) == 0 {
		exitOn(fmt.Errorf("no mission is called %q", want))
	}
	began := time.Now()
	var mu sync.Mutex
	problems := 0
	report := func(m *curriculum.Mission, format string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		problems++
		fmt.Printf("%s: %s\n", m.Key(), fmt.Sprintf(format, args...))
	}
	queue := make(chan *curriculum.Mission)
	var wg sync.WaitGroup
	for range *workers {
		wg.Go(func() {
			for m := range queue {
				env := envs[m.Unit.Course.Pack]
				task := lean.Task{Source: m.Template, Tests: m.Tests, Contracts: m.Contracts, ExpectedOutput: m.ExpectedOutput, Axioms: m.Unit.Course.Axioms}
				if r := env.Check(context.Background(), task); r.Outcome == lean.Passed || r.Outcome == lean.Stopped {
					report(m, "the untouched template came out as %q %s", r.Outcome, r.Detail)
				}
				if m.Ungraded {
					continue
				}
				task.Source = m.Solution
				if r := env.Check(context.Background(), task); r.Outcome != lean.Passed {
					report(m, "the solution came out as %q %v %v %v %s", r.Outcome, r.Axioms, r.Diagnostics, r.CheckDiagnostics, r.Detail)
				}
			}
		})
	}
	for _, m := range jobs {
		queue <- m
	}
	close(queue)
	wg.Wait()
	fmt.Printf("%d missions, %d problems, %s\n", len(jobs), problems, time.Since(began).Round(time.Second))
	if problems > 0 {
		os.Exit(1)
	}
}

func exitOn(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
