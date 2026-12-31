//go:build js && webtest

package main

import (
	"context"
	"encoding/json"
	"syscall/js"
	"time"

	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/engine"
	"leanvoyage/internal/lean"
)

// For scripts/web_test.py only: checks missions the way the mission screen
// does, with the text open in the live view.
func init() {
	forTests = func(cat *curriculum.Catalog, eng *engine.Engine) {
		judge := func(m *curriculum.Mission, text string) map[string]any {
			eng.Show(m.Unit.Course.Pack, m.Key(), text)
			began := time.Now()
			r, err := eng.Check(context.Background(), m, text)
			out := map[string]any{"mission": m.Key(), "outcome": r.Outcome.String(), "detail": r.Detail, "axioms": r.Axioms, "ms": time.Since(began).Milliseconds()}
			if err != nil {
				out["outcome"] = "error: " + err.Error()
			}
			list := func(ds []lean.Diagnostic) (o []map[string]any) {
				for _, d := range ds {
					o = append(o, map[string]any{"line": d.Start.Line, "col": d.Start.Col, "severity": d.Severity, "message": d.Message})
				}
				return
			}
			out["diagnostics"], out["checks"] = list(r.Diagnostics), list(r.CheckDiagnostics)
			return out
		}
		promise := func(work func() any) js.Value {
			return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, args []js.Value) any {
				go func() {
					raw, _ := json.Marshal(work())
					args[0].Invoke(string(raw))
				}()
				return nil
			}))
		}
		// voyageJudge(mission, text) gives one verdict.
		js.Global().Set("voyageJudge", js.FuncOf(func(_ js.Value, args []js.Value) any {
			key, text := args[0].String(), args[1].String()
			return promise(func() any { return judge(cat.Mission(key), text) })
		}))
		// voyageTexts(mission) gives the template and the solution.
		js.Global().Set("voyageTexts", js.FuncOf(func(_ js.Value, args []js.Value) any {
			m := cat.Mission(args[0].String())
			return []any{m.Template, m.Solution}
		}))
		js.Global().Set("voyageMissions", js.FuncOf(func(js.Value, []js.Value) any {
			var keys []any
			for _, m := range cat.Missions() {
				keys = append(keys, m.Key())
			}
			return keys
		}))
	}
}
