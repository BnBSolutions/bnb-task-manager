// Admin profile of a client or partner: details, account and invite, projects, payments, deals, history.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { FileList } from "../components/Files";
import { PartnerDeals } from "../components/PartnerDeals";
import { CopyButton, Empty, ErrorText, Loading, ProgressBar, StageBadge, useKinds } from "../components/ui";
import { useI18n, type DictKey } from "../i18n";
import { api } from "../lib/api";
import { fmtDate, fmtDateTime, fmtMoney } from "../lib/format";
import type { ClientProfile, Project } from "../lib/types";
import { ClientForm } from "./Clients";

/** Everything about one client or partner, for the admins. */
export function ClientProfilePage() {
  const id = Number(useParams().id);
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const navigate = useNavigate();
  const [editing, setEditing] = useState(false);
  const key = ["clients", id, "profile"];
  const q = useQuery({ queryKey: key, queryFn: () => api.get<ClientProfile>(`/api/clients/${id}/profile`) });
  const refresh = () => qc.invalidateQueries({ queryKey: ["clients"] });
  if (q.isError) return <Empty>404</Empty>;
  if (!q.data) return <Loading />;
  const { client: c, projects, payments, deals, referrals, messages, files } = q.data;
  const partner = c.kind === "partner";

  // Money the client still owes, per currency.
  const owed: Record<string, number> = {};
  for (const p of projects) if (p.remaining_cents > 0) owed[p.currency] = (owed[p.currency] ?? 0) + p.remaining_cents;
  const paid: Record<string, number> = {};
  for (const x of payments) paid[x.currency] = (paid[x.currency] ?? 0) + x.amount_cents;
  const sums = (m: Record<string, number>) =>
    Object.keys(m).length ? Object.entries(m).map(([cur, v]) => fmtMoney(v, cur, locale)).join(" + ") : "—";

  return (
    <>
      <div className="page-head">
        <div>
          <div className="small muted">
            <Link to="/clients">← {t("clientsAndPartners")}</Link>
          </div>
          <h1>
            {c.name}{" "}
            <span className="badge dark" style={{ verticalAlign: "middle" }}>
              {t(`clientKind_${c.kind}`)}
              {c.partner_type && ` · ${t(`partnerType_${c.partner_type}`)}`}
            </span>
          </h1>
          <div className="sub">
            {[c.company, c.country, c.email, c.phone].filter(Boolean).join(" · ") || "—"}
            {c.referred_by_name && (
              <>
                {" · "}
                {t("referredBy")}: <Link to={`/clients/${c.referred_by}`}>{c.referred_by_name}</Link>
              </>
            )}
          </div>
        </div>
        <span className="spacer" />
        <button className="btn" onClick={() => setEditing(true)}>
          {t("edit")}
        </button>
      </div>

      <div className="grid grid-4" style={{ marginBottom: 16 }}>
        <div className="stat">
          <div className="v">{projects.length}</div>
          <div className="l">{t("projectsCount")}</div>
        </div>
        <div className="stat">
          <div className="v" style={{ fontSize: 20 }}>
            {sums(paid)}
          </div>
          <div className="l">{t("paidTotal")}</div>
        </div>
        <div className={`stat${projects.some((p) => p.overdue) ? " alert" : ""}`}>
          <div className="v" style={{ fontSize: 20 }}>
            {sums(owed)}
          </div>
          <div className="l">{t("remaining")}</div>
        </div>
        {partner ? (
          <div className="stat">
            <div className="v" style={{ fontSize: 16 }}>
              <span style={{ color: "var(--green)" }}>{sums(c.receive)}</span>
              {" / "}
              <span className="amber-text">{sums(c.owe)}</span>
            </div>
            <div className="l">
              {t("toReceive")} / {t("toPay")}
            </div>
          </div>
        ) : (
          <div className="stat">
            <div className="v" style={{ fontSize: 20 }}>
              {messages.filter((m) => m.is_question && !m.resolved).length}
            </div>
            <div className="l">{t("openQuestions")}</div>
          </div>
        )}
      </div>

      <div className="grid grid-2" style={{ alignItems: "start" }}>
        <div className="stack" style={{ gap: 16 }}>
          <AccountCard profile={q.data} onChange={refresh} />
          {c.notes && (
            <div className="card">
              <div className="card-head">
                <h2>{t("notes")}</h2>
              </div>
              <div style={{ whiteSpace: "pre-wrap" }}>{c.notes}</div>
            </div>
          )}
          {partner && (
            <div className="card">
              <div className="card-head">
                <h2>{t("clientsYouBroughtAdmin")}</h2>
                <span className="muted">{referrals.length}</span>
              </div>
              {referrals.length === 0 ? (
                <Empty>{t("noReferrals")}</Empty>
              ) : (
                <table className="table">
                  <tbody>
                    {referrals.map((r) => (
                      <tr key={r.id} className="click" onClick={() => navigate(`/clients/${r.id}`)}>
                        <td className="strong">{r.name}</td>
                        <td className="muted">{r.company}</td>
                        <td className="num">{r.project_count}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
          )}
        </div>
        <div className="card">
          <div className="card-head">
            <h2>{t("tabFiles")}</h2>
          </div>
          <FileList files={files} onChange={refresh} showKind />
        </div>
      </div>

      <div className="card" style={{ marginTop: 16, padding: 0 }}>
        <div className="card-head" style={{ padding: "16px 18px 0" }}>
          <h2>{t("projects")}</h2>
        </div>
        {projects.length === 0 ? <Empty>{t("noProjects")}</Empty> : <ProjectsTable projects={projects} />}
      </div>

      {partner && (
        <div className="card" style={{ marginTop: 16 }}>
          <div className="card-head">
            <h2>{t("partnerDeals")}</h2>
          </div>
          <PartnerDeals partnerId={c.id} deals={deals} />
        </div>
      )}

      <div className="grid grid-2" style={{ marginTop: 16, alignItems: "start" }}>
        <div className="card">
          <div className="card-head">
            <h2>{t("tabPayments")}</h2>
          </div>
          {payments.length === 0 ? (
            <Empty>{t("noPayments")}</Empty>
          ) : (
            <table className="table">
              <tbody>
                {payments.map((x) => (
                  <tr key={x.id}>
                    <td className="nowrap">{fmtDate(x.paid_on, locale)}</td>
                    <td>
                      <Link to={`/projects/${x.project_id}`}>{x.project_name}</Link>
                      <div className="small muted">{x.note || t(`pay_${x.kind}`)}</div>
                    </td>
                    <td className="num strong nowrap">{fmtMoney(x.amount_cents, x.currency, locale)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
        <div className="card">
          <div className="card-head">
            <h2>{t("history")}</h2>
          </div>
          {messages.length === 0 ? (
            <Empty>{t("noMessages")}</Empty>
          ) : (
            <div className="thread">
              {messages.map((m) => (
                <div key={m.id} className={`msg${m.from_client ? " mine" : ""}`}>
                  <div className="who">
                    {m.author_name} · {m.project_name}
                    <span>{fmtDateTime(m.created_at, locale)}</span>
                  </div>
                  <div className="body">{m.body}</div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {editing && <ClientForm client={c} onClose={() => setEditing(false)} />}
    </>
  );
}

function ProjectsTable({ projects }: { projects: Project[] }) {
  const { locale } = useI18n();
  const kinds = useKinds();
  const navigate = useNavigate();
  return (
    <table className="table">
      <tbody>
        {projects.map((p) => (
          <tr key={p.id} className="click" onClick={() => navigate(`/projects/${p.id}`)}>
            <td>
              <div className="strong">{p.name}</div>
              <div className="small muted">{kinds(p.kinds)}</div>
            </td>
            <td>
              <StageBadge stage={p.stage} />
            </td>
            <td style={{ width: 170 }}>
              <div className="row">
                <div style={{ flex: 1 }}>
                  <ProgressBar value={p.progress} />
                </div>
                <span className="small strong">{p.progress}%</span>
              </div>
            </td>
            <td className="num nowrap">
              {p.remaining_cents > 0 ? (
                <span className={p.overdue ? "badge red" : ""}>{fmtMoney(p.remaining_cents, p.currency, locale)}</span>
              ) : (
                <span className="badge green">✓</span>
              )}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

/** The client's own login: invite, what they may do, turn it off. */
function AccountCard({ profile, onChange }: { profile: ClientProfile; onChange: () => void }) {
  const { t, locale } = useI18n();
  const c = profile.client;
  const [link, setLink] = useState<string | null>(null);
  const invite = useMutation({
    mutationFn: () => api.post<{ url: string }>(`/api/clients/${c.id}/invite`),
    onSuccess: (r) => {
      setLink(r.url);
      onChange();
    },
  });
  const update = useMutation({
    mutationFn: (body: { access?: string; active?: boolean }) => api.patch(`/api/clients/${c.id}/account`, body),
    onSuccess: onChange,
  });
  const state: DictKey = c.account_active ? "accountActive" : c.account_invited ? "accountInvited" : "accountNone";
  return (
    <div className="card">
      <div className="card-head">
        <h2>{t("account")}</h2>
        <span className="spacer" />
        <span className={`badge${c.account_active ? " green" : c.account_invited ? " amber" : ""}`}>{t(state)}</span>
      </div>
      <div className="stack" style={{ gap: 10 }}>
        <div className="small muted">
          {t("accountLogin")}: <span className="strong">{c.email || "—"}</span>
          {c.last_login && ` · ${t("lastLogin")}: ${fmtDateTime(c.last_login, locale)}`}
        </div>
        <div className="seg" style={{ alignSelf: "start" }}>
          {(["propose", "view"] as const).map((a) => (
            <button key={a} className={c.access === a ? "on" : ""} onClick={() => update.mutate({ access: a })}>
              {t(`access_${a}`)}
            </button>
          ))}
        </div>
        <div className="row" style={{ flexWrap: "wrap" }}>
          <button className="btn primary sm" onClick={() => invite.mutate()} disabled={invite.isPending}>
            {c.account_active ? t("newPasswordLink") : t("createInvite")}
          </button>
          {c.account_active && (
            <button className="btn sm danger" onClick={() => confirm(t("confirmDisableAccount")) && update.mutate({ active: false })}>
              {t("disableAccount")}
            </button>
          )}
        </div>
        {link && (
          <div className="stack" style={{ gap: 4 }}>
            <div className="row">
              <input className="input" readOnly value={link} onFocus={(e) => e.target.select()} />
              <CopyButton text={link} />
            </div>
            <div className="small muted">{t("inviteSendHint")}</div>
          </div>
        )}
        <ErrorText error={invite.error ?? update.error} />
      </div>
    </div>
  );
}
