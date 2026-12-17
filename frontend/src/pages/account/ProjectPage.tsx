// One project as the client sees it: stages, payments, tasks, proposing a task, conversation.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { FileList } from "../../components/Files";
import { Months } from "../../components/Months";
import { Empty, ErrorText, Field, Loading, ProgressBar, StageStepper, StatusBadge, useMinutes } from "../../components/ui";
import { useI18n } from "../../i18n";
import { api } from "../../lib/api";
import { fmtDate, fmtDateTime, fmtMoney } from "../../lib/format";
import type { AccountMe, AccountMessage, AccountProjectDetail, AccountTask } from "../../lib/types";
import { PartnerMoney } from "./Home";

export function AccountProjectPage({ me }: { me: AccountMe }) {
  const id = Number(useParams().id);
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const key = ["account", "project", id];
  const q = useQuery({
    queryKey: key,
    queryFn: () => api.get<AccountProjectDetail>(`/api/account/projects/${id}`),
    refetchInterval: 60_000,
  });
  const refresh = () => qc.invalidateQueries({ queryKey: key });
  if (q.isError) return <Empty>404</Empty>;
  if (!q.data) return <Loading />;
  const d = q.data;
  const p = d.project;
  const waiting = d.tasks.filter((x) => x.status === "proposed" || x.status === "rejected");
  const work = d.tasks.filter((x) => x.status !== "proposed" && x.status !== "rejected");
  return (
    <>
      <div className="muted small" style={{ marginBottom: 4 }}>
        <Link to="/account">← {t("navProjects")}</Link>
        {!p.own && p.client_name && ` · ${p.client_name}`}
      </div>
      <h1 style={{ marginBottom: 18 }}>{p.name}</h1>

      <div className="card">
        <StageStepper stage={p.stage} />
        <div className="row" style={{ marginTop: 18, gap: 14 }}>
          <div style={{ flex: 1 }}>
            <ProgressBar value={p.progress} big />
          </div>
          <span className="strong" style={{ fontSize: 20 }}>
            {p.progress}%
          </span>
        </div>
        <div className="row small muted" style={{ marginTop: 8 }}>
          <span>
            {t("status_done")}: {p.tasks_done}/{p.tasks_total}
          </span>
          <span className="spacer" />
          {p.deadline && (
            <span>
              {t("deadline")}: {fmtDate(p.deadline, locale)}
            </span>
          )}
        </div>
      </div>

      {p.own && (p.billed_cents > 0 || d.months.length > 0) && <AccountMoney detail={d} />}
      {d.deals.length > 0 && <PartnerMoney deals={d.deals} />}

      <div className="card">
        <div className="card-head">
          <h2>{t("tasks")}</h2>
        </div>
        {work.length === 0 ? <Empty>{t("noTasks")}</Empty> : work.map((task) => <TaskLine key={task.id} task={task} currency={d.project.currency} />)}
        {waiting.length > 0 && (
          <>
            <h3 style={{ margin: "16px 0 6px" }}>{t("proposals")}</h3>
            {waiting.map((task) => (
              <TaskLine key={task.id} task={task} currency={d.project.currency} />
            ))}
          </>
        )}
      </div>

      {p.own && me.access === "propose" && <ProposeForm projectId={p.id} onDone={refresh} />}
      {p.own && d.files.length > 0 && (
        <div className="card">
          <div className="card-head">
            <h2>{t("tabFiles")}</h2>
          </div>
          <FileList files={d.files} readOnly showKind base="/api/account/files" />
        </div>
      )}
      {p.own && <Conversation projectId={p.id} messages={d.messages} onDone={refresh} />}
    </>
  );
}

