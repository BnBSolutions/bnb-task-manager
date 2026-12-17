// Project page: header stats and the tabs (tasks by stage, files, payments, partners, conversation).
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { FileList, UploadButton } from "../../components/Files";
import { ProjectPartners } from "../../components/Partners";
import { ProjectForm } from "../../components/ProjectForm";
import { TaskModal } from "../../components/TaskModal";
import { TaskRow } from "../../components/TaskRow";
import { Empty, Loading, ProgressBar, StageStepper, useKinds, useMinutes } from "../../components/ui";
import { useI18n, type DictKey } from "../../i18n";
import { api } from "../../lib/api";
import { useAuth } from "../../lib/auth";
import { fmtDate, fmtDateTime, fmtMoney } from "../../lib/format";
import { keys, useInvalidateWork, useProject } from "../../lib/queries";
import { STAGES, type ProjectDetail, type Stage } from "../../lib/types";

type Tab = "tasks" | "files" | "payments" | "partners" | "messages";
import { ChargesCard, ExtrasCard, PaymentsTab } from "./Payments";

export function ProjectPage() {
  const [openTask, setOpenTask] = useState<number | null>(null);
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
        <div className={`stat${p.late || p.late_tasks ? " alert" : ""}`}>
          <div className="v" style={{ fontSize: 20 }}>
            {p.deadline ? fmtDate(p.deadline, locale) : t("noDeadline")}
          </div>
          <div className="l">
            {p.late ? t("projectLate") : t("deadline")}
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
          <ExtrasCard detail={detail.data} onOpen={setOpenTask} />
          <ChargesCard detail={detail.data} />
          {openTask !== null && <TaskModal taskId={openTask} onClose={() => setOpenTask(null)} />}
        </>
      )}
      {tab === "partners" && <ProjectPartners detail={detail.data} />}
      {tab === "messages" && <MessagesTab detail={detail.data} />}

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
