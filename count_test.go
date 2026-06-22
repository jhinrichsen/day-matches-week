package daymatchesweek

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func ExampleCount() {
	fmt.Println("Count(2026) =", Count(2026))
	fmt.Println("Count(Normalize(401)) =", Count(Normalize(401)))
	fmt.Println("Normalize(-1) =", Normalize(-1))
	// Output:
	// Count(2026) = 7
	// Count(Normalize(401)) = 9
	// Normalize(-1) = 399
}

func TestCountAgainstGoldenPeriod(t *testing.T) {
	f, err := os.Open("testdata/period-400.csv")
	if err != nil {
		t.Fatalf("open golden file: %v", err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}
	if len(rows) != 400 {
		t.Fatalf("expected 400 rows, got %d", len(rows))
	}

	for i, row := range rows {
		if len(row) != 2 {
			t.Fatalf("row %d: expected 2 columns, got %d", i+1, len(row))
		}

		year, err := strconv.Atoi(row[0])
		if err != nil {
			t.Fatalf("row %d: parse year: %v", i+1, err)
		}
		want, err := strconv.Atoi(row[1])
		if err != nil {
			t.Fatalf("row %d: parse value: %v", i+1, err)
		}

		if got := Count(year); got != want {
			t.Fatalf("row %d: Count(%d) = %d, want %d", i+1, year, got, want)
		}
	}
}

func BenchmarkCount2026(b *testing.B) {
	for b.Loop() {
		_ = Count(2026)
	}
}

func BenchmarkCountNormalized2026(b *testing.B) {
	year := Normalize(2026)
	for b.Loop() {
		_ = Count(year)
	}
}
