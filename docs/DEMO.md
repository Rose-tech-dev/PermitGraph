# Five-minute technical demonstration

1. Open `examples/settlement.json`. Identify the supplier, both trust paths, and the settlement worker's required flows.
2. Run `analyze` at the timestamp in the README. Show the returned edge-level witness.
3. Explain why removing `records-read` is cheap but invalid: required settlement access needs the same edge.
4. Run `plan`. Show both supplier entry edges removed, cost 5, and preserved settlement witnesses.
5. Run the infeasible fixture. Explain why returning no plan is correct when the same access is both required and forbidden.
6. Run `go test ./graph -run TestPlannerMatchesExhaustiveOracle -v`. Explain the independent brute-force oracle rather than relying on screenshots.

Interview discussion: what makes the search complete, why its worst case is exponential, how bounds affect guarantees, why a graph model does not implement every IAM semantic, and where a real cloud adapter would belong.
