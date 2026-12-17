// Package api serves the JSON HTTP API and the built frontend.
package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/config"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

// Server holds the dependencies of every handler.
type Server struct {
	cfg     config.Config
	store   *store.Store
	notify  *telegram.Notifier
	log     *slog.Logger
	static  fs.FS
	login   *auth.Limiter
	portal  *auth.Limiter
	nowFunc func() time.Time
	version string // changes with every frontend build
}

// New creates a Server. static holds the built frontend and may be nil.
func New(cfg config.Config, st *store.Store, n *telegram.Notifier, log *slog.Logger, static fs.FS) *Server {
	version := "dev"
	if static != nil {
		if index, err := fs.ReadFile(static, "index.html"); err == nil {
			sum := sha256.Sum256(index)
			version = hex.EncodeToString(sum[:6])
		}
	}
	srv := &Server{
		version: version,
		cfg:     cfg,
		store:   st,
		notify:  n,
		log:     log,
		static:  static,
		login:   auth.NewLimiter(10, 15*time.Minute),
		portal:  auth.NewLimiter(30, 10*time.Minute),
		nowFunc: time.Now,
	}
	st.Today = srv.today
	return srv
}

// today returns the current local date as YYYY-MM-DD.
func (s *Server) today() string { return s.nowFunc().In(s.cfg.Location).Format(time.DateOnly) }

// Handler returns the full HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	s.routes(mux)
	return s.recoverer(s.logRequests(securityHeaders(s.versionHeader(mux))))
}

func (s *Server) routes(mux *http.ServeMux) {
	admin := func(pattern string, h func(http.ResponseWriter, *http.Request, store.User)) {
		mux.Handle(pattern, s.requireUser(h))
	}

	mux.HandleFunc("GET /healthz", s.health)

	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	admin("GET /api/auth/me", s.handleMe)
	admin("PATCH /api/auth/me", s.handleUpdateMe)
	admin("GET /api/settings", s.handleSettings)

	admin("GET /api/users", s.handleListUsers)
	admin("POST /api/users", s.handleCreateUser)
	admin("PATCH /api/users/{id}", s.handleUpdateUser)
	admin("DELETE /api/users/{id}", s.handleDeleteUser)

	admin("GET /api/clients", s.handleListClients)
	admin("POST /api/clients", s.handleCreateClient)
	admin("GET /api/clients/{id}", s.handleGetClient)
	admin("PATCH /api/clients/{id}", s.handleUpdateClient)
	admin("DELETE /api/clients/{id}", s.handleDeleteClient)
	admin("GET /api/clients/{id}/deals", s.handleListClientDeals)
	admin("POST /api/projects/{id}/deals", s.handleCreateDeal)
	admin("POST /api/deals", s.handleCreateDeal)
	admin("GET /api/projects/{id}/money.pdf", s.handleProjectMoneyPDF)
	admin("GET /api/reports/money.pdf", s.handleCompanyMoneyPDF)
	admin("PATCH /api/deals/{id}", s.handleUpdateDeal)
	admin("DELETE /api/deals/{id}", s.handleDeleteDeal)
	admin("POST /api/deals/{id}/payments", s.handleCreateDealPayment)
	admin("DELETE /api/deal-payments/{id}", s.handleDeleteDealPayment)

	admin("GET /api/projects", s.handleListProjects)
	admin("POST /api/projects", s.handleCreateProject)
	admin("GET /api/projects/{id}", s.handleGetProject)
	admin("PATCH /api/projects/{id}", s.handleUpdateProject)
	admin("DELETE /api/projects/{id}", s.handleDeleteProject)
	admin("POST /api/projects/{id}/payments", s.handleCreatePayment)
	admin("DELETE /api/payments/{id}", s.handleDeletePayment)
	admin("POST /api/projects/{id}/charges", s.handleCreateCharge)
	admin("PATCH /api/charges/{id}", s.handleUpdateCharge)
	admin("DELETE /api/charges/{id}", s.handleDeleteCharge)
	admin("POST /api/charges/{id}/pay", s.handlePayChargeMonth)
	admin("POST /api/projects/{id}/messages", s.handleCreateProjectMessage)

	admin("GET /api/tasks", s.handleListTasks)
	admin("POST /api/tasks", s.handleCreateTask)
	admin("POST /api/tasks/reorder", s.handleReorderTasks)
	admin("GET /api/tasks/{id}", s.handleGetTask)
	admin("PATCH /api/tasks/{id}", s.handleUpdateTask)
	admin("DELETE /api/tasks/{id}", s.handleDeleteTask)
	admin("POST /api/tasks/{id}/messages", s.handleCreateTaskMessage)

	admin("PATCH /api/messages/{id}", s.handleUpdateMessage)
	admin("DELETE /api/messages/{id}", s.handleDeleteMessage)

	admin("POST /api/files", s.handleUploadFile)
	admin("GET /api/files/{id}", s.handleDownloadFile)
	admin("DELETE /api/files/{id}", s.handleDeleteFile)

	admin("GET /api/planning", s.handlePlanning)
	admin("GET /api/dashboard", s.handleDashboard)
	admin("GET /api/inbox", s.handleInbox)
	admin("GET /api/reports", s.handleReport)

	admin("POST /api/telegram/link", s.handleTelegramLinkMe)
	admin("DELETE /api/telegram/link", s.handleTelegramUnlinkMe)
	admin("POST /api/clients/{id}/telegram/link", s.handleTelegramLinkClient)

	admin("GET /api/clients/{id}/profile", s.handleClientProfile)
	admin("POST /api/clients/{id}/invite", s.handleInviteClient)
	admin("PATCH /api/clients/{id}/account", s.handleUpdateAccountAccess)

	// Client and partner accounts.
	account := func(pattern string, h func(http.ResponseWriter, *http.Request, store.Client)) {
		mux.Handle(pattern, s.requireAccount(h))
	}
	mux.HandleFunc("GET /api/account/invite/{token}", s.handleGetInvite)
	mux.HandleFunc("POST /api/account/invite/{token}", s.handleAcceptInvite)
	mux.HandleFunc("POST /api/account/logout", s.handleAccountLogout)
	account("GET /api/account/me", s.handleAccountMe)
	account("PATCH /api/account/me", s.handleUpdateAccountMe)
	account("GET /api/account/overview", s.handleAccountOverview)
	account("GET /api/account/projects/{id}", s.handleAccountProject)
	account("POST /api/account/projects/{id}/messages", s.handleAccountMessage)
	account("POST /api/account/projects/{id}/tasks", s.handleAccountProposal)
	account("GET /api/account/files/{id}", s.handleAccountFile)
	account("POST /api/account/telegram", s.handleAccountTelegramLink)
	account("DELETE /api/account/telegram", s.handleAccountTelegramUnlink)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "unknown endpoint")
	})
	mux.Handle("/", s.spa())
}

