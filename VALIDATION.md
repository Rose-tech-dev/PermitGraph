# PermitGraph validation

Verified locally on Windows x64, 2 December 2026.

Commands below ran against this standalone delivered directory. GitHub Actions files are configured; no hosted CI execution or repository publication was performed.

| Check | Result |
|---|---|
| `go test ./... -cover` | Expected exit 0; passed |
| `go vet ./...` | Expected exit 0; passed |
| `go build -trimpath -buildvcs=false -o bin/permitgraph.exe ./cmd/permitgraph` | Expected exit 0; passed |
| `PROJECT\bin\permitgraph.exe plan --input examples/settlement.json --at 2026-11-10T10:00:00Z` | Expected exit 0; passed |
| `PROJECT\bin\permitgraph.exe analyze --input examples/settlement.json --at 2026-11-10T10:00:00Z` | Expected exit 0; passed |
| `PROJECT\bin\permitgraph.exe dot --input examples/settlement.json --at 2026-11-10T10:00:00Z` | Expected exit 0; passed |
| `PROJECT\bin\permitgraph.exe plan --input examples/infeasible.json --at 2026-11-10T10:00:00Z` | Expected exit 2; passed |
| `go test ./graph -run ^$ -bench BenchmarkPlanSharedIdentity -benchmem -count=1` | Expected exit 0; passed |

The supplied example data is synthetic. Detailed expected behavior and integration limits are documented in the README and threat model.

The actual Windows `Run-Demo.cmd` launcher also completed successfully and its JSON result matched the expected scenario.
