// Settings: language, Telegram connection and which notification categories to get; team users.
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { ErrorText, Field, Loading, Modal, useToast } from "../components/ui";
import { LANGS, useI18n, type Lang } from "../i18n";
import { api } from "../lib/api";
import { useAuth } from "../lib/auth";
import { useInvalidateWork, useSettings, useUsers } from "../lib/queries";
import { NOTIFY_CATEGORIES, type NotifyCategory, type User } from "../lib/types";

export function SettingsPage() {
  const { t } = useI18n();
  const { user } = useAuth();
  if (!user) return <Loading />;
  return (
    <>
      <div className="page-head">
        <h1>{t("settings")}</h1>
      </div>
      <div className="grid grid-2" style={{ alignItems: "start" }}>
        <div className="stack" style={{ gap: 16 }}>
          <Profile user={user} />
          <Password />
        </div>
        <div className="stack" style={{ gap: 16 }}>
          <Telegram user={user} />
          <Team me={user} />
        </div>
      </div>
    </>
  );
}

function Profile({ user }: { user: User }) {
  const { t, setLang } = useI18n();
  const { refresh } = useAuth();
  const toast = useToast();
  const [f, setF] = useState({ name: user.name, email: user.email, lang: user.lang as Lang, is_developer: user.is_developer });
  const save = useMutation({
    mutationFn: () => api.patch<User>("/api/auth/me", f),
    onSuccess: async () => {
      setLang(f.lang);
      await refresh();
      toast(t("saved"));
    },
  });
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <div className="card-head">
        <h2>{t("profile")}</h2>
      </div>
      <div className="stack">
        <Field label={t("name")}>
          <input className="input" value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} required />
        </Field>
        <Field label={t("email")}>
          <input className="input" type="email" value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} required />
        </Field>
        <Field label={t("language")}>
          <select className="input" value={f.lang} onChange={(e) => setF({ ...f, lang: e.target.value as Lang })}>
            {LANGS.map((l) => (
              <option key={l.code} value={l.code}>
                {l.label === "RO" ? "Română" : l.label === "RU" ? "Русский" : "English"}
              </option>
            ))}
          </select>
        </Field>
        <label className="check">
          <input type="checkbox" checked={f.is_developer} onChange={(e) => setF({ ...f, is_developer: e.target.checked })} />
          {t("isDeveloper")}
        </label>
      </div>
      <ErrorText error={save.error} />
      <div className="form-actions">
        <button className="btn primary" disabled={save.isPending}>
          {t("save")}
        </button>
      </div>
    </form>
  );
}

function Password() {
  const { t } = useI18n();
  const toast = useToast();
  const [cur, setCur] = useState("");
  const [next, setNext] = useState("");
  const save = useMutation({
    mutationFn: () => api.patch("/api/auth/me", { current_password: cur, new_password: next }),
    onSuccess: () => {
      setCur("");
      setNext("");
      toast(t("saved"));
    },
  });
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <div className="card-head">
        <h2>{t("changePassword")}</h2>
      </div>
      <div className="stack">
        <Field label={t("currentPassword")}>
          <input className="input" type="password" autoComplete="current-password" value={cur} onChange={(e) => setCur(e.target.value)} required />
        </Field>
        <Field label={t("newPassword")}>
          <input className="input" type="password" autoComplete="new-password" minLength={8} value={next} onChange={(e) => setNext(e.target.value)} required />
        </Field>
      </div>
      <ErrorText error={save.error} />
      <div className="form-actions">
        <button className="btn primary" disabled={save.isPending || next.length < 8}>
          {t("save")}
        </button>
      </div>
    </form>
  );
}

function Telegram({ user }: { user: User }) {
  const { t } = useI18n();
  const settings = useSettings();
  const { refresh } = useAuth();
  const link = useMutation({
    mutationFn: () => api.post<{ url: string }>("/api/telegram/link"),
    onSuccess: (r) => window.open(r.url, "_blank", "noopener"),
  });
  const unlink = useMutation({ mutationFn: () => api.del("/api/telegram/link"), onSuccess: () => refresh() });
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("telegram")}</h2>
        <span className="spacer" />
        {settings.data?.telegram_enabled && (
          <span className={`badge${user.telegram_linked ? " green" : ""}`}>{user.telegram_linked ? t("telegramLinked") : t("telegramNotLinked")}</span>
        )}
      </div>
      {!settings.data?.telegram_enabled ? (
        <p className="muted" style={{ margin: 0 }}>
          {t("telegramOff")}
        </p>
      ) : (
        <>
          <p className="muted" style={{ marginTop: 0 }}>
            {t("telegramHint")}
          </p>
          <div className="row">
            <button className="btn primary" onClick={() => link.mutate()} disabled={link.isPending}>
              {t("telegramConnect")}
            </button>
            {user.telegram_linked && (
              <button className="btn" onClick={() => unlink.mutate()}>
                {t("telegramDisconnect")}
              </button>
            )}
          </div>
          <ErrorText error={link.error} />
          <NotifyPrefs user={user} />
        </>
      )}
    </div>
  );
}

