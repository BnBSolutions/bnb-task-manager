// Partner deals on a project (revenue split, amounts to receive or pay) and the deal card with its settlements.
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { Link } from "react-router-dom";
import { useI18n } from "../i18n";
import { api } from "../lib/api";
import { fmtDate, fmtMoney, parseMoney } from "../lib/format";
import { fromISO } from "../lib/dates";
import { useClients, useInvalidateWork, useSettings } from "../lib/queries";
import type { Deal, DealMode, DealRecurrence, ProjectDetail } from "../lib/types";
import { Months } from "./Months";
import { Empty, ErrorText, Field } from "./ui";

/** What the deal's terms are, in words: "15 000 €" or "30% of 4 000 € received". */
export function useDealTerms() {
  const { t, locale } = useI18n();
  return (d: Deal) =>
    d.mode === "percent"
      ? t("percentOfPaid", { p: d.percent, sum: fmtMoney(d.project_paid_cents, d.currency, locale) })
      : fmtMoney(d.amount_cents, d.currency, locale) + (d.recurrence === "monthly" ? t("perMonth") : "");
}

/** The first day of the month of a date, as YYYY-MM. */
export const monthOf = (date?: string) => (date ?? "").slice(0, 7);

/** Partners of one project: who gets or pays what, and what is settled. */
export function ProjectPartners({ detail }: { detail: ProjectDetail }) {
  const { t, locale } = useI18n();
  const p = detail.project;
  const clients = useClients();
  const invalidate = useInvalidateWork();
  const partners = (clients.data ?? []).filter((c) => c.kind === "partner");
  const free = partners.filter((c) => !detail.deals.some((d) => d.partner_id === c.id && d.recurrence === "once"));
  const referrer = clients.data?.find((c) => c.id === p.client_id)?.referred_by ?? null;
  const suggested = free.find((c) => c.id === referrer)?.id ?? free[0]?.id ?? 0;

  const settings = useSettings();
  const [f, setF] = useState({ partner: 0, mode: "percent" as DealMode, recurrence: "once" as DealRecurrence, start: "", amount: "", percent: "", note: "" });
  const partnerId = f.partner || suggested;
  const monthly = f.mode !== "percent" && f.recurrence === "monthly";
  const start = f.start || monthOf(settings.data?.today);
  const cents = parseMoney(f.amount);
  const pct = Number(f.percent.replace(",", "."));
  const valid = partnerId > 0 && (f.mode === "percent" ? pct > 0 && pct <= 100 : !!cents);
  const add = useMutation({
    mutationFn: () =>
      api.post(`/api/projects/${p.id}/deals`, {
        partner_id: partnerId,
        mode: f.mode,
        amount_cents: f.mode === "percent" ? 0 : cents,
        percent: f.mode === "percent" ? pct : 0,
        recurrence: monthly ? "monthly" : "once",
        start_month: monthly ? start : null,
        note: f.note,
      }),
    onSuccess: async () => {
      setF({ ...f, partner: 0, amount: "", percent: "", note: "" });
      await invalidate();
    },
  });

  const shares = detail.deals.filter((d) => d.mode === "percent");
  const partnerShare = shares.reduce((s, d) => s + d.percent, 0);

  return (
    <div className="stack" style={{ gap: 16 }}>
      {shares.length > 0 && (
        <div className="card">
          <div className="card-head">
            <h2>{t("revenueSplit")}</h2>
          </div>
          <div className="split">
            {partnerShare < 100 && (
              <div className="seg-us" style={{ flex: 100 - partnerShare }}>
                {t("us")} · {round(100 - partnerShare)}%
              </div>
            )}
            {shares.map((d) => (
              <div key={d.id} className="seg-partner" style={{ flex: d.percent }}>
                {d.partner_name} · {d.percent}%
              </div>
            ))}
          </div>
          {partnerShare > 100 && <div className="error-text" style={{ marginTop: 8 }}>{t("splitOver100")}</div>}
          <div className="small muted" style={{ marginTop: 8 }}>
            {t("paid")}: {fmtMoney(p.paid_cents, p.currency, locale)}
            {shares.map((d) => ` · ${d.partner_name}: ${fmtMoney(d.due_cents, d.currency, locale)}`)}
            {partnerShare < 100 &&
              ` · ${t("us")}: ${fmtMoney(p.paid_cents - shares.reduce((s, d) => s + d.due_cents, 0), p.currency, locale)}`}
          </div>
        </div>
      )}

      <div className="card">
        <div className="card-head">
          <h2>{t("tabPartners")}</h2>
        </div>
        {detail.deals.length === 0 ? (
          <Empty>{t("noDeals")}</Empty>
        ) : (
          <div className="stack" style={{ gap: 12 }}>
            {detail.deals.map((d) => (
              <DealCard key={d.id} deal={d} showPartner />
            ))}
          </div>
        )}
      </div>

      <form
        className="card"
        onSubmit={(e) => {
          e.preventDefault();
          if (valid) add.mutate();
        }}
      >
        <div className="card-head">
          <h2>{t("addDeal")}</h2>
        </div>
        {partners.length === 0 ? (
          <div className="muted">
            {t("noPartnersYet")} <Link to="/clients">→</Link>
          </div>
        ) : (
          <div className="form-grid" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(130px, 1fr))", alignItems: "end" }}>
            <Field label={t("partner")}>
              <select className="input" value={partnerId} onChange={(e) => setF({ ...f, partner: Number(e.target.value) })}>
                {free.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                    {c.partner_type ? ` (${t(`partnerType_${c.partner_type}`)})` : ""}
                    {c.id === referrer ? ` · ${t("referredBy")}` : ""}
                  </option>
                ))}
              </select>
            </Field>
            <Field label={t("kind")}>
              <select className="input" value={f.mode} onChange={(e) => setF({ ...f, mode: e.target.value as DealMode })}>
                {(["percent", "receive", "owe"] as const).map((m) => (
                  <option key={m} value={m}>
                    {t(`dealMode_${m}`)}
                  </option>
                ))}
              </select>
            </Field>
            {f.mode === "percent" ? (
              <Field label={`${t("percent")} (%)`}>
                <input className="input" inputMode="decimal" value={f.percent} onChange={(e) => setF({ ...f, percent: e.target.value })} placeholder="30" />
              </Field>
            ) : (
              <Field label={`${t("amount")} (${p.currency})`}>
                <input className="input" inputMode="decimal" value={f.amount} onChange={(e) => setF({ ...f, amount: e.target.value })} />
              </Field>
            )}
            {f.mode !== "percent" && (
              <Field label={t("repeat")}>
                <select className="input" value={f.recurrence} onChange={(e) => setF({ ...f, recurrence: e.target.value as DealRecurrence })}>
                  <option value="once">{t("once")}</option>
                  <option value="monthly">{t("monthly")}</option>
                </select>
              </Field>
            )}
            {monthly && (
              <Field label={t("firstMonth")}>
                <input className="input" type="month" value={start} onChange={(e) => setF({ ...f, start: e.target.value })} />
              </Field>
            )}
            <Field label={t("note")}>
              <input className="input" value={f.note} onChange={(e) => setF({ ...f, note: e.target.value })} />
            </Field>
            <button className="btn primary" disabled={!valid || add.isPending || free.length === 0}>
              {t("add")}
            </button>
          </div>
        )}
        <ErrorText error={add.error} />
      </form>
    </div>
  );
}

