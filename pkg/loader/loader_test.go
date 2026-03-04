package loader

import (
	"path/filepath"
	"testing"

	"os"
)

func TestLoadSpec_File(t *testing.T) {
	td := t.TempDir()
	content := `openapi: 3.0.0
info:
  title: test
  version: "1.0"
paths:
  /ping:
    get:
      responses:
        '200':
          description: pong
`
	p := filepath.Join(td, "spec.yaml")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	doc, err := LoadSpec(p)
	if err != nil {
		t.Fatalf("LoadSpec failed: %v", err)
	}
	if doc == nil || doc.Paths == nil || len(doc.Paths) == 0 {
		t.Fatalf("expected parsed document with paths; got %+v", doc)
	}
}

func TestLoadSpec_FilePrefix(t *testing.T) {
	td := t.TempDir()
	content := `openapi: 3.0.0
info:
  title: test
  version: "1.0"
paths: {}`
	p := filepath.Join(td, "spec.yaml")
	_ = os.WriteFile(p, []byte(content), 0o644)

	// Test with file:// prefix
	doc, err := LoadSpec("file://" + p)
	if err != nil {
		t.Fatalf("LoadSpec with file:// failed: %v", err)
	}
	if doc == nil {
		t.Fatal("expected doc")
	}
}
