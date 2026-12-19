import { useEffect, useMemo, useRef, useState } from "react";
import { Pause, Play, RotateCcw, ZoomIn, ZoomOut } from "lucide-react";
import gsap from "gsap";
import { edgeCurve, layoutGraph, pathSets } from "../lib/graph-view.js";

const lenses = ["All", "Risk paths", "Business flows"];

function nodeWidth(id) {
  return {
    supplier: 112,
    "settlement-worker": 194,
    "vendor-api": 146,
    "export-role": 162,
    "operations-role": 180,
    "customer-records": 184,
    "payment-ledger": 184,
  }[id] || 190;
}

function nodeHeight(id) {
  if (id === "supplier") return 105;
  if (id.includes("role")) return 80;
  if (id === "settlement-worker" || id === "vendor-api") return 64;
  return 70;
}

function nodeOutline(id, width, height) {
  const left = -width / 2;
  const right = width / 2;
  const top = -height / 2;
  const bottom = height / 2;
  if (id === "export-role")
    return `M ${left} ${top + 34} L ${left + 56} ${top} H ${right - 19} Q ${right} ${top} ${right} ${top + 19} V ${bottom - 18} Q ${right} ${bottom} ${right - 18} ${bottom} H ${left} Z`;
  if (id === "customer-records")
    return `M ${left + 22} ${top} H ${right} V ${bottom - 24} Q ${right} ${bottom} ${right - 24} ${bottom} H ${left} V ${top + 22} Q ${left} ${top} ${left + 22} ${top} Z`;
  if (id === "settlement-worker" || id === "vendor-api" || id === "payment-ledger")
    return `M ${left} ${top} H ${right} V ${bottom - 22} Q ${right} ${bottom} ${right - 22} ${bottom} H ${left} Z`;
  if (id === "operations-role")
    return `M ${left} ${top} H ${right - 28} Q ${right} ${top} ${right} ${top + 28} V ${bottom} H ${left} Z`;
  return `M ${left + 20} ${top} H ${right - 20} Q ${right} ${top} ${right} ${top + 20} V ${bottom - 20} Q ${right} ${bottom} ${right - 20} ${bottom} H ${left + 20} Q ${left} ${bottom} ${left} ${bottom - 20} V ${top + 20} Q ${left} ${top} ${left + 20} ${top} Z`;
}

function edgeCaption(edge, sets) {
  if (sets.proposed.has(edge.id)) return "trust (remove)";
  if (edge.requires_mfa) return "MFA-gated";
  if (edge.effect === "deny") return "deny";
  if (sets.required.has(edge.id)) return "required";
  if (edge.id === "operations-export-trust") return "shared";
  return "";
}

