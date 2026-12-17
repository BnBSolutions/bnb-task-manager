// The account's own profile: contact details, password, Telegram notifications.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ErrorText, Field } from "../../components/ui";
import { useI18n } from "../../i18n";
import { api } from "../../lib/api";
import type { AccountMe } from "../../lib/types";

export function TelegramCard() {
  const { t } = useI18n();
  const link = useMutation({
    mutationFn: () => api.post<{ url: string }>("/api/account/telegram"),
    onSuccess: (r) => window.open(r.url, "_blank", "noopener"),
  });
  return (
    <div className="card row">
      <span>✈</span>
      <span className="strong">{t("portalTelegram")}</span>
      <span className="spacer" />
      <button className="btn primary sm" onClick={() => link.mutate()} disabled={link.isPending}>
        {t("telegramConnect")}
      </button>
      <ErrorText error={link.error} />
    </div>
  );
}

export function AccountProfile({ me }: { me: AccountMe }) {
  const { t } = useI18n();
  const qc = useQueryClient();
  const [f, setF] = useState({ name: me.name, company: me.company, country: me.country, email: me.email, phone: me.phone });
  const [pw, setPw] = useState({ current: "", next: "" });
  const [saved, setSaved] = useState(false);
  const refresh = () => qc.invalidateQueries({ queryKey: ["account"] });
  const save = useMutation({
    mutationFn: () => api.patch("/api/account/me", f),
    onSuccess: async () => {
      setSaved(true);
      await refresh();
    },
  });
  const changePw = useMutation({
    mutationFn: () => api.patch("/api/account/me", { current_password: pw.current, new_password: pw.next }),
    onSuccess: () => setPw({ current: "", next: "" }),
  });
  const tgLink = useMutation({
    mutationFn: () => api.post<{ url: string }>("/api/account/telegram"),
    onSuccess: (r) => window.open(r.url, "_blank", "noopener"),
  });
  const tgOff = useMutation({ mutationFn: () => api.del("/api/account/telegram"), onSuccess: refresh });
  const set = (k: keyof typeof f, v: string) => {
    setF((x) => ({ ...x, [k]: v }));
    setSaved(false);
  };
  return (
    <>
      <h1 style={{ marginBottom: 18 }}>{t("myProfile")}</h1>
      <form
        className="card"
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate();
        }}
      >
        <div className="form-grid">
          <Field label={t("name")}>
            <input className="input" value={f.name} onChange={(e) => set("name", e.target.value)} required />
          </Field>
          <Field label={t("company")}>
            <input className="input" value={f.company} onChange={(e) => set("company", e.target.value)} />
          </Field>
          <Field label={t("email")}>
            <input className="input" type="email" value={f.email} onChange={(e) => set("email", e.target.value)} required />
          </Field>
          <Field label={t("phone")}>
            <input className="input" value={f.phone} onChange={(e) => set("phone", e.target.value)} />
          </Field>
          <Field label={t("country")}>
            <input className="input" value={f.country} onChange={(e) => set("country", e.target.value)} />
          </Field>
        </div>
        <div className="small muted">{t("emailIsLogin")}</div>
        <ErrorText error={save.error} />
        <div className="form-actions" style={{ alignItems: "center" }}>
          {saved && <span className="badge green">✓ {t("saved")}</span>}
          <button className="btn primary" disabled={save.isPending}>
            {t("save")}
          </button>
        </div>
      </form>

      <div className="card">
        <div className="card-head">
          <h2>{t("telegram")}</h2>
          <span className="spacer" />
          <span className={`badge${me.telegram_linked ? " green" : ""}`}>{me.telegram_linked ? t("telegramLinked") : t("telegramNotLinked")}</span>
        </div>
        {me.telegram_allowed ? (
          <div className="row">
            <button className="btn primary" onClick={() => tgLink.mutate()} disabled={tgLink.isPending}>
              {t("telegramConnect")}
            </button>
            {me.telegram_linked && (
              <button className="btn" onClick={() => tgOff.mutate()}>
                {t("telegramDisconnect")}
              </button>
            )}
          </div>
        ) : (
          <p className="muted" style={{ margin: 0 }}>
            {t("telegramNotOffered")}
          </p>
        )}
        <ErrorText error={tgLink.error ?? tgOff.error} />
      </div>

      <form
        className="card"
        onSubmit={(e) => {
          e.preventDefault();
          changePw.mutate();
        }}
      >
        <div className="card-head">
          <h2>{t("changePassword")}</h2>
        </div>
        <div className="form-grid">
          <Field label={t("currentPassword")}>
            <input className="input" type="password" autoComplete="current-password" value={pw.current} onChange={(e) => setPw({ ...pw, current: e.target.value })} required />
          </Field>
          <Field label={t("newPassword")}>
            <input className="input" type="password" autoComplete="new-password" value={pw.next} onChange={(e) => setPw({ ...pw, next: e.target.value })} required minLength={8} />
          </Field>
        </div>
        <ErrorText error={changePw.error} />
        <div className="form-actions" style={{ alignItems: "center" }}>
          {changePw.isSuccess && <span className="badge green">✓ {t("saved")}</span>}
          <button className="btn primary" disabled={changePw.isPending || pw.next.length < 8}>
            {t("save")}
          </button>
        </div>
      </form>
    </>
  );
}

/** The page an invite link opens: the person picks their password. */
