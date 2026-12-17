// Clients and partners list with balances, and the form to add or edit one.
import { useMutation, useQuery } from "@tanstack/react-query";
import { DealsTable } from "../components/Partners";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { CopyButton, Empty, ErrorText, Field, Loading, Modal } from "../components/ui";
import { useI18n } from "../i18n";
import { api } from "../lib/api";
import { useClients, useInvalidateWork, useSettings } from "../lib/queries";
import { fmtMoney } from "../lib/format";
import type { Client, ClientKind, Deal, PartnerType } from "../lib/types";

type Filter = "all" | "client" | PartnerType;

function Balance({ c }: { c: Client }) {
  const { t, locale } = useI18n();
  const rec = Object.entries(c.receive);
  const owe = Object.entries(c.owe);
  if (rec.length === 0 && owe.length === 0) return <span className="muted">—</span>;
  return (
    <div className="balance">
      {rec.map(([cur, v]) => (
        <span key={"r" + cur} style={{ color: "var(--green)" }}>
          {t("toReceive")}: <b>{fmtMoney(v, cur, locale)}</b>
        </span>
      ))}
      {owe.map(([cur, v]) => (
        <span key={"o" + cur} className="amber-text">
          {t("toPay")}: <b>{fmtMoney(v, cur, locale)}</b>
        </span>
      ))}
    </div>
  );
}

