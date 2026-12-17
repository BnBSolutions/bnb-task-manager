// Package report renders the money records (what was billed, what came in
// and what is still owed) as a branded PDF, for one project or the company.
package report

import (
	_ "embed"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

//go:embed fonts/DejaVuSans.ttf
var fontRegular []byte

//go:embed fonts/DejaVuSans-Bold.ttf
var fontBold []byte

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

func money(cents int64, currency string) string { return telegram.FormatMoney(cents, currency) }

// doc wraps the PDF with the brand header and a few layout helpers.
type doc struct {
	pdf  *fpdf.Fpdf
	lang string
}

const (
	font   = "DejaVu"
	margin = 15.0
)

func newDoc(lang string) *doc {
	if _, ok := strs[lang]; !ok {
		lang = "ro"
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(true, margin+5)
	pdf.AddUTF8FontFromBytes(font, "", fontRegular)
	pdf.AddUTF8FontFromBytes(font, "B", fontBold)
	d := &doc{pdf: pdf, lang: lang}
	pdf.SetFooterFunc(func() {
		pdf.SetY(-margin)
		pdf.SetFont(font, "", 8)
		pdf.SetTextColor(120, 120, 120)
		pdf.CellFormat(0, 5, fmt.Sprintf("<BNB> innovate · %s %d", d.t("page"), pdf.PageNo()), "", 0, "C", false, 0, "")
	})
	pdf.AddPage()
	return d
}

func (d *doc) t(key string) string {
	if s, ok := strs[d.lang][key]; ok {
		return s
	}
	return strs["ro"][key]
}

// header draws the logo, the document title and the date it was made.
func (d *doc) header(title, subtitle, today string) {
	p := d.pdf
	p.SetTextColor(0, 0, 0)
	p.SetFont(font, "B", 18)
	w := p.GetStringWidth("<BNB>")
	p.CellFormat(w+1.5, 9, "<BNB>", "", 0, "L", false, 0, "")
	p.SetFont(font, "", 15)
	p.CellFormat(40, 9.6, "innovate", "", 0, "L", false, 0, "")
	p.SetFont(font, "", 9)
	p.SetTextColor(110, 110, 110)
	p.CellFormat(0, 9, d.t("made_on")+" "+d.date(today), "", 1, "R", false, 0, "")
	y := p.GetY() + 2
	p.SetDrawColor(0, 0, 0)
	p.SetLineWidth(0.6)
	p.Line(margin, y, 210-margin, y)
	p.SetY(y + 6)
	p.SetTextColor(0, 0, 0)
	p.SetFont(font, "B", 15)
	p.MultiCell(0, 7, title, "", "L", false)
	if subtitle != "" {
		p.SetFont(font, "", 11)
		p.SetTextColor(70, 70, 70)
		p.MultiCell(0, 6, subtitle, "", "L", false)
	}
	p.Ln(4)
}

func (d *doc) section(title string) {
	p := d.pdf
	if p.GetY() > 250 {
		p.AddPage()
	}
	p.SetFont(font, "B", 12)
	p.SetTextColor(0, 0, 0)
	p.SetFillColor(240, 240, 238)
	p.CellFormat(0, 8, " "+title, "", 1, "L", true, 0, "")
	p.Ln(2)
}

func (d *doc) sub(title string) {
	d.pdf.SetFont(font, "B", 10)
	d.pdf.SetTextColor(0, 0, 0)
	d.pdf.CellFormat(0, 6, title, "", 1, "L", false, 0, "")
}

func (d *doc) text(s string) {
	d.pdf.SetFont(font, "", 9)
	d.pdf.SetTextColor(110, 110, 110)
	d.pdf.MultiCell(0, 5, s, "", "L", false)
}

func (d *doc) kv(k, v string) {
	p := d.pdf
	p.SetFont(font, "", 10)
	p.SetTextColor(90, 90, 90)
	p.CellFormat(45, 6, k, "", 0, "L", false, 0, "")
	p.SetFont(font, "B", 10)
	p.SetTextColor(0, 0, 0)
	p.CellFormat(0, 6, v, "", 1, "L", false, 0, "")
}

func (d *doc) tableHead(cols []string, widths []float64, align []string) {
	p := d.pdf
	if p.GetY()+7+12 > 297-margin-5 { // keep the head with at least one row
		p.AddPage()
	}
	p.SetFont(font, "B", 8.5)
	p.SetTextColor(255, 255, 255)
	p.SetFillColor(17, 17, 17)
	for i, c := range cols {
		p.CellFormat(widths[i], 7, " "+c+" ", "", 0, align[i], true, 0, "")
	}
	p.Ln(-1)
}

// row writes one table row; long text in the widest column wraps.
func (d *doc) row(cells []string, widths []float64, align []string, bold bool) {
	p := d.pdf
	style := ""
	if bold {
		style = "B"
	}
	p.SetFont(font, style, 9)
	p.SetTextColor(0, 0, 0)
	lines := 1
	for i, c := range cells {
		if n := len(p.SplitText(" "+c+" ", widths[i])); n > lines {
			lines = n
		}
	}
	h := 5.5 * float64(lines)
	if p.GetY()+h > 297-margin-5 {
		p.AddPage()
	}
	x, y := p.GetX(), p.GetY()
	for i, c := range cells {
		p.SetXY(x, y)
		p.MultiCell(widths[i], 5.5, " "+c+" ", "", align[i], false)
		x += widths[i]
	}
	p.SetDrawColor(225, 225, 222)
	p.SetLineWidth(0.2)
	p.Line(margin, y+h+0.5, margin+sum(widths), y+h+0.5)
	p.SetXY(margin, y+h+1)
}

func sum(xs []float64) float64 {
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t
}

func (d *doc) date(s string) string {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return s
	}
	return t.Format("02.01.2006")
}

func (d *doc) month(s string) string {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return s
	}
	return fmt.Sprintf("%s %d", monthNames[d.lang][t.Month()-1], t.Year())
}

