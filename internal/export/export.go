// Package export writes every recorded day as a zip of CSV files or as an
// Excel workbook with a sheet per day.
package export

import (
	"archive/zip"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

func header(s domain.Settings) []string {
	question := "Consciously used?"
	if s.DollarSlots {
		question = "Consciously invested?"
	}
	return []string{"Date", "Time", "What did you do?", question}
}

var answers = map[string]string{domain.Yes: "Yes", domain.KindOf: "Kind of", domain.No: "No"}

// Day is one date's header and rows.
type Day struct {
	Date   string
	Header []string
	Rows   [][]string
}

// Days lays out each day that has something recorded: every slot of the active
// hours, marked "No entry" where empty, plus anything recorded outside them.
func Days(entries []domain.Entry, s domain.Settings, loc *time.Location) []Day {
	byDate := map[string][]domain.Entry{}
	var dates []string
	for _, e := range entries {
		if !e.Filled() {
			continue
		}
		date := time.Unix(e.SlotStart, 0).In(loc).Format(time.DateOnly)
		if byDate[date] == nil {
			dates = append(dates, date)
		}
		byDate[date] = append(byDate[date], e)
	}
	slices.Sort(dates)

	type row struct {
		start time.Time
		cells []string
	}
	var out []Day
	for _, date := range dates {
		day, _ := time.ParseInLocation(time.DateOnly, date, loc)
		var rows []row
		add := func(start, end time.Time, text, answer string) {
			rows = append(rows, row{start, []string{date, start.Format("15:04") + "-" + end.Format("15:04"), text, answer}})
		}
		shown := map[int64]bool{}
		for _, slot := range domain.DaySlots(day, s) {
			if e, ok := domain.Covering(byDate[date], slot.Start); ok {
				shown[e.SlotStart] = true
				add(slot.Start, slot.End, e.Text, answers[e.Conscious])
			} else {
				add(slot.Start, slot.End, "No entry", "")
			}
		}
		for _, e := range byDate[date] {
			if !shown[e.SlotStart] {
				start := time.Unix(e.SlotStart, 0).In(loc)
				add(start, start.Add(time.Duration(e.DurationMin)*time.Minute), e.Text, answers[e.Conscious])
			}
		}
		slices.SortStableFunc(rows, func(a, b row) int { return a.start.Compare(b.start) })
		d := Day{Date: date, Header: header(s)}
		for _, r := range rows {
			d.Rows = append(d.Rows, r.cells)
		}
		out = append(out, d)
	}
	return out
}

// CSVZip writes one CSV file per day.
func CSVZip(w io.Writer, days []Day) error {
	z := zip.NewWriter(w)
	for _, d := range days {
		f, err := z.Create(d.Date + ".csv")
		if err != nil {
			return err
		}
		// A byte order mark, so Excel reads the text as UTF-8.
		if _, err := io.WriteString(f, "\ufeff"); err != nil {
			return err
		}
		c := csv.NewWriter(f)
		if err := c.WriteAll(append([][]string{d.Header}, d.Rows...)); err != nil {
			return err
		}
	}
	return z.Close()
}

// XLSX writes a workbook with one sheet per day. Cells are inline strings, so
// nothing typed is ever read as a formula.
func XLSX(w io.Writer, days []Day) error {
	const (
		decl = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
		ns   = "http://schemas.openxmlformats.org/"
		main = ns + "spreadsheetml/2006/main"
		rels = ns + "officeDocument/2006/relationships"
		kind = "application/vnd.openxmlformats-officedocument.spreadsheetml."
	)
	z := zip.NewWriter(w)
	put := func(name, body string) error {
		f, err := z.Create(name)
		if err == nil {
			_, err = io.WriteString(f, decl+body)
		}
		return err
	}

	var types, sheets, links strings.Builder
	for i, d := range days {
		n := i + 1
		fmt.Fprintf(&types, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="%sworksheet+xml"/>`, n, kind)
		fmt.Fprintf(&sheets, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, d.Date, n, n)
		fmt.Fprintf(&links, `<Relationship Id="rId%d" Type="%s/worksheet" Target="worksheets/sheet%d.xml"/>`, n, rels, n)

		var rows strings.Builder
		for r, cells := range append([][]string{d.Header}, d.Rows...) {
			style := 0
			if r == 0 {
				style = 1
			}
			fmt.Fprintf(&rows, `<row r="%d">`, r+1)
			for c, v := range cells {
				fmt.Fprintf(&rows, `<c r="%c%d" t="inlineStr" s="%d"><is><t xml:space="preserve">`, 'A'+c, r+1, style)
				if err := xml.EscapeText(&rows, []byte(v)); err != nil {
					return err
				}
				rows.WriteString(`</t></is></c>`)
			}
			rows.WriteString(`</row>`)
		}
		err := put(fmt.Sprintf("xl/worksheets/sheet%d.xml", n), `<worksheet xmlns="`+main+`">`+
			`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" state="frozen"/></sheetView></sheetViews>`+
			`<cols><col min="1" max="2" width="14" customWidth="1"/><col min="3" max="3" width="60" customWidth="1"/><col min="4" max="4" width="20" customWidth="1"/></cols>`+
			`<sheetData>`+rows.String()+`</sheetData></worksheet>`)
		if err != nil {
			return err
		}
	}
	fmt.Fprintf(&links, `<Relationship Id="rId%d" Type="%s/styles" Target="styles.xml"/>`, len(days)+1, rels)

	parts := [][2]string{
		{"[Content_Types].xml", `<Types xmlns="` + ns + `package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="` + kind + `sheet.main+xml"/>` +
			`<Override PartName="/xl/styles.xml" ContentType="` + kind + `styles+xml"/>` + types.String() + `</Types>`},
		{"_rels/.rels", `<Relationships xmlns="` + ns + `package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + rels + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="` + main + `" xmlns:r="` + rels + `"><sheets>` + sheets.String() + `</sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="` + ns + `package/2006/relationships">` + links.String() + `</Relationships>`},
		{"xl/styles.xml", `<styleSheet xmlns="` + main + `">` +
			`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
			`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
			`<borders count="1"><border/></borders><cellStyleXfs count="1"><xf/></cellStyleXfs>` +
			`<cellXfs count="2"><xf xfId="0"/><xf xfId="0" fontId="1" applyFont="1"/></cellXfs>` +
			`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`},
	}
	for _, p := range parts {
		if err := put(p[0], p[1]); err != nil {
			return err
		}
	}
	return z.Close()
}
