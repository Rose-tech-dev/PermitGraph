# Threat model

## Protected decisions

The tool must not propose a modeled change that leaves a forbidden path open or breaks a declared required flow. It must not label an incomplete search optimal.

## Trust boundaries

- The input snapshot and declared business requirements are supplied by the operator. Missing grants and missing business requirements cannot be discovered from this file alone.
- Unknown JSON fields are rejected by the CLI. Node/edge IDs, actions, references, costs, sizes, timestamps, and candidate removal IDs are validated.
- Active explicit denies are applied before traversal. Unrecognized model versions are rejected.
- No cloud credentials are read. No remote requests, shell commands, or cloud mutations are performed by the executable.

## Important residual risks

A stale snapshot can produce a logically correct but operationally outdated plan. Context evaluation is deliberately narrower than real cloud authorization. Change costs represent operator-supplied effort, not financial-loss estimates. A valid snapshot digest proves identity of the representation, not authenticity of its source.

Operational adoption would require signed or authenticated inventory collection, broader authorization semantics, multiple session contexts, impact review, fresh-state validation before applying changes, and a separate authorized deployment path. Those integrations are not present in this local tool.
