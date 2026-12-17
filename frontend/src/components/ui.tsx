// Small shared UI pieces: fields, badges, progress bar, stage stepper, modal, estimate input.
import { createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { useI18n, type DictKey } from "../i18n";
import { ApiError } from "../lib/api";
import { fmtMinutes } from "../lib/format";
import { STAGES, type Stage, type Task, type TaskStatus } from "../lib/types";

export function Logo({ size = 1 }: { size?: number }) {
  return (
    <span className="logo" style={{ fontSize: `${size}em` }} aria-label="BNB innovate">
      <span className="bnb">&lt;BNB&gt;</span>
      <span className="innovate">innovate</span>
    </span>
  );
}

export function Modal({
  title,
  onClose,
  children,
  wide,
}: {
  title: ReactNode;
  onClose: () => void;
  children: ReactNode;
  wide?: boolean;
}) {
  const { t } = useI18n();
  const down = useRef(false);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      window.removeEventListener("keydown", onKey);
      document.body.style.overflow = prev;
    };
  }, [onClose]);
  return (
    <div
      className="backdrop"
      // Close only when both press and release happen on the backdrop, so
      // selecting text inside the modal never closes it.
      onMouseDown={(e) => (down.current = e.target === e.currentTarget)}
      onMouseUp={(e) => down.current && e.target === e.currentTarget && onClose()}
    >
      <div className={`modal${wide ? " wide" : ""}`} role="dialog" aria-modal="true">
        <div className="modal-head">
          <h2 style={{ flex: 1 }}>{title}</h2>
          <button className="btn ghost icon" onClick={onClose} aria-label={t("close")}>
            ✕
          </button>
        </div>
        <div className="modal-body">{children}</div>
      </div>
    </div>
  );
}

export function Field({ label, children, full, hint }: { label: string; children: ReactNode; full?: boolean; hint?: string }) {
  return (
    <label className={`field${full ? " full" : ""}`}>
      {label}
      {children}
      {hint && <span className="small muted" style={{ fontWeight: 400 }}>{hint}</span>}
    </label>
  );
}

export function ProgressBar({ value, big }: { value: number; big?: boolean }) {
  return (
    <div className={`progress${big ? " big" : ""}`} role="progressbar" aria-valuenow={value} aria-valuemin={0} aria-valuemax={100}>
      <div style={{ width: `${Math.min(100, Math.max(0, value))}%` }} />
    </div>
  );
}

const statusColor: Record<TaskStatus, string> = {
  proposed: "amber",
  todo: "",
  in_progress: "blue",
  done: "green",
  rejected: "",
};

export function StatusBadge({ status }: { status: TaskStatus }) {
  const { t } = useI18n();
  return <span className={`badge ${statusColor[status]}`}>{t(`status_${status}` as DictKey)}</span>;
}

export function StageBadge({ stage }: { stage: Stage }) {
  const { t } = useI18n();
  return <span className="badge">{t(`stage_${stage}` as DictKey)}</span>;
}

export function StageStepper({ stage, onChange }: { stage: Stage; onChange?: (s: Stage) => void }) {
  const { t } = useI18n();
  const idx = STAGES.indexOf(stage);
  return (
    <div className={`stepper${onChange ? "" : " readonly"}`}>
      {STAGES.map((s, i) => (
        <button
          key={s}
          type="button"
          className={`step${i < idx ? " past" : ""}${i === idx ? " current" : ""}`}
          onClick={() => onChange?.(s)}
          disabled={!onChange}
        >
          <span className="n">{i < idx ? "✓" : i + 1}</span>
          {t(`stage_${s}` as DictKey)}
        </button>
      ))}
    </div>
  );
}

export function useMinutes() {
  const { t } = useI18n();
  return (m: number) => fmtMinutes(m, t("hoursShort"), t("minutesShort"));
}

/** Hours + minutes input that edits a number of minutes. */
export function EstimateInput({ value, onChange }: { value: number; onChange: (m: number) => void }) {
  const { t } = useI18n();
  const h = Math.floor(value / 60);
  const m = value % 60;
  const presets = [30, 60, 120, 240, 480];
  const fmt = useMinutes();
  return (
    <div className="stack" style={{ gap: 6 }}>
      <div className="row">
        <input
          className="input"
          type="number"
          min={0}
          max={100}
          value={h}
          onChange={(e) => onChange(Math.max(0, Number(e.target.value) || 0) * 60 + m)}
          style={{ width: 80 }}
          aria-label={t("hoursLabel")}
        />
        <span className="muted">{t("hoursLabel")}</span>
        <select className="input" value={m} onChange={(e) => onChange(h * 60 + Number(e.target.value))} style={{ width: 90 }}>
          {[0, 15, 30, 45].map((x) => (
            <option key={x} value={x}>
              {x}
            </option>
          ))}
        </select>
        <span className="muted">{t("minutesLabel")}</span>
      </div>
      <div className="row wrap" style={{ gap: 4 }}>
        {presets.map((p) => (
          <button key={p} type="button" className={`btn sm${value === p ? " primary" : ""}`} onClick={() => onChange(p)}>
            {fmt(p)}
          </button>
        ))}
      </div>
    </div>
  );
}

export function ErrorText({ error }: { error: unknown }) {
  const { t } = useI18n();
  if (!error) return null;
  let msg = t("errorGeneric");
  if (error instanceof ApiError) {
    if (error.code === "bad_credentials") msg = t("badCredentials");
    else if (error.code === "too_many_attempts") msg = t("tooManyAttempts");
    else if (error.code === "file_too_large") msg = t("fileTooLarge");
    else if (error.status < 500) msg = error.message;
  }
  return <div className="error-text">{msg}</div>;
}

export function Loading() {
  const { t } = useI18n();
  return <div className="empty">{t("loading")}</div>;
}

export function Empty({ children }: { children: ReactNode }) {
  return <div className="empty">{children}</div>;
}

/** The round tick that moves a task todo → done. */
export function TaskTick({ task, onToggle }: { task: Pick<Task, "status">; onToggle: () => void }) {
  const { t } = useI18n();
  const done = task.status === "done";
  return (
    <button
      type="button"
      className={`tick${done ? " on" : ""}${task.status === "in_progress" ? " progress-on" : ""}`}
      onClick={(e) => {
        e.stopPropagation();
        onToggle();
      }}
      title={t("markDone")}
      aria-label={t("markDone")}
    >
      ✓
    </button>
  );
}

// ---- toast ----
const ToastCtx = createContext<(msg: string) => void>(() => {});

export function ToastProvider({ children }: { children: ReactNode }) {
  const [msg, setMsg] = useState<string | null>(null);
  const timer = useRef<number>(undefined);
  const show = useCallback((m: string) => {
    setMsg(m);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setMsg(null), 2200);
  }, []);
  return (
    <ToastCtx.Provider value={show}>
      {children}
      {msg && <div className="toast">{msg}</div>}
    </ToastCtx.Provider>
  );
}

export const useToast = () => useContext(ToastCtx);

export function CopyButton({ text }: { text: string }) {
  const { t } = useI18n();
  const toast = useToast();
  return (
    <button
      type="button"
      className="btn sm"
      onClick={async () => {
        await navigator.clipboard.writeText(text);
        toast(t("copied"));
      }}
    >
      {t("copy")}
    </button>
  );
}

/** "Site + Aplicație" from a project's kinds. */
export function useKinds() {
  const { t } = useI18n();
  return (kinds: string[]) => kinds.map((k) => t(`kind_${k}` as DictKey)).join(" + ");
}
