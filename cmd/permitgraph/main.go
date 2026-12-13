package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"example.com/permitgraph/graph"
)

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: permitgraph analyze|plan|dot --input snapshot.json --at 2026-11-10T10:00:00Z [--mfa] [--budget 10000]")
	}
	mode := args[0]
	if mode != "analyze" && mode != "plan" && mode != "dot" {
		return fmt.Errorf("unknown command %q", mode)
	}
	f := flag.NewFlagSet(mode, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	input := f.String("input", "", "snapshot path")
	at := f.String("at", "", "explicit RFC3339 evaluation time")
	mfa := f.Bool("mfa", false, "MFA context for every modeled edge")
	budget := f.Int("budget", 10000, "maximum explored states")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() != 0 || *input == "" || *at == "" {
		return errors.New("--input and --at are required; positional arguments are not supported")
	}
	when, err := time.Parse(time.RFC3339, *at)
	if err != nil {
		return fmt.Errorf("invalid --at: %w", err)
	}
	file, err := os.Open(*input)
	if err != nil {
		return err
	}
	defer file.Close()
	decoder := json.NewDecoder(io.LimitReader(file, 8*1024*1024))
	decoder.DisallowUnknownFields()
	var s graph.Snapshot
	if err = decoder.Decode(&s); err != nil {
		return fmt.Errorf("invalid snapshot: %w", err)
	}
	if err = decoder.Decode(new(any)); err != io.EOF {
		return errors.New("snapshot must contain exactly one JSON object")
	}
	if err = graph.Validate(s); err != nil {
		return err
	}
	if mode == "dot" {
		fmt.Fprintln(out, "digraph PermitGraph {")
		fmt.Fprintln(out, "  rankdir=LR;")
		for _, n := range s.Nodes {
			label := n.Label
			if label == "" {
				label = n.ID
			}
			fmt.Fprintf(out, "  %s [label=%s];\n", strconv.Quote(n.ID), strconv.Quote(label))
		}
		for _, e := range s.Edges {
			if e.Effect == "allow" {
				fmt.Fprintf(out, "  %s -> %s [label=%s];\n", strconv.Quote(e.From), strconv.Quote(e.To), strconv.Quote(e.ID+": "+e.Action))
			}
		}
		_, err = fmt.Fprintln(out, "}")
		return err
	}
	ctx := graph.Context{At: when, MFA: *mfa}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if mode == "analyze" {
		a, e := graph.Analyze(s, ctx, nil)
		if e != nil {
			return e
		}
		return encoder.Encode(a)
	}
	p, e := graph.PlanRemediation(s, ctx, *budget)
	if e != nil {
		return e
	}
	if e = encoder.Encode(p); e != nil {
		return e
	}
	if p.Status == "infeasible" {
		return errors.New("no safe cut exists in this snapshot")
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "permitgraph:", err)
		os.Exit(2)
	}
}
