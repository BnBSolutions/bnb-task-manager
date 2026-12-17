// The form to create or edit a project (client, types, deadline, price, payment due).
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useI18n, type DictKey } from "../i18n";
import { api } from "../lib/api";
import { parseMoney } from "../lib/format";
import { useClients, useInvalidateWork } from "../lib/queries";
import { STAGES, type Project, type ProjectKind, type ProjectStatus, type Stage } from "../lib/types";
import { ErrorText, Field, Modal } from "./ui";

const CURRENCIES = ["EUR", "USD", "MDL", "RON", "RUB", "GBP"];

export function ProjectForm({ project, onClose }: { project?: Project; onClose: () => void }) {
  const { t } = useI18n();
  const clients = useClients();
  const navigate = useNavigate();
  const invalidate = useInvalidateWork();
  const [f, setF] = useState({
    name: project?.name ?? "",
    client_id: project?.client_id ?? null,
    kinds: project?.kinds ?? (["site"] as ProjectKind[]),
    own_product: project?.own_product ?? false,
    country: project?.country ?? "",
    description: project?.description ?? "",
    deadline: project?.deadline ?? "",
    price: project ? String(project.price_cents / 100) : "",
    currency: project?.currency ?? "EUR",
    payment_due: project?.payment_due ?? "",
    stage: project?.stage ?? ("tz" as Stage),
    status: project?.status ?? ("active" as ProjectStatus),
  });
  const set = <K extends keyof typeof f>(k: K, v: (typeof f)[K]) => setF((x) => ({ ...x, [k]: v }));
  const price = parseMoney(f.price);
  const toggleKind = (k: ProjectKind) =>
    set("kinds", f.kinds.includes(k) ? f.kinds.filter((x) => x !== k) : [...f.kinds, k]);

  const save = useMutation({
    mutationFn: () => {
      const body = {
        name: f.name.trim(),
        client_id: f.client_id,
        kinds: f.kinds,
        own_product: f.own_product,
        country: f.country.trim(),
        description: f.description,
        deadline: f.deadline || null,
        price_cents: price ?? 0,
        currency: f.currency,
        payment_due: f.payment_due || null,
        stage: f.stage,
        status: f.status,
      };
      return project ? api.patch<Project>(`/api/projects/${project.id}`, body) : api.post<Project>("/api/projects", body);
    },
    onSuccess: async (p) => {
      await invalidate();
      onClose();
      if (!project) navigate(`/projects/${p.id}`);
    },
  });

  const onClient = (id: number | null) => {
    set("client_id", id);
    const c = clients.data?.find((x) => x.id === id);
    if (c?.country && !f.country) set("country", c.country);
  };

  return (
    <Modal title={project ? project.name : t("newProject")} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate();
        }}
      >
        <div className="form-grid">
          <Field label={t("projectName")} full>
            <input className="input" value={f.name} onChange={(e) => set("name", e.target.value)} required autoFocus />
          </Field>
          <Field label={t("clientOrPartner")}>
            <select className="input" value={f.client_id ?? ""} onChange={(e) => onClient(e.target.value ? Number(e.target.value) : null)}>
              <option value="">{t("noClient")}</option>
              {clients.data?.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                  {c.company ? ` · ${c.company}` : ""}
                  {c.kind === "partner" ? ` (${t("clientKind_partner")}${c.partner_type ? ` · ${t(`partnerType_${c.partner_type}`)}` : ""})` : ""}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t("kindsHint")}>
            <div className="row" style={{ height: 36, gap: 14 }}>
              {(["site", "app", "other"] as const).map((k) => (
                <label key={k} className="check">
                  <input type="checkbox" checked={f.kinds.includes(k)} onChange={() => toggleKind(k)} />
                  {t(`kind_${k}`)}
                </label>
              ))}
            </div>
          </Field>
          <label className="check full" title={t("ownProductHint")}>
            <input type="checkbox" checked={f.own_product} onChange={(e) => set("own_product", e.target.checked)} />
            {t("ownProduct")} <span className="muted small">— {t("ownProductHint")}</span>
          </label>
          <Field label={t("country")}>
            <input className="input" value={f.country} onChange={(e) => set("country", e.target.value)} />
          </Field>
          <Field label={t("deadline")}>
            <input className="input" type="date" value={f.deadline} onChange={(e) => set("deadline", e.target.value)} />
          </Field>
          <Field label={t("price")}>
            <div className="row">
              <input className="input" inputMode="decimal" value={f.price} onChange={(e) => set("price", e.target.value)} placeholder="0" />
              <select className="input" style={{ width: 100 }} value={f.currency} onChange={(e) => set("currency", e.target.value)}>
                {CURRENCIES.map((c) => (
                  <option key={c}>{c}</option>
                ))}
              </select>
            </div>
          </Field>
          <Field label={t("paymentDue")}>
            <input className="input" type="date" value={f.payment_due} onChange={(e) => set("payment_due", e.target.value)} />
          </Field>
          <div className="full small muted">{t("monthlyHint")}</div>
          <Field label={t("stage")}>
            <select className="input" value={f.stage} onChange={(e) => set("stage", e.target.value as Stage)}>
              {STAGES.map((s) => (
                <option key={s} value={s}>
                  {t(`stage_${s}` as DictKey)}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t("status")}>
            <select className="input" value={f.status} onChange={(e) => set("status", e.target.value as ProjectStatus)}>
              {(["active", "paused", "done"] as const).map((s) => (
                <option key={s} value={s}>
                  {t(`pstatus_${s}`)}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t("description")} full>
            <textarea className="input" value={f.description} onChange={(e) => set("description", e.target.value)} />
          </Field>
        </div>
        <ErrorText error={save.error} />
        <div className="form-actions">
          <button type="button" className="btn" onClick={onClose}>
            {t("cancel")}
          </button>
          <button className="btn primary" disabled={save.isPending || !f.name.trim() || price === null || f.kinds.length === 0}>
            {project ? t("save") : t("create")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
