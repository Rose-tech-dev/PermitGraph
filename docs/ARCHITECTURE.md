# Architecture and design decisions

```mermaid
flowchart LR
  A[Strict snapshot decoder] --> B[Validated capability model]
  B --> C[Context and deny filtering]
  C --> D[Shortest witness search]
  D --> E[Uniform-cost cut search]
  E --> F[Business access validation]
  F --> G[JSON plan and evidence]
```

## The module boundary

`graph` owns validation, applicable-edge calculation, witness generation, and safe optimization. `cmd/permitgraph` owns filesystem access, CLI parsing, resource limits, and rendering. The engine has no filesystem, clock, network, or global process dependency. Evaluation time is supplied explicitly.

The result is a deep module with three entry points: `Validate`, `Analyze`, and `PlanRemediation`. Types in `model.go` form the public contract.

## Why Go

The graph traversal and priority queue benefit from static types, predictable allocations, and a small native executable. The standard library supplies the heap, JSON decoder, hashing, and command-line tools. There is no dependency graph to bootstrap.

## Optimization argument

1. Find one forbidden request that remains reachable and return one concrete witness path.
2. Every valid remediation must remove at least one removable edge on that witness. Otherwise that exact path still exists.
3. Branch on those removable edges, retaining previous removals.
4. Reject any state that loses a required flow. Removing more edges cannot restore that flow, so this pruning is safe.
5. Pop states in increasing total positive change cost. Therefore the first feasible popped state is globally minimum-cost within the modeled candidate space.

An unremovable dangerous witness makes that branch infeasible. The solver still explores other queued branches. Stable edge ordering and lexical tie-breaking make equal-cost results reproducible.

## Complexity and bounds

An individual witness search is `O(V + E)` in the applicable graph. Checking all requests costs `O(R(V + E))`. Optimization is exponential in removable edges in the worst case; the explored-state budget is an explicit hard limit. Snapshot limits are 5,000 nodes, 20,000 edges, and 128 requests in each category. These are input guards, not benchmarked capacity promises.

Before/after results include the snapshot SHA-256 and supplied context. The hash identifies the parsed snapshot representation, including array ordering; it is not a digital signature. DOT output shows configured allow relationships, while JSON analysis is the authoritative context-filtered result.

## Extension seam

A future provider adapter should export an explicitly documented graph. It must preserve the relationship between business requirements and concrete principals. Full IAM evaluation should use an authoritative evaluation layer; it should not quietly expand this model's claims. Remediation application belongs in a separate approval-controlled adapter.
