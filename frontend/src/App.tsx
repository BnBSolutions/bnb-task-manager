// Routes: the admin app (sidebar layout), the client/partner account app (/account), invites and the login page.
import { useEffect, useRef, useState } from "react";
import { NavLink, Navigate, Route, Routes, useLocation } from "react-router-dom";
import { Loading, Logo } from "./components/ui";
import { LANGS, useI18n, type DictKey } from "./i18n";
import { api, checkVersion, updateReady } from "./lib/api";
import { useAuth } from "./lib/auth";
import { useInbox } from "./lib/queries";
import { ClientsPage } from "./pages/Clients";
import { DashboardPage } from "./pages/Dashboard";
import { InboxPage } from "./pages/Inbox";
import { LoginPage } from "./pages/Login";
import { PlanningPage } from "./pages/Planning";
import { AccountApp, InvitePage, OldLinkPage } from "./pages/account";
import { ClientProfilePage } from "./pages/ClientProfile";
import { ProjectPage } from "./pages/project";
import { ProjectsPage } from "./pages/Projects";
import { ReportsPage } from "./pages/Reports";
import { SettingsPage } from "./pages/Settings";

export function App() {
  const location = useLocation();
  // The client portal is public and has its own layout.
  // Clients and partners have their own app, with their own login.
  if (/^\/(c|invite|account)(\/|$)/.test(location.pathname)) {
    return (
      <Routes>
        <Route path="/c/:token" element={<OldLinkPage />} />
        <Route path="/invite/:token" element={<InvitePage />} />
        <Route path="/account/*" element={<AccountApp />} />
      </Routes>
    );
  }
  return <AdminApp />;
}

/** Shows a bar when a newer build is live; moving to another page loads it. */
function UpdateBar() {
  const { t } = useI18n();
  const location = useLocation();
  const [ready, setReady] = useState(updateReady);
  const first = useRef(location.pathname);
  useEffect(() => {
    const on = () => setReady(true);
    window.addEventListener("bnb:update", on);
    const timer = window.setInterval(checkVersion, 60_000);
    window.addEventListener("focus", checkVersion);
    return () => {
      window.removeEventListener("bnb:update", on);
      window.removeEventListener("focus", checkVersion);
      window.clearInterval(timer);
    };
  }, []);
  useEffect(() => {
    // A page change is a safe moment: nothing is being typed.
    if (ready && location.pathname !== first.current) window.location.reload();
    first.current = location.pathname;
  }, [location.pathname, ready]);
  if (!ready) return null;
  return (
    <div className="update-bar">
      {t("updateReady")}
      <button className="btn sm" onClick={() => window.location.reload()}>
        {t("reload")}
      </button>
    </div>
  );
}

function AdminApp() {
  const { user, loading } = useAuth();
  if (loading) return <Loading />;
  if (!user) return <LoginPage />;
  return (
    <div className="app">
      <UpdateBar />
      <Sidebar />
      <main className="main">
        <Routes>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/planning" element={<PlanningPage />} />
          <Route path="/projects" element={<ProjectsPage />} />
          <Route path="/projects/:id" element={<ProjectPage />} />
          <Route path="/clients" element={<ClientsPage />} />
          <Route path="/clients/:id" element={<ClientProfilePage />} />
          <Route path="/inbox" element={<InboxPage />} />
          <Route path="/reports" element={<ReportsPage />} />
          <Route path="/settings" element={<SettingsPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  );
}

const NAV: { to: string; key: DictKey; icon: string }[] = [
  { to: "/", key: "navToday", icon: "☀" },
  { to: "/planning", key: "navPlanning", icon: "▦" },
  { to: "/projects", key: "navProjects", icon: "◧" },
  { to: "/clients", key: "navClients", icon: "☺" },
  { to: "/inbox", key: "navInbox", icon: "✉" },
  { to: "/reports", key: "navReports", icon: "▤" },
  { to: "/settings", key: "navSettings", icon: "⚙" },
];

function Sidebar() {
  const { t, lang, setLang } = useI18n();
  const { user, logout, refresh } = useAuth();
  const inbox = useInbox();
  const pending = (inbox.data?.proposals.length ?? 0) + (inbox.data?.questions.length ?? 0);
  return (
    <aside className="sidebar">
      <div className="logo">
        <Logo size={1.05} />
      </div>
      {NAV.map((n) => (
        <NavLink key={n.to} to={n.to} end={n.to === "/"} className={({ isActive }) => `nav-link${isActive ? " active" : ""}`}>
          <span className="icon">{n.icon}</span>
          {t(n.key)}
          {n.to === "/inbox" && pending > 0 && <span className="badge">{pending}</span>}
        </NavLink>
      ))}
      <div className="sidebar-foot">
        <div className="seg" role="group" aria-label={t("language")}>
          {LANGS.map((l) => (
            <button
              key={l.code}
              className={lang === l.code ? "on" : ""}
              onClick={() => {
                setLang(l.code);
                // Remember the choice on the account, so it follows the user to other devices.
                void api.patch("/api/auth/me", { lang: l.code }).then(refresh);
              }}
            >
              {l.label}
            </button>
          ))}
        </div>
        <div className="sidebar-user">
          <span className="ellipsis">{user?.name}</span>
          <button className="btn sm ghost" style={{ color: "#c9c9c4" }} onClick={() => void logout()}>
            {t("logout")}
          </button>
        </div>
      </div>
    </aside>
  );
}