export default function AccessGraph({ data, preview, onPreview }) {
  const ref = useRef();
  const [selected, setSelected] = useState(null);
  const [zoom, setZoom] = useState(1);
  const [lens, setLens] = useState("All");
  const [tracing, setTracing] = useState(false);
  const layout = useMemo(() => layoutGraph(data.snapshot), [data.snapshot]);
  const sets = useMemo(
    () => pathSets(data.analysis, data.plan),
    [data.analysis, data.plan],
  );
  const node = layout.nodes.find((item) => item.id === selected);

  useEffect(() => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const ctx = gsap.context(() => {
      for (const path of ref.current.querySelectorAll('path[data-edge="allow"]')) {
        const length = path.getTotalLength();
        gsap.fromTo(
          path,
          { strokeDasharray: length, strokeDashoffset: length },
          {
            strokeDashoffset: 0,
            duration: 0.7,
            ease: "power2.out",
            clearProps: "strokeDasharray,strokeDashoffset",
          },
        );
      }
    }, ref);
    return () => ctx.revert();
  }, [data.version]);

  function chooseAccess(isProposed) {
    if (isProposed !== preview) onPreview();
  }

  return (
    <section
      className="panel graph-panel"
      ref={ref}
      aria-label="Actual access relationships"
    >
      <div className="graph-toolbar">
        <div className="graph-mode" role="group" aria-label="Access view">
          <button
            className={!preview ? "selected" : ""}
            aria-pressed={!preview}
            onClick={() => chooseAccess(false)}
          >
            Current access
          </button>
          <button
            className={preview ? "selected" : ""}
            aria-pressed={preview}
            onClick={() => chooseAccess(true)}
          >
            Proposed change
          </button>
        </div>
        <div className="graph-lenses" role="group" aria-label="Graph filters">
          {lenses.map((name) => (
            <button
              className={lens === name ? "selected" : ""}
              aria-pressed={lens === name}
              key={name}
              onClick={() => setLens(name)}
            >
              {name}
            </button>
          ))}
        </div>
      </div>
      <div className="graph-viewport">
        <div className="graph-columns" aria-hidden="true">
          <span>IDENTITIES</span>
          <span>ROLES</span>
          <span>RESOURCES</span>
        </div>
        <svg
          className={`access-graph ${tracing ? "is-tracing" : ""}`}
          viewBox={`${450 - 450 / zoom} ${220 - 220 / zoom} ${900 / zoom} ${440 / zoom}`}
          role="img"
          aria-label="Identity, role and resource graph. Select a node for its details."
        >
          <defs>
            {["risk", "business", "neutral", "deny", "mfa"].map((type) => (
              <marker
                key={type}
                id={`arrow-${type}`}
                viewBox="0 0 10 10"
                refX="8"
                refY="5"
                markerWidth="5"
                markerHeight="5"
                orient="auto-start-reverse"
              >
                <path d="M 0 0 L 10 5 L 0 10 z" className={`arrow-${type}`} />
              </marker>
            ))}
          </defs>
          {data.snapshot.edges.map((edge, index) => {
            const from = layout.positions.get(edge.from);
            const to = layout.positions.get(edge.to);
            if (!from || !to) return null;
            const risky = sets.proposed.has(edge.id) || sets.risky.has(edge.id);
            const required = sets.required.has(edge.id);
            const type =
              edge.effect === "deny"
                ? "deny"
                : edge.requires_mfa
                  ? "mfa"
                : risky
                  ? "risk"
                  : required
                    ? "business"
                    : "neutral";
            const visibleInLens =
              lens === "All" ||
              (lens === "Risk paths" && risky) ||
              (lens === "Business flows" && required);
            const removed = preview && sets.proposed.has(edge.id);
            const focused =
              selected && (edge.from === selected || edge.to === selected);
            const caption = edgeCaption(edge, sets);
            const captionWidth = Math.max(54, caption.length * 8 + 18);
            const captionX = (from.x + to.x) / 2;
            const captionY = (from.y + to.y) / 2 + (index % 2 ? 17 : -13);
            const beaconX = from.x + (to.x - from.x) * 0.38;
            const beaconY = from.y + (to.y - from.y) * 0.38;
            return (
              <g
                key={edge.id}
                className={visibleInLens ? "edge-group" : "edge-group edge-dimmed"}
              >
                  <path
                  data-edge={edge.effect}
                  className={`edge edge-${type} ${removed ? "edge-removed" : ""} ${focused ? "edge-focused" : ""}`}
                  d={edgeCurve(from, to, index, nodeWidth(edge.from), nodeWidth(edge.to))}
                  markerEnd={`url(#arrow-${type})`}
                >
                  <title>
                    {edge.id}: {edge.effect} {edge.action}
                    {edge.requires_mfa ? " (MFA required)" : ""}
                    {edge.expires_at ? ` (expires ${edge.expires_at})` : ""}
                  </title>
                </path>
                {risky && edge.effect !== "deny" && (
                  <circle
                    className="edge-beacon"
                    cx={beaconX}
                    cy={beaconY}
                    r="7"
                    aria-hidden="true"
                  />
                )}
                {caption && (
                  <g
                    className={`edge-label edge-label-${type}`}
                    transform={`translate(${captionX} ${captionY})`}
                    aria-hidden="true"
                  >
                    <rect x={-captionWidth / 2} y="-13" width={captionWidth} height="26" rx="13" />
                    <text textAnchor="middle" dominantBaseline="middle">
                      {caption}
                    </text>
                  </g>
                )}
              </g>
            );
          })}
          {layout.nodes.map((item) => {
            const width = nodeWidth(item.id);
            const height = nodeHeight(item.id);
            return (
              <g
                key={item.id}
                transform={`translate(${item.x},${item.y})`}
                tabIndex="0"
                role="button"
                aria-label={`Inspect ${item.id}, ${item.kind}`}
                aria-pressed={selected === item.id}
                onClick={() => setSelected(item.id)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    setSelected(item.id);
                  }
                }}
                className={`graph-node graph-node-${item.kind} graph-node-${item.id} ${selected === item.id ? "selected" : ""}`}
              >
                {item.id === "supplier" ? (
                  <circle className="graph-shape" r={height / 2} />
                ) : (
                  <path
                    className="graph-shape"
                    d={nodeOutline(item.id, width, height)}
                  />
                )}
                <text textAnchor="middle" dominantBaseline="middle">
                  {item.id}
                </text>
                <title>
                  {item.label || item.id} — {item.kind}
                </title>
              </g>
            );
          })}
        </svg>
      </div>
      <div className="graph-caption">
        <span>
          {data.snapshot.nodes.length} nodes / {data.snapshot.edges.length} relationships
        </span>
        <div className="graph-actions">
          <button
            className={`trace-button ${tracing ? "selected" : ""}`}
            aria-pressed={tracing}
            onClick={() => setTracing((value) => !value)}
          >
            {tracing ? <Pause size={16} fill="currentColor" /> : <Play size={16} fill="currentColor" />}
            {tracing ? "Stop trace" : "Trace paths"}
          </button>
          <button
            className="icon-button"
            aria-label="Reset graph zoom"
            onClick={() => {
              setZoom(1);
              setSelected(null);
            }}
          >
            <RotateCcw size={17} />
          </button>
          <button
            className="icon-button"
            aria-label="Zoom out"
            onClick={() => setZoom((value) => Math.max(0.7, value - 0.15))}
          >
            <ZoomOut size={17} />
          </button>
          <button
            className="icon-button"
            aria-label="Zoom in"
            onClick={() => setZoom((value) => Math.min(1.5, value + 0.15))}
          >
            <ZoomIn size={17} />
          </button>
        </div>
      </div>
      {node && (
        <div className="node-inspector">
          <strong>{node.id}</strong>
          <span>{node.kind}</span>
          <span>
            {data.snapshot.edges.filter((edge) => edge.from === node.id).length} outbound relationships
          </span>
          <button className="text-button" onClick={() => setSelected(null)}>
            Clear selection
          </button>
        </div>
      )}
    </section>
  );
}