var monthNames = map[string][12]string{
	"ro": {"ianuarie", "februarie", "martie", "aprilie", "mai", "iunie", "iulie", "august", "septembrie", "octombrie", "noiembrie", "decembrie"},
	"ru": {"январь", "февраль", "март", "апрель", "май", "июнь", "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь"},
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
}

var strs = map[string]map[string]string{
	"ro": {
		"title_project": "Evidența banilor pe proiect", "title_company": "Evidența banilor — toată firma",
		"all_time": "Toată perioada", "made_on": "Generat pe", "page": "pagina",
		"client": "Client", "billed": "Facturat până acum", "paid": "Încasat", "remaining": "Rest de plată", "next_due": "Următoarea plată",
		"what_billed": "Ce s-a facturat", "item": "Pentru ce", "state": "Stare", "amount": "Suma",
		"price": "Prețul proiectului", "due": "termen", "extra": "Lucru în plus", "not_done": "se facturează când e gata", "done_on": "gata pe",
		"unpaid": "neachitat", "paid_state": "achitat", "monthly": "Plată lunară",
		"payments": "Încasări", "date": "Data", "for_what": "Pentru ce", "total_received": "Total încasat", "no_payments": "Nicio încasare.",
		"kind_advance": "Avans", "kind_payment": "Plată",
		"totals": "Totaluri", "currency": "Valuta", "received_period": "Încasat în perioadă", "remaining_now": "Rest de plată acum",
		"nothing": "Nicio încasare și nicio datorie în această perioadă.",
	},
	"ru": {
		"title_project": "Учёт денег по проекту", "title_company": "Учёт денег — вся компания",
		"all_time": "За всё время", "made_on": "Создано", "page": "страница",
		"client": "Клиент", "billed": "Выставлено", "paid": "Получено", "remaining": "Осталось оплатить", "next_due": "Следующий платёж",
		"what_billed": "За что выставлено", "item": "За что", "state": "Состояние", "amount": "Сумма",
		"price": "Цена проекта", "due": "срок", "extra": "Доп. работа", "not_done": "выставится после выполнения", "done_on": "готово",
		"unpaid": "не оплачено", "paid_state": "оплачено", "monthly": "Ежемесячный платёж",
		"payments": "Поступления", "date": "Дата", "for_what": "За что", "total_received": "Всего получено", "no_payments": "Поступлений нет.",
		"kind_advance": "Аванс", "kind_payment": "Платёж",
		"totals": "Итого", "currency": "Валюта", "received_period": "Получено за период", "remaining_now": "Осталось оплатить",
		"nothing": "За этот период нет ни поступлений, ни долгов.",
	},
	"en": {
		"title_project": "Project money records", "title_company": "Money records — whole company",
		"all_time": "All time", "made_on": "Made on", "page": "page",
		"client": "Client", "billed": "Billed so far", "paid": "Received", "remaining": "Still owed", "next_due": "Next payment",
		"what_billed": "What was billed", "item": "For", "state": "State", "amount": "Amount",
		"price": "Project price", "due": "due", "extra": "Extra work", "not_done": "billed when done", "done_on": "done on",
		"unpaid": "unpaid", "paid_state": "paid", "monthly": "Monthly payment",
		"payments": "Payments received", "date": "Date", "for_what": "For", "total_received": "Total received", "no_payments": "No payments.",
		"kind_advance": "Advance", "kind_payment": "Payment",
		"totals": "Totals", "currency": "Currency", "received_period": "Received in period", "remaining_now": "Still owed now",
		"nothing": "No payments and no debts in this period.",
	},
}
