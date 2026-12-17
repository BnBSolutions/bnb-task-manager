// Types mirror the JSON of the Go API (backend/internal/store and api).

export type Stage = "tz" | "production" | "deploy" | "testing" | "handover" | "maintenance";
export const STAGES: Stage[] = ["tz", "production", "deploy", "testing", "handover", "maintenance"];
export type TaskStatus = "proposed" | "todo" | "in_progress" | "done" | "rejected";
export type ProjectStatus = "active" | "paused" | "done";
export type ProjectKind = "site" | "app" | "other";
export type FileKind = "contract" | "tz" | "attachment";
export type ClientKind = "client" | "partner";

export interface User {
  id: number;
  name: string;
  email: string;
  is_developer: boolean;
  lang: "ro" | "ru" | "en";
  telegram_linked: boolean;
  notify_categories: NotifyCategory[];
  notify_own: boolean;
  created_at: string;
}

export const NOTIFY_CATEGORIES = ["tasks", "planning", "projects", "money", "clients", "files", "reminders"] as const;
export type NotifyCategory = (typeof NOTIFY_CATEGORIES)[number];

export interface Settings {
  day_capacity_minutes: number;
  timezone: string;
  today: string;
  telegram_enabled: boolean;
  telegram_bot: string;
  public_url: string;
}

export type PartnerType = "product" | "referral";
export type DealMode = "receive" | "owe" | "percent";

export interface Client {
  id: number;
  kind: ClientKind;
  partner_type: PartnerType | null;
  referred_by: number | null;
  referred_by_name: string | null;
  referral_count: number;
  access: "propose" | "view";
  account_active: boolean;
  account_invited: boolean;
  last_login: string | null;
  receive: Record<string, number>;
  owe: Record<string, number>;
  name: string;
  company: string;
  country: string;
  email: string;
  phone: string;
  notes: string;
  telegram_allowed: boolean;
  telegram_linked: boolean;
  project_count: number;
}

export interface Project {
  id: number;
  client_id: number | null;
  client_name: string | null;
  name: string;
  kinds: ProjectKind[];
  own_product: boolean;
  country: string;
  description: string;
  deadline: string | null;
  price_cents: number;
  currency: string;
  payment_due: string | null;
  monthly_cents: number;
  extras_cents: number;
  extras_billed_cents: number;
  billed_cents: number;
  next_due: string | null;
  overdue: boolean;
  stage: Stage;
  status: ProjectStatus;
  paid_cents: number;
  remaining_cents: number;
  tasks_total: number;
  tasks_done: number;
  minutes_total: number;
  minutes_done: number;
  progress: number;
  late_tasks: number;
  late: boolean;
  open_questions: number;
  proposals: number;
}

export interface Task {
  id: number;
  project_id: number;
  project_name: string;
  title: string;
  description: string;
  stage: Stage;
  status: TaskStatus;
  estimate_minutes: number;
  price_cents: number;
  currency: string;
  deadline: string | null;
  planned_date: string | null;
  assignee_id: number | null;
  assignee_name: string | null;
  sort_order: number;
  done_at: string | null;
  proposed_by: string | null;
  comment_count: number;
  file_count: number;
  late: boolean;
}

export interface Payment {
  id: number;
  project_id: number;
  kind: "advance" | "payment";
  amount_cents: number;
  paid_on: string;
  note: string;
}

export interface MonthlyCharge {
  id: number;
  project_id: number;
  name: string;
  amount_cents: number;
  billing_day: number;
  start_date: string;
  end_date: string | null;
}

export interface ChargeMonth {
  charge_id: number;
  charge_name: string;
  period: string;
  amount_cents: number;
  paid_cents: number;
  paid: boolean;
  upcoming: boolean;
  payment_id: number | null;
}


export interface FileInfo {
  id: number;
  project_id: number;
  task_id: number | null;
  kind: FileKind;
  name: string;
  mime: string;
  size_bytes: number;
  uploaded_by: string | null;
  created_at: string;
}

export interface Message {
  id: number;
  project_id: number;
  project_name: string;
  task_id: number | null;
  task_title: string | null;
  author_name: string;
  from_client: boolean;
  body: string;
  is_question: boolean;
  resolved: boolean;
  created_at: string;
}

