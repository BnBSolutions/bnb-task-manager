// The task window: edit every field of a task (incl. separate price), comments and attachments.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useI18n, type DictKey } from "../i18n";
import { api } from "../lib/api";
import { useAuth } from "../lib/auth";
import { fmtDateTime, parseMoney } from "../lib/format";
import { keys, useCreateTask, useInvalidateWork, useProjects, useTask, useUpdateTask, useUsers, type TaskPatch } from "../lib/queries";
import { STAGES, type Stage, type Task, type TaskStatus } from "../lib/types";
import { FileList, UploadButton } from "./Files";
import { EstimateInput, ErrorText, Field, Loading, Modal } from "./ui";

interface Draft {
  project_id: number;
  title: string;
  description: string;
  stage: Stage;
  status: TaskStatus;
  estimate_minutes: number;
  price: string; // extra work, in the project currency
  deadline: string;
  planned_date: string;
  assignee_id: number | null;
}

function draftFrom(t: Task): Draft {
  return {
    project_id: t.project_id,
    title: t.title,
    description: t.description,
    stage: t.stage,
    status: t.status,
    estimate_minutes: t.estimate_minutes,
    price: t.price_cents ? String(t.price_cents / 100) : "",
    deadline: t.deadline ?? "",
    planned_date: t.planned_date ?? "",
    assignee_id: t.assignee_id,
  };
}

function toPatch({ price, ...d }: Draft): TaskPatch {
  return {
    ...d,
    price_cents: parseMoney(price) ?? 0,
    title: d.title.trim(),
    deadline: d.deadline || null,
    planned_date: d.planned_date || null,
  };
}

/**
 * Opens an existing task (taskId) or creates a new one (defaults).
 */
export function TaskModal({
  taskId,
  defaults,
  onClose,
}: {
  taskId: number | null;
  defaults?: Partial<Draft>;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const isNew = taskId === null;
  const detail = useTask(taskId);
  const projects = useProjects();
  const users = useUsers();
  const { user } = useAuth();
  const create = useCreateTask();
  const update = useUpdateTask();
  const invalidate = useInvalidateWork();
  const [draft, setDraft] = useState<Draft | null>(null);

  useEffect(() => {
    if (isNew && draft === null) {
      const dev = users.data?.find((u) => u.is_developer);
      setDraft({
        project_id: defaults?.project_id ?? 0,
        title: "",
        description: "",
        stage: defaults?.stage ?? "production",
        status: "todo",
        estimate_minutes: 60,
        price: "",
        deadline: "",
        planned_date: defaults?.planned_date ?? "",
        assignee_id: defaults?.assignee_id ?? dev?.id ?? user?.id ?? null,
        ...defaults,
      });
    } else if (!isNew && detail.data && draft === null) {
      setDraft(draftFrom(detail.data.task));
    }
  }, [isNew, detail.data, draft, defaults, users.data, user]);

  const currency = projects.data?.find((p) => p.id === draft?.project_id)?.currency;
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setDraft((d) => (d ? { ...d, [k]: v } : d));

  const del = useMutation({
    mutationFn: () => api.del(`/api/tasks/${taskId}`),
    onSuccess: async () => {
      await invalidate();
      onClose();
    },
  });

  const save = async () => {
    if (!draft) return;
    if (isNew) {
      await create.mutateAsync({ ...toPatch(draft), project_id: draft.project_id, title: draft.title.trim() });
    } else {
      await update.mutateAsync({ id: taskId, patch: toPatch(draft) });
    }
    onClose();
  };

  const task = detail.data?.task;
  const title = isNew ? t("newTask") : (task?.project_name ?? t("loading"));
  const pending = create.isPending || update.isPending;

  return (
    <Modal title={title} onClose={onClose} wide={!isNew}>
      {!draft ? (
        <Loading />
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void save();
          }}
        >
          <div className="form-grid">
            <Field label={t("taskTitle")} full>
              <input className="input" value={draft.title} onChange={(e) => set("title", e.target.value)} autoFocus={isNew} required maxLength={300} />
            </Field>
            {isNew && (
              <Field label={t("projectName")} full>
                <select className="input" value={draft.project_id} onChange={(e) => set("project_id", Number(e.target.value))} required>
                  <option value={0} disabled>
                    —
                  </option>
                  {projects.data
                    ?.filter((p) => p.status !== "done")
                    .map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name}
                        {p.client_name ? ` · ${p.client_name}` : ""}
                      </option>
                    ))}
                </select>
              </Field>
            )}
            <Field label={t("description")} full>
              <textarea className="input" value={draft.description} onChange={(e) => set("description", e.target.value)} rows={3} />
            </Field>
            <Field label={t("estimate")}>
              <EstimateInput value={draft.estimate_minutes} onChange={(m) => set("estimate_minutes", m)} />
            </Field>
            <Field label={`${t("taskPrice")}${currency ? ` (${currency})` : ""}`} hint={t("taskPriceHint")}>
              <input className="input" inputMode="decimal" value={draft.price} onChange={(e) => set("price", e.target.value)} placeholder="0" />
            </Field>
            <div className="stack" style={{ gap: 14 }}>
              <Field label={t("plannedDate")}>
                <input className="input" type="date" value={draft.planned_date} onChange={(e) => set("planned_date", e.target.value)} />
              </Field>
              <Field label={t("deadline")}>
                <input className="input" type="date" value={draft.deadline} onChange={(e) => set("deadline", e.target.value)} />
              </Field>
            </div>
            <Field label={t("assignee")}>
              <select
                className="input"
                value={draft.assignee_id ?? ""}
                onChange={(e) => set("assignee_id", e.target.value ? Number(e.target.value) : null)}
              >
                <option value="">{t("unassigned")}</option>
                {users.data?.map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label={t("stage")}>
              <select className="input" value={draft.stage} onChange={(e) => set("stage", e.target.value as Stage)}>
                {STAGES.map((s) => (
                  <option key={s} value={s}>
                    {t(`stage_${s}` as DictKey)}
                  </option>
                ))}
              </select>
            </Field>
            <Field label={t("status")}>
              <select className="input" value={draft.status} onChange={(e) => set("status", e.target.value as TaskStatus)}>
                {(["todo", "in_progress", "done", ...(draft.status === "proposed" || draft.status === "rejected" ? ["proposed", "rejected"] : [])] as TaskStatus[]).map(
                  (s) => (
                    <option key={s} value={s}>
                      {t(`status_${s}` as DictKey)}
                    </option>
                  ),
                )}
              </select>
            </Field>
            {task?.proposed_by && (
              <div className="row">
                <span className="badge amber">{t("proposedBy", { name: task.proposed_by })}</span>
              </div>
            )}
          </div>
          <ErrorText error={create.error ?? update.error ?? del.error} />
          <div className="form-actions">
            {!isNew && (
              <button
                type="button"
                className="btn danger"
                onClick={() => confirm(t("confirmDelete")) && del.mutate()}
                style={{ marginRight: "auto" }}
              >
                {t("delete")}
              </button>
            )}
            <button type="button" className="btn" onClick={onClose}>
              {t("cancel")}
            </button>
            <button type="submit" className="btn primary" disabled={pending || !draft.title.trim() || !draft.project_id}>
              {isNew ? t("create") : t("save")}
            </button>
          </div>
        </form>
      )}
      {!isNew && detail.data && <TaskExtras taskId={taskId} projectId={detail.data.task.project_id} />}
    </Modal>
  );
}

