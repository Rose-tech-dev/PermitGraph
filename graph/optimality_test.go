package graph

import (
	"math/rand/v2"
	"testing"
)

// The oracle enumerates every possible removable edge subset, independently
// of the production witness-branching search. Keep graphs small on purpose.
func TestPlannerMatchesExhaustiveOracle(t *testing.T) {
	rng := rand.New(rand.NewPCG(17, 29))
	for sample := 0; sample < 80; sample++ {
		s := fixture()
		for i := range s.Edges {
			s.Edges[i].Cost = 1 + rng.IntN(8)
		}
		if rng.IntN(2) == 1 {
			s.Edges = append(s.Edges, Edge{ID: "alternate", From: "supplier", To: "records", Action: "read", Effect: "allow", Removable: true, Cost: 1 + rng.IntN(8)})
		}
		if rng.IntN(3) == 1 {
			s.Edges[0].Removable = false
		}
		candidates := []Edge{}
		for _, e := range s.Edges {
			if e.Removable {
				candidates = append(candidates, e)
			}
		}
		best := -1
		for mask := 0; mask < (1 << len(candidates)); mask++ {
			removed := map[string]bool{}
			cost := 0
			for i, e := range candidates {
				if mask&(1<<i) != 0 {
					removed[e.ID] = true
					cost += e.Cost
				}
			}
			a, err := Analyze(s, context(), removed)
			if err != nil {
				t.Fatal(err)
			}
			safe := true
			for _, w := range a.Required {
				safe = safe && w.Reachable
			}
			for _, w := range a.Forbidden {
				safe = safe && !w.Reachable
			}
			if safe && (best < 0 || cost < best) {
				best = cost
			}
		}
		plan, err := PlanRemediation(s, context(), 1000)
		if err != nil {
			t.Fatal(err)
		}
		if best < 0 {
			if plan.Status != "infeasible" {
				t.Fatalf("sample %d: oracle infeasible, got %+v", sample, plan)
			}
		} else if !plan.Optimal || plan.Cost != best {
			t.Fatalf("sample %d: oracle %d, plan %+v", sample, best, plan)
		}
	}
}
