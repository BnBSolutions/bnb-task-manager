// Every deal with one partner on its profile page, and the form to add one (once or monthly, with or without a project).
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { useI18n } from "../i18n";
import { api } from "../lib/api";
import { parseMoney } from "../lib/format";
import { useInvalidateWork, useProjects, useSettings } from "../lib/queries";
import type { Deal, DealMode, DealRecurrence } from "../lib/types";
import { Empty, ErrorText, Field } from "./ui";
import { DealCard, monthOf } from "./Partners";

/** Every deal with one partner, and a form for a new one: on a project or on
 * its own, once or every month ("we receive 100 USD a month"). */
export function PartnerDeals({ partnerId, deals }: { partnerId: number; deals: Deal[] }) {
  const { t } = useI18n();
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const projects = useProjects();
  const [f, setF] = useState({
    project: 0,
    mode: "receive" as DealMode,
    recurrence: "monthly" as DealRecurrence,
    amount: "",
    percent: "",
    currency: "EUR",
    start: "",
    end: "",
    note: "",
  });
  const project = projects.data?.find((p) => p.id === f.project);
  const mode = !project && f.mode === "percent" ? "receive" : f.mode;
  const monthly = mode !== "percent" && f.recurrence === "monthly";
  const start = f.start || monthOf(settings.data?.today);
  const cents = parseMoney(f.amount);
  const pct = Number(f.percent.replace(",", "."));
  const currencyOk = !!project || /^[A-Za-z]{3}$/.test(f.currency.trim());
  const valid = currencyOk && (mode === "percent" ? pct > 0 && pct <= 100 : !!cents) && (!monthly || !!start);
  const add = useMutation({
    mutationFn: () =>
      api.post("/api/deals", {
        partner_id: partnerId,
        project_id: project?.id ?? null,
        mode,
        recurrence: monthly ? "monthly" : "once",
        amount_cents: mode === "percent" ? 0 : cents,
        percent: mode === "percent" ? pct : 0,
        currency: project ? null : f.currency.trim().toUpperCase(),
        start_month: monthly ? start : null,
        end_month: monthly && f.end ? f.end : null,
        note: f.note,
      }),
    onSuccess: async () => {
      setF({ ...f, amount: "", percent: "", end: "", note: "" });
      await invalidate();
    },
  });

  return (
    <div className="stack" style={{ gap: 12 }}>
      {deals.length === 0 ? (
        <Empty>{t("noPartnerDeals")}</Empty>
      ) : (
        deals.map((d) => <DealCard key={d.id} deal={d} />)
      )}
      <form
        className="deal"
        onSubmit={(e) => {
          e.preventDefault();
          if (valid) add.mutate();
        }}
      >
        <div className="strong" style={{ marginBottom: 4 }}>
          {t("addPartnerDeal")}
        </div>
        <div className="small muted" style={{ marginBottom: 10 }}>
          {t("partnerDealHint")}
        </div>
        <div className="form-grid" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(140px, 1fr))", alignItems: "end" }}>
          <Field label={t("projectOptional")}>
            <select className="input" value={f.project} onChange={(e) => setF({ ...f, project: Number(e.target.value) })}>
              <option value={0}>— {t("generalDeal")} —</option>
              {(projects.data ?? []).map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t("kind")}>
            <select className="input" value={mode} onChange={(e) => setF({ ...f, mode: e.target.value as DealMode })}>
              {(["receive", "owe", "percent"] as const)
                .filter((m) => m !== "percent" || project)
                .map((m) => (
                  <option key={m} value={m}>
                    {t(`dealMode_${m}`)}
                  </option>
                ))}
            </select>
          </Field>
          {mode !== "percent" && (
            <Field label={t("repeat")}>
              <select className="input" value={f.recurrence} onChange={(e) => setF({ ...f, recurrence: e.target.value as DealRecurrence })}>
                <option value="monthly">{t("monthly")}</option>
                <option value="once">{t("once")}</option>
              </select>
            </Field>
          )}
          {mode === "percent" ? (
            <Field label={`${t("percent")} (%)`}>
              <input className="input" inputMode="decimal" value={f.percent} onChange={(e) => setF({ ...f, percent: e.target.value })} placeholder="30" />
            </Field>
          ) : (
            <Field label={`${t("amount")}${monthly ? ` ${t("perMonth")}` : ""}${project ? ` (${project.currency})` : ""}`}>
              <input className="input" inputMode="decimal" value={f.amount} onChange={(e) => setF({ ...f, amount: e.target.value })} placeholder="100" />
            </Field>
          )}
          {!project && (
            <Field label={t("currency")}>
              <input className="input" value={f.currency} maxLength={3} onChange={(e) => setF({ ...f, currency: e.target.value.toUpperCase() })} />
            </Field>
          )}
          {monthly && (
            <>
              <Field label={t("firstMonth")}>
                <input className="input" type="month" value={start} onChange={(e) => setF({ ...f, start: e.target.value })} />
              </Field>
              <Field label={t("lastMonth")}>
                <input className="input" type="month" value={f.end} onChange={(e) => setF({ ...f, end: e.target.value })} />
              </Field>
            </>
          )}
          <Field label={t("note")}>
            <input className="input" value={f.note} onChange={(e) => setF({ ...f, note: e.target.value })} />
          </Field>
          <button className="btn primary" disabled={!valid || add.isPending}>
            {t("add")}
          </button>
        </div>
        <ErrorText error={add.error} />
      </form>
    </div>
  );
}