function round(n: number) {
  return Math.round(n * 100) / 100;
}

/** One deal with what is due and settled; showPartner names the partner, else the project. */
export function DealCard({ deal: d, showPartner }: { deal: Deal; showPartner?: boolean }) {
  const { t, locale } = useI18n();
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const terms = useDealTerms();
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState("");
  const cents = parseMoney(amount);
  const money = (c: number) => fmtMoney(c, d.currency, locale);
  const pay = useMutation({
    mutationFn: () => api.post(`/api/deals/${d.id}/payments`, { amount_cents: cents, paid_on: date || settings.data?.today }),
    onSuccess: async () => {
      setAmount("");
      await invalidate();
    },
  });
  const delPay = useMutation({ mutationFn: (id: number) => api.del(`/api/deal-payments/${id}`), onSuccess: invalidate });
  const payMonth = useMutation({
    mutationFn: (period: string) =>
      api.post(`/api/deals/${d.id}/payments`, { amount_cents: d.amount_cents, period, paid_on: settings.data?.today }),
    onSuccess: invalidate,
  });
  const del = useMutation({ mutationFn: () => api.del(`/api/deals/${d.id}`), onSuccess: invalidate });
  const receive = d.mode === "receive";
  return (
    <div className="deal">
      <div className="row" style={{ flexWrap: "wrap" }}>
        {showPartner ? (
          <>
            <span className="strong">{d.partner_name}</span>
            {d.partner_type && <span className="badge">{t(`partnerType_${d.partner_type}`)}</span>}
          </>
        ) : d.project_id !== null ? (
          <Link to={`/projects/${d.project_id}`} className="strong">
            {d.project_name}
          </Link>
        ) : (
          <span className="strong">{t("generalDeal")}</span>
        )}
        {d.recurrence === "monthly" && <span className="badge">{t("monthly")}</span>}
        <span className={`badge ${receive ? "green" : "dark"}`}>{t(`dealMode_${d.mode}`)}</span>
        <span className="muted">{terms(d)}</span>
        {d.note && <span className="muted small">· {d.note}</span>}
        <span className="spacer" />
        <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && del.mutate()}>
          ✕
        </button>
      </div>
      <div className="deal-sums">
        <div>
          <div className="l">{receive ? t("toReceive") : t("toPay")}</div>
          <div className="v">{money(d.due_cents)}</div>
        </div>
        <div>
          <div className="l">{receive ? t("dealReceivedLabel") : t("dealPaidLabel")}</div>
          <div className="v">{money(d.paid_cents)}</div>
        </div>
        <div>
          <div className="l">{t("remaining")}</div>
          <div className="v">
            {d.remaining_cents > 0 ? (
              <span className={receive ? "" : "amber-text"}>{money(d.remaining_cents)}</span>
            ) : (
              <span className="badge green">✓ {t("settled")}</span>
            )}
          </div>
        </div>
      </div>
      <Months
        months={d.months}
        style={{ marginTop: 8 }}
        upcomingLabel={() => money(d.amount_cents)}
        onPay={(m) => payMonth.mutate(m.period)}
        onUndo={(id) => delPay.mutate(id)}
        busy={payMonth.isPending || delPay.isPending}
      />
      {d.payments.length > 0 && (
        <table className="table" style={{ marginTop: 6 }}>
          <tbody>
            {d.payments.map((x) => (
              <tr key={x.id}>
                <td className="nowrap small">{fmtDate(x.paid_on, locale)}</td>
                <td className="muted small">
                  {x.period && (
                    <span className="badge" style={{ marginRight: 6 }}>
                      {fromISO(x.period).toLocaleDateString(locale, { month: "long", year: "numeric" })}
                    </span>
                  )}
                  {x.note}
                </td>
                <td className="num nowrap">{money(x.amount_cents)}</td>
                <td style={{ width: 40 }}>
                  <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && delPay.mutate(x.id)}>
                    ✕
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <form
        className="row"
        style={{ marginTop: 8 }}
        onSubmit={(e) => {
          e.preventDefault();
          if (cents) pay.mutate();
        }}
      >
        <input
          className="input"
          style={{ maxWidth: 140 }}
          inputMode="decimal"
          placeholder={`${t("amount")} (${d.currency})`}
          value={amount}
          onChange={(e) => setAmount(e.target.value)}
        />
        <input className="input" style={{ maxWidth: 160 }} type="date" value={date || settings.data?.today || ""} onChange={(e) => setDate(e.target.value)} />
        <button className="btn sm" disabled={!cents || pay.isPending}>
          {t("recordPayment")}
        </button>
        {d.remaining_cents > 0 && (
          <button type="button" className="btn sm ghost" onClick={() => setAmount(String(d.remaining_cents / 100))}>
            = {money(d.remaining_cents)}
          </button>
        )}
      </form>
      <ErrorText error={pay.error ?? del.error ?? delPay.error ?? payMonth.error} />
    </div>
  );
}

/** A compact list of deals, for a partner's page or the report. */
export function DealsTable({ deals, showPartner }: { deals: Deal[]; showPartner?: boolean }) {
  const { t, locale } = useI18n();
  const terms = useDealTerms();
  if (deals.length === 0) return <Empty>{t("noDeals")}</Empty>;
  return (
    <table className="table">
      <thead>
        <tr>
          <th>{t("projectName")}</th>
          {showPartner && <th>{t("partner")}</th>}
          <th>{t("kind")}</th>
          <th className="num">{t("toReceive")}</th>
          <th className="num">{t("toPay")}</th>
        </tr>
      </thead>
      <tbody>
        {deals.map((d) => (
          <tr key={d.id}>
            <td>
              {d.project_id !== null ? (
                <Link to={`/projects/${d.project_id}`} className="strong">
                  {d.project_name}
                </Link>
              ) : (
                <span className="strong">{t("generalDeal")}</span>
              )}
              {d.own_product && <span className="badge" style={{ marginLeft: 6 }}>{t("ownProduct")}</span>}
            </td>
            {showPartner && <td>{d.partner_name}</td>}
            <td className="small">
              {t(`dealMode_${d.mode}`)} · <span className="muted">{terms(d)}</span>
            </td>
            <td className="num nowrap">{d.mode === "receive" && d.remaining_cents > 0 ? fmtMoney(d.remaining_cents, d.currency, locale) : "—"}</td>
            <td className="num nowrap">{d.mode !== "receive" && d.remaining_cents > 0 ? fmtMoney(d.remaining_cents, d.currency, locale) : "—"}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
