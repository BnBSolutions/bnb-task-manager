// One task line in lists: done tick, badges (late, price, status), day, assignee, estimate.
import { useI18n } from "../i18n";
import { fmtDate, fmtMoney } from "../lib/format";
import { useUpdateTask } from "../lib/queries";
import type { Task } from "../lib/types";
import { StatusBadge, TaskTick, useMinutes } from "./ui";

export function useToggleDone() {
  const update = useUpdateTask();
  return (task: Task) => update.mutate({ id: task.id, patch: { status: task.status === "done" ? "todo" : "done" } });
}

export function TaskRow({
  task,
  onOpen,
  showProject,
  showDate,
}: {
  task: Task;
  onOpen: (id: number) => void;
  showProject?: boolean;
  showDate?: boolean;
}) {
  const { t, locale } = useI18n();
  const toggle = useToggleDone();
  const fmt = useMinutes();
  return (
    <div className={`task-row${task.status === "done" ? " done" : ""}`} onClick={() => onOpen(task.id)}>
      {task.status === "proposed" ? (
        <span className="badge amber">{t("status_proposed")}</span>
      ) : (
        <TaskTick task={task} onToggle={() => toggle(task)} />
      )}
      <div className="title ellipsis">
        {showProject && <span className="muted">{task.project_name} · </span>}
        {task.title}
      </div>
      <div className="meta">
        {task.late && <span className="badge red">{t("late")}</span>}
        {task.price_cents > 0 && (
          <span className="badge green" title={t("extraWork")}>
            +{fmtMoney(task.price_cents, task.currency, locale)}
          </span>
        )}
        {task.status === "in_progress" && <StatusBadge status={task.status} />}
        {task.comment_count > 0 && <span title={t("comments")}>💬 {task.comment_count}</span>}
        {task.file_count > 0 && <span title={t("attachments")}>📎 {task.file_count}</span>}
        {showDate && <span className="nowrap">{task.planned_date ? fmtDate(task.planned_date, locale, { day: "numeric", month: "short" }) : t("notPlanned")}</span>}
        {task.assignee_name && <span className="badge">{task.assignee_name}</span>}
        {task.estimate_minutes > 0 && <span className="nowrap">{fmt(task.estimate_minutes)}</span>}
      </div>
    </div>
  );
}
