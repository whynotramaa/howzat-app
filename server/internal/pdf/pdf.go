package pdf

import (
	"bytes"
	_ "embed"
	"strconv"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"rsc.io/qr"

	"github.com/whynotramaa/howzat-app/server/internal/web"
)

//go:embed fonts/DMSans-Regular.ttf
var regular []byte

//go:embed fonts/DMSans-Bold.ttf
var bold []byte

const (
	family = "DM Sans"
	margin = 18.0
	line   = 6.0
	logo   = 18.0
)

type Brand struct {
	Name     string
	Place    string
	Accent   string
	Logo     []byte
	LogoType string
}

type Doc struct {
	f     *fpdf.Fpdf
	width float64
}

func New(b Brand, title string) *Doc {
	d := Blank(b, title)
	d.font("B", 20)
	d.f.MultiCell(0, 9, title, "", "L", false)
	d.f.Ln(2)
	return d
}

func Blank(b Brand, title string) *Doc {
	f := fpdf.New("P", "mm", "A4", "")
	f.AddUTF8FontFromBytes(family, "", regular)
	f.AddUTF8FontFromBytes(family, "B", bold)
	f.SetMargins(margin, margin, margin)
	f.SetAutoPageBreak(true, margin)
	f.SetTitle(title, true)
	f.SetCreator("Howzat", true)
	f.AddPage()
	w, _ := f.GetPageSize()
	d := &Doc{f: f, width: w - 2*margin}
	d.header(b)
	return d
}

func (d *Doc) header(b Brand) {
	f := d.f
	left := margin
	if kind, ok := strings.CutPrefix(b.LogoType, "image/"); ok && len(b.Logo) > 0 {
		opts := fpdf.ImageOptions{ImageType: kind, ReadDpi: false}
		if info := f.RegisterImageOptionsReader("logo", opts, bytes.NewReader(b.Logo)); info != nil && f.Ok() {
			scale := logo / max(info.Width(), info.Height())
			f.ImageOptions("logo", margin, margin, info.Width()*scale, info.Height()*scale, false, opts, 0, "")
			left += logo + 5
		}
	}
	f.SetXY(left, margin)
	d.font("B", 14)
	f.CellFormat(0, 8, b.Name, "", 2, "L", false, 0, "")
	d.font("", 10)
	d.muted()
	f.CellFormat(0, 5, b.Place, "", 2, "L", false, 0, "")
	f.SetY(margin + logo + 4)
	r, g, bl := rgb(b.Accent)
	f.SetDrawColor(r, g, bl)
	f.SetLineWidth(0.8)
	f.Line(margin, f.GetY(), margin+d.width, f.GetY())
	f.SetY(f.GetY() + 6)
}

func (d *Doc) font(style string, size float64) {
	d.f.SetFont(family, style, size)
	d.f.SetTextColor(20, 24, 31)
}

func (d *Doc) muted() { d.f.SetTextColor(85, 96, 112) }

func (d *Doc) Space(height float64) { d.f.Ln(height) }

func (d *Doc) Heading(text string) {
	if _, height := d.f.GetPageSize(); d.f.GetY() > height-margin-25 {
		d.f.AddPage()
	}
	d.f.Ln(4)
	d.font("B", 13)
	d.f.CellFormat(0, 8, text, "", 1, "L", false, 0, "")
}

func (d *Doc) Text(text string) {
	d.font("", 11)
	d.f.MultiCell(0, line, text, "", "L", false)
}

func (d *Doc) Quiet(text string) {
	d.font("", 10)
	d.muted()
	d.f.MultiCell(0, 5, text, "", "L", false)
}

func (d *Doc) Big(text string) {
	d.font("B", 30)
	d.f.CellFormat(0, 16, text, "", 1, "L", false, 0, "")
}

func (d *Doc) Table(head []string, widths []float64, rows [][]string) {
	f := d.f
	f.SetDrawColor(213, 219, 226)
	f.SetLineWidth(0.2)
	d.font("", 9)
	d.muted()
	for i, h := range head {
		f.CellFormat(widths[i]*d.width, line, h, "B", 0, align(i), false, 0, "")
	}
	f.Ln(line)
	d.font("", 10.5)
	for _, row := range rows {
		for i, cell := range row {
			f.CellFormat(widths[i]*d.width, line+1, d.fit(cell, widths[i]*d.width-2), "B", 0, align(i), false, 0, "")
		}
		f.Ln(line + 1)
	}
}

func (d *Doc) fit(text string, width float64) string {
	if d.f.GetStringWidth(text) <= width {
		return text
	}
	runes := []rune(text)
	for len(runes) > 0 && d.f.GetStringWidth(string(runes)+"...") > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "..."
}

func (d *Doc) QR(text string, size float64) error {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return err
	}
	dot := size / float64(code.Size)
	x, y := margin+(d.width-size)/2, d.f.GetY()+4
	d.f.SetFillColor(20, 24, 31)
	for row := range code.Size {
		for col := range code.Size {
			if code.Black(col, row) {
				d.f.Rect(x+float64(col)*dot, y+float64(row)*dot, dot+0.02, dot+0.02, "F")
			}
		}
	}
	d.f.SetY(y + size + 6)
	return nil
}

func (d *Doc) Centre(text string, size float64) {
	d.font("B", size)
	d.f.MultiCell(0, size/2, text, "", "C", false)
}

func Between(from, to string) string {
	a, errA := time.Parse(time.DateOnly, from)
	b, errB := time.Parse(time.DateOnly, to)
	if errA != nil || errB != nil {
		return ""
	}
	return a.Format("2 Jan 2006") + " to " + b.Format("2 Jan 2006")
}

func (d *Doc) File(name string) (web.File, error) {
	var out bytes.Buffer
	err := d.f.Output(&out)
	return web.File{Name: name, Type: "application/pdf", Body: out.Bytes()}, err
}

func align(column int) string {
	if column == 0 {
		return "L"
	}
	return "R"
}

func rgb(hex string) (int, int, int) {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 24)
	if err != nil || len(hex) != 7 {
		return 20, 24, 31
	}
	return int(v >> 16), int(v >> 8 & 255), int(v & 255)
}
