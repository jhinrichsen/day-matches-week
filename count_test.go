package daymatchesweek

import (
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	rows := readGoldenPeriod(t)

	for i, row := range rows {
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

func TestOEISGoSnippetAgainstGoldenPeriod(t *testing.T) {
	rows := readGoldenPeriod(t)

	oeis, err := os.ReadFile("oeis.txt")
	if err != nil {
		t.Fatalf("read oeis.txt: %v", err)
	}

	var snippet []string
	inGo := false
	for _, line := range strings.Split(string(oeis), "\n") {
		switch {
		case line == "%o (Go)":
			inGo = true
		case inGo && line == "%o":
			snippet = append(snippet, "")
		case inGo && strings.HasPrefix(line, "%o "):
			s := strings.TrimPrefix(line, "%o ")
			if strings.HasPrefix(s, "func main()") {
				continue
			}
			snippet = append(snippet, s)
		case inGo:
			inGo = false
		}
	}
	if len(snippet) == 0 {
		t.Fatal("no Go snippet found in oeis.txt")
	}
	snippet = append(snippet, "var _ = fmt.Printf")

	var want strings.Builder
	want.WriteString("package main\n\nimport \"os\"\n\nvar golden = []int{")
	for i, row := range rows {
		if i > 0 {
			want.WriteByte(',')
		}
		want.WriteString(row[1])
	}
	want.WriteString("}\n\nfunc main() {\n")
	want.WriteString("for i, v := range golden {\n")
	want.WriteString("if got := a(i + 1); got != v { os.Exit(1) }\n")
	want.WriteString("}\n")
	want.WriteString("}\n")

	dir := t.TempDir()
	snippetPath := filepath.Join(dir, "snippet.go")
	checkPath := filepath.Join(dir, "check.go")
	if err := os.WriteFile(snippetPath, []byte(strings.Join(snippet, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write snippet.go: %v", err)
	}
	if err := os.WriteFile(checkPath, []byte(want.String()), 0o644); err != nil {
		t.Fatalf("write check.go: %v", err)
	}

	cmd := exec.Command("go", "run", checkPath, snippetPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("oeis Go snippet mismatch or failed to build: %v\n%s", err, out)
	}
}

func readGoldenPeriod(t *testing.T) [][]string {
	t.Helper()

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
	}
	return rows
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
