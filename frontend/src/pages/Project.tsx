import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Fragment, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { FileList, UploadButton } from "../components/Files";
import { ProjectPartners } from "../components/Partners";
import { ProjectForm } from "../components/ProjectForm";
import { TaskModal } from "../components/TaskModal";
import { TaskRow } from "../components/TaskRow";
import { CopyButton, Empty, ErrorText, Field, Loading, ProgressBar, StageStepper, useKinds, useMinutes } from "../components/ui";
import { useI18n, type DictKey } from "../i18n";
import { api } from "../lib/api";
import { useAuth } from "../lib/auth";
import { fromISO } from "../lib/dates";
import { fmtDate, fmtDateTime, fmtMoney, parseMoney } from "../lib/format";
import { keys, useInvalidateWork, useProject, useSettings } from "../lib/queries";
import { STAGES, type ProjectDetail, type Stage } from "../lib/types";

type Tab = "tasks" | "files" | "payments" | "partners" | "messages" | "links";

export function ProjectPage() {
  const id = Number(useParams().id);
  const { t, locale } = useI18n();
  const detail = useProject(id);
  const navigate = useNavigate();
  const invalidate = useInvalidateWork();
  const [tab, setTab] = useState<Tab>("tasks");
  const [editing, setEditing] = useState(false);
  const fmt = useMinutes();
  const kinds = useKinds();

  const setStage = useMutation({
    mutationFn: (stage: Stage) => api.patch(`/api/projects/${id}`, { stage }),
    onSuccess: invalidate,
  });
  const del = useMutation({
    mutationFn: () => api.del(`/api/projects/${id}`),
    onSuccess: async () => {
      await invalidate();
      navigate("/projects");
    },
  });

  if (detail.isError) return <Empty>404</Empty>;
  if (!detail.data) return <Loading />;
  const { project: p } = detail.data;
  const openQuestions = detail.data.messages.filter((m) => m.is_question && !m.resolved).length;

  return (
    <>
      <div className="page-head">
        <div>
          <h1>{p.name}</h1>
          <div className="sub">
            {p.own_product && <span className="badge dark" style={{ marginRight: 6 }}>{t("ownProduct")}</span>}
            {p.client_name ? `${p.client_name} · ` : p.own_product ? "" : `${t("noClient")} · `}
            {kinds(p.kinds)}
            {p.country && ` · ${p.country}`} · {t(`pstatus_${p.status}`)}
          </div>
        </div>
        <span className="spacer" />
        <button className="btn" onClick={() => setEditing(true)}>
          {t("edit")}
        </button>
        <button className="btn danger" onClick={() => confirm(t("confirmDelete")) && del.mutate()}>
          {t("deleteProject")}
        </button>
      </div>

      <div className="card" style={{ marginBottom: 16 }}>
        <StageStepper stage={p.stage} onChange={(s) => s !== p.stage && setStage.mutate(s)} />
        <div className="small muted" style={{ marginTop: 8 }}>
          {t("stageHint")}
        </div>
      </div>

      <div className="grid grid-4" style={{ marginBottom: 16 }}>
        <div className="stat">
          <div className="v">{p.progress}%</div>
          <ProgressBar value={p.progress} />
          <div className="l" style={{ marginTop: 6 }}>
            {p.tasks_done}/{p.tasks_total} · {fmt(p.minutes_done)} / {fmt(p.minutes_total)}
          </div>
        </div>
        <div className={`stat${p.late_tasks ? " alert" : ""}`}>
          <div className="v" style={{ fontSize: 20 }}>
            {p.deadline ? fmtDate(p.deadline, locale) : t("noDeadline")}
          </div>
          <div className="l">
            {t("deadline")}
            {p.late_tasks > 0 && ` · ${p.late_tasks} ${t("late")}`}
          </div>
        </div>
        <div className="stat">
          <div className="v" style={{ fontSize: 20 }}>
            {fmtMoney(p.paid_cents, p.currency, locale)}
          </div>
          <div className="l">
            {t("paid")} / {fmtMoney(p.billed_cents, p.currency, locale)}
            {p.monthly_cents > 0 && ` · ${fmtMoney(p.monthly_cents, p.currency, locale)}${t("perMonth")}`}
          </div>
        </div>
        <div className={`stat${p.overdue ? " alert" : ""}`}>
          <div className="v" style={{ fontSize: 20 }}>
            {fmtMoney(p.remaining_cents, p.currency, locale)}
          </div>
          <div className="l">
            {t("remaining")}
            {p.next_due && ` · ${t("nextPayment")}: ${fmtDate(p.next_due, locale)}`}
          </div>
        </div>
      </div>

      {p.description && (
        <div className="card" style={{ marginBottom: 16, whiteSpace: "pre-wrap" }}>
          {p.description}
        </div>
      )}

      <div className="tabs">
        {(
          [
            ["tasks", "tabTasks", p.proposals],
            ["files", "tabFiles", 0],
            ["payments", "tabPayments", 0],
            ["partners", "tabPartners", 0],
            ["messages", "tabMessages", openQuestions],
            ["links", "tabLinks", 0],
          ] as [Tab, DictKey, number][]
        ).map(([k, label, n]) => (
          <button key={k} className={tab === k ? "on" : ""} onClick={() => setTab(k)}>
            {t(label)}
            {n > 0 && <span className="badge amber">{n}</span>}
          </button>
        ))}
      </div>

      {tab === "tasks" && <TasksTab detail={detail.data} />}
      {tab === "files" && <FilesTab detail={detail.data} />}
      {tab === "payments" && (
        <>
          <PaymentsTab detail={detail.data} />
          <ChargesCard detail={detail.data} />
        </>
      )}
      {tab === "partners" && <ProjectPartners detail={detail.data} />}
      {tab === "messages" && <MessagesTab detail={detail.data} />}
      {tab === "links" && <LinksTab detail={detail.data} />}

      {editing && <ProjectForm project={p} onClose={() => setEditing(false)} />}
    </>
  );
}