function NotifyPrefs({ user }: { user: User }) {
  const { t } = useI18n();
  const { refresh } = useAuth();
  const save = useMutation({
    mutationFn: (patch: Partial<Pick<User, "notify_categories" | "notify_own">>) => api.patch("/api/auth/me", patch),
    onSuccess: () => refresh(),
  });
  const cats = user.notify_categories ?? [];
  const toggle = (c: NotifyCategory) =>
    save.mutate({ notify_categories: cats.includes(c) ? cats.filter((x) => x !== c) : [...cats, c] });
  return (
    <div style={{ marginTop: 16, paddingTop: 14, borderTop: "1px solid var(--line)" }}>
      <div className="strong" style={{ marginBottom: 8 }}>
        {t("notifyWhat")}
      </div>
      <div className="stack" style={{ gap: 6 }}>
        {NOTIFY_CATEGORIES.map((c) => (
          <label key={c} className="check">
            <input type="checkbox" checked={cats.includes(c)} onChange={() => toggle(c)} disabled={save.isPending} />
            <span className="strong">{t(`notify_${c}`)}</span>
            <span className="muted small">— {t(`notifyHint_${c}`)}</span>
          </label>
        ))}
        <label className="check" style={{ marginTop: 6 }}>
          <input type="checkbox" checked={user.notify_own} onChange={(e) => save.mutate({ notify_own: e.target.checked })} disabled={save.isPending} />
          <span className="strong">{t("notifyOwn")}</span>
        </label>
      </div>
      <ErrorText error={save.error} />
    </div>
  );
}

function Team({ me }: { me: User }) {
  const { t } = useI18n();
  const users = useUsers();
  const invalidate = useInvalidateWork();
  const [adding, setAdding] = useState(false);
  const del = useMutation({
    mutationFn: (id: number) => api.del(`/api/users/${id}`),
    onSuccess: async () => {
      await invalidate();
      await users.refetch();
    },
  });
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("team")}</h2>
        <span className="spacer" />
        <button className="btn sm" onClick={() => setAdding(true)}>
          + {t("addAdmin")}
        </button>
      </div>
      <table className="table">
        <tbody>
          {users.data?.map((u) => (
            <tr key={u.id}>
              <td>
                <div className="strong">
                  {u.name} {u.id === me.id && <span className="muted">({t("you")})</span>}
                </div>
                <div className="small muted">{u.email}</div>
              </td>
              <td>{u.is_developer && <span className="badge dark">{t("developer")}</span>}</td>
              <td>{u.telegram_linked && <span className="badge green">Telegram</span>}</td>
              <td style={{ width: 40 }}>
                {u.id !== me.id && (
                  <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && del.mutate(u.id)}>
                    ✕
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {adding && <AddUser onClose={() => setAdding(false)} onDone={() => users.refetch()} />}
    </div>
  );
}

function AddUser({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const { t, lang } = useI18n();
  const [f, setF] = useState({ name: "", email: "", password: "", is_developer: false, lang });
  const save = useMutation({
    mutationFn: () => api.post("/api/users", f),
    onSuccess: () => {
      onDone();
      onClose();
    },
  });
  return (
    <Modal title={t("addAdmin")} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate();
        }}
      >
        <div className="stack">
          <Field label={t("name")}>
            <input className="input" value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} required autoFocus />
          </Field>
          <Field label={t("email")}>
            <input className="input" type="email" value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} required />
          </Field>
          <Field label={t("newPassword")}>
            <input className="input" type="password" autoComplete="new-password" minLength={8} value={f.password} onChange={(e) => setF({ ...f, password: e.target.value })} required />
          </Field>
          <label className="check">
            <input type="checkbox" checked={f.is_developer} onChange={(e) => setF({ ...f, is_developer: e.target.checked })} />
            {t("developer")}
          </label>
        </div>
        <ErrorText error={save.error} />
        <div className="form-actions">
          <button type="button" className="btn" onClick={onClose}>
            {t("cancel")}
          </button>
          <button className="btn primary" disabled={save.isPending}>
            {t("create")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