// versionHeader tells the browser which frontend build is live, so an open
// tab can notice an update and offer to reload.
func (s *Server) versionHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-App-Version", s.version)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Pool().Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "db_down", "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---- JSON helpers ----

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, apiError{Error: code, Message: msg})
}

// errInput is a validation error shown to the user.
type errInput struct{ code, msg string }

func (e errInput) Error() string { return e.msg }

func invalid(code, msg string) error { return errInput{code: code, msg: msg} }

// fail maps an error to an HTTP response and logs unexpected ones.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var in errInput
	switch {
	case errors.As(err, &in):
		writeError(w, http.StatusBadRequest, in.code, in.msg)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "not found")
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "already exists")
	case errors.Is(err, store.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
	case errors.Is(err, context.Canceled):
		// client went away
	default:
		s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
	}
}

// decode reads a JSON body of at most 1 MiB, rejecting unknown fields.
func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return invalid("bad_json", "invalid request body: "+err.Error())
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, store.ErrNotFound
	}
	return id, nil
}

func queryID(r *http.Request, key string) int64 {
	id, _ := strconv.ParseInt(r.URL.Query().Get(key), 10, 64)
	return id
}

// ---- middleware ----

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			s.log.Info("http", "method", r.Method, "path", r.URL.Path, "status", sw.status, "ms", time.Since(start).Milliseconds())
		}
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "value", v, "stack", string(debug.Stack()))
				writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'")
		// Every state-changing API call must carry this header. Browsers never
		// add it to cross-site form posts, which blocks CSRF together with the
		// SameSite cookie.
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get("X-Requested-With") != "bnb" {
				writeError(w, http.StatusForbidden, "csrf", "missing X-Requested-With header")
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP returns the caller's address. Behind a trusted proxy (TRUST_PROXY)
// the last X-Forwarded-For entry is the one the proxy itself added, so it
// cannot be forged by the caller; otherwise the header is ignored.
func (s *Server) clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" && s.cfg.TrustProxy {
		parts := strings.Split(fwd, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
