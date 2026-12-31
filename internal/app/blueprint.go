package app

import (
	"fmt"
	"math"
	"sort"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

// blueprint shows how a big theorem rests on smaller ones: the theorem on top,
// what it uses below it.
type blueprint struct {
	goals  []*curriculum.Mission
	pick   int
	plan   *plan
	cursor *node
	scroll int
}

type node struct {
	m            *curriculum.Mission // nil for a bend in a long arrow
	layer, spot  int
	x            float64
	uses, usedBy []*node
}

type plan struct {
	layers [][]*node
	count  int // lemmas, the theorem included
}

func (a *App) planFor(m *curriculum.Mission) *plan {
	return layout(m, a.Cat.Mission)
}

func newBlueprint(a *App, m *curriculum.Mission) *blueprint {
	s := &blueprint{}
	for _, n := range a.Cat.Missions() {
		if n.Boss || n == m {
			if p := a.planFor(n); p.count > 2 {
				s.goals = append(s.goals, n)
			}
		}
	}
	here := a.Cat.Mission(a.St.Last)
	for i, g := range s.goals { // start in the galaxy being played, at the first one still open
		if here != nil && here.Unit.Course != g.Unit.Course && here.Unit.Course.Pack.Mathlib {
			continue
		}
		if r := a.St.Missions[g.Key()]; m == g || m == nil && (r == nil || r.Stars == 0) {
			s.pick = i
			break
		}
	}
	s.load(a)
	return s
}

func (s *blueprint) load(a *App) {
	if len(s.goals) == 0 {
		return
	}
	s.plan = a.planFor(s.goals[s.pick])
	s.cursor = s.plan.layers[0][0]
	s.scroll = 0
}

// layout puts every lemma one layer below the lowest one that uses it, and
// orders the layers so that few arrows cross.
func layout(goal *curriculum.Mission, find func(key string) *curriculum.Mission) *plan {
	nodes := map[*curriculum.Mission]*node{}
	var order []*node
	var visit func(m *curriculum.Mission) *node
	visit = func(m *curriculum.Mission) *node {
		n := nodes[m]
		if n == nil {
			n = &node{m: m}
			nodes[m] = n
			order = append(order, n)
			for _, d := range m.Deps {
				if to := find(d); to != nil && to != m {
					n.uses = append(n.uses, visit(to))
				}
			}
		}
		return n
	}
	root := visit(goal)
	var sink func(n *node, layer int)
	sink = func(n *node, layer int) {
		if layer < n.layer || layer > 60 {
			return
		}
		n.layer = layer
		for _, d := range n.uses {
			sink(d, layer+1)
		}
	}
	sink(root, 0)
	p := &plan{count: len(order)}
	put := func(n *node) {
		for len(p.layers) <= n.layer {
			p.layers = append(p.layers, nil)
		}
		n.spot = len(p.layers[n.layer])
		p.layers[n.layer] = append(p.layers[n.layer], n)
	}
	for _, n := range order {
		put(n)
	}
	for _, n := range order {
		for i, d := range n.uses {
			from := n
			for l := n.layer + 1; l < d.layer; l++ { // bends in the layers between
				b := &node{layer: l, usedBy: []*node{from}}
				put(b)
				if from == n {
					n.uses[i] = b
				} else {
					from.uses = []*node{b}
				}
				from = b
			}
			if from != n {
				from.uses = []*node{d}
			}
			d.usedBy = append(d.usedBy, from)
		}
	}
	for range 12 {
		for _, down := range []bool{true, false} {
			for k := range p.layers {
				l := p.layers[k]
				if !down {
					l = p.layers[len(p.layers)-1-k]
				}
				for _, n := range l {
					near := n.usedBy
					if !down {
						near = n.uses
					}
					n.x = float64(n.spot)
					if len(near) > 0 {
						n.x = 0
						for _, o := range near {
							n.x += (float64(o.spot) + 0.5) / float64(len(p.layers[o.layer])) / float64(len(near))
						}
						n.x *= float64(len(l))
					}
				}
				sort.SliceStable(l, func(i, j int) bool { return l[i].x < l[j].x })
				for i, n := range l {
					n.spot = i
				}
			}
		}
	}
	return p
}

func (s *blueprint) Name(*App) string { return "Blueprints" }
func (s *blueprint) Hints(*App) []Hint {
	return []Hint{{"arrows", "Choose lemma"}, {"enter", "Open mission"}, {"tab", "Next theorem"}, {"esc", "Back"}}
}

func (s *blueprint) Update(a *App, msg any) tea.Cmd {
	if s.plan == nil {
		if k, ok := msg.(Key); ok && (k.Name == "esc" || k.Name == "enter") {
			return a.pop()
		}
		return nil
	}
	turn := func(by int) {
		s.pick = (s.pick + by + len(s.goals)) % len(s.goals)
		s.load(a)
	}
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "tab":
			turn(1)
		case "shift+tab":
			turn(-1)
		case "enter":
			return a.goTo(s.cursor.m)
		case "esc", "backspace":
			return a.pop()
		case "up", "down", "left", "right":
			s.steer(msg.Name)
		}
	case Click:
		switch kind, i := tui.ParseID(msg.ID); kind {
		case "goal":
			s.pick = i
			s.load(a)
		case "node":
			n := s.plan.layers[i/100][i%100]
			if n == s.cursor && !msg.Drag {
				return a.goTo(n.m)
			}
			s.cursor = n
		}
	case Wheel:
		s.steer(map[int]string{1: "down", -1: "up"}[sign(msg.By)])
	}
	return nil
}

