// React Query hooks for every API read and the shared task mutations; invalidates after changes.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, qs } from "./api";
import type {
  Client,
  Dashboard,
  Inbox,
  Planning,
  Project,
  ProjectDetail,
  Report,
  Settings,
  Task,
  TaskDetail,
  User,
} from "./types";

export const keys = {
  me: ["me"] as const,
  settings: ["settings"] as const,
  users: ["users"] as const,
  clients: ["clients"] as const,
  projects: ["projects"] as const,
  project: (id: number) => ["projects", id] as const,
  task: (id: number) => ["task", id] as const,
  planning: (from: string, to: string, assignee: number) => ["planning", from, to, assignee] as const,
  dashboard: ["dashboard"] as const,
  inbox: ["inbox"] as const,
  report: (from: string, to: string, assignee: number) => ["report", from, to, assignee] as const,
};

export const useSettings = () => useQuery({ queryKey: keys.settings, queryFn: () => api.get<Settings>("/api/settings") });
export const useUsers = () => useQuery({ queryKey: keys.users, queryFn: () => api.get<User[]>("/api/users") });
export const useClients = () => useQuery({ queryKey: keys.clients, queryFn: () => api.get<Client[]>("/api/clients") });
export const useProjects = () => useQuery({ queryKey: keys.projects, queryFn: () => api.get<Project[]>("/api/projects") });
export const useProject = (id: number) =>
  useQuery({ queryKey: keys.project(id), queryFn: () => api.get<ProjectDetail>(`/api/projects/${id}`) });
export const useTask = (id: number | null) =>
  useQuery({
    queryKey: keys.task(id ?? 0),
    queryFn: () => api.get<TaskDetail>(`/api/tasks/${id}`),
    enabled: id !== null,
  });
export const usePlanning = (from: string, to: string, assignee: number) =>
  useQuery({
    queryKey: keys.planning(from, to, assignee),
    queryFn: () => api.get<Planning>(`/api/planning${qs({ from, to, assignee_id: assignee || undefined })}`),
    placeholderData: (prev) => prev,
  });
export const useDashboard = () =>
  useQuery({ queryKey: keys.dashboard, queryFn: () => api.get<Dashboard>("/api/dashboard"), refetchInterval: 60_000 });
export const useInbox = () =>
  useQuery({ queryKey: keys.inbox, queryFn: () => api.get<Inbox>("/api/inbox"), refetchInterval: 60_000 });
export const useReport = (from: string, to: string, assignee: number) =>
  useQuery({
    queryKey: keys.report(from, to, assignee),
    queryFn: () => api.get<Report>(`/api/reports${qs({ from, to, assignee_id: assignee || undefined })}`),
    placeholderData: (prev) => prev,
  });

/** Refreshes every view that shows tasks or projects after a change. */
export function useInvalidateWork() {
  const qc = useQueryClient();
  return () =>
    Promise.all([
      qc.invalidateQueries({ queryKey: ["projects"] }),
      qc.invalidateQueries({ queryKey: ["planning"] }),
      qc.invalidateQueries({ queryKey: ["task"] }),
      qc.invalidateQueries({ queryKey: keys.dashboard }),
      qc.invalidateQueries({ queryKey: keys.inbox }),
      qc.invalidateQueries({ queryKey: ["report"] }),
      qc.invalidateQueries({ queryKey: keys.clients }),
      qc.invalidateQueries({ queryKey: ["client-deals"] }),
    ]);
}

export type TaskPatch = Partial<
  Pick<Task, "title" | "description" | "stage" | "status" | "estimate_minutes" | "price_cents" | "deadline" | "planned_date" | "assignee_id" | "sort_order" | "project_id">
>;

export function useUpdateTask() {
  const invalidate = useInvalidateWork();
  return useMutation({
    mutationFn: ({ id, patch }: { id: number; patch: TaskPatch }) => api.patch<Task>(`/api/tasks/${id}`, patch),
    onSettled: invalidate,
  });
}

export function useCreateTask() {
  const invalidate = useInvalidateWork();
  return useMutation({
    mutationFn: (t: TaskPatch & { project_id: number; title: string }) => api.post<Task>("/api/tasks", t),
    onSettled: invalidate,
  });
}
