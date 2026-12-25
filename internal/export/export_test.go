package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

func sample() []Day {
	at := func(d, h, m int) int64 { return time.Date(2026, 3, d, h, m, 0, 0, time.UTC).Unix() }
	entries := []domain.Entry{
		{SlotStart: at(11, 9, 0), DurationMin: 15, Text: `=1+1 <b> & "x", y`, Conscious: domain.Yes},
		{SlotStart: at(10, 23, 30), DurationMin: 15, Text: "overtime"},
		{SlotStart: at(12, 9, 0), DurationMin: 15}, // cleared
	}
	return Days(entries, domain.DefaultSettings(), time.UTC)
}

func TestDays(t *testing.T) {
	days := sample()
	if len(days) != 2 || days[0].Date != "2026-03-10" {
		t.Fatalf("got %+v", days)
	}
	// 48 slots from 9 to 21, plus one recorded after hours.
	if len(days[0].Rows) != 49 || days[0].Rows[48][2] != "overtime" || days[0].Rows[0][2] != "No entry" {
		t.Fatalf("got %d rows: %v", len(days[0].Rows), days[0].Rows[48])
	}
	if days[1].Rows[0][3] != "Yes" {
		t.Fatalf("got %v", days[1].Rows[0])
	}
}

func TestFilesAreWellFormed(t *testing.T) {
	for name, write := range map[string]func(io.Writer, []Day) error{"csv.zip": CSVZip, "book.xlsx": XLSX} {
		var b bytes.Buffer
		if err := write(&b, sample()); err != nil {
			t.Fatal(err)
		}
		if dir := os.Getenv("EXPORT_DIR"); dir != "" {
			os.WriteFile(dir+"/"+name, b.Bytes(), 0o600)
		}
		z, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range z.File {
			r, _ := f.Open()
			body, _ := io.ReadAll(r)
			if strings.HasSuffix(f.Name, ".csv") {
				continue
			}
			d := xml.NewDecoder(bytes.NewReader(body))
			for {
				if _, err := d.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Fatalf("%s: %v", f.Name, err)
				}
			}
		}
	}
}
