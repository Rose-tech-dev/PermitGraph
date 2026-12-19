import { TriangleAlert } from "lucide-react";

export default function PlanPanel({
  data,
  busy,
  onCalculate,
  onPreview,
  preview,
}) {
  const plan = data.plan;
  const removalCount = plan
    ? String(plan.removed_edge_ids.length).padStart(2, "0")
    : "—";
  const changeCost = plan ? String(plan.cost).padStart(2, "0") : "—";

  return (
    <aside className="panel plan-panel" data-enter>
      <h2>The safe change</h2>
      {data.plan_error ? (
        <div className="plan-error">
          <TriangleAlert size={23} />
          <p>{data.plan_error}</p>
        </div>
      ) : plan?.status === "infeasible" ? (
        <div className="plan-error">
          <TriangleAlert size={23} />
          <h3>No safe change found</h3>
          <p>
            The declared business access and risk constraints cannot both be
            satisfied with the removable edges.
          </p>
        </div>
      ) : (
        <>
          <div className="plan-count">
            <strong>{removalCount}</strong>
            <span>trust edges<br />to remove</span>
          </div>
          <div className="plan-cost">
            <span>Change cost</span>
            <strong>{changeCost}</strong>
          </div>
          <ul className="cut-list">
            {plan?.removed_edge_ids.map((id) => (
              <li key={id}>{id}</li>
            ))}
          </ul>
          {plan?.optimal_in_model && (
            <p className="optimal-note">Minimum cost within this model</p>
          )}
        </>
      )}
      <div className="plan-buttons">
        <button
          className="button full calculate-button"
          onClick={onCalculate}
          disabled={busy}
        >
          {busy ? "Calculating…" : "Calculate change plan"}
        </button>
        {plan?.status === "optimal" && plan.removed_edge_ids.length > 0 && (
          <button className="button preview-button" onClick={onPreview}>
            {preview ? "Return to current access" : "Preview removal"}
          </button>
        )}
      </div>
    </aside>
  );
}
