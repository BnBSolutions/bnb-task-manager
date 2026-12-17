// Login for everyone: admins go to the app, clients and partners to their account.
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { ErrorText, Field, Logo } from "../components/ui";
import { LANGS, useI18n } from "../i18n";
import { api } from "../lib/api";
import { useAuth } from "../lib/auth";

export function LoginPage() {
  const { t, lang, setLang } = useI18n();
  const { refresh } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const login = useMutation({
    mutationFn: () => api.post<{ account?: boolean }>("/api/auth/login", { email, password }),
    // Clients and partners log in here too, and go to their own account.
    onSuccess: (r) => (r.account ? window.location.assign("/account") : refresh()),
  });
  return (
    <div className="login-wrap">
      <form
        className="login-card stack"
        style={{ gap: 16 }}
        onSubmit={(e) => {
          e.preventDefault();
          login.mutate();
        }}
      >
        <div className="row">
          <Logo size={1.2} />
          <span className="spacer" />
          <div className="seg">
            {LANGS.map((l) => (
              <button type="button" key={l.code} className={lang === l.code ? "on" : ""} onClick={() => setLang(l.code)}>
                {l.label}
              </button>
            ))}
          </div>
        </div>
        <h2>{t("loginTitle")}</h2>
        <Field label={t("email")}>
          <input className="input" type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} required autoFocus />
        </Field>
        <Field label={t("password")}>
          <input
            className="input"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </Field>
        <ErrorText error={login.error} />
        <button className="btn primary" style={{ height: 40 }} disabled={login.isPending}>
          {t("login")}
        </button>
      </form>
    </div>
  );
}
