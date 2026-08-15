package csv

import (
	"encoding/csv"
	"os"
	"reflect"
	"testing"
)

func TestSanitizeCell(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"=SUM(A1)", "'=SUM(A1)"},
		{"+1", "'+1"},
		{"-5", "'-5"},
		{"@cmd", "'@cmd"},
		{"normal", "normal"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := sanitizeCell(tt.in); got != tt.want {
			t.Errorf("sanitizeCell(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSanitizeRecord(t *testing.T) {
	in := []string{"=1", "safe", "@x"}
	want := []string{"'=1", "safe", "'@x"}
	got := sanitizeRecord(in)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sanitizeRecord(%v) = %v, want %v", in, got, want)
	}
}

func TestExportCSV(t *testing.T) {
	filename := t.TempDir() + "/out.csv"
	e := NewExporter()

	headers := []string{"ID", "Title"}
	rows := [][]string{
		{"1", "=FORMULA"},
		{"2", "Safe"},
	}

	if err := e.ExportCSV(filename, headers, rows); err != nil {
		t.Fatalf("ExportCSV returned error: %v", err)
	}

	file, err := os.Open(filename)
	if err != nil {
		t.Fatalf("failed to open exported file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("got %d records, want 3 (header + 2 rows)", len(records))
	}
	if !reflect.DeepEqual(records[0], headers) {
		t.Errorf("header = %v, want %v", records[0], headers)
	}
	// formula cell should be sanitized in the file
	if records[1][1] != "'=FORMULA" {
		t.Errorf("formula cell not sanitized, got %q", records[1][1])
	}
}
