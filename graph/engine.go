package graph

import (
	"container/heap"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
)

func validID(id string) bool {
	if len(id) == 0 || len(id) > 128 || id == "*" {
		return false
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func Validate(s Snapshot) error {
	if s.Version != 1 {
		return errors.New("unsupported snapshot version; expected 1")
	}
	if len(s.Nodes) == 0 || len(s.Nodes) > 5000 || len(s.Edges) > 20000 || len(s.Forbidden) > 128 || len(s.Required) > 128 {
		return errors.New("snapshot size exceeds model limits")
	}
	nodes := map[string]string{}
	for _, n := range s.Nodes {
		if !validID(n.ID) || nodes[n.ID] != "" {
			return fmt.Errorf("invalid or duplicate node %q", n.ID)
		}
		if n.Kind != "identity" && n.Kind != "role" && n.Kind != "resource" {
			return fmt.Errorf("invalid node kind %q", n.Kind)
		}
		nodes[n.ID] = n.Kind
	}
	edges := map[string]bool{}
	for _, e := range s.Edges {
		if !validID(e.ID) || edges[e.ID] {
			return fmt.Errorf("invalid or duplicate edge %q", e.ID)
		}
		edges[e.ID] = true
		if e.Effect != "allow" && e.Effect != "deny" {
			return fmt.Errorf("edge %s has invalid effect", e.ID)
		}
		if e.Cost < 0 || e.Cost > 1000000 || (e.Removable && e.Cost == 0) {
			return fmt.Errorf("edge %s needs a positive bounded change cost", e.ID)
		}
		if e.Effect == "deny" && (e.Removable || e.Cost != 0) {
			return fmt.Errorf("deny %s cannot be a remediation candidate", e.ID)
		}
		for _, id := range []string{e.From, e.To} {
			if nodes[id] == "" && !(e.Effect == "deny" && id == "*") {
				return fmt.Errorf("edge %s references unknown node %q", e.ID, id)
			}
		}
		if !actionValid(e.Action) && !(e.Effect == "deny" && e.Action == "*") {
			return fmt.Errorf("edge %s has unsupported action", e.ID)
		}
		if e.From != "*" && nodes[e.From] == "resource" {
			return fmt.Errorf("resource cannot grant capabilities: %s", e.ID)
		}
		if e.Effect == "allow" && ((e.Action == "assume" && nodes[e.To] != "role") || (e.Action != "assume" && nodes[e.To] != "resource")) {
			return fmt.Errorf("edge %s has an invalid action target", e.ID)
		}
		if e.ExpiresAt != "" {
			if _, err := time.Parse(time.RFC3339, e.ExpiresAt); err != nil {
				return fmt.Errorf("edge %s has invalid expiration: %w", e.ID, err)
			}
		}
	}
	for _, requests := range [][]Request{s.Forbidden, s.Required} {
		for _, r := range requests {
			if nodes[r.Principal] == "" || nodes[r.Principal] == "resource" || nodes[r.Resource] != "resource" || !actionValid(r.Action) || r.Action == "assume" {
				return fmt.Errorf("invalid access request: %+v", r)
			}
		}
	}
	return nil
}

func actionValid(a string) bool {
	return a == "assume" || a == "read" || a == "write" || a == "delete" || a == "admin"
}
func active(e Edge, c Context) bool {
	if e.RequiresMFA && !c.MFA {
		return false
	}
	if e.ExpiresAt != "" {
		until, _ := time.Parse(time.RFC3339, e.ExpiresAt)
		if !c.At.Before(until) {
			return false
		}
	}
	return true
}
func matches(pattern, value string) bool { return pattern == "*" || pattern == value }

type compiled struct {
	snapshot Snapshot
	adj      map[string][]Edge
	ctx      Context
	digest   string
}

func compile(s Snapshot, c Context) (*compiled, error) {
	if err := Validate(s); err != nil {
		return nil, err
	}
	if c.At.IsZero() {
		return nil, errors.New("an explicit evaluation time is required")
	}
	b, _ := json.Marshal(s)
	sum := sha256.Sum256(b)
	g := &compiled{snapshot: s, adj: map[string][]Edge{}, ctx: c, digest: hex.EncodeToString(sum[:])}
	denies := []Edge{}
	for _, e := range s.Edges {
		if e.Effect == "deny" && active(e, c) {
			denies = append(denies, e)
		}
	}
	for _, e := range s.Edges {
		if e.Effect != "allow" || !active(e, c) {
			continue
		}
		denied := false
		for _, d := range denies {
			if matches(d.From, e.From) && matches(d.To, e.To) && matches(d.Action, e.Action) {
				denied = true
				break
			}
		}
		if !denied {
			g.adj[e.From] = append(g.adj[e.From], e)
		}
	}
	for key := range g.adj {
		sort.Slice(g.adj[key], func(i, j int) bool { return g.adj[key][i].ID < g.adj[key][j].ID })
	}
	return g, nil
}

func (g *compiled) witness(r Request, removed map[string]bool) Witness {
	w := Witness{Request: r, EdgeIDs: []string{}}
	type prior struct{ from, edge string }
	parents := map[string]prior{}
	seen := map[string]bool{r.Principal: true}
	queue := []string{r.Principal}
	for pos := 0; pos < len(queue); pos++ {
		from := queue[pos]
		for _, e := range g.adj[from] {
			if removed[e.ID] {
				continue
			}
			if e.Action == r.Action && e.To == r.Resource {
				ids := []string{e.ID}
				for cursor := from; cursor != r.Principal; {
					p := parents[cursor]
					ids = append(ids, p.edge)
					cursor = p.from
				}
				for i, j := 0, len(ids)-1; i < j; i, j = i+1, j-1 {
					ids[i], ids[j] = ids[j], ids[i]
				}
				w.Reachable = true
				w.EdgeIDs = ids
				return w
			}
			if e.Action == "assume" && !seen[e.To] {
				seen[e.To] = true
				parents[e.To] = prior{from, e.ID}
				queue = append(queue, e.To)
			}
		}
	}
	return w
}
func (g *compiled) analyze(removed map[string]bool) Analysis {
	a := Analysis{SnapshotSHA256: g.digest, At: g.ctx.At.UTC().Format(time.RFC3339), MFA: g.ctx.MFA, Forbidden: []Witness{}, Required: []Witness{}}
	for _, r := range g.snapshot.Forbidden {
		a.Forbidden = append(a.Forbidden, g.witness(r, removed))
	}
	for _, r := range g.snapshot.Required {
		a.Required = append(a.Required, g.witness(r, removed))
	}
	return a
}

func Analyze(s Snapshot, c Context, removed map[string]bool) (Analysis, error) {
	g, err := compile(s, c)
	if err != nil {
		return Analysis{}, err
	}
	known := map[string]bool{}
	for _, e := range s.Edges {
		known[e.ID] = e.Effect == "allow" && e.Removable
	}
	for id, on := range removed {
		if on && !known[id] {
			return Analysis{}, fmt.Errorf("edge %q is unknown or not removable", id)
		}
	}
	return g.analyze(removed), nil
}

type candidate struct {
	ids  []string
	cost int
	key  string
}
type candidates []candidate

func (q candidates) Len() int { return len(q) }
func (q candidates) Less(i, j int) bool {
	if q[i].cost != q[j].cost {
		return q[i].cost < q[j].cost
	}
	return q[i].key < q[j].key
}
func (q candidates) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *candidates) Push(v any)   { *q = append(*q, v.(candidate)) }
func (q *candidates) Pop() any     { old := *q; n := len(old); x := old[n-1]; *q = old[:n-1]; return x }

// PlanRemediation uses uniform-cost search. Every valid cut must intersect an
// observed forbidden witness. Branching on that witness is complete; a popped
// feasible state is a global minimum under the stated positive edge costs.
func PlanRemediation(s Snapshot, c Context, budget int) (Plan, error) {
	if budget < 1 || budget > 100000 {
		return Plan{}, errors.New("search budget must be 1..100000")
	}
	g, err := compile(s, c)
	if err != nil {
		return Plan{}, err
	}
	before := g.analyze(nil)
	for _, w := range before.Required {
		if !w.Reachable {
			return Plan{}, fmt.Errorf("required access is already broken: %+v", w.Request)
		}
	}
	edgeByID := map[string]Edge{}
	for _, e := range s.Edges {
		edgeByID[e.ID] = e
	}
	q := &candidates{{ids: []string{}}}
	heap.Init(q)
	visited := map[string]bool{"": true}
	states := 0
	for q.Len() > 0 {
		if states >= budget {
			return Plan{}, fmt.Errorf("search budget exhausted after %d states; no optimality claim", states)
		}
		cur := heap.Pop(q).(candidate)
		states++
		removed := map[string]bool{}
		for _, id := range cur.ids {
			removed[id] = true
		}
		after := g.analyze(removed)
		safe := true
		for _, w := range after.Required {
			if !w.Reachable {
				safe = false
				break
			}
		}
		if !safe {
			continue
		}
		var danger *Witness
		for i := range after.Forbidden {
			if after.Forbidden[i].Reachable {
				danger = &after.Forbidden[i]
				break
			}
		}
		if danger == nil {
			return Plan{Status: "optimal", Removed: cur.ids, Cost: cur.cost, States: states, Before: before, After: after, Optimal: true}, nil
		}
		for _, id := range danger.EdgeIDs {
			e := edgeByID[id]
			if !e.Removable {
				continue
			}
			ids := append(append([]string{}, cur.ids...), id)
			sort.Strings(ids)
			key := strings.Join(ids, "\x00")
			if !visited[key] {
				visited[key] = true
				heap.Push(q, candidate{ids: ids, cost: cur.cost + e.Cost, key: key})
			}
		}
	}
	return Plan{Status: "infeasible", Removed: []string{}, States: states, Before: before, After: before}, nil
}
