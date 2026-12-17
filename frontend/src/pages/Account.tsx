import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Link, NavLink, Navigate, Route, Routes, useNavigate, useParams } from "react-router-dom";
import { FileList } from "../components/Files";
import { useDealTerms } from "../components/Partners";
import { Empty, ErrorText, Field, Loading, Logo, ProgressBar, StageBadge, StageStepper, StatusBadge, useKinds, useMinutes } from "../components/ui";
import { LANGS, useI18n } from "../i18n";
import { api, ApiError } from "../lib/api";
import { fromISO } from "../lib/dates";
import { fmtDate, fmtDateTime, fmtMoney } from "../lib/format";
import type { AccountMe, AccountMessage, AccountOverview, AccountProject, AccountProjectDetail, AccountTask, Deal } from "../lib/types";

const meKey = ["account", "me"];

/** The app a client or partner sees after logging in to their own account. */
export function AccountApp() {
  const me = useQuery({
    queryKey: meKey,
    queryFn: () => api.get<AccountMe>("/api/account/me"),
    retry: (n, e) => !(e instanceof ApiError && e.status === 401) && n < 2,
  });
  if (me.isError) return <Navigate to="/login" replace />;
  if (!me.data) return <Loading />;
  return (
    <>
      <AccountTop me={me.data} />
      <div className="portal">
        <Routes>
          <Route index element={<AccountHome />} />
          <Route path="projects/:id" element={<AccountProjectPage me={me.data} />} />
          <Route path="profile" element={<AccountProfile me={me.data} />} />
          <Route path="*" element={<Navigate to="/account" replace />} />
        </Routes>
        <div className="portal-foot">{useI18n().t("poweredBy")}</div>
      </div>
    </>
  );
}

function AccountTop({ me }: { me: AccountMe }) {
  const { t, lang, setLang } = useI18n();
  const logout = useMutation({
    mutationFn: () => api.post("/api/account/logout"),
    onSettled: () => window.location.assign("/login"),
  });
  return (
    <div className="portal-top">
      <div className="inner" style={{ gap: 16 }}>
        <Link to="/account">
          <Logo size={1.1} />
        </Link>
        <nav className="account-nav">
          <NavLink to="/account" end>
            {t("navProjects")}
          </NavLink>
          <NavLink to="/account/profile">{t("myProfile")}</NavLink>
        </nav>
        <span className="spacer" />
        <span className="small" style={{ color: "#bbb" }}>
          {me.name}
        </span>
        <div className="seg" style={{ background: "transparent", borderColor: "#333" }}>
          {LANGS.map((l) => (
            <button
              key={l.code}
              className={lang === l.code ? "on" : ""}
              style={lang === l.code ? { background: "#fff", color: "#000" } : { color: "#ccc" }}
              onClick={() => setLang(l.code)}
            >
              {l.label}
            </button>
          ))}
        </div>
        <button className="btn sm" onClick={() => logout.mutate()}>
          {t("logout")}
        </button>
      </div>
    </div>
  );
}

function AccountHome() {
  const { t, locale } = useI18n();
  const ov = useQuery({ queryKey: ["account", "overview"], queryFn: () => api.get<AccountOverview>("/api/account/overview") });
  if (!ov.data) return <Loading />;
  const { me, projects, deals, referrals } = ov.data;
  const own = projects.filter((p) => p.own);
  const related = projects.filter((p) => !p.own);
  return (
    <>
      <div className="muted small">{me.kind === "partner" ? t("partnerAccount") : t("clientAccount")}</div>
      <h1 style={{ marginBottom: 18 }}>
        {t("hello")}, {me.name}
      </h1>
      {me.telegram_allowed && !me.telegram_linked && <TelegramCard />}

      {(own.length > 0 || me.kind === "client") && (
        <div className="card">
          <div className="card-head">
            <h2>{t("myProjects")}</h2>
          </div>
          {own.length === 0 ? <Empty>{t("noProjects")}</Empty> : <ProjectList projects={own} />}
        </div>
      )}

      {me.kind === "partner" && (
        <>
          <PartnerMoney deals={deals} />
          <div className="card">
            <div className="card-head">
              <h2>{t("clientsYouBrought")}</h2>
              <span className="muted">{referrals.length}</span>
            </div>
            {referrals.length === 0 ? (
              <Empty>{t("noReferrals")}</Empty>
            ) : (
              <div className="row" style={{ flexWrap: "wrap", gap: 6 }}>
                {referrals.map((r) => (
                  <span key={r} className="badge">
                    {r}
                  </span>
                ))}
              </div>
            )}
          </div>
          <div className="card">
            <div className="card-head">
              <h2>{t("partnerProjectsTitle")}</h2>
            </div>
            {related.length === 0 ? <Empty>{t("noProjects")}</Empty> : <ProjectList projects={related} />}
          </div>
        </>
      )}
      {me.kind !== "partner" && own.some((p) => p.remaining_cents > 0) && (
        <div className="small muted" style={{ marginTop: -6 }}>
          {t("remaining")}:{" "}
          {own
            .filter((p) => p.remaining_cents > 0)
            .map((p) => `${p.name} ${fmtMoney(p.remaining_cents, p.currency, locale)}`)
            .join(" · ")}
        </div>
      )}
    </>
  );
}

