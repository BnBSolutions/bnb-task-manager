// Reports for a day/week/month: work done, late tasks, debts, partner deals; money PDFs.
import { useState } from "react";
import { DealsTable } from "../components/Partners";
import { Link } from "react-router-dom";
import { Empty, Loading, useMinutes } from "../components/ui";
import { useI18n } from "../i18n";
import { addDays, addMonths, monthEnd, monthStart, toISO, weekStart } from "../lib/dates";
import { fmtDate, fmtDay, fmtMoney } from "../lib/format";
import { useReport, useSettings, useUsers } from "../lib/queries";
import type { Task } from "../lib/types";

type Period = "day" | "week" | "month";

function bounds(period: Period, anchor: string): [string, string] {
  if (period === "day") return [anchor, anchor];
  if (period === "week") {
    const s = weekStart(anchor);
    return [s, addDays(s, 6)];
  }
  return [monthStart(anchor), monthEnd(anchor)];
}

function shift(period: Period, anchor: string, dir: number): string {
  if (period === "day") return addDays(anchor, dir);
  if (period === "week") return addDays(anchor, 7 * dir);
  return addMonths(anchor, dir);
}

export function ReportsPage() {
  const { t, lang } = useI18n();
  const settings = useSettings();
  const users = useUsers();
  const [period, setPeriod] = useState<Period>("week");
  const [anchor, setAnchor] = useState<string | null>(null);
  const [assignee, setAssignee] = useState(0);
  const today = settings.data?.today;
  const a = anchor ?? today;
  if (!a || !today) return <Loading />;
  const [from, to] = bounds(period, a);
  return (
    <>
      <div className="page-head no-print">
        <h1>{t("reports")}</h1>
        <div className="seg">
          {(["day", "week", "month"] as const).map((p) => (
            <button key={p} className={period === p ? "on" : ""} onClick={() => setPeriod(p)}>
              {t(p === "day" ? "periodDay" : p === "week" ? "periodWeek" : "periodMonth")}
            </button>
          ))}
        </div>
        <div className="row" style={{ gap: 4 }}>
          <button className="btn icon" onClick={() => setAnchor(shift(period, a, -1))}>
            ‹
          </button>
          <button className="btn" onClick={() => setAnchor(today)}>
            {t("navToday")}
          </button>
          <button className="btn icon" onClick={() => setAnchor(shift(period, a, 1))}>
            ›
          </button>
        </div>
        <select className="input" style={{ width: 170 }} value={assignee} onChange={(e) => setAssignee(Number(e.target.value))}>
          <option value={0}>{t("everyone")}</option>
          {users.data?.map((u) => (
            <option key={u.id} value={u.id}>
              {u.name}
            </option>
          ))}
        </select>
        <span className="spacer" />
        <a className="btn" href={`/api/reports/money.pdf?lang=${lang}&from=${from}&to=${to}`} download>
          {t("moneyPdfPeriod")}
        </a>
        <a className="btn" href={`/api/reports/money.pdf?lang=${lang}`} download>
          {t("moneyPdfAll")}
        </a>
        <button className="btn" onClick={() => window.print()}>
          🖶 {t("print")}
        </button>
      </div>
      <ReportBody from={from} to={to} assignee={assignee} />
    </>
  );
}

