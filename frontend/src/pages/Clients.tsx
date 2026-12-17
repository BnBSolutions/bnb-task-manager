import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { CopyButton, Empty, ErrorText, Field, Loading, Modal } from "../components/ui";
import { useI18n } from "../i18n";
import { api } from "../lib/api";
import { useClients, useInvalidateWork, useSettings } from "../lib/queries";
import type { Client, ClientKind } from "../lib/types";

export function ClientsPage() {
  const { t } = useI18n();
  const clients = useClients();
  const [editing, setEditing] = useState<Client | "new" | null>(null);
  const [filter, setFilter] = useState<"all" | ClientKind>("all");
  if (!clients.data) return <Loading />;
  const list = clients.data.filter((c) => filter === "all" || c.kind === filter);
  return (
    <>
      <div className="page-head">
        <h1>{t("clientsAndPartners")}</h1>
        <div className="seg">
          {(["all", "client", "partner"] as const).map((k) => (
            <button key={k} className={filter === k ? "on" : ""} onClick={() => setFilter(k)}>
              {k === "all" ? t("all") : t(`clientKind_${k}`)}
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
                <th>Telegram</th>
              </tr>
            </thead>
            <tbody>
              {list.map((c) => (
                <tr key={c.id} className="click" onClick={() => setEditing(c)}>
                  <td>
                    <span className="strong">{c.name}</span>{" "}
                    {c.kind === "partner" && <span className="badge dark">{t("clientKind_partner")}</span>}
                  </td>
                  <td>{c.company}</td>
                  <td>{c.country}</td>
                  <td>{c.email}</td>
                  <td>{c.phone}</td>
                  <td className="num">{c.project_count}</td>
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

function ClientForm({ client, onClose }: { client?: Client; onClose: () => void }) {
  const { t } = useI18n();
  const invalidate = useInvalidateWork();
  const settings = useSettings();
  const [f, setF] = useState({
    kind: client?.kind ?? ("client" as ClientKind),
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
    mutationFn: () => (client ? api.patch(`/api/clients/${client.id}`, f) : api.post("/api/clients", f)),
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