function TasksTab({ detail }: { detail: ProjectDetail }) {
  const { t } = useI18n();
  const [open, setOpen] = useState<number | null>(null);
  const [createStage, setCreateStage] = useState<Stage | null>(null);
  const proposals = detail.tasks.filter((x) => x.status === "proposed");
  const active = detail.tasks.filter((x) => x.status !== "proposed" && x.status !== "rejected");
  return (
    <>
      {proposals.length > 0 && (
        <div className="card" style={{ borderColor: "var(--amber)" }}>
          <div className="card-head">
            <h2>{t("proposals")}</h2>
          </div>
          {proposals.map((task) => (
            <TaskRow key={task.id} task={task} onOpen={setOpen} />
          ))}
        </div>
      )}
      {STAGES.map((stage) => {
        const list = active.filter((x) => x.stage === stage);
        return (
          <div className="card" key={stage}>
            <div className="card-head">
              <h2>{t(`stage_${stage}` as DictKey)}</h2>
              <span className="muted small">
                {list.filter((x) => x.status === "done").length}/{list.length}
              </span>
              <span className="spacer" />
              <button className="btn sm" onClick={() => setCreateStage(stage)}>
                + {t("newTask")}
              </button>
            </div>
            {list.length === 0 ? (
              <div className="muted small" style={{ padding: "4px 10px" }}>
                {t("noTasks")}
              </div>
            ) : (
              list.map((task) => <TaskRow key={task.id} task={task} onOpen={setOpen} showDate />)
            )}
          </div>
        );
      })}
      {open !== null && <TaskModal taskId={open} onClose={() => setOpen(null)} />}
      {createStage && (
        <TaskModal taskId={null} defaults={{ project_id: detail.project.id, stage: createStage }} onClose={() => setCreateStage(null)} />
      )}
    </>
  );
}

