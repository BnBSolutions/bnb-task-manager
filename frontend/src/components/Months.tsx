import type { ReactNode } from "react";
import { useI18n } from "../i18n";
import { fromISO } from "../lib/dates";

/** One month of a recurring amount, as the API sends it. */
export interface MonthItem {
  period: string;
  paid: boolean;
  upcoming: boolean;
  payment_id?: number | null;
}

/** A row of month tiles marked paid or unpaid. With onPay, an unpaid month
 * gets a Paid button; with onUndo, a month paid by its own payment can be undone. */
export function Months<M extends MonthItem>({
  months,
  keyOf = (m) => m.period,
  detail,
  upcomingLabel,
  onPay,
  onUndo,
  busy,
  style,
}: {
  months: M[];
  keyOf?: (m: M) => string;
  detail?: (m: M) => ReactNode;
  upcomingLabel: (m: M) => ReactNode;
  onPay?: (m: M) => void;
  onUndo?: (paymentId: number) => void;
  busy?: boolean;
  style?: React.CSSProperties;
}) {
  const { t, locale } = useI18n();
  if (months.length === 0) return null;
  return (
    <div className="months" style={style}>
      {months.map((m) => (
        <div key={keyOf(m)} className={`month${m.paid ? " paid" : m.upcoming ? " upcoming" : " due"}`}>
          <div className="mname">{fromISO(m.period).toLocaleDateString(locale, { month: "long", year: "numeric" })}</div>
          {detail && <div className="small">{detail(m)}</div>}
          <div className="mstate">{m.paid ? `✓ ${t("paidLabel")}` : m.upcoming ? upcomingLabel(m) : t("unpaid")}</div>
          {onUndo && m.payment_id != null ? (
            <button className="btn sm ghost" onClick={() => onUndo(m.payment_id!)} disabled={busy}>
              {t("undo")}
            </button>
          ) : (
            onPay &&
            !m.paid && (
              <button className="btn sm primary" onClick={() => onPay(m)} disabled={busy}>
                {t("markPaid")}
              </button>
            )
          )}
        </div>
      ))}
    </div>
  );
}
