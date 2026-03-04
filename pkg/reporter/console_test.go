package reporter

import (
	"bytes"
	"io"
	"os"
	"testing"

	"api-drift-check/internal/models"
)

func captureStdout(f func()) string {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		panic(err)
	}
	os.Stdout = w
	f()
	if err := w.Close(); err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		panic(err)
	}
	os.Stdout = old
	if err := r.Close(); err != nil {
		panic(err)
	}
	return buf.String()
}

func TestPrintReport(t *testing.T) {
	tests := []struct {
		name     string
		report   *models.DiffReport
		wantCode int
		wantOut  []string
	}{
		{
			name:     "nil report",
			report:   nil,
			wantCode: 0,
			wantOut:  []string{"No report to print"},
		},
		{
			name: "breaking changes",
			report: &models.DiffReport{
				Summary: "Found 1 change",
				Changes: []models.Change{
					{ID: "c1", Path: "/a", Level: models.Breaking, Message: "broken"},
				},
			},
			wantCode: 1,
			wantOut:  []string{"API Drift Report", "[X]", "broken", "breaking change(s) detected"},
		},
		{
			name: "safe changes",
			report: &models.DiffReport{
				Summary: "Found 1 change",
				Changes: []models.Change{
					{ID: "c2", Path: "/b", Level: models.Safe, Message: "safe"},
				},
			},
			wantCode: 0,
			wantOut:  []string{"API Drift Report", "[+]", "safe", "No breaking changes detected"},
		},
		{
			name: "unknown changes",
			report: &models.DiffReport{
				Summary: "Found 1 change",
				Changes: []models.Change{
					{ID: "c3", Path: "/c", Level: models.ChangeType(99), Message: "info"},
				},
			},
			wantCode: 0,
			wantOut:  []string{"[i]", "info"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := captureStdout(func() {
				got := PrintReport(tc.report)
				if got != tc.wantCode {
					t.Errorf("PrintReport() = %d; want %d", got, tc.wantCode)
				}
			})
			for _, sub := range tc.wantOut {
				if !bytes.Contains([]byte(out), []byte(sub)) {
					t.Errorf("expected output to contain %q; got:\n%s", sub, out)
				}
			}
		})
	}
}

func TestPrintReportJSON(t *testing.T) {
	tests := []struct {
		name     string
		report   *models.DiffReport
		wantCode int
		wantOut  []string
	}{
		{
			name:     "nil report",
			report:   nil,
			wantCode: 0,
			wantOut:  []string{"null"},
		},
		{
			name: "valid report",
			report: &models.DiffReport{
				Summary: "sum",
				Changes: []models.Change{
					{ID: "c1", Level: models.Breaking},
				},
			},
			wantCode: 1,
			wantOut:  []string{`"summary": "sum"`, `"level": 0`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := captureStdout(func() {
				got := PrintReportJSON(tc.report)
				if got != tc.wantCode {
					t.Errorf("PrintReportJSON() = %d; want %d", got, tc.wantCode)
				}
			})
			for _, sub := range tc.wantOut {
				if !bytes.Contains([]byte(out), []byte(sub)) {
					t.Errorf("expected output to contain %q; got:\n%s", sub, out)
				}
			}
		})
	}
}