func (s *blueprint) steer(dir string) {
	by := 1
	if dir == "up" || dir == "left" {
		by = -1
	}
	if dir == "left" || dir == "right" {
		l := s.plan.layers[s.cursor.layer]
		for i := s.cursor.spot + by; i >= 0 && i < len(l); i += by {
			if l[i].m != nil {
				s.cursor = l[i]
				return
			}
		}
		return
	}
	for k := s.cursor.layer + by; k >= 0 && k < len(s.plan.layers); k += by {
		var best *node
		for _, n := range s.plan.layers[k] {
			if n.m != nil && (best == nil || math.Abs(n.x-s.cursor.x) < math.Abs(best.x-s.cursor.x)) {
				best = n
			}
		}
		if best != nil {
			s.cursor = best
			return
		}
	}
}

func (s *blueprint) Draw(a *App, c *tui.Canvas) {
	th, t := a.th, a.scene()
	if s.plan == nil {
		box := a.panel(c, "Blueprints", true)
		why := "They appear once a galaxy with linked missions is installed."
		if inBrowser {
			why = "They belong to the Mathlib galaxies, which only the full game has."
		}
		for i, l := range tui.WrapText("Blueprints show how a boss theorem is built from lemmas. "+why, box.W()-2) {
			box.Draw(1, 1+i, l, tui.FG(th.Text))
		}
		return
	}
	const tall = 5 // rows per layer
	info := c.Sub(0, c.H()-6, c.W(), 6)
	c.Fill(th.BG)
	x := 1
	first := 0
	for w, i := 0, s.pick; i >= 0; i-- { // keep the chosen tab in sight
		w += tui.Width(s.goals[i].Title) + 5
		if w > c.W()-4 {
			break
		}
		first = i
	}
	for i := first; i < len(s.goals); i++ {
		if x+tui.Width(s.goals[i].Title)+4 > c.W() && i > first {
			c.Draw(x, 0, "…", tui.FG(th.Dim))
			break
		}
		x = a.button(c, x, 0, tui.ID("goal", i), s.goals[i].Title, i == s.pick) + 1
	}
	area := c.Sub(0, 2, c.W(), c.H()-8)
	n := len(s.plan.layers)
	full := n*tall - 2
	if full <= area.H() {
		s.scroll = 0
	} else {
		s.scroll = min(max(s.scroll, s.cursor.layer*tall+3-area.H()), s.cursor.layer*tall)
		s.scroll = min(max(s.scroll, 0), full-area.H())
	}
	off := max((area.H()-full)/2, 0) - s.scroll
	widths := make([]int, n)
	wide := 26 // boxes grow to the longest title if there is room
	for _, l := range s.plan.layers {
		for _, v := range l {
			if v.m != nil {
				wide = min(max(wide, tui.Width(v.m.Title)+4), 44)
			}
		}
	}
	for k, l := range s.plan.layers {
		real, bends := 0, 0
		for _, v := range l {
			if v.m != nil {
				real++
			} else {
				bends++
			}
		}
		w := min(wide, (area.W()-2-3*bends)/max(real, 1)-2)
		widths[k] = w
		at := (area.W() - real*(w+2) - bends*3) / 2
		for _, v := range l {
			if v.m != nil {
				v.x = float64(at) + float64(w)/2
				at += w + 2
			} else {
				v.x = float64(at) + 1
				at += 3
			}
		}
	}
	solved := func(v *node) bool {
		for v.m == nil {
			v = v.uses[0]
		}
		r := a.St.Missions[v.m.Key()]
		return r != nil && r.Stars > 0
	}
	near := func(u, d *node) bool { // the arrow belongs to the chosen lemma
		for u.m == nil {
			u = u.usedBy[0]
		}
		for d.m == nil {
			d = d.uses[0]
		}
		return u == s.cursor || d == s.cursor
	}
	dots := art.NewDots(area)
	for k, l := range s.plan.layers {
		for _, u := range l {
			for _, d := range u.uses {
				top := float64(4 * (off + k*tall + 3))
				if u.m == nil {
					top -= 6
				}
				bottom := float64(4 * (off + (k+1)*tall))
				if d.m == nil {
					bottom += 6
				}
				x0, x1 := 2*u.x, 2*d.x
				col := th.Border
				lit := solved(d)
				if lit {
					col = th.Good
				}
				if near(u, d) {
					col = tui.Mix(col, th.Bright, 0.45)
				}
				steps := int(math.Max(math.Abs(x1-x0), bottom-top)) + 1
				for i := 0; i <= steps; i++ {
					f := float64(i) / float64(steps)
					e := f * f * (3 - 2*f)
					paint := col
					if lit { // proved lemmas send light up
						if g := math.Mod(t*0.5+f, 1); g < 0.12 {
							paint = th.Star
						}
					}
					dots.Set(int(x0+(x1-x0)*e), int(top+(bottom-top)*f), paint)
				}
			}
		}
	}
	dots.Flush()
	for k, l := range s.plan.layers {
		for i, v := range l {
			if v.m == nil {
				continue
			}
			w := widths[k]
			box := area.Sub(int(v.x)-w/2, off+k*tall, w, 3)
			done := solved(v)
			border, text := tui.FG(th.Border), tui.FG(th.Text)
			switch {
			case v == s.cursor:
				border, text = tui.FG(th.Accent2).With(tui.Bold), tui.FG(th.Bright).With(tui.Bold)
			case done:
				border = tui.FG(th.Good)
			}
			box.Fill(th.Panel)
			if done {
				box.Fill(tui.Mix(th.Panel, th.Good, 0.12))
			}
			var in *tui.Canvas
			if v.m.Boss {
				in = box.DoubleFrame("", border, tui.Style{})
			} else {
				in = box.Frame("", border, tui.Style{})
			}
			name := tui.Fit(v.m.Title, in.W())
			in.PutCenter(0, name, text)
			area.Mark(tui.ID("node", k*100+i), int(v.x)-w/2, off+k*tall, w, 3)
		}
	}
	m := s.cursor.m
	box := a.panel(info, a.unitTitle(m.Unit), true)
	at := box.PutFit(0, 0, box.W()-20, m.Title, tui.FG(th.Bright).With(tui.Bold))
	stars := 0
	if r := a.St.Missions[m.Key()]; r != nil {
		stars = r.Stars
	}
	box.Stars(at+2, 0, stars, tui.FG(th.Star), tui.FG(th.Faint))
	state := "Ready to prove. Press enter."
	missing := 0
	for _, d := range s.cursor.uses {
		if !solved(d) {
			missing++
		}
	}
	switch {
	case stars > 0:
		state = "Proved."
	case !a.St.UnitOpen(a.Cat, m.Unit):
		state = "Its planet is still locked."
	case missing > 0:
		state = fmt.Sprintf("Rests on %d lemma%s you have not proved yet. You may still try it first.", missing, plural(missing))
	}
	box.PutFit(0, 1, box.W(), state, tui.FG(th.Text))
	proved, all := 0, 0
	for _, l := range s.plan.layers {
		for _, v := range l {
			if v.m != nil {
				all++
				if solved(v) {
					proved++
				}
			}
		}
	}
	box.Bar(0, 3, min(40, box.W()/2), float64(proved)/float64(all), th.Raised, th.Accent3, th.Good)
	box.Draw(min(40, box.W()/2)+2, 3, fmt.Sprintf("%d of %d pieces proved", proved, all), tui.FG(th.Dim))
}