function ProjectList({ projects }: { projects: AccountProject[] }) {
  const { t, locale } = useI18n();
  const kinds = useKinds();
  const navigate = useNavigate();
  return (
    <table className="table">
      <tbody>
        {projects.map((p) => (
          <tr key={p.id} className="click" onClick={() => navigate(`/account/projects/${p.id}`)}>
            <td>
              <div className="strong">{p.name}</div>
              <div className="small muted">
                {!p.own && p.client_name ? `${p.client_name} · ` : ""}
                {kinds(p.kinds)}
              </div>
            </td>
            <td>
              <StageBadge stage={p.stage} />
            </td>
            <td style={{ width: 180 }}>
              <div className="row">
                <div style={{ flex: 1 }}>
                  <ProgressBar value={p.progress} />
                </div>
                <span className="small strong">{p.progress}%</span>
              </div>
            </td>
            <td className="num nowrap">
              {p.own &&
                (p.remaining_cents > 0 ? (
                  <span className={p.overdue ? "badge red" : ""}>
                    {t("remaining")}: {fmtMoney(p.remaining_cents, p.currency, locale)}
                  </span>
                ) : (
                  p.billed_cents > 0 && <span className="badge green">✓ {t("paidLabel")}</span>
                ))}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

/** A partner's money: what they get from us or owe us, per project. */
function PartnerMoney({ deals }: { deals: Deal[] }) {
  const { t, locale } = useI18n();
  const terms = useDealTerms();
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("partnerMoney")}</h2>
      </div>
      {deals.length === 0 ? (
        <Empty>{t("noDeals")}</Empty>
      ) : (
        <table className="table">
          <thead>
            <tr>
              <th>{t("projectName")}</th>
              <th>{t("kind")}</th>
              <th className="num">{t("partnerDue")}</th>
              <th className="num">{t("paid")}</th>
              <th className="num">{t("remaining")}</th>
            </tr>
          </thead>
          <tbody>
            {deals.map((d) => (
              <tr key={d.id}>
                <td>
                  {d.project_id !== null ? (
                    <Link className="strong" to={`/account/projects/${d.project_id}`}>
                      {d.project_name}
                    </Link>
                  ) : (
                    <span className="strong">{t("generalDeal")}</span>
                  )}
                  {d.own_product && <span className="badge" style={{ marginLeft: 6 }}>{t("ownProduct")}</span>}
                </td>
                <td className="small">
                  {t(`partnerSide_${d.mode}`)} · <span className="muted">{terms(d)}</span>
                </td>
                <td className="num nowrap">{fmtMoney(d.due_cents, d.currency, locale)}</td>
                <td className="num nowrap">{fmtMoney(d.paid_cents, d.currency, locale)}</td>
                <td className="num nowrap strong">
                  {d.remaining_cents > 0 ? fmtMoney(d.remaining_cents, d.currency, locale) : <span className="badge green">✓</span>}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

function AccountProjectPage({ me }: { me: AccountMe }) {
  const id = Number(useParams().id);
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const key = ["account", "project", id];
  const q = useQuery({
    queryKey: key,
    queryFn: () => api.get<AccountProjectDetail>(`/api/account/projects/${id}`),
    refetchInterval: 60_000,
  });
  const refresh = () => qc.invalidateQueries({ queryKey: key });
  if (q.isError) return <Empty>404</Empty>;
  if (!q.data) return <Loading />;
  const d = q.data;
  const p = d.project;
  const waiting = d.tasks.filter((x) => x.status === "proposed" || x.status === "rejected");
  const work = d.tasks.filter((x) => x.status !== "proposed" && x.status !== "rejected");
  return (
    <>
      <div className="muted small" style={{ marginBottom: 4 }}>
        <Link to="/account">← {t("navProjects")}</Link>
        {!p.own && p.client_name && ` · ${p.client_name}`}
      </div>
      <h1 style={{ marginBottom: 18 }}>{p.name}</h1>

      <div className="card">
        <StageStepper stage={p.stage} />
        <div className="row" style={{ marginTop: 18, gap: 14 }}>
          <div style={{ flex: 1 }}>
            <ProgressBar value={p.progress} big />
          </div>
          <span className="strong" style={{ fontSize: 20 }}>
            {p.progress}%
          </span>
        </div>
        <div className="row small muted" style={{ marginTop: 8 }}>
          <span>
            {t("status_done")}: {p.tasks_done}/{p.tasks_total}
          </span>
          <span className="spacer" />
          {p.deadline && (
            <span>
              {t("deadline")}: {fmtDate(p.deadline, locale)}
            </span>
          )}
        </div>
      </div>

      {p.own && (p.billed_cents > 0 || d.months.length > 0) && <AccountMoney detail={d} />}
      {d.deals.length > 0 && <PartnerMoney deals={d.deals} />}

      <div className="card">
        <div className="card-head">
          <h2>{t("tasks")}</h2>
        </div>
        {work.length === 0 ? <Empty>{t("noTasks")}</Empty> : work.map((task) => <TaskLine key={task.id} task={task} />)}
        {waiting.length > 0 && (
          <>
            <h3 style={{ margin: "16px 0 6px" }}>{t("proposals")}</h3>
            {waiting.map((task) => (
              <TaskLine key={task.id} task={task} />
            ))}
          </>
        )}
      </div>

      {p.own && me.access === "propose" && <ProposeForm projectId={p.id} onDone={refresh} />}
      {p.own && d.files.length > 0 && (
        <div className="card">
          <div className="card-head">
            <h2>{t("tabFiles")}</h2>
          </div>
          <FileList files={d.files} readOnly showKind base="/api/account/files" />
        </div>
      )}
      {p.own && <Conversation projectId={p.id} messages={d.messages} onDone={refresh} />}
    </>
  );
}

function AccountMoney({ detail }: { detail: AccountProjectDetail }) {
  const { t, locale } = useI18n();
  const p = detail.project;
  const money = (c: number) => fmtMoney(c, p.currency, locale);
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("tabPayments")}</h2>
      </div>
      <div className="deal-sums" style={{ marginTop: 0 }}>
        <div>
          <div className="l">{t("billedSoFar")}</div>
          <div className="v">{money(p.billed_cents)}</div>
        </div>
        <div>
          <div className="l">{t("paid")}</div>
          <div className="v">{money(p.paid_cents)}</div>
        </div>
        <div>
          <div className="l">{t("remaining")}</div>
          <div className="v">
            {p.remaining_cents > 0 ? (
              <span className={p.overdue ? "amber-text" : ""}>{money(p.remaining_cents)}</span>
            ) : (
              <span className="badge green">✓ {t("paidLabel")}</span>
            )}
          </div>
        </div>
      </div>
      {p.next_due && p.remaining_cents > 0 && (
        <div className="small muted" style={{ marginTop: 8 }}>
          {t("nextPayment")}: {fmtDate(p.next_due, locale)}
        </div>
      )}
      {detail.months.length > 0 && (
        <div className="months" style={{ marginTop: 12 }}>
          {[...detail.months].reverse().map((m) => (
            <div key={`${m.charge_id}-${m.period}`} className={`month${m.paid ? " paid" : m.upcoming ? " upcoming" : " due"}`}>
              <div className="mname">{fromISO(m.period).toLocaleDateString(locale, { month: "long", year: "numeric" })}</div>
              <div className="small">
                {m.charge_name} · {money(m.amount_cents)}
              </div>
              <div className="mstate">{m.paid ? `✓ ${t("paidLabel")}` : m.upcoming ? fmtDate(m.period, locale, { day: "numeric", month: "short" }) : t("unpaid")}</div>
            </div>
          ))}
        </div>
      )}
      {detail.payments.length > 0 && (
        <table className="table" style={{ marginTop: 12 }}>
          <tbody>
            {detail.payments.map((x) => (
              <tr key={x.id}>
                <td className="nowrap">{fmtDate(x.paid_on, locale)}</td>
                <td className="muted">{x.note || t(`pay_${x.kind}`)}</td>
                <td className="num strong nowrap">{money(x.amount_cents)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

function TaskLine({ task }: { task: AccountTask }) {
  const fmt = useMinutes();
  const { t, locale } = useI18n();
  return (
    <div className={`task-row${task.status === "done" ? " done" : ""}`} style={{ cursor: "default" }}>
      <span className={`tick${task.status === "done" ? " on" : ""}${task.status === "in_progress" ? " progress-on" : ""}`}>✓</span>
      <div className="title">
        {task.title}
        {task.description && <div className="small muted" style={{ whiteSpace: "pre-wrap", fontWeight: 400 }}>{task.description}</div>}
      </div>
      <div className="meta">
        {task.mine && <span className="badge">{t("yourProposal")}</span>}
        {task.status === "proposed" && <span className="badge amber">{t("portalWaiting")}</span>}
        {task.status !== "todo" && task.status !== "done" && task.status !== "proposed" && <StatusBadge status={task.status} />}
        {task.planned_date && task.status !== "done" && <span>{fmtDate(task.planned_date, locale, { day: "numeric", month: "short" })}</span>}
        {task.estimate_minutes > 0 && <span>{fmt(task.estimate_minutes)}</span>}
      </div>
    </div>
  );
}

function ProposeForm({ projectId, onDone }: { projectId: number; onDone: () => void }) {
  const { t } = useI18n();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [sent, setSent] = useState(false);
  const send = useMutation({
    mutationFn: () => api.post(`/api/account/projects/${projectId}/tasks`, { title, description }),
    onSuccess: () => {
      setTitle("");
      setDescription("");
      setSent(true);
      onDone();
    },
  });
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        send.mutate();
      }}
    >
      <div className="card-head">
        <h2>{t("portalPropose")}</h2>
      </div>
      <p className="muted" style={{ marginTop: 0 }}>
        {t("portalProposeHint")}
      </p>
      <div className="stack">
        <Field label={t("taskTitle")}>
          <input
            className="input"
            value={title}
            onChange={(e) => {
              setTitle(e.target.value);
              setSent(false);
            }}
            required
            maxLength={300}
          />
        </Field>
        <Field label={t("description")}>
          <textarea className="input" value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
      </div>
      <ErrorText error={send.error} />
      <div className="form-actions" style={{ alignItems: "center" }}>
        {sent && <span className="badge green">{t("portalProposed")}</span>}
        <button className="btn primary" disabled={!title.trim() || send.isPending}>
          {t("send")}
        </button>
      </div>
    </form>
  );
}

function Conversation({ projectId, messages, onDone }: { projectId: number; messages: AccountMessage[]; onDone: () => void }) {
  const { t, locale } = useI18n();
  const [body, setBody] = useState("");
  const send = useMutation({
    mutationFn: () => api.post(`/api/account/projects/${projectId}/messages`, { body: body.trim() }),
    onSuccess: () => {
      setBody("");
      onDone();
    },
  });
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("portalConversation")}</h2>
      </div>
      {messages.length === 0 ? (
        <Empty>{t("noMessages")}</Empty>
      ) : (
        <div className="thread">
          {messages.map((m) => (
            <div key={m.id} className={`msg${m.from_client ? " mine" : ""}`}>
              <div className="who">
                {m.from_client ? m.author_name || t("fromClient") : `${m.author_name} · BNB Innovate`}
                <span>{fmtDateTime(m.created_at, locale)}</span>
              </div>
              <div className="body">{m.body}</div>
            </div>
          ))}
        </div>
      )}
      <form
        className="composer"
        onSubmit={(e) => {
          e.preventDefault();
          if (body.trim()) send.mutate();
        }}
      >
        <textarea className="input" placeholder={t("portalAsk")} value={body} onChange={(e) => setBody(e.target.value)} />
        <button className="btn primary" disabled={!body.trim() || send.isPending}>
          {t("send")}
        </button>
      </form>
      <ErrorText error={send.error} />
    </div>
  );
}

function TelegramCard() {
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

function AccountProfile({ me }: { me: AccountMe }) {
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
  useEffect(() => setSaved(false), [f]);
  const set = (k: keyof typeof f, v: string) => setF((x) => ({ ...x, [k]: v }));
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
