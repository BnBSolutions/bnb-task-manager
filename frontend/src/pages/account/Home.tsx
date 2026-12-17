// Account home: the client's projects, or for a partner their clients, projects and money.
import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate } from "react-router-dom";
import { useDealTerms } from "../../components/Partners";
import { Empty, Loading, ProgressBar, StageBadge, useKinds } from "../../components/ui";
import { useI18n } from "../../i18n";
import { api } from "../../lib/api";
import { fmtMoney } from "../../lib/format";
import type { AccountOverview, AccountProject, Deal } from "../../lib/types";
import { TelegramCard } from "./Profile";

export function AccountHome() {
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
export function PartnerMoney({ deals }: { deals: Deal[] }) {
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
