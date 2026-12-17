// What needs an answer: client task proposals (approve with time, day, price) and client questions.
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { Link } from "react-router-dom";
import { EstimateInput, Empty, ErrorText, Field, Loading } from "../components/ui";
import { useI18n } from "../i18n";
import { api } from "../lib/api";
import { fmtDateTime, parseMoney } from "../lib/format";
import { useInbox, useInvalidateWork, useSettings, useUpdateTask, useUsers } from "../lib/queries";
import type { Task } from "../lib/types";

export function InboxPage() {
  const { t, locale } = useI18n();
  const inbox = useInbox();
  const invalidate = useInvalidateWork();
  const resolve = useMutation({
    mutationFn: (id: number) => api.patch(`/api/messages/${id}`, { resolved: true }),
    onSuccess: invalidate,
  });
  if (!inbox.data) return <Loading />;
  const { proposals, questions } = inbox.data;
  return (
    <>
      <div className="page-head">
        <h1>{t("inbox")}</h1>
      </div>
      {proposals.length === 0 && questions.length === 0 && (
        <div className="card">
          <Empty>{t("inboxEmpty")}</Empty>
        </div>
      )}
      {proposals.length > 0 && (
        <>
          <h2 style={{ margin: "0 0 10px" }}>{t("proposals")}</h2>
          <div className="grid grid-2" style={{ marginBottom: 24 }}>
            {proposals.map((p) => (
              <Proposal key={p.id} task={p} />
            ))}
          </div>
        </>
      )}
      {questions.length > 0 && (
        <>
          <h2 style={{ margin: "0 0 10px" }}>{t("questions")}</h2>
          <div className="stack">
            {questions.map((m) => (
              <div key={m.id} className="card">
                <div className="row small muted" style={{ marginBottom: 6 }}>
                  <span className="badge amber">{m.author_name || t("fromClient")}</span>
                  <span className="strong" style={{ color: "var(--ink)" }}>
                    {m.project_name}
                  </span>
                  <span>{fmtDateTime(m.created_at, locale)}</span>
                </div>
                <div style={{ whiteSpace: "pre-wrap" }}>{m.body}</div>
                <div className="row" style={{ marginTop: 10 }}>
                  <Link className="btn sm primary" to={`/projects/${m.project_id}`}>
                    {t("goToProject")} →
                  </Link>
                  <button className="btn sm" onClick={() => resolve.mutate(m.id)}>
                    ✓ {t("markAnswered")}
                  </button>
                </div>
              </div>
            ))}
          </div>
        </>
      )}
    </>
  );
}

function Proposal({ task }: { task: Task }) {
  const { t } = useI18n();
  const users = useUsers();
  const settings = useSettings();
  const update = useUpdateTask();
  const [estimate, setEstimate] = useState(60);
  const [day, setDay] = useState("");
  const [assignee, setAssignee] = useState<number | "">("");
  const [price, setPrice] = useState("");
  const priceCents = parseMoney(price);
  const defaultAssignee = users.data?.find((u) => u.is_developer)?.id ?? "";
  return (
    <div className="card" style={{ borderColor: "var(--amber)" }}>
      <div className="row small muted" style={{ marginBottom: 6 }}>
        <span className="badge amber">{task.proposed_by ?? t("fromClient")}</span>
        <Link to={`/projects/${task.project_id}`} className="strong" style={{ color: "var(--ink)" }}>
          {task.project_name}
        </Link>
      </div>
      <h3 style={{ fontSize: 15 }}>{task.title}</h3>
      {task.description && <p style={{ whiteSpace: "pre-wrap", margin: "6px 0 0" }}>{task.description}</p>}
      <div className="form-grid" style={{ marginTop: 14 }}>
        <Field label={t("estimate")} full>
          <EstimateInput value={estimate} onChange={setEstimate} />
        </Field>
        <Field label={t("plannedDate")}>
          <input className="input" type="date" value={day || settings.data?.today || ""} onChange={(e) => setDay(e.target.value)} />
        </Field>
        <Field label={`${t("taskPrice")} (${task.currency})`} hint={t("taskPriceHint")}>
          <input className="input" inputMode="decimal" value={price} onChange={(e) => setPrice(e.target.value)} placeholder="0" />
        </Field>
        <Field label={t("assignee")}>
          <select className="input" value={assignee === "" ? defaultAssignee : assignee} onChange={(e) => setAssignee(e.target.value ? Number(e.target.value) : "")}>
            <option value="">{t("unassigned")}</option>
            {users.data?.map((u) => (
              <option key={u.id} value={u.id}>
                {u.name}
              </option>
            ))}
          </select>
        </Field>
      </div>
      <ErrorText error={update.error} />
      <div className="form-actions">
        <button className="btn danger" onClick={() => update.mutate({ id: task.id, patch: { status: "rejected" } })}>
          {t("reject")}
        </button>
        <button
          className="btn primary"
          disabled={update.isPending || priceCents === null}
          onClick={() => {
            const a = assignee === "" ? defaultAssignee : assignee;
            update.mutate({
              id: task.id,
              patch: {
                status: "todo",
                estimate_minutes: estimate,
                price_cents: priceCents ?? 0,
                planned_date: day || settings.data?.today || null,
                assignee_id: a === "" ? null : a,
              },
            });
          }}
        >
          ✓ {t("approve")}
        </button>
      </div>
    </div>
  );
}