function ReportBody({ from, to, assignee }: { from: string; to: string; assignee: number }) {
  const { t, locale } = useI18n();
  const fmt = useMinutes();
  const report = useReport(from, to, assignee);
  const r = report.data;
  if (!r) return <Loading />;
  const plannedMin = r.days.reduce((s, d) => s + d.planned_minutes, 0);
  const doneMin = r.days.reduce((s, d) => s + d.done_minutes, 0);
  const maxBar = Math.max(1, ...r.days.map((d) => Math.max(d.planned_minutes, d.done_minutes)));
  const received = Object.entries(r.received_cents);
  const title = from === to ? fmtDate(from, locale, { weekday: "long", day: "numeric", month: "long", year: "numeric" }) : `${fmtDate(from, locale)} – ${fmtDate(to, locale)}`;

  return (
    <>
      <h2 style={{ marginBottom: 14, textTransform: "capitalize" }}>{title}</h2>
      <div className="grid grid-4" style={{ marginBottom: 16 }}>
        <div className="stat">
          <div className="v">{r.done_tasks.length}</div>
          <div className="l">{t("doneTasks")}</div>
        </div>
        <div className="stat">
          <div className="v">{fmt(doneMin)}</div>
          <div className="l">
            {t("doneTime")} · {t("plannedTime")}: {fmt(plannedMin)}
          </div>
        </div>
        <div className={`stat${r.late_tasks.length ? " alert" : ""}`}>
          <div className="v">{r.late_tasks.length}</div>
          <div className="l">{t("lateTasks")}</div>
        </div>
        <div className="stat">
          <div className="v" style={{ fontSize: 20 }}>
            {received.length ? received.map(([c, v]) => fmtMoney(v, c, locale)).join(" + ") : "0"}
          </div>
          <div className="l">{t("received")}</div>
        </div>
      </div>

      {r.days.length > 1 && (
        <div className="card">
          <div className="card-head">
            <h2>{t("byDay")}</h2>
            <span className="spacer" />
            <div className="legend">
              <span>
                <i style={{ background: "var(--line)" }} />
                {t("planned")}
              </span>
              <span>
                <i style={{ background: "var(--ink)" }} />
                {t("done")}
              </span>
            </div>
          </div>
          <div className="day-bars">
            {r.days.map((d) => (
              <div key={d.date} className="b" title={`${fmtDay(d.date, locale)}: ${fmt(d.done_minutes)} / ${fmt(d.planned_minutes)}`}>
                <div className="plan" style={{ height: `${(d.planned_minutes / maxBar) * 100}%` }} />
                <div className="done" style={{ height: `${(d.done_minutes / maxBar) * 100}%` }} />
              </div>
            ))}
          </div>
          <table className="table" style={{ marginTop: 12 }}>
            <thead>
              <tr>
                <th>{t("day")}</th>
                <th className="num">{t("planned")}</th>
                <th className="num">{t("done")}</th>
                <th className="num">{t("doneTasks")}</th>
                <th className="num">{t("lateTasks")}</th>
              </tr>
            </thead>
            <tbody>
              {r.days
                .filter((d) => d.planned_tasks + d.done_tasks + d.late_tasks > 0)
                .map((d) => (
                  <tr key={d.date}>
                    <td style={{ textTransform: "capitalize" }}>{fmtDay(d.date, locale)}</td>
                    <td className="num">
                      {fmt(d.planned_minutes)} <span className="muted">({d.planned_tasks})</span>
                    </td>
                    <td className="num">{fmt(d.done_minutes)}</td>
                    <td className="num">{d.done_tasks}</td>
                    <td className="num">{d.late_tasks > 0 ? <span className="badge red">{d.late_tasks}</span> : 0}</td>
                  </tr>
                ))}
            </tbody>
          </table>
        </div>
      )}

      <div className="grid grid-2" style={{ marginTop: 16 }}>
        <TaskTable title={t("doneTasks")} tasks={r.done_tasks} dateOf={(x) => (x.done_at ? toISO(new Date(x.done_at)) : null)} />
        <TaskTable title={t("lateTasks")} tasks={r.late_tasks} dateOf={(x) => x.planned_date ?? x.deadline} red />
      </div>

      <div className="card" style={{ marginTop: 16 }}>
        <div className="card-head">
          <h2>{t("debts")}</h2>
        </div>
        {r.debts.length === 0 ? (
          <Empty>{t("noDebts")}</Empty>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>{t("client")}</th>
                <th>{t("projectName")}</th>
                <th className="num">{t("price")}</th>
                <th className="num">{t("paid")}</th>
                <th className="num">{t("remaining")}</th>
                <th>{t("paymentDue")}</th>
              </tr>
            </thead>
            <tbody>
              {r.debts.map((d) => (
                <tr key={d.project_id}>
                  <td>{d.client_name ?? "—"}</td>
                  <td>
                    <Link to={`/projects/${d.project_id}`}>{d.project_name}</Link>
                  </td>
                  <td className="num">
                    {fmtMoney(d.price_cents, d.currency, locale)}
                    {d.monthly_cents > 0 && <div className="small muted">{`${fmtMoney(d.monthly_cents, d.currency, locale)}${t("perMonth")}`}</div>}
                  </td>
                  <td className="num">{fmtMoney(d.paid_cents, d.currency, locale)}</td>
                  <td className="num strong">{fmtMoney(d.remaining_cents, d.currency, locale)}</td>
                  <td>
                    {fmtDate(d.payment_due, locale)} {d.overdue && <span className="badge red">{t("overdue")}</span>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card" style={{ marginTop: 16 }}>
        <div className="card-head">
          <h2>{t("partnerSettlements")}</h2>
        </div>
        <DealsTable deals={r.partner_deals ?? []} showPartner />
      </div>
    </>
  );
}

function TaskTable({ title, tasks, dateOf, red }: { title: string; tasks: Task[]; dateOf: (t: Task) => string | null; red?: boolean }) {
  const { locale } = useI18n();
  const fmt = useMinutes();
  return (
    <div className="card">
      <div className="card-head">
        <h2 style={red && tasks.length ? { color: "var(--red)" } : undefined}>{title}</h2>
        <span className="muted">{tasks.length}</span>
      </div>
      {tasks.length === 0 ? (
        <Empty>—</Empty>
      ) : (
        <table className="table">
          <tbody>
            {tasks.map((x) => (
              <tr key={x.id}>
                <td className="nowrap muted small">{fmtDate(dateOf(x), locale, { day: "numeric", month: "short" })}</td>
                <td>
                  <div className="strong">{x.title}</div>
                  <div className="small muted">
                    {x.project_name}
                    {x.assignee_name && ` · ${x.assignee_name}`}
                  </div>
                </td>
                <td className="num nowrap">{x.estimate_minutes ? fmt(x.estimate_minutes) : ""}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