export interface ProjectDetail {
  project: Project;
  tasks: Task[];
  payments: Payment[];
  charges: MonthlyCharge[];
  months: ChargeMonth[];
  deals: Deal[];
  files: FileInfo[];
  messages: Message[];
}

export interface TaskDetail {
  task: Task;
  messages: Message[];
  files: FileInfo[];
}

export interface DayLoad {
  date: string;
  minutes: number;
  tasks: number;
}

export interface Planning {
  capacity_minutes: number;
  today: string;
  days: DayLoad[];
  planned: Task[];
  backlog: Task[];
  late: Task[];
}

export interface Debt {
  project_id: number;
  project_name: string;
  client_name: string | null;
  currency: string;
  monthly_cents: number;
  price_cents: number;
  paid_cents: number;
  remaining_cents: number;
  payment_due: string | null;
  overdue: boolean;
}

export interface Dashboard {
  today: string;
  capacity_minutes: number;
  today_tasks: Task[];
  late: Task[];
  projects: Project[];
  questions: number;
  proposals: number;
  debts: Debt[];
}

export interface Inbox {
  proposals: Task[];
  questions: Message[];
}

export interface ReportDay {
  date: string;
  planned_minutes: number;
  planned_tasks: number;
  done_tasks: number;
  done_minutes: number;
  late_tasks: number;
}

export interface Report {
  from: string;
  to: string;
  days: ReportDay[];
  done_tasks: Task[];
  late_tasks: Task[];
  debts: Debt[];
  partner_deals: Deal[];
  received_cents: Record<string, number>;
}


export interface DealPayment {
  id: number;
  deal_id: number;
  amount_cents: number;
  paid_on: string;
  period: string | null;
  note: string;
}

export interface DealMonth {
  period: string;
  paid: boolean;
  upcoming: boolean;
  payment_id: number | null;
}

export type DealRecurrence = "once" | "monthly";

export interface Deal {
  id: number;
  project_id: number | null;
  project_name: string;
  own_product: boolean;
  currency: string;
  partner_id: number;
  partner_name: string;
  partner_type: PartnerType | null;
  mode: DealMode;
  recurrence: DealRecurrence;
  amount_cents: number;
  percent: number;
  start_month: string | null;
  end_month: string | null;
  note: string;
  project_paid_cents: number;
  due_cents: number;
  paid_cents: number;
  remaining_cents: number;
  months: DealMonth[];
  payments: DealPayment[];
}

export interface AccountMe {
  id: number;
  kind: ClientKind;
  partner_type: PartnerType | null;
  name: string;
  company: string;
  country: string;
  email: string;
  phone: string;
  access: "propose" | "view";
  telegram_allowed: boolean;
  telegram_linked: boolean;
}

export interface AccountProject {
  id: number;
  name: string;
  client_name: string | null;
  kinds: ProjectKind[];
  own_product: boolean;
  own: boolean;
  stage: Stage;
  status: ProjectStatus;
  deadline: string | null;
  progress: number;
  tasks_total: number;
  tasks_done: number;
  currency: string;
  price_cents: number;
  monthly_cents: number;
  extras_cents: number;
  extras_billed_cents: number;
  billed_cents: number;
  paid_cents: number;
  remaining_cents: number;
  next_due: string | null;
  overdue: boolean;
}

export interface AccountTask {
  id: number;
  title: string;
  description: string;
  stage: Stage;
  status: TaskStatus;
  estimate_minutes: number;
  price_cents: number;
  planned_date: string | null;
  mine: boolean;
}

export interface AccountMessage {
  id: number;
  author_name: string;
  from_client: boolean;
  body: string;
  created_at: string;
}

export interface AccountOverview {
  me: AccountMe;
  projects: AccountProject[];
  deals: Deal[];
  referrals: string[];
}

export interface AccountProjectDetail {
  project: AccountProject;
  stages: Stage[];
  tasks: AccountTask[];
  messages: AccountMessage[];
  files: FileInfo[];
  payments: Payment[];
  months: ChargeMonth[];
  deals: Deal[];
}

export interface ClientPayment {
  id: number;
  project_id: number;
  project_name: string;
  currency: string;
  kind: "advance" | "payment";
  amount_cents: number;
  paid_on: string;
  note: string;
}

export interface ClientProfile {
  client: Client;
  projects: Project[];
  payments: ClientPayment[];
  deals: Deal[];
  referrals: Client[];
  messages: Message[];
  files: FileInfo[];
}
