package app

import "testing"

func TestPlans(t *testing.T) {
	d := start(t, nil)
	s := newBlueprint(d.a, nil)
	if len(s.goals) == 0 {
		t.Skip("no linked missions installed")
	}
	for _, m := range d.a.Cat.Missions() {
		for _, dep := range m.Deps {
			if d.a.Cat.Mission(dep) == nil {
				t.Errorf("%s rests on %q, which does not exist", m.Key(), dep)
			}
		}
	}
	for i, g := range s.goals {
		p := d.a.planFor(g)
		seen := 0
		for k, l := range p.layers {
			for j, n := range l {
				if n.layer != k || n.spot != j {
					t.Errorf("%s: node out of place", g.Name)
				}
				if n.m != nil {
					seen++
				}
				for _, u := range n.uses {
					if u.layer != k+1 {
						t.Errorf("%s: an arrow skips a layer", g.Name)
					}
				}
			}
		}
		t.Logf("%d %s: %d lemmas in %d layers", i, g.Name, seen, len(p.layers))
		if seen != p.count {
			t.Errorf("%s: %d lemmas drawn, want %d", g.Name, seen, p.count)
		}
	}
}
