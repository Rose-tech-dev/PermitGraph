export function layoutGraph(snapshot) {
  const grouped = ["identity", "role", "resource"].map((kind) =>
    snapshot.nodes.filter((n) => n.kind === kind),
  );
  const positions = new Map();
  const rhythm = [
    [112, 252, 364],
    [112, 300],
    [128, 318],
  ];
  grouped.forEach((nodes, column) => {
    nodes.forEach((node, index) => {
      const fallback =
        nodes.length < 2
          ? 220
          : 108 + (index * 258) / (nodes.length - 1);
      positions.set(node.id, {
        x: [135, 445, 755][column],
        y: rhythm[column][index] ?? fallback,
        node,
      });
    });
  });
  return {
    positions,
    nodes: snapshot.nodes.map((node) => ({
      ...node,
      ...positions.get(node.id),
    })),
    width: 900,
    height: 440,
  };
}
export function pathSets(analysis, plan) {
  return {
    risky: new Set(
      (analysis?.forbidden || []).flatMap((w) =>
        w.reachable ? w.edge_ids : [],
      ),
    ),
    required: new Set(
      (analysis?.required || []).flatMap((w) =>
        w.reachable ? w.edge_ids : [],
      ),
    ),
    proposed: new Set(plan?.removed_edge_ids || []),
  };
}
export function edgeCurve(from, to, index = 0, fromWidth = 166, toWidth = 166) {
  const bend = from.x < to.x ? 110 : 150;
  const offset = ((index % 3) - 1) * 6;
  const start = from.x + fromWidth / 2;
  const end = to.x - toWidth / 2;
  if (Math.abs(to.x - from.x) < 4) {
    const direction = Math.sign(to.y - from.y) || -1;
    const y1 = from.y + direction * 28;
    const y2 = to.y - direction * 28;
    return `M ${from.x + 18} ${y1} C ${from.x + 75} ${y1}, ${to.x + 75} ${y2}, ${to.x + 18} ${y2}`;
  }
  return `M ${start} ${from.y + offset} C ${start + bend} ${from.y + offset}, ${end - bend} ${to.y + offset}, ${end} ${to.y + offset}`;
}
