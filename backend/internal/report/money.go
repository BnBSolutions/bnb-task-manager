// Package report renders the money records (what was billed, what came in
// and what is still owed) as a branded PDF, for one project or the company.
package report

import (
	_ "embed"
	"io"
	"sort"
	"strings"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/format"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

// ProjectMoney is everything the document shows about one project.
type ProjectMoney struct {
	Project  store.Project
	Payments []store.Payment       // newest first, as the store returns them
	Charges  []store.MonthlyCharge // to name what a month-tied payment paid
	Months   []store.ChargeMonth
	Extras   []store.TaskExtra
}

// Period limits the company document to payments received between From and
// To (YYYY-MM-DD, inclusive); empty means no limit.
type Period struct{ From, To string }

func (p Period) has(day string) bool {
	return (p.From == "" || day >= p.From) && (p.To == "" || day <= p.To)
}

// ProjectPDF writes the money records of one project.
func ProjectPDF(w io.Writer, lang, today string, m ProjectMoney) error {
	d := newDoc(lang)
	d.header(d.t("title_project"), m.Project.Name, today)
	d.projectBody(m, Period{}, true)
	return d.pdf.Output(w)
}

// CompanyPDF writes the money records of every project with money on it,
// one section per project, then the totals per currency.
func CompanyPDF(w io.Writer, lang, today string, period Period, projects []ProjectMoney) error {
	d := newDoc(lang)
	sub := d.t("all_time")
	if period.From != "" || period.To != "" {
		sub = d.date(period.From) + " – " + d.date(period.To)
	}
	d.header(d.t("title_company"), sub, today)

	received := map[string]int64{}
	remaining := map[string]int64{}
	shown := 0
	for _, m := range projects {
		in := int64(0)
		for _, p := range m.Payments {
			if period.has(p.PaidOn) {
				in += p.AmountCents
			}
		}
		if in == 0 && m.Project.RemainingCents == 0 {
			continue
		}
		received[m.Project.Currency] += in
		remaining[m.Project.Currency] += m.Project.RemainingCents
		if shown > 0 {
			d.pdf.Ln(4)
		}
		d.section(m.Project.Name + clientSuffix(m.Project))
		d.projectBody(m, period, false)
		shown++
	}
	if shown == 0 {
		d.text(d.t("nothing"))
	}

	d.pdf.Ln(6)
	d.section(d.t("totals"))
	d.tableHead([]string{d.t("currency"), d.t("received_period"), d.t("remaining_now")}, []float64{60, 60, 60}, []string{"L", "R", "R"})
	for _, cur := range currencies(received, remaining) {
		d.row([]string{cur, money(received[cur], cur), money(remaining[cur], cur)}, []float64{60, 60, 60}, []string{"L", "R", "R"}, true)
	}
	return d.pdf.Output(w)
}

// projectBody writes the summary, what was billed and the payments.
func (d *doc) projectBody(m ProjectMoney, period Period, full bool) {
	p := m.Project
	cur := p.Currency
	if full && p.ClientName != nil {
		d.kv(d.t("client"), *p.ClientName)
	}
	d.kv(d.t("billed"), money(p.BilledCents, cur))
	d.kv(d.t("paid"), money(p.PaidCents, cur))
	d.kv(d.t("remaining"), money(p.RemainingCents, cur))
	if p.NextDue != nil && p.RemainingCents > 0 {
		d.kv(d.t("next_due"), d.date(*p.NextDue))
	}

	// What the client owes for: the price, extra work and monthly items.
	if full {
		d.pdf.Ln(3)
		d.sub(d.t("what_billed"))
		widths, align := []float64{100, 45, 35}, []string{"L", "L", "R"}
		d.tableHead([]string{d.t("item"), d.t("state"), d.t("amount")}, widths, align)
		if p.PriceCents > 0 {
			due := ""
			if p.PaymentDue != nil {
				due = d.t("due") + " " + d.date(*p.PaymentDue)
			}
			d.row([]string{d.t("price"), due, money(p.PriceCents, cur)}, widths, align, false)
		}
		for _, e := range m.Extras {
			state := d.t("not_done")
			if e.DoneOn != nil {
				state = d.t("done_on") + " " + d.date(*e.DoneOn)
			}
			d.row([]string{d.t("extra") + ": " + e.Title, state, money(e.PriceCents, cur)}, widths, align, false)
		}
		for _, mo := range m.Months {
			if mo.Upcoming {
				continue
			}
			state := d.t("unpaid")
			if mo.Paid {
				state = d.t("paid_state")
			}
			d.row([]string{mo.ChargeName + " · " + d.month(mo.Period), state, money(mo.AmountCents, cur)}, widths, align, false)
		}
	}

	// Money received and what it was for.
	d.pdf.Ln(3)
	d.sub(d.t("payments"))
	names := map[int64]string{}
	for _, c := range m.Charges {
		names[c.ID] = c.Name
	}
	pays := make([]store.Payment, 0, len(m.Payments))
	for _, x := range m.Payments {
		if period.has(x.PaidOn) {
			pays = append(pays, x)
		}
	}
	sort.SliceStable(pays, func(i, j int) bool { return pays[i].PaidOn < pays[j].PaidOn })
	if len(pays) == 0 {
		d.text(d.t("no_payments"))
		return
	}
	widths, align := []float64{28, 117, 35}, []string{"L", "L", "R"}
	d.tableHead([]string{d.t("date"), d.t("for_what"), d.t("amount")}, widths, align)
	var sum int64
	for _, x := range pays {
		sum += x.AmountCents
		d.row([]string{d.date(x.PaidOn), d.purpose(x, names), money(x.AmountCents, cur)}, widths, align, false)
	}
	d.row([]string{"", d.t("total_received"), money(sum, cur)}, widths, align, true)
}

// purpose says what a payment was for: a month of a monthly item, or its kind and note.
func (d *doc) purpose(x store.Payment, charges map[int64]string) string {
	parts := []string{}
	if x.ChargeID != nil && x.Period != nil {
		name := charges[*x.ChargeID]
		if name == "" {
			name = d.t("monthly")
		}
		parts = append(parts, name+" · "+d.month(*x.Period))
	} else {
		parts = append(parts, d.t("kind_"+x.Kind))
	}
	note := strings.TrimSpace(x.Note)
	if x.ChargeID != nil && strings.HasPrefix(note, charges[*x.ChargeID]+" · ") {
		note = "" // the note the "paid" button writes repeats the month
	}
	if note != "" {
		parts = append(parts, note)
	}
	return strings.Join(parts, " — ")
}

func clientSuffix(p store.Project) string {
	if p.ClientName == nil {
		return ""
	}
	return " · " + *p.ClientName
}

func currencies(maps ...map[string]int64) []string {
	seen := map[string]bool{}
	for _, m := range maps {
		for k := range m {
			seen[k] = true
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func money(cents int64, currency string) string { return format.Money(cents, currency) }