function useRefreshProject(id: number) {
  const qc = useQueryClient();
  return () => qc.invalidateQueries({ queryKey: keys.project(id) });
}

function FilesTab({ detail }: { detail: ProjectDetail }) {
  const { t } = useI18n();
  const id = detail.project.id;
  const refresh = useRefreshProject(id);
  const docs = detail.files.filter((f) => f.kind !== "attachment");
  const attachments = detail.files.filter((f) => f.kind === "attachment");
  return (
    <div className="grid grid-2">
      <div className="card">
        <div className="card-head">
          <h2>{t("tabFiles")}</h2>
          <span className="spacer" />
          <UploadButton projectId={id} kind="contract" label={t("uploadContract")} onDone={refresh} primary />
          <UploadButton projectId={id} kind="tz" label={t("uploadTz")} onDone={refresh} primary />
        </div>
        <FileList files={docs} onChange={refresh} showKind />
      </div>
      <div className="card">
        <div className="card-head">
          <h2>{t("attachments")}</h2>
          <span className="spacer" />
          <UploadButton projectId={id} kind="attachment" label={t("uploadFile")} onDone={refresh} />
        </div>
        <FileList files={attachments} onChange={refresh} />
      </div>
    </div>
  );
}

function PaymentsTab({ detail }: { detail: ProjectDetail }) {
  const { t, locale } = useI18n();
  const p = detail.project;
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const [amount, setAmount] = useState("");
  const [kind, setKind] = useState<"advance" | "payment">(detail.payments.length ? "payment" : "advance");
  const [date, setDate] = useState("");
  const [note, setNote] = useState("");
  const cents = parseMoney(amount);
  const add = useMutation({
    mutationFn: () => api.post(`/api/projects/${p.id}/payments`, { kind, amount_cents: cents, paid_on: date || settings.data?.today, note }),
    onSuccess: async () => {
      setAmount("");
      setNote("");
      setKind("payment");
      await invalidate();
    },
  });
  const del = useMutation({ mutationFn: (pid: number) => api.del(`/api/payments/${pid}`), onSuccess: invalidate });
  return (
    <div className="grid grid-2">
      <div className="card">
        <div className="card-head">
          <h2>{t("tabPayments")}</h2>
        </div>
        {detail.payments.length === 0 ? (
          <Empty>{t("noPayments")}</Empty>
        ) : (
          <table className="table">
            <tbody>
              {detail.payments.map((x) => (
                <tr key={x.id}>
                  <td className="nowrap">{fmtDate(x.paid_on, locale)}</td>
                  <td>
                    <span className={`badge${x.kind === "advance" ? " dark" : ""}`}>{t(`pay_${x.kind}`)}</span>
                  </td>
                  <td className="muted">{x.note}</td>
                  <td className="num strong nowrap">{fmtMoney(x.amount_cents, p.currency, locale)}</td>
                  <td style={{ width: 40 }}>
                    <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && del.mutate(x.id)}>
                      ✕
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <div className="row" style={{ marginTop: 14, paddingTop: 12, borderTop: "1px solid var(--line)" }}>
          <span className="muted">{t("paid")}</span>
          <span className="strong">{fmtMoney(p.paid_cents, p.currency, locale)}</span>
          <span className="spacer" />
          <span className="muted">{t("remaining")}</span>
          <span className={`strong${p.remaining_cents > 0 ? "" : " badge green"}`}>{fmtMoney(p.remaining_cents, p.currency, locale)}</span>
        </div>
      </div>
      <form
        className="card"
        onSubmit={(e) => {
          e.preventDefault();
          add.mutate();
        }}
      >
        <div className="card-head">
          <h2>{t("addPayment")}</h2>
        </div>
        <div className="form-grid">
          <Field label={`${t("amount")} (${p.currency})`}>
            <input className="input" inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} required />
          </Field>
          <Field label={t("kind")}>
            <select className="input" value={kind} onChange={(e) => setKind(e.target.value as "advance" | "payment")}>
              <option value="advance">{t("pay_advance")}</option>
              <option value="payment">{t("pay_payment")}</option>
            </select>
          </Field>
          <Field label={t("date")}>
            <input className="input" type="date" value={date || settings.data?.today || ""} onChange={(e) => setDate(e.target.value)} />
          </Field>
          <Field label={t("note")}>
            <input className="input" value={note} onChange={(e) => setNote(e.target.value)} />
          </Field>
        </div>
        <ErrorText error={add.error} />
        <div className="form-actions">
          <button className="btn primary" disabled={!cents || add.isPending}>
            {t("add")}
          </button>
        </div>
      </form>
    </div>
  );
}

function ChargesCard({ detail }: { detail: ProjectDetail }) {
  const { t, locale } = useI18n();
  const p = detail.project;
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const today = settings.data?.today ?? "";
  const empty = { name: "", amount: "", start: "", day: 1, end: "" };
  const [f, setF] = useState(empty);
  const cents = parseMoney(f.amount);
  const add = useMutation({
    mutationFn: () =>
      api.post(`/api/projects/${p.id}/charges`, {
        name: f.name.trim(),
        amount_cents: cents,
        start_date: f.start || today,
        billing_day: f.day,
        end_date: f.end || null,
      }),
    onSuccess: async () => {
      setF(empty);
      await invalidate();
    },
  });
  const stop = useMutation({
    mutationFn: (id: number) => api.patch(`/api/charges/${id}`, { end_date: today }),
    onSuccess: invalidate,
  });
  const del = useMutation({ mutationFn: (id: number) => api.del(`/api/charges/${id}`), onSuccess: invalidate });
  const pay = useMutation({
    mutationFn: ({ charge, period }: { charge: number; period: string }) => api.post(`/api/charges/${charge}/pay`, { period }),
    onSuccess: invalidate,
  });
  const unpay = useMutation({ mutationFn: (paymentId: number) => api.del(`/api/payments/${paymentId}`), onSuccess: invalidate });
  return (
    <div className="card" style={{ marginTop: 16 }}>
      <div className="card-head">
        <h2>{t("monthlyCharges")}</h2>
        <span className="spacer" />
        {p.monthly_cents > 0 && (
          <span className="badge dark">
            {t("monthlyTotal")}: {fmtMoney(p.monthly_cents, p.currency, locale)}
          </span>
        )}
      </div>
      {detail.charges.length === 0 ? (
        <div className="muted small" style={{ padding: "4px 0 12px" }}>
          {t("noCharges")}
        </div>
      ) : (
        <table className="table" style={{ marginBottom: 14 }}>
          <tbody>
            {detail.charges.map((c) => {
              const ended = c.end_date !== null && c.end_date < today;
              const months = detail.months.filter((m) => m.charge_id === c.id).reverse();
              return (
                <Fragment key={c.id}>
                <tr style={ended ? { opacity: 0.55 } : undefined}>
                  <td className="strong">{c.name}</td>
                  <td className="num strong nowrap">
                    {fmtMoney(c.amount_cents, p.currency, locale)}
                    {t("perMonth")}
                  </td>
                  <td className="small muted">
                    {t("billingDay")}: {c.billing_day} · {fmtDate(c.start_date, locale)} → {c.end_date ? fmtDate(c.end_date, locale) : "…"}
                  </td>
                  <td className="nowrap" style={{ width: 1 }}>
                    {ended ? (
                      <span className="badge">{t("stopped")}</span>
                    ) : (
                      c.end_date === null && (
                        <button className="btn sm" onClick={() => stop.mutate(c.id)}>
                          {t("revoke")}
                        </button>
                      )
                    )}
                    <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && del.mutate(c.id)}>
                      ✕
                    </button>
                  </td>
                </tr>
                {months.length > 0 && (
                  <tr>
                    <td colSpan={4} style={{ paddingTop: 0 }}>
                      <div className="months">
                        {months.map((m) => (
                          <div key={m.period} className={`month${m.paid ? " paid" : m.upcoming ? " upcoming" : " due"}`}>
                            <div className="mname">{fromISO(m.period).toLocaleDateString(locale, { month: "long", year: "numeric" })}</div>
                            <div className="mstate">{m.paid ? `✓ ${t("paidLabel")}` : m.upcoming ? fmtDate(m.period, locale, { day: "numeric", month: "short" }) : t("unpaid")}</div>
                            {m.payment_id !== null ? (
                              <button className="btn sm ghost" onClick={() => unpay.mutate(m.payment_id!)} disabled={unpay.isPending}>
                                {t("undo")}
                              </button>
                            ) : (
                              !m.paid && (
                                <button className="btn sm primary" onClick={() => pay.mutate({ charge: c.id, period: m.period })} disabled={pay.isPending}>
                                  {t("markPaid")}
                                </button>
                              )
                            )}
                          </div>
                        ))}
                      </div>
                    </td>
                  </tr>
                )}
                </Fragment>
              );
            })}
          </tbody>
        </table>
      )}
      <form
        className="form-grid"
        style={{ gridTemplateColumns: "2fr 1fr 1fr 0.7fr 1fr auto", alignItems: "end", borderTop: "1px solid var(--line)", paddingTop: 14 }}
        onSubmit={(e) => {
          e.preventDefault();
          add.mutate();
        }}
      >
        <Field label={t("chargeName")}>
          <input className="input" value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} required />
        </Field>
        <Field label={`${t("amount")} (${p.currency})`}>
          <input className="input" inputMode="decimal" value={f.amount} onChange={(e) => setF({ ...f, amount: e.target.value })} required />
        </Field>
        <Field label={t("billingStart")}>
          <input className="input" type="date" value={f.start || today} onChange={(e) => setF({ ...f, start: e.target.value })} />
        </Field>
        <Field label={t("billingDay")}>
          <select className="input" value={f.day} onChange={(e) => setF({ ...f, day: Number(e.target.value) })}>
            {Array.from({ length: 28 }, (_, i) => i + 1).map((d) => (
              <option key={d} value={d}>
                {d}
              </option>
            ))}
          </select>
        </Field>
        <Field label={t("endDate")}>
          <input className="input" type="date" value={f.end} onChange={(e) => setF({ ...f, end: e.target.value })} />
        </Field>
        <button className="btn primary" disabled={!cents || !f.name.trim() || add.isPending}>
          {t("add")}
        </button>
      </form>
      <ErrorText error={add.error ?? stop.error ?? pay.error ?? unpay.error} />
    </div>
  );
}

function MessagesTab({ detail }: { detail: ProjectDetail }) {
  const { t, locale } = useI18n();
  const { user } = useAuth();
  const invalidate = useInvalidateWork();
  const refresh = useRefreshProject(detail.project.id);
  const [body, setBody] = useState("");
  const send = useMutation({
    mutationFn: () => api.post(`/api/projects/${detail.project.id}/messages`, { body: body.trim() }),
    onSuccess: async () => {
      setBody("");
      await Promise.all([refresh(), invalidate()]);
    },
  });
  const resolve = useMutation({
    mutationFn: (id: number) => api.patch(`/api/messages/${id}`, { resolved: true }),
    onSuccess: async () => {
      await Promise.all([refresh(), invalidate()]);
    },
  });
  return (
    <div className="card" style={{ maxWidth: 760 }}>
      {detail.messages.length === 0 ? (
        <Empty>{t("noMessages")}</Empty>
      ) : (
        <div className="thread">
          {detail.messages.map((m) => (
            <div key={m.id} className={`msg${!m.from_client && m.author_name === user?.name ? " mine" : ""}`}>
              <div className="who">
                {m.author_name || t("fromClient")}
                {m.from_client && <span className="badge amber">{t("fromClient")}</span>}
                <span>{fmtDateTime(m.created_at, locale)}</span>
              </div>
              <div className="body">{m.body}</div>
              {m.is_question && !m.resolved && (
                <button className="btn sm" style={{ marginTop: 6 }} onClick={() => resolve.mutate(m.id)}>
                  ✓ {t("markAnswered")}
                </button>
              )}
            </div>
          ))}
        </div>
      )}
      <form
        className="composer"
        onSubmit={(e) => {
          e.preventDefault();
          if (body.trim()) send.mutate();
        }}
      >
        <textarea className="input" placeholder={t("replyToClient")} value={body} onChange={(e) => setBody(e.target.value)} />
        <button className="btn primary" disabled={!body.trim() || send.isPending}>
          {t("send")}
        </button>
      </form>
    </div>
  );
}

function LinksTab({ detail }: { detail: ProjectDetail }) {
  const { t, locale } = useI18n();
  const refresh = useRefreshProject(detail.project.id);
  const [access, setAccess] = useState<"propose" | "view">("propose");
  const [label, setLabel] = useState("");
  const create = useMutation({
    mutationFn: () => api.post(`/api/projects/${detail.project.id}/shares`, { access, label }),
    onSuccess: async () => {
      setLabel("");
      await refresh();
    },
  });
  const revoke = useMutation({ mutationFn: (id: number) => api.del(`/api/shares/${id}`), onSuccess: refresh });
  const url = (token: string) => `${window.location.origin}/c/${token}`;
  return (
    <div className="grid grid-2">
      <div className="card">
        <div className="card-head">
          <h2>{t("tabLinks")}</h2>
        </div>
        {detail.shares.length === 0 ? (
          <Empty>—</Empty>
        ) : (
          <div className="stack">
            {detail.shares.map((s) => (
              <div key={s.id} className="file" style={{ opacity: s.revoked_at ? 0.5 : 1 }}>
                <div className="stack" style={{ gap: 3, flex: 1, minWidth: 0 }}>
                  <div className="row">
                    <span className={`badge${s.access === "propose" ? " dark" : ""}`}>{s.access === "propose" ? t("linkPropose") : t("linkView")}</span>
                    <span className="strong ellipsis">{s.label || s.client_name || ""}</span>
                  </div>
                  <span className="small muted ellipsis">{s.revoked_at ? t("revoked") : url(s.token)}</span>
                  <span className="small muted">{fmtDateTime(s.created_at, locale)}</span>
                </div>
                {!s.revoked_at && (
                  <>
                    <CopyButton text={url(s.token)} />
                    <a className="btn sm" href={url(s.token)} target="_blank" rel="noreferrer">
                      {t("open")}
                    </a>
                    <button className="btn sm danger" onClick={() => confirm(t("confirmDelete")) && revoke.mutate(s.id)}>
                      {t("revoke")}
                    </button>
                  </>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
      <form
        className="card"
        onSubmit={(e) => {
          e.preventDefault();
          create.mutate();
        }}
      >
        <div className="card-head">
          <h2>{t("createLink")}</h2>
        </div>
        <p className="muted" style={{ marginTop: 0 }}>
          {t("linksHint")}
        </p>
        <div className="stack">
          <label className="check">
            <input type="radio" checked={access === "propose"} onChange={() => setAccess("propose")} /> {t("linkPropose")}
          </label>
          <label className="check">
            <input type="radio" checked={access === "view"} onChange={() => setAccess("view")} /> {t("linkView")}
          </label>
          <Field label={t("linkLabel")}>
            <input className="input" value={label} onChange={(e) => setLabel(e.target.value)} />
          </Field>
        </div>
        <ErrorText error={create.error} />
        <div className="form-actions">
          <button className="btn primary" disabled={create.isPending}>
            {t("createLink")}
          </button>
        </div>
      </form>
    </div>
  );
}
