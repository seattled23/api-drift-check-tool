package loader

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoadSpec_URL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-yaml")
		if _, err := w.Write([]byte(`openapi: 3.0.0
info:
  title: srv
  version: "1.0"
paths:
  /ping:
    get:
      responses:
        '200':
          description: pong
`)); err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	}))
	defer srv.Close()

	doc, err := LoadSpec(srv.URL)
	if err != nil {
		t.Fatalf("LoadSpec from URL failed: %v", err)
	}
	if doc == nil || doc.Paths == nil || len(doc.Paths) == 0 {
		t.Fatalf("expected parsed document with paths; got %+v", doc)
	}
}
