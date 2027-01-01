package comparison

import (
	"bytes"
	"encoding/csv"
	"errors"
	"reflect"
	"testing"
)

type csvErrorWriter struct{}

func (csvErrorWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestWriteCSV(t *testing.T) {
	var buf bytes.Buffer
	results := []ComparisonResult{{Provider: "Provider, Inc", Service: "vm", Region: "east",
		Total36MonthCost: 12.5, AverageMonthly: 6.25, IsCheapest: true,
		Breakdown: CostBreakdown{ComputeCost: 7, Discounts: 0.75}}}
	if err := WriteCSV(&buf, results, Window{StartMonth: 2, EndMonth: 3}); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Provider, Inc", "vm", "east", "2", "3", "12.5", "6.25", "7", "0", "0", "0", "0.75", "true"}
	if len(rows) != 2 || len(rows[0]) != len(want) || !reflect.DeepEqual(rows[1], want) {
		t.Fatalf("unexpected CSV: %v", rows)
	}
}

func TestWriteCSVEmptyAndError(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSV(&buf, nil, Window{}); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil || len(rows) != 1 {
		t.Fatalf("expected header only, got %v, %v", rows, err)
	}
	if err := WriteCSV(csvErrorWriter{}, nil, Window{}); err == nil {
		t.Fatal("expected write error")
	}
}
