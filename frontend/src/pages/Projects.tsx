// Project list with stage, progress, deadline (late badge), price and what is still owed.
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { ProjectForm } from "../components/ProjectForm";
import { Empty, Loading, ProgressBar, StageBadge, useKinds } from "../components/ui";
import { useI18n } from "../i18n";
import { fmtDate, fmtMoney } from "../lib/format";
import { useProjects } from "../lib/queries";
import type { ProjectStatus } from "../lib/types";

export function ProjectsPage() {
  const { t, locale } = useI18n();
  const projects = useProjects();
  const navigate = useNavigate();
  const [creating, setCreating] = useState(false);
  const [filter, setFilter] = useState<ProjectStatus | "all">("active");
  const [q, setQ] = useState("");
  const kinds = useKinds();
  if (!projects.data) return <Loading />;
  const needle = q.trim().toLowerCase();
  const list = projects.data.filter(
    (p) =>
      (filter === "all" || p.status === filter) &&
      (!needle || p.name.toLowerCase().includes(needle) || (p.client_name ?? "").toLowerCase().includes(needle)),
  );
  return (
    <>
      <div className="page-head">
        <h1>{t("projects")}</h1>
        <div className="seg">
          {(["active", "paused", "done", "all"] as const).map((s) => (
            <button key={s} className={filter === s ? "on" : ""} onClick={() => setFilter(s)}>
              {s === "all" ? t("all") : t(`pstatus_${s}`)}
            </button>
          ))}
        </div>
        <span className="spacer" />
        <input className="input" style={{ width: 220 }} placeholder={t("search")} value={q} onChange={(e) => setQ(e.target.value)} />
        <button className="btn primary" onClick={() => setCreating(true)}>
          + {t("newProject")}
        </button>
      </div>
      <div className="card" style={{ padding: 0 }}>
        {list.length === 0 ? (
          <Empty>{t("noProjects")}</Empty>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>{t("projectName")}</th>
                <th>{t("clientOrPartner")}</th>
                <th>{t("stage")}</th>
                <th style={{ width: 170 }}>{t("progress")}</th>
                <th>{t("deadline")}</th>
                <th className="num">{t("price")}</th>
                <th className="num">{t("remaining")}</th>
              </tr>
            </thead>
            <tbody>
              {list.map((p) => (
                <tr key={p.id} className="click" onClick={() => navigate(`/projects/${p.id}`)}>
                  <td>
                    <div className="strong">
                      {p.name}
                      {p.own_product && <span className="badge dark" style={{ marginLeft: 6 }}>{t("ownProduct")}</span>}
                    </div>
                    <div className="row small muted" style={{ gap: 6 }}>
                      {kinds(p.kinds)}
                      {p.country && ` · ${p.country}`}
                      {p.late_tasks > 0 && <span className="badge red">{p.late_tasks} {t("late")}</span>}
                      {p.open_questions + p.proposals > 0 && <span className="badge amber">✉ {p.open_questions + p.proposals}</span>}
                    </div>
                  </td>
                  <td>{p.client_name ?? <span className="muted">{p.own_product ? "—" : t("noClient")}</span>}</td>
                  <td>
                    <StageBadge stage={p.stage} />
                  </td>
                  <td>
                    <div className="row">
                      <div style={{ flex: 1 }}>
                        <ProgressBar value={p.progress} />
                      </div>
                      <span className="small strong" style={{ width: 34, textAlign: "right" }}>
                        {p.progress}%
                      </span>
                    </div>
                  </td>
                  <td className="nowrap">
                    {p.deadline ? fmtDate(p.deadline, locale) : <span className="muted">{t("noDeadline")}</span>}
                    {p.late && (
                      <div style={{ marginTop: 4 }}>
                        <span className="badge red">{t("projectLate")}</span>
                      </div>
                    )}
                  </td>
                  <td className="num nowrap">
                    {p.price_cents > 0 && <div>{fmtMoney(p.price_cents, p.currency, locale)}</div>}
                    {p.monthly_cents > 0 && <div className={p.price_cents > 0 ? "small muted" : ""}>{`${fmtMoney(p.monthly_cents, p.currency, locale)}${t("perMonth")}`}</div>}
                  </td>
                  <td className="num nowrap">
                    {p.remaining_cents > 0 ? (
                      <span className={p.overdue ? "badge red" : ""}>
                        {fmtMoney(p.remaining_cents, p.currency, locale)}
                      </span>
                    ) : (
                      <span className="badge green">✓</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
      {creating && <ProjectForm onClose={() => setCreating(false)} />}
    </>
  );
}
