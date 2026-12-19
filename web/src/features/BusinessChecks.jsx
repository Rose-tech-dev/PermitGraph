import {
  ArrowRight,
  Check,
  Settings2,
  TriangleAlert,
  Plus,
  Trash2,
} from "lucide-react";
import { useEffect, useState } from "react";
import { Modal } from "../components/ui.jsx";

export default function BusinessChecks({ data, analysis, onEdit }) {
  const sourceLabel = /settlement/i.test(data.source || "")
    ? "Sample snapshot"
    : data.source || "Imported snapshot";
  const reviewTime = new Date(data.at).toLocaleString("en-GB", {
    timeZone: "UTC",
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  return (
    <section className="business-panel" data-enter>
      <div className="panel-heading">
        <h2>Business stays moving.</h2>
        <button className="button edit-constraints" onClick={onEdit}>
          <Settings2 size={20} />
          Edit constraints
        </button>
      </div>
      <div className="table-scroll">
        <table className="continuity-table">
          <thead className="sr-only">
            <tr>
              <th scope="col">Number</th>
              <th scope="col">Identity</th>
              <th scope="col">Flow</th>
              <th scope="col">Resource</th>
              <th scope="col">Action</th>
              <th scope="col">Result</th>
            </tr>
          </thead>
          <tbody>
            {analysis.required.map((row, index) => (
              <tr key={`${row.request.principal}-${row.request.resource}-${row.request.action}`}>
                <td className="row-number">{String(index + 1).padStart(2, "0")}</td>
                <td className="row-identity">{row.request.principal}</td>
                <td className="row-arrow" aria-hidden="true"><ArrowRight size={34} strokeWidth={1.7} /></td>
                <td className="row-resource">{row.request.resource}</td>
                <td className="row-action mono">{row.request.action}</td>
                <td>
                  <span
                    className={
                      "preserved-result " + (row.reachable ? "positive" : "negative")
                    }
                  >
                    {row.reachable ? (
                      <Check size={15} />
                    ) : (
                      <TriangleAlert size={15} />
                    )}{" "}
                    {row.reachable ? "Preserved" : "Not reachable"}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {!analysis.required.length && (
        <p className="continuity-empty">
          Add required business access to protect it during planning.
        </p>
      )}
      <footer className="continuity-foot">
        {sourceLabel} · {reviewTime} UTC
      </footer>
    </section>
  );
}
export function ConstraintEditor({ open, data, onClose, onSave, busy }) {
  const [draft, setDraft] = useState({ forbidden: [], required: [] });
  const [section, setSection] = useState("forbidden");
  const [principal, setPrincipal] = useState("");
  const [resource, setResource] = useState("");
  const [action, setAction] = useState("read");
  const principals = data.snapshot.nodes.filter((n) => n.kind !== "resource");
  const resources = data.snapshot.nodes.filter((n) => n.kind === "resource");
  useEffect(() => {
    if (open) {
      setDraft({
        forbidden: [...(data.snapshot.forbidden || [])],
        required: [...(data.snapshot.required || [])],
      });
      setPrincipal(principals[0]?.id || "");
      setResource(resources[0]?.id || "");
    }
  }, [open]);
  function add() {
    const row = { principal, resource, action };
    if (
      principal &&
      resource &&
      !draft[section].some((r) => JSON.stringify(r) === JSON.stringify(row))
    )
      setDraft((s) => ({ ...s, [section]: [...s[section], row] }));
  }
  return (
    <Modal open={open} title="Access review constraints" onClose={onClose} wide>
      <p>
        Choose the access that must be removed and the business access that must
        remain available.
      </p>
      <div className="constraint-tabs">
        <button
          className={section === "forbidden" ? "active" : ""}
          onClick={() => setSection("forbidden")}
        >
          Remove risky access ({draft.forbidden.length})
        </button>
        <button
          className={section === "required" ? "active" : ""}
          onClick={() => setSection("required")}
        >
          Preserve business access ({draft.required.length})
        </button>
      </div>
      <div className="form-row">
        <label className="field">
          Identity or role
          <select
            value={principal}
            onChange={(e) => setPrincipal(e.target.value)}
          >
            {principals.map((n) => (
              <option key={n.id}>{n.id}</option>
            ))}
          </select>
        </label>
        <label className="field">
          Resource
          <select
            value={resource}
            onChange={(e) => setResource(e.target.value)}
          >
            {resources.map((n) => (
              <option key={n.id}>{n.id}</option>
            ))}
          </select>
        </label>
      </div>
      <div className="actions-inline" style={{ marginTop: 14 }}>
        <label className="field">
          Action
          <select value={action} onChange={(e) => setAction(e.target.value)}>
            {["read", "write", "delete", "admin"].map((a) => (
              <option key={a}>{a}</option>
            ))}
          </select>
        </label>
        <button className="button secondary" onClick={add}>
          <Plus size={16} />
          Add constraint
        </button>
      </div>
      <div className="constraint-list">
        {draft[section].map((r, i) => (
          <div key={i}>
            <span>
              <strong>{r.principal}</strong> → {r.resource}{" "}
              <code>{r.action}</code>
            </span>
            <button
              className="icon-button"
              aria-label={`Remove ${r.principal} ${r.resource} constraint`}
              onClick={() =>
                setDraft((s) => ({
                  ...s,
                  [section]: s[section].filter((_, index) => index !== i),
                }))
              }
            >
              <Trash2 size={15} />
            </button>
          </div>
        ))}
      </div>
      <div className="form-actions">
        <button className="button secondary" onClick={onClose}>
          Cancel
        </button>
        <button
          className="button"
          disabled={busy}
          onClick={() => onSave(draft)}
        >
          {busy ? "Saving…" : "Save constraints"}
        </button>
      </div>
    </Modal>
  );
}
