// Accepting an invite (choosing a password) and the notice for old passwordless links.
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ErrorText, Field, Loading, Logo } from "../../components/ui";
import { useI18n } from "../../i18n";
import { api } from "../../lib/api";

export function InvitePage() {
  const token = useParams().token ?? "";
  const { t } = useI18n();
  const [pw, setPw] = useState("");
  const [pw2, setPw2] = useState("");
  const invite = useQuery({
    queryKey: ["invite", token],
    queryFn: () => api.get<{ name: string; email: string }>(`/api/account/invite/${token}`),
    retry: false,
  });
  const accept = useMutation({
    mutationFn: () => api.post(`/api/account/invite/${token}`, { password: pw }),
    onSuccess: () => window.location.assign("/account"),
  });
  return (
    <div className="login-wrap">
      <form
        className="login-card stack"
        style={{ gap: 16 }}
        onSubmit={(e) => {
          e.preventDefault();
          if (pw === pw2) accept.mutate();
        }}
      >
        <Logo size={1.2} />
        {invite.isError ? (
          <p className="muted">{t("inviteInvalid")}</p>
        ) : !invite.data ? (
          <Loading />
        ) : (
          <>
            <h2>
              {t("hello")}, {invite.data.name}
            </h2>
            <p className="muted" style={{ margin: 0 }}>
              {t("inviteHint")}
            </p>
            <Field label={t("email")}>
              <input className="input" value={invite.data.email} readOnly autoComplete="username" />
            </Field>
            <Field label={t("newPassword")}>
              <input className="input" type="password" autoComplete="new-password" value={pw} onChange={(e) => setPw(e.target.value)} minLength={8} required autoFocus />
            </Field>
            <Field label={t("repeatPassword")}>
              <input className="input" type="password" autoComplete="new-password" value={pw2} onChange={(e) => setPw2(e.target.value)} required />
            </Field>
            {pw2 && pw !== pw2 && <div className="error-text">{t("passwordsDiffer")}</div>}
            <ErrorText error={accept.error} />
            <button className="btn primary" style={{ height: 40 }} disabled={accept.isPending || pw.length < 8 || pw !== pw2}>
              {t("createAccount")}
            </button>
          </>
        )}
      </form>
    </div>
  );
}

/** Old passwordless links now point people to their account. */
export function OldLinkPage() {
  const { t } = useI18n();
  return (
    <div className="login-wrap">
      <div className="login-card stack" style={{ gap: 14 }}>
        <Logo size={1.2} />
        <p style={{ margin: 0 }}>{t("oldLinkGone")}</p>
        <Link className="btn primary" to="/login">
          {t("login")}
        </Link>
      </div>
    </div>
  );
}