function AccountMoney({ detail }: { detail: AccountProjectDetail }) {
  const { t, locale } = useI18n();
  const p = detail.project;
  const money = (c: number) => fmtMoney(c, p.currency, locale);
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("tabPayments")}</h2>
      </div>
      <div className="deal-sums" style={{ marginTop: 0 }}>
        <div>
          <div className="l">{t("billedSoFar")}</div>
          <div className="v">{money(p.billed_cents)}</div>
        </div>
        <div>
          <div className="l">{t("paid")}</div>
          <div className="v">{money(p.paid_cents)}</div>
        </div>
        <div>
          <div className="l">{t("remaining")}</div>
          <div className="v">
            {p.remaining_cents > 0 ? (
              <span className={p.overdue ? "amber-text" : ""}>{money(p.remaining_cents)}</span>
            ) : (
              <span className="badge green">✓ {t("paidLabel")}</span>
            )}
          </div>
        </div>
      </div>
      {p.extras_cents > 0 && (
        <div className="small muted" style={{ marginTop: 8 }}>
          {t("extrasTotal", { sum: money(p.extras_cents) })}
          {p.extras_billed_cents < p.extras_cents && ` · ${t("extraPending")}: ${money(p.extras_cents - p.extras_billed_cents)}`}
        </div>
      )}
      {p.next_due && p.remaining_cents > 0 && (
        <div className="small muted" style={{ marginTop: 8 }}>
          {t("nextPayment")}: {fmtDate(p.next_due, locale)}
        </div>
      )}
      <Months
        months={[...detail.months].reverse()}
        style={{ marginTop: 12 }}
        keyOf={(m) => `${m.charge_id}-${m.period}`}
        detail={(m) => `${m.charge_name} · ${money(m.amount_cents)}`}
        upcomingLabel={(m) => fmtDate(m.period, locale, { day: "numeric", month: "short" })}
      />
      {detail.payments.length > 0 && (
        <table className="table" style={{ marginTop: 12 }}>
          <tbody>
            {detail.payments.map((x) => (
              <tr key={x.id}>
                <td className="nowrap">{fmtDate(x.paid_on, locale)}</td>
                <td className="muted">{x.note || t(`pay_${x.kind}`)}</td>
                <td className="num strong nowrap">{money(x.amount_cents)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

function TaskLine({ task, currency }: { task: AccountTask; currency: string }) {
  const fmt = useMinutes();
  const { t, locale } = useI18n();
  return (
    <div className={`task-row${task.status === "done" ? " done" : ""}`} style={{ cursor: "default" }}>
      <span className={`tick${task.status === "done" ? " on" : ""}${task.status === "in_progress" ? " progress-on" : ""}`}>✓</span>
      <div className="title">
        {task.title}
        {task.description && <div className="small muted" style={{ whiteSpace: "pre-wrap", fontWeight: 400 }}>{task.description}</div>}
      </div>
      <div className="meta">
        {task.mine && <span className="badge">{t("yourProposal")}</span>}
        {task.status === "proposed" && <span className="badge amber">{t("portalWaiting")}</span>}
        {task.status !== "todo" && task.status !== "done" && task.status !== "proposed" && <StatusBadge status={task.status} />}
        {task.planned_date && task.status !== "done" && <span>{fmtDate(task.planned_date, locale, { day: "numeric", month: "short" })}</span>}
        {task.estimate_minutes > 0 && <span>{fmt(task.estimate_minutes)}</span>}
        {task.price_cents > 0 && (
          <span className="badge green" title={t("extraWork")}>
            +{fmtMoney(task.price_cents, currency, locale)}
          </span>
        )}
      </div>
    </div>
  );
}

function ProposeForm({ projectId, onDone }: { projectId: number; onDone: () => void }) {
  const { t } = useI18n();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [sent, setSent] = useState(false);
  const send = useMutation({
    mutationFn: () => api.post(`/api/account/projects/${projectId}/tasks`, { title, description }),
    onSuccess: () => {
      setTitle("");
      setDescription("");
      setSent(true);
      onDone();
    },
  });
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        send.mutate();
      }}
    >
      <div className="card-head">
        <h2>{t("portalPropose")}</h2>
      </div>
      <p className="muted" style={{ marginTop: 0 }}>
        {t("portalProposeHint")}
      </p>
      <div className="stack">
        <Field label={t("taskTitle")}>
          <input
            className="input"
            value={title}
            onChange={(e) => {
              setTitle(e.target.value);
              setSent(false);
            }}
            required
            maxLength={300}
          />
        </Field>
        <Field label={t("description")}>
          <textarea className="input" value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
      </div>
      <ErrorText error={send.error} />
      <div className="form-actions" style={{ alignItems: "center" }}>
        {sent && <span className="badge green">{t("portalProposed")}</span>}
        <button className="btn primary" disabled={!title.trim() || send.isPending}>
          {t("send")}
        </button>
      </div>
    </form>
  );
}

function Conversation({ projectId, messages, onDone }: { projectId: number; messages: AccountMessage[]; onDone: () => void }) {
  const { t, locale } = useI18n();
  const [body, setBody] = useState("");
  const send = useMutation({
    mutationFn: () => api.post(`/api/account/projects/${projectId}/messages`, { body: body.trim() }),
    onSuccess: () => {
      setBody("");
      onDone();
    },
  });
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("portalConversation")}</h2>
      </div>
      {messages.length === 0 ? (
        <Empty>{t("noMessages")}</Empty>
      ) : (
        <div className="thread">
          {messages.map((m) => (
            <div key={m.id} className={`msg${m.from_client ? " mine" : ""}`}>
              <div className="who">
                {m.from_client ? m.author_name || t("fromClient") : `${m.author_name} · BNB Innovate`}
                <span>{fmtDateTime(m.created_at, locale)}</span>
              </div>
              <div className="body">{m.body}</div>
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
        <textarea className="input" placeholder={t("portalAsk")} value={body} onChange={(e) => setBody(e.target.value)} />
        <button className="btn primary" disabled={!body.trim() || send.isPending}>
          {t("send")}
        </button>
      </form>
      <ErrorText error={send.error} />
    </div>
  );
}
