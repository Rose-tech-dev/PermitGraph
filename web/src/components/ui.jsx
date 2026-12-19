import { useEffect, useId, useRef } from "react";
import { X, AlertCircle, Upload, Copy } from "lucide-react";
import gsap from "gsap";
export function useEntrance(ref, deps = []) {
  useEffect(() => {
    if (!ref.current) return;
    const mm = gsap.matchMedia();
    mm.add("(prefers-reduced-motion: no-preference)", () => {
      const ctx = gsap.context(
        () =>
          gsap.fromTo(
            "[data-enter]",
            { opacity: 0, y: 10 },
            {
              opacity: 1,
              y: 0,
              duration: 0.5,
              stagger: 0.04,
              ease: "power2.out",
              clearProps: "all",
            },
          ),
        ref,
      );
      return () => ctx.revert();
    });
    return () => mm.revert();
  }, deps);
}
export function Modal({ open, title, onClose, children, wide = false }) {
  const ref = useRef(null);
  const id = useId();
  useEffect(() => {
    if (open && !ref.current.open) ref.current.showModal();
    if (!open && ref.current.open) ref.current.close();
  }, [open]);
  return (
    <dialog
      ref={ref}
      aria-labelledby={id}
      className={"modal " + (wide ? "modal-wide" : "")}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
    >
      <div className="modal-heading">
        <h2 id={id}>{title}</h2>
        <button
          className="icon-button"
          aria-label="Close dialog"
          onClick={onClose}
        >
          <X size={20} />
        </button>
      </div>
      {children}
    </dialog>
  );
}
export function ErrorBanner({ error, onDismiss }) {
  return error ? (
    <div className="error-banner" role="alert">
      <AlertCircle size={18} />
      <span>{error.message || String(error)}</span>
      {onDismiss && (
        <button
          aria-label="Dismiss error"
          className="icon-button"
          onClick={onDismiss}
        >
          <X size={16} />
        </button>
      )}
    </div>
  ) : null;
}
export function FilePicker({
  label,
  onFile,
  accept = ".json,.csv",
  disabled = false,
  className = "button secondary",
  icon = true,
}) {
  const ref = useRef();
  return (
    <>
      <input
        ref={ref}
        className="file-input"
        type="file"
        accept={accept}
        onChange={(e) => {
          const file = e.target.files?.[0];
          if (file) onFile(file);
          e.target.value = "";
        }}
      />
      <button
        disabled={disabled}
        className={className}
        onClick={() => ref.current.click()}
      >
        {icon && <Upload size={17} />}
        <span>{label}</span>
      </button>
    </>
  );
}
export function JsonView({ value }) {
  return <pre className="json-view">{JSON.stringify(value, null, 2)}</pre>;
}
export function CopyButton({ value, label = "Copy" }) {
  return (
    <button
      className="text-button"
      onClick={() => navigator.clipboard.writeText(value)}
    >
      <Copy size={15} />
      {label}
    </button>
  );
}
export function downloadJson(name, value) {
  const href = URL.createObjectURL(
    new Blob([JSON.stringify(value, null, 2)], { type: "application/json" }),
  );
  const a = document.createElement("a");
  a.href = href;
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(href), 1000);
}
export function Loading({ name }) {
  return (
    <main className="loading-screen" role="status">
      <span className="loader" />
      <h1>{name}</h1>
      <p>Opening your local workspace…</p>
    </main>
  );
}
export function Empty({ title, children }) {
  return (
    <div className="empty-state">
      <h3>{title}</h3>
      <p>{children}</p>
    </div>
  );
}
