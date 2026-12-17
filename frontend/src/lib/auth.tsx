// The signed-in admin user, loaded from /api/auth/me and shared through context.
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { createContext, useContext, useEffect, type ReactNode } from "react";
import { api, ApiError } from "./api";
import { keys } from "./queries";
import type { User } from "./types";
import { useI18n } from "../i18n";

interface AuthState {
  user: User | null;
  loading: boolean;
  refresh: () => Promise<unknown>;
  logout: () => Promise<void>;
}

const Ctx = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient();
  const { setLang } = useI18n();
  const q = useQuery({
    queryKey: keys.me,
    queryFn: async () => {
      try {
        return await api.get<User>("/api/auth/me");
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) return null;
        throw e;
      }
    },
    staleTime: Infinity,
  });

  useEffect(() => {
    const onUnauthorized = () => qc.setQueryData(keys.me, null);
    window.addEventListener("bnb:unauthorized", onUnauthorized);
    return () => window.removeEventListener("bnb:unauthorized", onUnauthorized);
  }, [qc]);

  const lang = q.data?.lang;
  useEffect(() => {
    if (lang) setLang(lang);
  }, [lang, setLang]);

  const value: AuthState = {
    user: q.data ?? null,
    loading: q.isPending,
    refresh: () => qc.invalidateQueries({ queryKey: keys.me }),
    logout: async () => {
      await api.post("/api/auth/logout");
      qc.clear();
      qc.setQueryData(keys.me, null);
    },
  };
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

export function useAuth(): AuthState {
  const v = useContext(Ctx);
  if (!v) throw new Error("useAuth outside AuthProvider");
  return v;
}
