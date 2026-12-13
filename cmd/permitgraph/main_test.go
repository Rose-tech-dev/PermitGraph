package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/permitgraph/graph"
)

func TestCLIRejectsUnknownFields(t *testing.T) {
	p := filepath.Join(t.TempDir(), "input.json")
	if err := os.WriteFile(p, []byte(`{"version":1,"surprise":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := run([]string{"analyze", "--input", p, "--at", "2026-11-10T10:00:00Z"}, &out)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("unexpected: %v", err)
	}
}
func TestCLIRequiresExplicitTime(t *testing.T) {
	var out bytes.Buffer
	if run([]string{"plan", "--input", "anything"}, &out) == nil {
		t.Fatal("missing time allowed")
	}
}

func TestCLIProducesExecutableExamplePlan(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"plan", "--input", "../../examples/settlement.json", "--at", "2026-11-10T10:00:00Z"}, &out); err != nil {
		t.Fatal(err)
	}
	var plan graph.Plan
	if err := json.Unmarshal(out.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	if !plan.Optimal || plan.Cost != 5 || len(plan.Removed) != 2 {
		t.Fatalf("unexpected example plan: %+v", plan)
	}
}

func TestCLIProducesAnalysisAndGraph(t *testing.T) {
	for _, mode := range []string{"analyze", "dot"} {
		t.Run(mode, func(t *testing.T) {
			var out bytes.Buffer
			if err := run([]string{mode, "--input", "../../examples/settlement.json", "--at", "2026-11-10T10:00:00Z"}, &out); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), "supplier") {
				t.Fatal("output has no example identity")
			}
		})
	}
}
