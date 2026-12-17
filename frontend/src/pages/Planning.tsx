// Week planning: drag tasks between days, with the daily capacity (8h) per person.
import {
  DndContext,
  DragOverlay,
  PointerSensor,
  useDraggable,
  useDroppable,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragStartEvent,
} from "@dnd-kit/core";
import { useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { TaskModal } from "../components/TaskModal";
import { useToggleDone } from "../components/TaskRow";
import { Loading, TaskTick, useMinutes } from "../components/ui";
import { useI18n } from "../i18n";
import { addDays, fromISO, range, weekStart } from "../lib/dates";
import { fmtDay } from "../lib/format";
import { keys, usePlanning, useSettings, useUpdateTask, useUsers } from "../lib/queries";
import type { Planning, Task } from "../lib/types";

const BACKLOG = "backlog";

export function PlanningPage() {
  const { t } = useI18n();
  const settings = useSettings();
  const today = settings.data?.today;
  const [start, setStart] = useState<string | null>(null);
  const [assignee, setAssignee] = useState(0);
  const users = useUsers();
  const from = start ?? (today ? weekStart(today) : null);
  if (!from || !today) return <Loading />;
  const to = addDays(from, 6);

  return (
    <>
      <div className="page-head">
        <h1>{t("planning")}</h1>
        <span className="muted">{t("workday")}</span>
        <span className="spacer" />
        <select className="input" style={{ width: 180 }} value={assignee} onChange={(e) => setAssignee(Number(e.target.value))}>
          <option value={0}>{t("everyone")}</option>
          {users.data?.map((u) => (
            <option key={u.id} value={u.id}>
              {u.name}
            </option>
          ))}
        </select>
        <div className="row" style={{ gap: 4 }}>
          <button className="btn icon" onClick={() => setStart(addDays(from, -7))} aria-label="previous week">
            {t("prevWeek")}
          </button>
          <button className="btn" onClick={() => setStart(weekStart(today))}>
            {t("thisWeek")}
          </button>
          <button className="btn icon" onClick={() => setStart(addDays(from, 7))} aria-label="next week">
            {t("nextWeek")}
          </button>
        </div>
      </div>
      <Board from={from} to={to} today={today} assignee={assignee} />
    </>
  );
}

function Board({ from, to, today, assignee }: { from: string; to: string; today: string; assignee: number }) {
  const { t, locale } = useI18n();
  const plan = usePlanning(from, to, assignee);
  const update = useUpdateTask();
  const qc = useQueryClient();
  const [dragging, setDragging] = useState<Task | null>(null);
  const [open, setOpen] = useState<number | null>(null);
  const [createOn, setCreateOn] = useState<string | null>(null);
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 6 } }));
  const days = useMemo(() => range(from, to), [from, to]);

  const data = plan.data;
  const byDay = useMemo(() => {
    const m = new Map<string, Task[]>();
    for (const task of data?.planned ?? []) {
      const list = m.get(task.planned_date!) ?? [];
      list.push(task);
      m.set(task.planned_date!, list);
    }
    return m;
  }, [data]);
  if (!data) return <Loading />;

  const all = [...data.planned, ...data.backlog, ...data.late];
  const find = (id: number) => all.find((x) => x.id === id) ?? null;

  const onStart = (e: DragStartEvent) => setDragging(find(Number(e.active.id)));
  const onEnd = (e: DragEndEvent) => {
    setDragging(null);
    const task = find(Number(e.active.id));
    if (!task || !e.over) return;
    const target = e.over.id === BACKLOG ? null : String(e.over.id);
    if (target === task.planned_date) return;
    // Move the card at once; the server answer then refreshes every view.
    const key = keys.planning(from, to, assignee);
    qc.setQueryData<Planning>(key, (old) => {
      if (!old) return old;
      const moved = { ...task, planned_date: target, late: false };
      const without = (l: Task[]) => l.filter((x) => x.id !== task.id);
      const inWeek = target !== null && target >= from && target <= to;
      return {
        ...old,
        planned: inWeek ? [...without(old.planned), moved] : without(old.planned),
        backlog: target === null ? [...without(old.backlog), moved] : without(old.backlog),
        late: without(old.late),
      };
    });
    update.mutate({ id: task.id, patch: { planned_date: target } });
  };

  return (
    <DndContext sensors={sensors} onDragStart={onStart} onDragEnd={onEnd} onDragCancel={() => setDragging(null)}>
      <div className="board">
        <div className="side-col">
          <Column id={BACKLOG} title={t("backlog")} subtitle={t("backlogHint")}>
            {data.backlog.map((task) => (
              <Chip key={task.id} task={task} onOpen={setOpen} />
            ))}
          </Column>
          {data.late.length > 0 && (
            <div className="col" style={{ borderColor: "var(--red)" }}>
              <div className="col-head">
                <div className="d" style={{ color: "var(--red)" }}>
                  {t("lateTasks")} ({data.late.length})
                </div>
              </div>
              <div className="col-body">
                {data.late.map((task) => (
                  <Chip key={task.id} task={task} onOpen={setOpen} showDate />
                ))}
              </div>
            </div>
          )}
        </div>
        <div className="week">
          {days.map((day) => {
            const tasks = (byDay.get(day) ?? []).sort((a, b) => a.sort_order - b.sort_order || a.id - b.id);
            const minutes = tasks.filter((x) => x.status !== "rejected").reduce((s, x) => s + x.estimate_minutes, 0);
            return (
              <Column
                key={day}
                id={day}
                title={fromISO(day).toLocaleDateString(locale, { day: "numeric", month: "short" })}
                weekday={fromISO(day).toLocaleDateString(locale, { weekday: "short" })}
                today={day === today}
                load={{ minutes, capacity: data.capacity_minutes }}
                onAdd={() => setCreateOn(day)}
              >
                {tasks.map((task) => (
                  <Chip key={task.id} task={task} onOpen={setOpen} />
                ))}
              </Column>
            );
          })}
        </div>
      </div>
      <DragOverlay dropAnimation={null}>{dragging && <ChipBody task={dragging} overlay />}</DragOverlay>
      {open !== null && <TaskModal taskId={open} onClose={() => setOpen(null)} />}
      {createOn && (
        <TaskModal
          taskId={null}
          defaults={{ planned_date: createOn, ...(assignee ? { assignee_id: assignee } : {}) }}
          onClose={() => setCreateOn(null)}
        />
      )}
    </DndContext>
  );
}

