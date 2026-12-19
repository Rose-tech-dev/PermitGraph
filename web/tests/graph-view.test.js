import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { layoutGraph, pathSets } from "../src/lib/graph-view.js";
test("layout preserves all actual nodes including the MFA-gated identity", () => {
  const snapshot = JSON.parse(
    readFileSync(new URL("../../examples/settlement.json", import.meta.url)),
  );
  const layout = layoutGraph(snapshot);
  assert.equal(layout.nodes.length, 7);
  assert.ok(layout.positions.has("vendor-api"));
  for (const edge of snapshot.edges) {
    assert.ok(layout.positions.has(edge.from));
    assert.ok(layout.positions.has(edge.to));
  }
});
test("only backend witnesses and planned changes receive risk highlighting", () => {
  const sets = pathSets(
    {
      forbidden: [
        { reachable: false, edge_ids: ["blocked"] },
        { reachable: true, edge_ids: ["risk"] },
      ],
      required: [{ reachable: true, edge_ids: ["business"] }],
    },
    { removed_edge_ids: ["alternate"] },
  );
  assert.ok(!sets.risky.has("blocked"));
  assert.ok(sets.risky.has("risk"));
  assert.ok(sets.proposed.has("alternate"));
  assert.ok(sets.required.has("business"));
});
