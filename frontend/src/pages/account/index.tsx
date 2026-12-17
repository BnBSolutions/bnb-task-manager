// The client/partner account app: top bar and its routes.
import { useMutation, useQuery } from "@tanstack/react-query";
import { Link, NavLink, Navigate, Route, Routes } from "react-router-dom";
import { Loading, Logo } from "../../components/ui";
import { LANGS, useI18n } from "../../i18n";
import { api, ApiError } from "../../lib/api";
import type { AccountMe } from "../../lib/types";
import { AccountHome } from "./Home";
import { AccountProfile } from "./Profile";
import { AccountProjectPage } from "./ProjectPage";

export { InvitePage, OldLinkPage } from "./Invite";

const meKey = ["account", "me"];

/** The app a client or partner sees after logging in to their own account. */
export function AccountApp() {
  const { t } = useI18n();
  const me = useQuery({
    queryKey: meKey,
    queryFn: () => api.get<AccountMe>("/api/account/me"),
    retry: (n, e) => !(e instanceof ApiError && e.status === 401) && n < 2,
  });
  if (me.isError) return <Navigate to="/login" replace />;
  if (!me.data) return <Loading />;
  return (
    <>
      <AccountTop me={me.data} />
      <div className="portal">
        <Routes>
          <Route index element={<AccountHome />} />
          <Route path="projects/:id" element={<AccountProjectPage me={me.data} />} />
          <Route path="profile" element={<AccountProfile me={me.data} />} />
          <Route path="*" element={<Navigate to="/account" replace />} />
        </Routes>
        <div className="portal-foot">{t("poweredBy")}</div>
      </div>
    </>
  );
}

function AccountTop({ me }: { me: AccountMe }) {
  const { t, lang, setLang } = useI18n();
  const logout = useMutation({
    mutationFn: () => api.post("/api/account/logout"),
    onSettled: () => window.location.assign("/login"),
  });
  return (
    <div className="portal-top">
      <div className="inner" style={{ gap: 16 }}>
        <Link to="/account">
          <Logo size={1.1} />
        </Link>
        <nav className="account-nav">
          <NavLink to="/account" end>
            {t("navProjects")}
          </NavLink>
          <NavLink to="/account/profile">{t("myProfile")}</NavLink>
        </nav>
        <span className="spacer" />
        <span className="small" style={{ color: "#bbb" }}>
          {me.name}
        </span>
        <div className="seg" style={{ background: "transparent", borderColor: "#333" }}>
          {LANGS.map((l) => (
            <button
              key={l.code}
              className={lang === l.code ? "on" : ""}
              style={lang === l.code ? { background: "#fff", color: "#000" } : { color: "#ccc" }}
              onClick={() => setLang(l.code)}
            >
              {l.label}
            </button>
          ))}
        </div>
        <button className="btn sm" onClick={() => logout.mutate()}>
          {t("logout")}
        </button>
      </div>
    </div>
  );
}
