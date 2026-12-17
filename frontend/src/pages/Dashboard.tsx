// Today: tasks planned for today, late work, active projects and what needs an answer.
import { useState } from "react";
import { Link } from "react-router-dom";
import { TaskModal } from "../components/TaskModal";
import { TaskRow } from "../components/TaskRow";
import { Empty, Loading, ProgressBar, StageBadge, useMinutes } from "../components/ui";
import { useI18n } from "../i18n";
import { useAuth } from "../lib/auth";
import { fmtDate, fmtMoney } from "../lib/format";
import { useDashboard } from "../lib/queries";

export function DashboardPage() {
  const { t, locale } = useI18n();
  const { user } = useAuth();
  const dash = useDashboard();
  const fmt = useMinutes();
  const [open, setOpen] = useState<number | null>(null);
  const [creating, setCreating] = useState(false);
  const d = dash.data;
  if (!d) return <Loading />;

  const planned = d.today_tasks.reduce((s, x) => s + x.estimate_minutes, 0);
  const doneMin = d.today_tasks.filter((x) => x.status === "done").reduce((s, x) => s + x.estimate_minutes, 0);
  const over = planned > d.capacity_minutes;
  const debtByCurrency = d.debts.reduce<Record<string, number>>((acc, x) => {
    acc[x.currency] = (acc[x.currency] ?? 0) + x.remaining_cents;
    return acc;
  }, {});

  return (
    <>
      <div className="page-head">
        <div>
          <h1>
            {t("goodMorning")}, {user?.name.split(" ")[0]}
          </h1>
          <div className="sub" style={{ textTransform: "capitalize" }}>
            {fmtDate(d.today, locale, { weekday: "long", day: "numeric", month: "long" })}
          </div>
        </div>
        <span className="spacer" />
        <button className="btn primary" onClick={() => setCreating(true)}>
          + {t("newTask")}
        </button>
      </div>

      <div className="grid grid-4" style={{ marginBottom: 16 }}>
        <div className={`stat${over ? " alert" : ""}`}>
          <div className="v">
            {fmt(doneMin)} / {fmt(planned)}
          </div>
          <div className="l">{over ? t("overCapacity", { h: fmt(d.capacity_minutes) }) : t("dayLoad")}</div>
        </div>
        <Link to="/inbox" className={`stat${d.proposals + d.questions > 0 ? " alert" : ""}`}>
          <div className="v">{d.proposals + d.questions}</div>
          <div className="l">
            {d.questions} {t("openQuestions")} · {d.proposals} {t("pendingProposals")}
          </div>
        </Link>
        <div className={`stat${d.late.length ? " alert" : ""}`}>
          <div className="v">{d.late.length}</div>
          <div className="l">{t("lateTasks")}</div>
        </div>
        <Link to="/reports" className="stat">
          <div className="v" style={{ fontSize: 20 }}>
            {Object.entries(debtByCurrency).map(([c, v]) => fmtMoney(v, c, locale)).join(" + ") || "0"}
          </div>
          <div className="l">{t("clientDebts")}</div>
        </Link>
      </div>

      <div className="grid grid-2">
        <div className="card">
          <div className="card-head">
            <h2>{t("todayTasks")}</h2>
            <span className="spacer" />
            <Link to="/planning" className="btn sm">
              {t("navPlanning")} →
            </Link>
          </div>
          {d.today_tasks.length === 0 ? (
            <Empty>{t("nothingToday")}</Empty>
          ) : (
            d.today_tasks.map((task) => <TaskRow key={task.id} task={task} onOpen={setOpen} showProject />)
          )}
          {d.late.length > 0 && (
            <>
              <h3 style={{ margin: "18px 0 6px", color: "var(--red)" }}>
                {t("lateTasks")} ({d.late.length})
              </h3>
              {d.late.map((task) => (
                <TaskRow key={task.id} task={task} onOpen={setOpen} showProject showDate />
              ))}
            </>
          )}
        </div>

        <div className="card">
          <div className="card-head">
            <h2>{t("activeProjects")}</h2>
            <span className="spacer" />
            <Link to="/projects" className="btn sm">
              {t("navProjects")} →
            </Link>
          </div>
          {d.projects.length === 0 ? (
            <Empty>{t("noProjects")}</Empty>
          ) : (
            <div className="stack">
              {d.projects.map((p) => (
                <Link key={p.id} to={`/projects/${p.id}`} className="card project-card" style={{ padding: 14 }}>
                  <div className="row" style={{ marginBottom: 8 }}>
                    <span className="name ellipsis">{p.name}</span>
                    <StageBadge stage={p.stage} />
                    <span className="spacer" />
                    {p.late_tasks > 0 && <span className="badge red">{p.late_tasks} {t("late")}</span>}
                    {p.open_questions + p.proposals > 0 && <span className="badge amber">✉ {p.open_questions + p.proposals}</span>}
                  </div>
                  <div className="row" style={{ gap: 10 }}>
                    <div style={{ flex: 1 }}>
                      <ProgressBar value={p.progress} />
                    </div>
                    <span className="small strong">{p.progress}%</span>
                  </div>
                  <div className="row small muted" style={{ marginTop: 6 }}>
                    <span>{p.client_name ?? t("noClient")}</span>
                    <span className="spacer" />
                    {p.deadline && (
                      <span className={p.late ? "badge red" : undefined}>
                        {p.late ? t("projectLate") : t("deadline")}: {fmtDate(p.deadline, locale)}
                      </span>
                    )}
                  </div>
                </Link>
              ))}
            </div>
          )}
        </div>
      </div>

      {open !== null && <TaskModal taskId={open} onClose={() => setOpen(null)} />}
      {creating && <TaskModal taskId={null} defaults={{ planned_date: d.today }} onClose={() => setCreating(false)} />}
    </>
  );
}