function Column({
  id,
  title,
  subtitle,
  weekday,
  today,
  load,
  onAdd,
  children,
}: {
  id: string;
  title: string;
  subtitle?: string;
  weekday?: string;
  today?: boolean;
  load?: { minutes: number; capacity: number };
  onAdd?: () => void;
  children: React.ReactNode;
}) {
  const { t } = useI18n();
  const fmt = useMinutes();
  const { setNodeRef, isOver } = useDroppable({ id });
  const over = load ? load.minutes > load.capacity : false;
  return (
    <div ref={setNodeRef} className={`col${today ? " today" : ""}${isOver ? " over" : ""}`}>
      <div className="col-head">
        <div className="row">
          <div>
            {weekday && <div className="wd">{weekday}</div>}
            <span className="d">{title}</span>
          </div>
          <span className="spacer" />
          {onAdd && (
            <button className="btn sm ghost icon" onClick={onAdd} aria-label={t("newTask")} title={t("newTask")}>
              +
            </button>
          )}
        </div>
        {subtitle && <div className="small muted">{subtitle}</div>}
        {load && (
          <div className={`load${over ? " warn" : ""}`}>
            <div className="bar">
              <div style={{ width: `${Math.min(100, (load.minutes / load.capacity) * 100)}%` }} />
            </div>
            <div className="txt">
              <span>{t("capacity", { used: fmt(load.minutes), cap: fmt(load.capacity) })}</span>
              {over && <span>⚠</span>}
            </div>
          </div>
        )}
      </div>
      <div className="col-body">{children}</div>
    </div>
  );
}

function Chip({ task, onOpen, showDate }: { task: Task; onOpen: (id: number) => void; showDate?: boolean }) {
  const { attributes, listeners, setNodeRef, isDragging } = useDraggable({ id: String(task.id) });
  return (
    <div ref={setNodeRef} {...listeners} {...attributes} onClick={() => onOpen(task.id)}>
      <ChipBody task={task} dragging={isDragging} showDate={showDate} />
    </div>
  );
}

function ChipBody({ task, dragging, overlay, showDate }: { task: Task; dragging?: boolean; overlay?: boolean; showDate?: boolean }) {
  const { locale } = useI18n();
  const fmt = useMinutes();
  const toggle = useToggleDone();
  const cls = ["chip", task.status === "done" && "done", task.late && "late", dragging && "dragging", overlay && "overlay"].filter(Boolean).join(" ");
  return (
    <div className={cls}>
      <div className="p ellipsis">{task.project_name}</div>
      <div className="t">{task.title}</div>
      <div className="m">
        <span onPointerDown={(e) => e.stopPropagation()}>
          <TaskTick task={task} onToggle={() => toggle(task)} />
        </span>
        {task.estimate_minutes > 0 && <span>{fmt(task.estimate_minutes)}</span>}
        {showDate && task.planned_date && <span>{fmtDay(task.planned_date, locale)}</span>}
        <span className="spacer" />
        {task.assignee_name && <span className="ellipsis">{task.assignee_name.split(" ")[0]}</span>}
      </div>
    </div>
  );
}