export function ClientsPage() {
  const { t } = useI18n();
  const clients = useClients();
  const [editing, setEditing] = useState<Client | "new" | null>(null);
  const [filter, setFilter] = useState<Filter>("all");
  const navigate = useNavigate();
  if (!clients.data) return <Loading />;
  const list = clients.data.filter(
    (c) => filter === "all" || (filter === "client" ? c.kind === "client" : c.kind === "partner" && c.partner_type === filter),
  );
  return (
    <>
      <div className="page-head">
        <h1>{t("clientsAndPartners")}</h1>
        <div className="seg">
          {(["all", "client", "product", "referral"] as const).map((k) => (
            <button key={k} className={filter === k ? "on" : ""} onClick={() => setFilter(k)}>
              {k === "all" ? t("all") : k === "client" ? t("clientKind_client") : `${t("clientKind_partner")} · ${t(`partnerType_${k}`)}`}
            </button>
          ))}
        </div>
        <span className="spacer" />
        <button className="btn primary" onClick={() => setEditing("new")}>
          + {t("newClient")}
        </button>
      </div>
      <div className="card" style={{ padding: 0 }}>
        {list.length === 0 ? (
          <Empty>{t("noClients")}</Empty>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>{t("name")}</th>
                <th>{t("company")}</th>
                <th>{t("country")}</th>
                <th>{t("email")}</th>
                <th>{t("phone")}</th>
                <th className="num">{t("projectsCount")}</th>
                <th>{t("balance")}</th>
                <th>{t("account")}</th>
                <th>Telegram</th>
              </tr>
            </thead>
            <tbody>
              {list.map((c) => (
                <tr key={c.id} className="click" onClick={() => navigate(`/clients/${c.id}`)}>
                  <td>
                    <span className="strong">{c.name}</span>{" "}
                    {c.kind === "partner" && (
                      <span className="badge dark">
                        {t("clientKind_partner")}
                        {c.partner_type && ` · ${t(`partnerType_${c.partner_type}`)}`}
                      </span>
                    )}
                    {c.referred_by_name && (
                      <div className="small muted">
                        {t("referredBy")}: {c.referred_by_name}
                      </div>
                    )}
                    {c.referral_count > 0 && <div className="small muted">{t("clientsBrought", { n: c.referral_count })}</div>}
                  </td>
                  <td>{c.company}</td>
                  <td>{c.country}</td>
                  <td>{c.email}</td>
                  <td>{c.phone}</td>
                  <td className="num">{c.project_count}</td>
                  <td>
                    <Balance c={c} />
                  </td>
                  <td>
                    {c.account_active ? (
                      <span className="badge green">{t("accountActive")}</span>
                    ) : c.account_invited ? (
                      <span className="badge amber">{t("accountInvited")}</span>
                    ) : (
                      <span className="muted">—</span>
                    )}
                  </td>
                  <td>
                    {c.telegram_allowed ? (
                      <span className={`badge${c.telegram_linked ? " green" : " amber"}`}>
                        {c.telegram_linked ? t("telegramLinked") : t("telegramNotLinked")}
                      </span>
                    ) : (
                      <span className="muted">—</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
      {editing && <ClientForm client={editing === "new" ? undefined : editing} onClose={() => setEditing(null)} />}
    </>
  );
}

export function ClientForm({ client, onClose }: { client?: Client; onClose: () => void }) {
  const { t } = useI18n();
  const clients = useClients();
  const partners = (clients.data ?? []).filter((c) => c.kind === "partner" && c.id !== client?.id);
  const deals = useQuery({
    queryKey: ["client-deals", client?.id],
    queryFn: () => api.get<Deal[]>(`/api/clients/${client!.id}/deals`),
    enabled: client?.kind === "partner",
  });
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const [f, setF] = useState({
    kind: client?.kind ?? ("client" as ClientKind),
    partner_type: client?.partner_type ?? ("referral" as PartnerType),
    referred_by: client?.referred_by ?? null,
    name: client?.name ?? "",
    company: client?.company ?? "",
    country: client?.country ?? "",
    email: client?.email ?? "",
    phone: client?.phone ?? "",
    notes: client?.notes ?? "",
    telegram_allowed: client?.telegram_allowed ?? false,
  });
  const [link, setLink] = useState<string | null>(null);
  const set = <K extends keyof typeof f>(k: K, v: (typeof f)[K]) => setF((x) => ({ ...x, [k]: v }));
  const save = useMutation({
    mutationFn: () => {
      const body = { ...f, partner_type: f.kind === "partner" ? f.partner_type : null, referred_by: f.kind === "client" ? f.referred_by : null };
      return client ? api.patch(`/api/clients/${client.id}`, body) : api.post("/api/clients", body);
    },
    onSuccess: async () => {
      await invalidate();
      onClose();
    },
  });
  const del = useMutation({
    mutationFn: () => api.del(`/api/clients/${client!.id}`),
    onSuccess: async () => {
      await invalidate();
      onClose();
    },
  });
  const tgLink = useMutation({
    mutationFn: () => api.post<{ url: string }>(`/api/clients/${client!.id}/telegram/link`),
    onSuccess: (r) => setLink(r.url),
  });
  return (
    <Modal title={client ? client.name : t("newClient")} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate();
        }}
      >
        <div className="form-grid">
          <div className="seg full" style={{ justifySelf: "start" }}>
            {(["client", "partner"] as const).map((k) => (
              <button type="button" key={k} className={f.kind === k ? "on" : ""} onClick={() => set("kind", k)}>
                {t(`clientKind_${k}`)}
              </button>
            ))}
          </div>
          {f.kind === "partner" ? (
            <Field label={t("partnerType")} full>
              <div className="stack" style={{ gap: 6 }}>
                {(["product", "referral"] as const).map((k) => (
                  <label key={k} className="check">
                    <input type="radio" name="ptype" checked={f.partner_type === k} onChange={() => set("partner_type", k)} />
                    <span className="strong">{t(`partnerType_${k}`)}</span>
                    <span className="muted small">— {t(`partnerTypeHint_${k}`)}</span>
                  </label>
                ))}
              </div>
            </Field>
          ) : (
            <Field label={t("referredBy")} full>
              <select className="input" value={f.referred_by ?? ""} onChange={(e) => set("referred_by", e.target.value ? Number(e.target.value) : null)}>
                <option value="">{t("referredByNone")}</option>
                {partners.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name}
                    {p.partner_type ? ` (${t(`partnerType_${p.partner_type}`)})` : ""}
                  </option>
                ))}
              </select>
              <div className="small muted" style={{ marginTop: 4 }}>
                {t("referredHint")}
              </div>
            </Field>
          )}
          <Field label={t("name")}>
            <input className="input" value={f.name} onChange={(e) => set("name", e.target.value)} required autoFocus />
          </Field>
          <Field label={t("company")}>
            <input className="input" value={f.company} onChange={(e) => set("company", e.target.value)} />
          </Field>
          <Field label={t("country")}>
            <input className="input" value={f.country} onChange={(e) => set("country", e.target.value)} />
          </Field>
          <Field label={t("phone")}>
            <input className="input" value={f.phone} onChange={(e) => set("phone", e.target.value)} />
          </Field>
          <Field label={t("email")} full>
            <input className="input" type="email" value={f.email} onChange={(e) => set("email", e.target.value)} />
          </Field>
          <Field label={t("notes")} full>
            <textarea className="input" value={f.notes} onChange={(e) => set("notes", e.target.value)} />
          </Field>
          <label className="check full">
            <input type="checkbox" checked={f.telegram_allowed} onChange={(e) => set("telegram_allowed", e.target.checked)} />
            {t("telegramAllowed")}
          </label>
          {client?.telegram_allowed && settings.data?.telegram_enabled && (
            <div className="full stack" style={{ gap: 6 }}>
              <div className="row">
                <span className={`badge${client.telegram_linked ? " green" : " amber"}`}>
                  {client.telegram_linked ? t("telegramLinked") : t("telegramNotLinked")}
                </span>
                <button type="button" className="btn sm" onClick={() => tgLink.mutate()}>
                  {t("telegramLink")}
                </button>
              </div>
              {link && (
                <div className="row">
                  <input className="input" readOnly value={link} onFocus={(e) => e.target.select()} />
                  <CopyButton text={link} />
                </div>
              )}
              <ErrorText error={tgLink.error} />
            </div>
          )}
        </div>
        {client?.kind === "partner" && f.kind === "partner" && (
          <div style={{ marginTop: 14 }}>
            <div className="strong" style={{ marginBottom: 6 }}>
              {t("partnerProjects")}
            </div>
            {deals.data ? <DealsTable deals={deals.data} /> : <Loading />}
          </div>
        )}
        <ErrorText error={save.error ?? del.error} />
        <div className="form-actions">
          {client && (
            <button type="button" className="btn danger" style={{ marginRight: "auto" }} onClick={() => confirm(t("confirmDelete")) && del.mutate()}>
              {t("delete")}
            </button>
          )}
          <button type="button" className="btn" onClick={onClose}>
            {t("cancel")}
          </button>
          <button className="btn primary" disabled={save.isPending || !f.name.trim()}>
            {client ? t("save") : t("create")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
