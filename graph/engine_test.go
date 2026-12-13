package graph

import (
	"reflect"
	"testing"
	"time"
)

func fixture() Snapshot {
	return Snapshot{Version: 1, Name: "shared payments identity", Nodes: []Node{
		{ID: "supplier", Kind: "identity"}, {ID: "reconciler", Kind: "identity"},
		{ID: "bridge", Kind: "role"}, {ID: "exports", Kind: "role"}, {ID: "records", Kind: "resource"},
	}, Edges: []Edge{
		{ID: "supplier-entry", From: "supplier", To: "bridge", Action: "assume", Effect: "allow", Removable: true, Cost: 2},
		{ID: "business-entry", From: "reconciler", To: "bridge", Action: "assume", Effect: "allow", Removable: true, Cost: 1},
		{ID: "shared-role", From: "bridge", To: "exports", Action: "assume", Effect: "allow", Removable: true, Cost: 1},
		{ID: "read", From: "exports", To: "records", Action: "read", Effect: "allow", Removable: true, Cost: 1},
	}, Forbidden: []Request{{"supplier", "records", "read"}}, Required: []Request{{"reconciler", "records", "read"}}}
}
func context() Context { return Context{At: time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)} }

func TestFindsWitnessAndPreservesBusinessAccess(t *testing.T) {
	a, err := Analyze(fixture(), context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Forbidden[0].Reachable || !reflect.DeepEqual(a.Forbidden[0].EdgeIDs, []string{"supplier-entry", "shared-role", "read"}) {
		t.Fatalf("missing witness: %+v", a)
	}
	if !a.Required[0].Reachable || len(a.SnapshotSHA256) != 64 {
		t.Fatalf("incomplete evidence: %+v", a)
	}
}
func TestPlannerChoosesSafeCutInsteadOfCheapestDisruption(t *testing.T) {
	p, err := PlanRemediation(fixture(), context(), 100)
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "optimal" || !p.Optimal || p.Cost != 2 || !reflect.DeepEqual(p.Removed, []string{"supplier-entry"}) {
		t.Fatalf("bad plan: %+v", p)
	}
	if p.After.Forbidden[0].Reachable || !p.After.Required[0].Reachable {
		t.Fatal("plan breaks its safety contract")
	}
}
func TestCutsEveryAlternatePath(t *testing.T) {
	s := fixture()
	s.Edges = append(s.Edges, Edge{ID: "direct", From: "supplier", To: "records", Action: "read", Effect: "allow", Removable: true, Cost: 3})
	p, err := PlanRemediation(s, context(), 100)
	if err != nil {
		t.Fatal(err)
	}
	if p.Cost != 5 || !reflect.DeepEqual(p.Removed, []string{"direct", "supplier-entry"}) {
		t.Fatalf("alternate path escaped: %+v", p)
	}
}
func TestExplicitDenyOverridesParallelAllow(t *testing.T) {
	s := fixture()
	s.Edges = append(s.Edges, Edge{ID: "deny-entry", From: "supplier", To: "bridge", Action: "assume", Effect: "deny"})
	a, err := Analyze(s, context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Forbidden[0].Reachable || !a.Required[0].Reachable {
		t.Fatal("deny must only affect the matching relationship")
	}
}
func TestWildcardDenyIsFailClosed(t *testing.T) {
	s := fixture()
	s.Edges = append(s.Edges, Edge{ID: "deny-all-read", From: "*", To: "records", Action: "read", Effect: "deny"})
	a, err := Analyze(s, context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Forbidden[0].Reachable || a.Required[0].Reachable {
		t.Fatal("wildcard deny was ignored")
	}
}
func TestExpiryBoundaryAndMFA(t *testing.T) {
	s := fixture()
	s.Edges[0].RequiresMFA = true
	a, _ := Analyze(s, context(), nil)
	if a.Forbidden[0].Reachable {
		t.Fatal("missing MFA allowed")
	}
	c := context()
	c.MFA = true
	a, _ = Analyze(s, c, nil)
	if !a.Forbidden[0].Reachable {
		t.Fatal("MFA context ignored")
	}
	s.Edges[0].ExpiresAt = c.At.Format(time.RFC3339)
	a, _ = Analyze(s, c, nil)
	if a.Forbidden[0].Reachable {
		t.Fatal("expired edge at exact boundary")
	}
}
func TestCyclesTerminate(t *testing.T) {
	s := fixture()
	s.Edges = append(s.Edges, Edge{ID: "cycle", From: "exports", To: "bridge", Action: "assume", Effect: "allow"})
	a, err := Analyze(s, context(), nil)
	if err != nil || !a.Forbidden[0].Reachable {
		t.Fatalf("cycle: %v", err)
	}
}
func TestImpossibleCutIsReportedWithoutPartialPlan(t *testing.T) {
	s := fixture()
	for i := range s.Edges {
		s.Edges[i].Removable = false
	}
	p, err := PlanRemediation(s, context(), 100)
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "infeasible" || p.Optimal || len(p.Removed) != 0 {
		t.Fatalf("misleading result: %+v", p)
	}
}
func TestBudgetExhaustionNeverClaimsOptimality(t *testing.T) {
	_, err := PlanRemediation(fixture(), context(), 1)
	if err == nil {
		t.Fatal("must report budget exhaustion")
	}
}
func TestValidationRejectsAmbiguity(t *testing.T) {
	for _, name := range []string{"duplicate", "unknown-node", "bad-effect", "bad-expiry", "zero-cost", "invalid-action", "wrong-target", "wrong-version"} {
		t.Run(name, func(t *testing.T) {
			s := fixture()
			switch name {
			case "duplicate":
				s.Edges[1].ID = s.Edges[0].ID
			case "unknown-node":
				s.Edges[0].To = "missing"
			case "bad-effect":
				s.Edges[0].Effect = "alow"
			case "bad-expiry":
				s.Edges[0].ExpiresAt = "tomorrow"
			case "zero-cost":
				s.Edges[0].Cost = 0
			case "invalid-action":
				s.Forbidden[0].Action = "execute"
			case "wrong-target":
				s.Edges[0].To = "records"
			case "wrong-version":
				s.Version = 2
			}
			if Validate(s) == nil {
				t.Fatal("accepted invalid snapshot")
			}
		})
	}
}
func TestRejectsUnknownRemovedEdge(t *testing.T) {
	_, err := Analyze(fixture(), context(), map[string]bool{"typo": true})
	if err == nil {
		t.Fatal("unknown patch edge ignored")
	}
}
func TestRequiresInitiallyWorkingBusinessFlow(t *testing.T) {
	s := fixture()
	s.Required[0].Action = "write"
	_, err := PlanRemediation(s, context(), 100)
	if err == nil {
		t.Fatal("broken baseline was not reported")
	}
}
func TestDeterministicAcrossInputOrdering(t *testing.T) {
	s := fixture()
	p1, _ := PlanRemediation(s, context(), 100)
	s.Edges[0], s.Edges[3] = s.Edges[3], s.Edges[0]
	p2, err := PlanRemediation(s, context(), 100)
	if err != nil || !reflect.DeepEqual(p1.Removed, p2.Removed) {
		t.Fatalf("unstable plan: %+v %v", p2, err)
	}
}
func BenchmarkPlanSharedIdentity(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := PlanRemediation(fixture(), context(), 1000); err != nil {
			b.Fatal(err)
		}
	}
}
