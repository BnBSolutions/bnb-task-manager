package report

// PDF layout: the <BNB> innovate header, sections, tables, page footer and date formats.

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"
)

//go:embed fonts/DejaVuSans.ttf
var fontRegular []byte

//go:embed fonts/DejaVuSans-Bold.ttf
var fontBold []byte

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