function TaskExtras({ taskId, projectId }: { taskId: number; projectId: number }) {
  const { t, locale } = useI18n();
  const { user } = useAuth();
  const detail = useTask(taskId);
  const qc = useQueryClient();
  const [body, setBody] = useState("");
  const send = useMutation({
    mutationFn: (b: string) => api.post(`/api/tasks/${taskId}/messages`, { body: b }),
    onSuccess: () => {
      setBody("");
      void qc.invalidateQueries({ queryKey: keys.task(taskId) });
    },
  });
  const refresh = () => qc.invalidateQueries({ queryKey: keys.task(taskId) });
  if (!detail.data) return null;
  const { messages, files } = detail.data;
  return (
    <div className="grid grid-2" style={{ marginTop: 22, borderTop: "1px solid var(--line)", paddingTop: 18 }}>
      <div>
        <h3 style={{ marginBottom: 10 }}>
          {t("comments")} <span className="muted">{messages.length || ""}</span>
        </h3>
        <div className="thread">
          {messages.map((m) => (
            <div key={m.id} className={`msg${m.author_name === user?.name ? " mine" : ""}`}>
              <div className="who">
                {m.author_name} <span>{fmtDateTime(m.created_at, locale)}</span>
              </div>
              <div className="body">{m.body}</div>
            </div>
          ))}
        </div>
        <form
          className="composer"
          onSubmit={(e) => {
            e.preventDefault();
            if (body.trim()) send.mutate(body.trim());
          }}
        >
          <textarea
            className="input"
            placeholder={t("writeComment")}
            value={body}
            onChange={(e) => setBody(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit();
            }}
          />
          <button className="btn primary" disabled={!body.trim() || send.isPending}>
            {t("send")}
          </button>
        </form>
      </div>
      <div>
        <div className="row" style={{ marginBottom: 10 }}>
          <h3 style={{ flex: 1 }}>{t("attachments")}</h3>
          <UploadButton projectId={projectId} taskId={taskId} kind="attachment" label={t("uploadFile")} onDone={refresh} />
        </div>
        <FileList files={files} onChange={refresh} />
      </div>
    </div>
  );
}
