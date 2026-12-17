// Money, dates and durations as text in the reader's locale.
import { fromISO } from "./dates";

export function fmtMinutes(m: number, h = "h", min = "m"): string {
  const hours = Math.floor(m / 60);
  const rest = m % 60;
  if (hours === 0) return `${rest}${min}`;
  if (rest === 0) return `${hours}${h}`;
  return `${hours}${h} ${rest}${min}`;
}

export function fmtMoney(cents: number, currency: string, locale: string): string {
  try {
    return new Intl.NumberFormat(locale, {
      style: "currency",
      currency,
      maximumFractionDigits: cents % 100 === 0 ? 0 : 2,
    }).format(cents / 100);
  } catch {
    return `${(cents / 100).toFixed(2)} ${currency}`;
  }
}

export function fmtDate(s: string | null | undefined, locale: string, opts?: Intl.DateTimeFormatOptions): string {
  if (!s) return "—";
  return fromISO(s).toLocaleDateString(locale, opts ?? { day: "numeric", month: "short", year: "numeric" });
}

export function fmtDay(s: string, locale: string): string {
  return fromISO(s).toLocaleDateString(locale, { weekday: "short", day: "numeric", month: "short" });
}

export function fmtDateTime(iso: string, locale: string): string {
  return new Date(iso).toLocaleString(locale, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
}

export function fmtBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(0)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

/** Parses "1 250,50" or "1250.5" into cents. */
export function parseMoney(s: string): number | null {
  const clean = s.replace(/\s/g, "").replace(",", ".");
  if (clean === "") return 0;
  const n = Number(clean);
  if (!Number.isFinite(n) || n < 0) return null;
  return Math.round(n * 100);
}
