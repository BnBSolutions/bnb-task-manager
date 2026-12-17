// File list and upload button for a project or task (contract, TZ, attachments).
import { useMutation } from "@tanstack/react-query";
import { useRef } from "react";
import { useI18n, type DictKey } from "../i18n";
import { api } from "../lib/api";
import { fmtBytes, fmtDateTime } from "../lib/format";
import type { FileInfo, FileKind } from "../lib/types";
import { Empty, ErrorText } from "./ui";

export function UploadButton({
  projectId,
  taskId,
  kind,
  label,
  onDone,
  primary,
}: {
  projectId: number;
  taskId?: number;
  kind: FileKind;
  label: string;
  onDone: () => void;
  primary?: boolean;
}) {
  const { t } = useI18n();
  const input = useRef<HTMLInputElement>(null);
  const upload = useMutation({
    mutationFn: async (files: FileList) => {
      for (const file of Array.from(files)) {
        const form = new FormData();
        form.set("project_id", String(projectId));
        if (taskId) form.set("task_id", String(taskId));
        form.set("kind", kind);
        form.set("file", file);
        await api.upload("/api/files", form);
      }
    },
    onSettled: () => {
      if (input.current) input.current.value = "";
      onDone();
    },
  });
  return (
    <span className="stack" style={{ gap: 4 }}>
      <input ref={input} type="file" multiple hidden onChange={(e) => e.target.files?.length && upload.mutate(e.target.files)} />
      <button type="button" className={`btn sm${primary ? " primary" : ""}`} onClick={() => input.current?.click()} disabled={upload.isPending}>
        {upload.isPending ? t("uploading") : `⬆ ${label}`}
      </button>
      <ErrorText error={upload.error} />
    </span>
  );
}

export function FileList({
  files,
  onChange,
  showKind,
  readOnly,
  base = "/api/files",
}: {
  files: FileInfo[];
  onChange?: () => void;
  showKind?: boolean;
  readOnly?: boolean;
  base?: string;
}) {
  const { t, locale } = useI18n();
  const del = useMutation({ mutationFn: (id: number) => api.del(`/api/files/${id}`), onSuccess: onChange });
  if (files.length === 0) return <Empty>{t("noFiles")}</Empty>;
  return (
    <div className="files">
      {files.map((f) => {
        const ext = f.name.includes(".") ? f.name.split(".").pop()!.slice(0, 4) : "file";
        return (
          <div key={f.id} className="file">
            <div className="ext">{ext}</div>
            <div className="stack" style={{ gap: 1, flex: 1, minWidth: 0 }}>
              <a href={`${base}/${f.id}`} target="_blank" rel="noreferrer" className="ellipsis">
                {f.name}
              </a>
              <span className="muted small">
                {showKind && <span className="badge dark" style={{ marginRight: 6 }}>{t(`file_${f.kind}` as DictKey)}</span>}
                {fmtBytes(f.size_bytes)} · {fmtDateTime(f.created_at, locale)}
                {f.uploaded_by ? ` · ${f.uploaded_by}` : ""}
              </span>
            </div>
            {!readOnly && (
              <button className="btn sm ghost danger" onClick={() => confirm(t("confirmDelete")) && del.mutate(f.id)} aria-label={t("delete")}>
                ✕
              </button>
            )}
          </div>
        );
      })}
    </div>
  );
}
