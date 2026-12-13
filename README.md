# PermitGraph

On Windows, **double-click `Run-Demo.cmd`** to run the local example. The source commands and runtime requirements are below. PermitGraph includes a Windows executable.
**Find the least expensive permission changes that remove modeled risky access while keeping essential business access working.**

PermitGraph is an independent security engineering project written in Go. It solves a constraint problem: closing a dangerous permission path is easy; closing every alternative path without breaking settlement, reporting, or customer support requires reasoning about the whole graph.

## Run in one minute

Requires Go 1.24 or newer. No Go modules need downloading.

```sh
go run ./cmd/permitgraph analyze --input examples/settlement.json --at 2026-11-10T10:00:00Z
go run ./cmd/permitgraph plan --input examples/settlement.json --at 2026-11-10T10:00:00Z
go test ./... -cover
```

The synthetic Luxembourg settlement example has two independent supplier access paths. Removing a cheap shared read permission would interrupt required settlement access. The planner instead removes `supplier-legacy-trust` and `supplier-alternate-trust`, with a total modeled change cost of **5**, and returns before/after witnesses.

```sh
go build -trimpath -o permitgraph ./cmd/permitgraph
go run ./cmd/permitgraph dot --input examples/settlement.json --at 2026-11-10T10:00:00Z
go run ./cmd/permitgraph plan --input examples/infeasible.json --at 2026-11-10T10:00:00Z
```

The last command deliberately has contradictory safety requirements and exits with code 2 after reporting `infeasible`. The DOT command prints a Graphviz representation; it does not require Graphviz to be installed.

On Windows, use `permitgraph.exe` as the output name if you want an executable you can double-click or invoke directly.

## What is distinctive

- **Business-preserving remediation:** required flows are hard constraints rather than a score the optimizer can trade away.
- **Counterfactual evidence:** every plan contains original forbidden paths, changed edge IDs, and verified required paths after the changes.
- **Exact optimization within a bounded model:** uniform-cost search branches on observed dangerous witnesses. Positive change costs make the first feasible popped state optimal.
- **Honest failure modes:** impossible goals and exhausted search budgets are separate outcomes. Exhaustion never becomes a partial plan labeled optimal.
- **Context-aware edges:** expiration, MFA gates, and applicable explicit denies change reachability.

## Input model

`examples/settlement.json` is the complete editable contract.

| Field | Meaning |
|---|---|
| `nodes` | Identities, roles, and resources |
| `edges` | Directed `allow`/`deny` capabilities with stable IDs |
| `action` | `assume`, `read`, `write`, `delete`, or `admin` |
| `removable`, `cost` | Whether the planner may remove an allow edge; cost is a positive integer change-effort unit |
| `requires_mfa` | Edge applies only in an MFA-present evaluation context |
| `expires_at` | Optional RFC3339 expiration; access expires at the exact boundary |
| `forbidden` | Access requests that must become unreachable |
| `required` | Access requests that must remain reachable |

An `assume` edge reaches another role. Resource actions terminate a path. An active deny overrides an allow with matching source, target, and action; deny fields may use the complete wildcard `*`. Partial wildcard patterns are intentionally unsupported. MFA is one explicit context for the analysis, not a claim about every possible session.

Run with `--mfa` to evaluate the MFA-present context. Review both contexts when an identity can hold different session types. Required access must already work in the selected baseline context, otherwise planning stops.

## Engineering evidence

The test suite includes an **independent exhaustive subset oracle over 80 deterministic small graphs**. It checks the production planner's minimum-cost result against brute force. Additional cases cover alternate paths, cycles, deny precedence, expiry boundaries, MFA, invalid schemas, and business outages.

```sh
go test ./... -count=1
go vet ./...
go test ./graph -run '^$' -bench BenchmarkPlanSharedIdentity -benchmem
```

The benchmark measures a small shared-identity graph; it is not a claim about enterprise graph capacity. The search budget defaults to 10,000 states. Limits and complexity are explained in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Scope

This is a capability-graph analyzer, **not an AWS IAM simulator**. It does not model SCPs, session policies, permission boundaries, resource-policy exceptions, cloud API side effects, or all identity federation semantics. It computes a reviewable change proposal and never calls a cloud API.

All supplied identities and resources are synthetic. The Luxembourg scenario reflects the need to preserve essential financial functions during security changes. [CSSF's ICT risk guidance](https://www.cssf.lu/en/ict-and-cyber-risk-for-dora-entities/) provides the business context; [AWS policy evaluation documentation](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html) explains why a real IAM integration needs a more complete authorization model.

See [docs/THREAT_MODEL.md](docs/THREAT_MODEL.md) and [docs/DEMO.md](docs/DEMO.md). GitHub Actions runs the verification workflow in [.github/workflows/check.yml](.github/workflows/check.yml) on pushes and pull requests.
