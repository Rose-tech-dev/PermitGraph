import { useEffect, useRef, useState } from "react";
import {
  ArrowUpRight,
  ChevronDown,
  Upload,
  Clock,
  Network,
  Check,
} from "lucide-react";
import { api, post } from "./lib/api.js";
import {
  Modal,
  FilePicker,
  ErrorBanner,
  Loading,
  JsonView,
  useEntrance,
} from "./components/ui.jsx";
import AccessGraph from "./features/AccessGraph.jsx";
import BusinessChecks, {
  ConstraintEditor,
} from "./features/BusinessChecks.jsx";
import PlanPanel from "./features/PlanPanel.jsx";

export default function App() {
  const root = useRef();
  const [data, setData] = useState(null),
    [busy, setBusy] = useState(false),
    [error, setError] = useState(null),
    [tab, setTab] = useState("Access graph");
  const [importOpen, setImportOpen] = useState(false),
    [constraints, setConstraints] = useState(false),
    [contextOpen, setContextOpen] = useState(false),
    [contextTime, setContextTime] = useState(""),
    [mfa, setMfa] = useState(false),
    [raw, setRaw] = useState(null),
    [preview, setPreview] = useState(null),
    [notice, setNotice] = useState("");
  useEffect(() => {
    let live = true;
    api("/api/workspace")
      .then((v) => {
        if (live) setData(v);
      })
      .catch((e) => {
        if (live) setError(e);
      });
    return () => {
      live = false;
    };
  }, []);
  useEntrance(root, [!!data]);
  useEffect(() => {
    if (notice) {
      const id = setTimeout(() => setNotice(""), 3500);
      return () => clearTimeout(id);
    }
  }, [notice]);
  async function run(fn, message) {
    setBusy(true);
    setError(null);
    try {
      const result = await fn();
      if (result) setData(result);
      setPreview(null);
      if (message) setNotice(message);
      return true;
    } catch (e) {
      setError(e);
      return false;
    } finally {
      setBusy(false);
    }
  }
  if (!data)
    return (
      <>
        <ErrorBanner error={error} />
        <Loading name="PermitGraph" />
      </>
    );
  async function importFile(file) {
    try {
      const content = await file.text();
      let value;
      if (file.name.toLowerCase().endsWith(".csv")) {
        value = await post("/api/csv", {
          content,
          source: file.name,
          at: data.at,
          forbidden: [],
          required: [],
          expectedVersion: data.version,
        });
      } else {
        const parsed = JSON.parse(content);
        value = await post("/api/snapshot", {
          snapshot: parsed.snapshot || parsed,
          at: parsed.at || data.at,
          mfa: parsed.mfa ?? data.mfa,
          source: file.name,
          expectedVersion: data.version,
        });
      }
      setData(value);
      setPreview(null);
      setImportOpen(false);
      setNotice("Access data imported into this workspace.");
      if (
        !value.snapshot.required?.length &&
        !value.snapshot.forbidden?.length
      ) {
        setTab("Business checks");
        setConstraints(true);
      }
    } catch (e) {
      setError(e);
    }
  }
  async function previewPlan() {
    if (preview) {
      setPreview(null);
      return;
    }
    setError(null);
    try {
      setPreview(
        await post("/api/simulate", {
          removed: data.plan.removed_edge_ids,
          at: data.at,
          mfa: data.mfa,
        }),
      );
    } catch (e) {
      setError(e);
    }
  }
  function editContext() {
    setContextTime(data.at.slice(0, 19));
    setMfa(data.mfa);
    setContextOpen(true);
  }
  return (
    <div className="permit-app" ref={root}>
      <main className="permit-main">
        <header className="app-header">
          <a className="brand" href="/" aria-label="PermitGraph home">
            <svg className="brand-symbol" viewBox="0 0 42 30" aria-hidden="true">
              <path d="M16.2 9.1 13 6a7.2 7.2 0 0 0-10.2 10.2l3.1 3.1A7.2 7.2 0 0 0 16.1 19l9.7-9.7A7.2 7.2 0 1 1 36 19.5l-3.1 3.1a7.2 7.2 0 0 1-10.2 0L13 12.9" />
            </svg>
            <strong>PermitGraph</strong>
          </a>
          <nav className="top-nav" aria-label="Workspace sections">
            {["Access graph", "Business checks", "Change history"].map((name) => (
              <button
                aria-current={tab === name ? "page" : undefined}
                className={tab === name ? "active" : ""}
                key={name}
                onClick={() => setTab(name)}
              >
                {name}
              </button>
            ))}
          </nav>
          <div className="actions-inline header-actions">
            <button
              aria-label="Import snapshot"
              className="button nav-import"
              onClick={() => setImportOpen(true)}
            >
              <Upload size={16} />
              <span>Import snapshot</span>
            </button>
            <a
              aria-label="Export review"
              className="icon-button nav-export"
              href="/api/export"
              download
            >
              <ArrowUpRight size={22} />
            </a>
          </div>
        </header>
        <div className="workspace-content">
          <section className="intro" data-enter aria-label="PermitGraph access review">
            <h1>
              <span>Cut the risk.</span>
              <span>Keep the flow.</span>
            </h1>
            <div className="intro-context">
              <button className="model-button" onClick={editContext}>
                {data.snapshot.name === "Synthetic Luxembourg settlement platform"
                  ? "Settlement access"
                  : data.snapshot.name}
                <ChevronDown size={20} />
              </button>
              <p>
                Find the smallest safe access change.<br />
                Keep critical business paths intact.
              </p>
            </div>
          </section>
          <ErrorBanner error={error} onDismiss={() => setError(null)} />
          {tab === "Access graph" && (
            <>
              <div className="graph-layout" data-enter>
                <AccessGraph data={data} preview={!!preview} onPreview={previewPlan} />
                <PlanPanel
                  data={data}
                  busy={busy}
                  preview={!!preview}
                  onCalculate={() =>
                    run(
                      () =>
                        post("/api/plan", {
                          at: data.at,
                          mfa: data.mfa,
                          expectedVersion: data.version,
                        }),
                      "Change plan recalculated.",
                    )
                  }
                  onPreview={previewPlan}
                />
              </div>
              <BusinessChecks
                data={data}
                analysis={preview || data.analysis}
                onEdit={() => setConstraints(true)}
              />
            </>
          )}
          {tab === "Business checks" && (
            <>
              <BusinessChecks
                data={data}
                analysis={data.analysis}
                onEdit={() => setConstraints(true)}
              />
              <section className="panel risky-panel" data-enter>
                <div className="panel-heading">
                  <h2>Access selected for removal</h2>
                  <button
                    className="button small secondary"
                    onClick={() => setConstraints(true)}
                  >
                    Edit constraints
                  </button>
                </div>
                <div className="table-scroll">
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>Identity</th>
                        <th>Resource</th>
                        <th>Action</th>
                        <th>Current reachability</th>
                      </tr>
                    </thead>
                    <tbody>
                      {data.analysis.forbidden.map((w, i) => (
                        <tr key={i}>
                          <td>{w.request.principal}</td>
                          <td>{w.request.resource}</td>
                          <td className="mono">{w.request.action}</td>
                          <td>
                            <span
                              className={
                                "status " + (w.reachable ? "bad" : "good")
                              }
                            >
                              {w.reachable
                                ? "Reachable"
                                : "Blocked in this context"}
                            </span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                {!data.analysis.forbidden.length && (
                  <p className="table-empty">
                    Select identities and resources to review their access.
                  </p>
                )}
              </section>
            </>
          )}
          {tab === "Change history" && (
            <section className="panel history-panel" data-enter>
              <div className="panel-heading">
                <h2>Review activity</h2>
                <span className="muted">Last 50 workspace changes</span>
              </div>
              {data.history.length ? (
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Version</th>
                      <th>Operation</th>
                      <th>Source</th>
                      <th>Recorded at (UTC)</th>
                    </tr>
                  </thead>
                  <tbody>
                    {[...data.history].reverse().map((item) => (
                      <tr key={item.version}>
                        <td className="mono">v{item.version}</td>
                        <td>
                          {item.operation === "plan"
                            ? "Calculated change plan"
                            : "Imported access data"}
                        </td>
                        <td>{item.source}</td>
                        <td>
                          {new Date(item.at)
                            .toISOString()
                            .replace("T", " ")
                            .slice(0, 19)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              ) : (
                <div className="empty-state">
                  <Clock size={23} />
                  <h3>No edits recorded yet</h3>
                  <p>Imports and plan calculations are saved here.</p>
                </div>
              )}
            </section>
          )}
          <footer className="workspace-footer">
            <span>
              <Network size={14} />
              Capability graph review
            </span>
            <button className="text-button" onClick={() => setRaw(data)}>
              Inspect source and result
            </button>
            <span className="version">v{data.version}</span>
          </footer>
        </div>
      </main>
      <Modal
        open={importOpen}
        title="Import access data"
        onClose={() => setImportOpen(false)}
      >
        <p>
          Load a PermitGraph snapshot or a CSV entitlement inventory. Existing
          versions remain visible in review activity.
        </p>
        <div className="import-choice">
          <FilePicker
            label="Choose snapshot or CSV"
            onFile={importFile}
            accept=".json,.csv"
            className="button full"
          />
          <p>CSV header</p>
          <code>
            id,from,to,action,effect,removable,cost,requires_mfa,expires_at
          </code>
          <p>
            For a new CSV, add risky access and required business flows after
            import.
          </p>
        </div>
        <ErrorBanner error={error} onDismiss={() => setError(null)} />
      </Modal>
      <ConstraintEditor
        open={constraints}
        data={data}
        busy={busy}
        onClose={() => setConstraints(false)}
        onSave={async (draft) => {
          if (
            await run(
              () =>
                post("/api/snapshot", {
                  snapshot: { ...data.snapshot, ...draft },
                  source: data.source,
                  at: data.at,
                  mfa: data.mfa,
                  expectedVersion: data.version,
                }),
              "Access constraints saved.",
            )
          )
            setConstraints(false);
        }}
      />
      <Modal
        open={contextOpen}
        title="Review context"
        onClose={() => setContextOpen(false)}
      >
        <div className="form-grid">
          <label className="field">
            Evaluation time (UTC)
            <input
              type="datetime-local"
              step="1"
              value={contextTime}
              onChange={(e) => setContextTime(e.target.value)}
            />
          </label>
          <label className="check-field">
            <input
              type="checkbox"
              checked={mfa}
              onChange={(e) => setMfa(e.target.checked)}
            />
            MFA context is present
          </label>
          <p>
            Expiration and MFA conditions are evaluated using this context. The
            graph is a capability model, not a complete provider policy
            simulator.
          </p>
        </div>
        <div className="form-actions">
          <button
            className="button"
            disabled={busy || !contextTime}
            onClick={async () => {
              if (
                await run(
                  () =>
                    post("/api/plan", {
                      at: new Date(contextTime + "Z").toISOString(),
                      mfa,
                      expectedVersion: data.version,
                    }),
                  "Review context updated.",
                )
              )
                setContextOpen(false);
            }}
          >
            Apply context
          </button>
        </div>
      </Modal>
      <Modal
        open={raw !== null}
        title="Source and computed result"
        onClose={() => setRaw(null)}
        wide
      >
        <JsonView value={raw} />
      </Modal>
      {notice && (
        <div className="toast" role="status">
          <Check size={14} /> {notice}
        </div>
      )}
    </div>
  );
}
