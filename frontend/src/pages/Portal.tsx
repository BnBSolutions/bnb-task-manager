import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useParams } from "react-router-dom";
import { Empty, ErrorText, Field, Loading, Logo, ProgressBar, StageStepper, StatusBadge, useMinutes } from "../components/ui";
import { LANGS, useI18n } from "../i18n";
import { api, ApiError } from "../lib/api";
import { fmtDate, fmtDateTime } from "../lib/format";
import type { Portal, PortalMessage, PortalTask } from "../lib/types";

/** Public page a client opens through a share link. */
export function PortalPage() {
  const token = useParams().token ?? "";
  const { t, lang, setLang, locale } = useI18n();
  const qc = useQueryClient();
  const key = ["portal", token];
  const portal = useQuery({
    queryKey: key,
    queryFn: () => api.get<Portal>(`/api/portal/${token}`),
    retry: (n, e) => !(e instanceof ApiError && e.status === 404) && n < 2,
    refetchInterval: 60_000,
  });
  const refresh = () => qc.invalidateQueries({ queryKey: key });

  const top = (
    <div className="portal-top">
      <div className="inner">
        <Logo size={1.1} />
        <span className="spacer" />
        <div className="seg" style={{ background: "transparent", borderColor: "#333" }}>
          {LANGS.map((l) => (
            <button key={l.code} className={lang === l.code ? "on" : ""} style={lang === l.code ? { background: "#fff", color: "#000" } : { color: "#ccc" }} onClick={() => setLang(l.code)}>
              {l.label}
            </button>
          ))}
        </div>
      </div>
    </div>
  );

  if (portal.isError) {
    return (
      <>
        {top}
        <div className="portal">
          <div className="card">
            <Empty>{t("portalInvalid")}</Empty>
          </div>
        </div>
      </>
    );
  }
  if (!portal.data) return <Loading />;
  const p = portal.data;
  const waiting = p.tasks.filter((x) => x.status === "proposed" || x.status === "rejected");
  const work = p.tasks.filter((x) => x.status !== "proposed" && x.status !== "rejected");

  return (
    <>
      {top}
      <div className="portal">
        <div className="muted small" style={{ marginBottom: 4 }}>
          {t("portalTitle")}
        </div>
        <h1 style={{ marginBottom: 18 }}>{p.project_name}</h1>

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

        {p.telegram_allowed && !p.telegram_linked && <TelegramButton token={token} />}

        <div className="card">
          <div className="card-head">
            <h2>{t("tasks")}</h2>
          </div>
          {work.length === 0 ? <Empty>{t("noTasks")}</Empty> : work.map((task) => <PortalTaskRow key={task.id} task={task} />)}
          {waiting.length > 0 && (
            <>
              <h3 style={{ margin: "16px 0 6px" }}>{t("proposals")}</h3>
              {waiting.map((task) => (
                <PortalTaskRow key={task.id} task={task} />
              ))}
            </>
          )}
        </div>

        {p.access === "propose" && <ProposeForm token={token} onDone={refresh} />}
        <Conversation token={token} messages={p.messages} onDone={refresh} />

        <div className="portal-foot">{t("poweredBy")}</div>
      </div>
    </>
  );
}

function PortalTaskRow({ task }: { task: PortalTask }) {
  const fmt = useMinutes();
  const { locale } = useI18n();
  return (
    <div className={`task-row${task.status === "done" ? " done" : ""}`} style={{ cursor: "default" }}>
      <span className={`tick${task.status === "done" ? " on" : ""}${task.status === "in_progress" ? " progress-on" : ""}`}>✓</span>
      <div className="title">
        {task.title}
        {task.description && <div className="small muted" style={{ whiteSpace: "pre-wrap", fontWeight: 400 }}>{task.description}</div>}
      </div>
      <div className="meta">
        {task.status !== "todo" && task.status !== "done" && <StatusBadge status={task.status} />}
        {task.planned_date && task.status !== "done" && <span>{fmtDate(task.planned_date, locale, { day: "numeric", month: "short" })}</span>}
        {task.estimate_minutes > 0 && <span>{fmt(task.estimate_minutes)}</span>}
      </div>
    </div>
  );
}

function ProposeForm({ token, onDone }: { token: string; onDone: () => void }) {
  const { t } = useI18n();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [sent, setSent] = useState(false);
  const send = useMutation({
    mutationFn: () => api.post(`/api/portal/${token}/tasks`, { title, description }),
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
          <input className="input" value={title} onChange={(e) => { setTitle(e.target.value); setSent(false); }} required maxLength={300} />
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

function Conversation({ token, messages, onDone }: { token: string; messages: PortalMessage[]; onDone: () => void }) {
  const { t, locale } = useI18n();
  const [body, setBody] = useState("");
  const send = useMutation({
    mutationFn: () => api.post(`/api/portal/${token}/messages`, { body: body.trim() }),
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

function TelegramButton({ token }: { token: string }) {
  const { t } = useI18n();
  const link = useMutation({
    mutationFn: () => api.post<{ url: string }>(`/api/portal/${token}/telegram`),
    onSuccess: (r) => window.open(r.url, "_blank", "noopener"),
  });
  return (
    <div className="card row">
      <span>✈</span>
      <span className="strong">{t("portalTelegram")}</span>
      <span className="spacer" />
      <button className="btn primary sm" onClick={() => link.mutate()} disabled={link.isPending}>
        {t("telegramConnect")}
      </button>
      <ErrorText error={link.error} />
    </div>
  );
}
