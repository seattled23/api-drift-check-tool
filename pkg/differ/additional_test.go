package differ

import (
	"os"
	"testing"

	"api-drift-check/internal/models"
	"api-drift-check/pkg/loader"
)

func TestCompare_NewEndpointSafe(t *testing.T) {
	old := `openapi: 3.0.0
info:
  title: old
  version: "1.0"
paths:
  /a:
    get:
      responses:
        '200':
          description: ok
`
	new := `openapi: 3.0.0
info:
  title: new
  version: "1.1"
paths:
  /a:
    get:
      responses:
        '200':
          description: ok
  /b:
    post:
      responses:
        '201':
          description: created
`
	td := t.TempDir()
	oldp := td + "/old.yaml"
	newp := td + "/new.yaml"
	_ = os.WriteFile(oldp, []byte(old), 0o644)
	_ = os.WriteFile(newp, []byte(new), 0o644)

	oldDoc, err := loader.LoadSpec(oldp)
	if err != nil {
		t.Fatalf("load old: %v", err)
	}
	newDoc, err := loader.LoadSpec(newp)
	if err != nil {
		t.Fatalf("load new: %v", err)
	}

	report := Compare(oldDoc, newDoc)
	if report == nil {
		t.Fatalf("expected report")
	}
	found := false
	for _, c := range report.Changes {
		if c.Level == models.Safe || c.Message == "New operation POST /b added" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected a safe change for new endpoint; got: %+v", report.Changes)
	}
}
