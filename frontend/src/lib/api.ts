// Thin fetch wrapper for the Go API. Session is an HttpOnly cookie; every
// write carries X-Requested-With, which the server requires against CSRF.

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}

let seenVersion: string | null = null;
export let updateReady = false;

/** Remembers the first server build seen; a different one later means the app was updated. */
function noteVersion(v: string | null) {
  if (!v) return;
  if (seenVersion === null) seenVersion = v;
  else if (v !== seenVersion && !updateReady) {
    updateReady = true;
    window.dispatchEvent(new Event("bnb:update"));
  }
}

/** Asks the server which build is live; used by a timer so an idle tab notices updates too. */
export async function checkVersion() {
  try {
    const res = await fetch("/healthz", { cache: "no-store" });
    noteVersion(res.headers.get("X-App-Version"));
  } catch {
    // offline: try again next time
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { "X-Requested-With": "bnb" };
  let payload: BodyInit | undefined;
  if (body instanceof FormData) {
    payload = body;
  } else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }
  const res = await fetch(path, { method, headers, body: payload, credentials: "same-origin" });
  noteVersion(res.headers.get("X-App-Version"));
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new ApiError(res.status, data.error ?? "unknown", data.message ?? res.statusText);
    if (res.status === 401 && !path.startsWith("/api/auth/login") && !path.startsWith("/api/portal")) {
      window.dispatchEvent(new Event("bnb:unauthorized"));
    }
    throw err;
  }
  return data as T;
}

export const api = {
  get: <T>(path: string) => request<T>("GET", path),
  post: <T>(path: string, body?: unknown) => request<T>("POST", path, body ?? {}),
  patch: <T>(path: string, body: unknown) => request<T>("PATCH", path, body),
  del: (path: string) => request<void>("DELETE", path),
  upload: <T>(path: string, form: FormData) => request<T>("POST", path, form),
};

export function qs(params: Record<string, string | number | boolean | undefined | null>): string {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== "" && v !== false) p.set(k, String(v));
  }
  const s = p.toString();
  return s ? `?${s}` : "";
}
