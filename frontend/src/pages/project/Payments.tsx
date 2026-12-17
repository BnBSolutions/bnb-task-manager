// Project money: payments received, extra work (priced tasks), monthly charges and months.
import { useMutation } from "@tanstack/react-query";
import { Fragment, useState } from "react";
import { Months } from "../../components/Months";
import { Empty, ErrorText, Field } from "../../components/ui";
import { useI18n } from "../../i18n";
import { api } from "../../lib/api";
import { fmtDate, fmtMoney, parseMoney } from "../../lib/format";
import { useInvalidateWork, useSettings } from "../../lib/queries";
import { type ProjectDetail } from "../../lib/types";

export function PaymentsTab({ detail }: { detail: ProjectDetail }) {
  const { t, locale, lang } = useI18n();
  const p = detail.project;
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const [amount, setAmount] = useState("");
  const [kind, setKind] = useState<"advance" | "payment">(detail.payments.length ? "payment" : "advance");
  const [date, setDate] = useState("");
  const [note, setNote] = useState("");
  const cents = parseMoney(amount);
  const add = useMutation({
    mutationFn: () => api.post(`/api/projects/${p.id}/payments`, { kind, amount_cents: cents, paid_on: date || settings.data?.today, note }),
    onSuccess: async () => {
      setAmount("");
      setNote("");
      setKind("payment");
      await invalidate();
    },
  });
  const del = useMutation({ mutationFn: (pid: number) => api.del(`/api/payments/${pid}`), onSuccess: invalidate });
  return (
    <div className="grid grid-2">
      <div className="card">
        <div className="card-head">
          <h2>{t("tabPayments")}</h2>
          <span className="spacer" />
          <a className="btn sm" href={`/api/projects/${p.id}/money.pdf?lang=${lang}`} download>
            ⬇ {t("moneyPdf")}
          </a>
        </div>
        {detail.payments.length === 0 ? (
          <Empty>{t("noPayments")}</Empty>
        ) : (
          <table className="table">
            <tbody>
              {detail.payments.map((x) => (
                <tr key={x.id}>
                  <td className="nowrap">{fmtDate(x.paid_on, locale)}</td>
                  <td>
                    <span className={`badge${x.kind === "advance" ? " dark" : ""}`}>{t(`pay_${x.kind}`)}</span>
                  </td>
                  <td className="muted">{x.note}</td>
                  <td className="num strong nowrap">{fmtMoney(x.amount_cents, p.currency, locale)}</td>
                  <td style={{ width: 40 }}>
                    <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && del.mutate(x.id)}>
                      ✕
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <div className="row" style={{ marginTop: 14, paddingTop: 12, borderTop: "1px solid var(--line)" }}>
          <span className="muted">{t("paid")}</span>
          <span className="strong">{fmtMoney(p.paid_cents, p.currency, locale)}</span>
          <span className="spacer" />
          <span className="muted">{t("remaining")}</span>
          <span className={`strong${p.remaining_cents > 0 ? "" : " badge green"}`}>{fmtMoney(p.remaining_cents, p.currency, locale)}</span>
        </div>
      </div>
      <form
        className="card"
        onSubmit={(e) => {
          e.preventDefault();
          add.mutate();
        }}
      >
        <div className="card-head">
          <h2>{t("addPayment")}</h2>
        </div>
        <div className="form-grid">
          <Field label={`${t("amount")} (${p.currency})`}>
            <input className="input" inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} required />
          </Field>
          <Field label={t("kind")}>
            <select className="input" value={kind} onChange={(e) => setKind(e.target.value as "advance" | "payment")}>
              <option value="advance">{t("pay_advance")}</option>
              <option value="payment">{t("pay_payment")}</option>
            </select>
          </Field>
          <Field label={t("date")}>
            <input className="input" type="date" value={date || settings.data?.today || ""} onChange={(e) => setDate(e.target.value)} />
          </Field>
          <Field label={t("note")}>
            <input className="input" value={note} onChange={(e) => setNote(e.target.value)} />
          </Field>
        </div>
        <ErrorText error={add.error} />
        <div className="form-actions">
          <button className="btn primary" disabled={!cents || add.isPending}>
            {t("add")}
          </button>
        </div>
      </form>
    </div>
  );
}

export function ChargesCard({ detail }: { detail: ProjectDetail }) {
  const { t, locale } = useI18n();
  const p = detail.project;
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const today = settings.data?.today ?? "";
  const empty = { name: "", amount: "", start: "", day: 1, end: "" };
  const [f, setF] = useState(empty);
  const cents = parseMoney(f.amount);
  const add = useMutation({
    mutationFn: () =>
      api.post(`/api/projects/${p.id}/charges`, {
        name: f.name.trim(),
        amount_cents: cents,
        start_date: f.start || today,
        billing_day: f.day,
        end_date: f.end || null,
      }),
    onSuccess: async () => {
      setF(empty);
      await invalidate();
    },
  });
  const stop = useMutation({
    mutationFn: (id: number) => api.patch(`/api/charges/${id}`, { end_date: today }),
    onSuccess: invalidate,
  });
  const del = useMutation({ mutationFn: (id: number) => api.del(`/api/charges/${id}`), onSuccess: invalidate });
  const pay = useMutation({
    mutationFn: ({ charge, period }: { charge: number; period: string }) => api.post(`/api/charges/${charge}/pay`, { period }),
    onSuccess: invalidate,
  });
  const unpay = useMutation({ mutationFn: (paymentId: number) => api.del(`/api/payments/${paymentId}`), onSuccess: invalidate });
  return (
    <div className="card" style={{ marginTop: 16 }}>
      <div className="card-head">
        <h2>{t("monthlyCharges")}</h2>
        <span className="spacer" />
        {p.monthly_cents > 0 && (
          <span className="badge dark">
            {t("monthlyTotal")}: {fmtMoney(p.monthly_cents, p.currency, locale)}
          </span>
        )}
      </div>
      {detail.charges.length === 0 ? (
        <div className="muted small" style={{ padding: "4px 0 12px" }}>
          {t("noCharges")}
        </div>
      ) : (
        <table className="table" style={{ marginBottom: 14 }}>
          <tbody>
            {detail.charges.map((c) => {
              const ended = c.end_date !== null && c.end_date < today;
              const months = detail.months.filter((m) => m.charge_id === c.id).reverse();
              return (
                <Fragment key={c.id}>
                <tr style={ended ? { opacity: 0.55 } : undefined}>
                  <td className="strong">{c.name}</td>
                  <td className="num strong nowrap">
                    {fmtMoney(c.amount_cents, p.currency, locale)}
                    {t("perMonth")}
                  </td>
                  <td className="small muted">
                    {t("billingDay")}: {c.billing_day} · {fmtDate(c.start_date, locale)} → {c.end_date ? fmtDate(c.end_date, locale) : "…"}
                  </td>
                  <td className="nowrap" style={{ width: 1 }}>
                    {ended ? (
                      <span className="badge">{t("stopped")}</span>
                    ) : (
                      c.end_date === null && (
                        <button className="btn sm" onClick={() => stop.mutate(c.id)}>
                          {t("revoke")}
                        </button>
                      )
                    )}
                    <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && del.mutate(c.id)}>
                      ✕
                    </button>
                  </td>
                </tr>
                {months.length > 0 && (
                  <tr>
                    <td colSpan={4} style={{ paddingTop: 0 }}>
                      <Months
                        months={months}
                        upcomingLabel={(m) => fmtDate(m.period, locale, { day: "numeric", month: "short" })}
                        onPay={(m) => pay.mutate({ charge: c.id, period: m.period })}
                        onUndo={(id) => unpay.mutate(id)}
                        busy={pay.isPending || unpay.isPending}
                      />
                    </td>
                  </tr>
                )}
                </Fragment>
              );
            })}
          </tbody>
        </table>
      )}
      <form
        className="form-grid"
        style={{ gridTemplateColumns: "2fr 1fr 1fr 0.7fr 1fr auto", alignItems: "end", borderTop: "1px solid var(--line)", paddingTop: 14 }}
        onSubmit={(e) => {
          e.preventDefault();
          add.mutate();
        }}
      >
        <Field label={t("chargeName")}>
          <input className="input" value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} required />
        </Field>
        <Field label={`${t("amount")} (${p.currency})`}>
          <input className="input" inputMode="decimal" value={f.amount} onChange={(e) => setF({ ...f, amount: e.target.value })} required />
        </Field>
        <Field label={t("billingStart")}>
          <input className="input" type="date" value={f.start || today} onChange={(e) => setF({ ...f, start: e.target.value })} />
        </Field>
        <Field label={t("billingDay")}>
          <select className="input" value={f.day} onChange={(e) => setF({ ...f, day: Number(e.target.value) })}>
            {Array.from({ length: 28 }, (_, i) => i + 1).map((d) => (
              <option key={d} value={d}>
                {d}
              </option>
            ))}
          </select>
        </Field>
        <Field label={t("endDate")}>
          <input className="input" type="date" value={f.end} onChange={(e) => setF({ ...f, end: e.target.value })} />
        </Field>
        <button className="btn primary" disabled={!cents || !f.name.trim() || add.isPending}>
          {t("add")}
        </button>
      </form>
      <ErrorText error={add.error ?? stop.error ?? pay.error ?? unpay.error} />
    </div>
  );
}

/** Priced tasks: extra work billed on top of the project price once done. */
export function ExtrasCard({ detail, onOpen }: { detail: ProjectDetail; onOpen: (taskId: number) => void }) {
  const { t, locale } = useI18n();
  const p = detail.project;
  const extras = detail.tasks.filter((x) => x.price_cents > 0 && x.status !== "proposed" && x.status !== "rejected");
  if (extras.length === 0) return null;
  return (
    <div className="card" style={{ marginTop: 16 }}>
      <div className="card-head">
        <h2>{t("extraWork")}</h2>
        <span className="spacer" />
        <span className="badge dark">{fmtMoney(p.extras_cents, p.currency, locale)}</span>
      </div>
      <table className="table">
        <tbody>
          {extras.map((x) => (
            <tr key={x.id} className="click" onClick={() => onOpen(x.id)}>
              <td className="strong">{x.title}</td>
              <td>
                {x.status === "done" ? (
                  <span className="badge green">✓ {t("extraBilled")}</span>
                ) : (
                  <span className="badge">{t("extraPending")}</span>
                )}
              </td>
              <td className="num strong nowrap">{fmtMoney(x.price_cents, p.currency, locale)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="small muted" style={{ marginTop: 8 }}>
        {t("taskPriceHint")}
      </div>
    </div>
  );
}
