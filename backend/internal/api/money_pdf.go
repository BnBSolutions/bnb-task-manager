package api

// The money records PDF: one project, or the whole company for a period (see package report).

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/report"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

// projectMoney gathers what the money document shows about one project.
func (s *Server) projectMoney(ctx context.Context, today string, p store.Project) (report.ProjectMoney, error) {
	m := report.ProjectMoney{Project: p}
	var err error
	if m.Payments, err = s.store.ListPayments(ctx, p.ID); err != nil {
		return m, err
	}
	if m.Charges, err = s.store.ListCharges(ctx, p.ID); err != nil {
		return m, err
	}
	if m.Months, err = s.store.ChargeMonths(ctx, today, p.ID); err != nil {
		return m, err
	}
	extras, err := s.store.TaskExtras(ctx, p.ID)
	m.Extras = extras[p.ID]
	return m, err
}

// handleProjectMoneyPDF serves GET /api/projects/{id}/money.pdf?lang=ro.
func (s *Server) handleProjectMoneyPDF(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, today := r.Context(), s.today()
	p, err := s.store.ProjectByID(ctx, today, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.projectMoney(ctx, today, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var buf bytes.Buffer
	if err := report.ProjectPDF(&buf, r.URL.Query().Get("lang"), today, m); err != nil {
		s.fail(w, r, err)
		return
	}
	sendPDF(w, fmt.Sprintf("bani-%s-%s.pdf", slug(p.Name), today), buf.Bytes())
}

// handleCompanyMoneyPDF serves GET /api/reports/money.pdf?lang=ro&from=&to=.
func (s *Server) handleCompanyMoneyPDF(w http.ResponseWriter, r *http.Request, _ store.User) {
	q := r.URL.Query()
	period := report.Period{From: q.Get("from"), To: q.Get("to")}
	for field, v := range map[string]string{"from": period.From, "to": period.To} {
		if v != "" {
			if err := checkDate(field, store.Of(v)); err != nil {
				s.fail(w, r, err)
				return
			}
		}
	}
	ctx, today := r.Context(), s.today()
	projects, err := s.store.ListProjects(ctx, today, "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	all := make([]report.ProjectMoney, 0, len(projects))
	for _, p := range projects {
		m, err := s.projectMoney(ctx, today, p)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		all = append(all, m)
	}
	var buf bytes.Buffer
	if err := report.CompanyPDF(&buf, q.Get("lang"), today, period, all); err != nil {
		s.fail(w, r, err)
		return
	}
	sendPDF(w, fmt.Sprintf("bani-firma-%s.pdf", today), buf.Bytes())
}

func sendPDF(w http.ResponseWriter, name string, b []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

// slug makes a file-name-safe version of a name: "Shop & App" -> "shop-app".
func slug(s string) string {
	var b strings.Builder
	dash := false
	s = strings.NewReplacer("ă", "a", "â", "a", "î", "i", "ș", "s", "ş", "s", "ț", "t", "ţ", "t").Replace(strings.ToLower(s))
	for _, r := range s {
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "proiect"
	}
	return out
}
