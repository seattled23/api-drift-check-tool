package differ

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"api-drift-check/pkg/loader"
)

func writeTempSpec(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write temp spec %s: %v", path, err)
	}
	return path
}

func TestCompare_DifferRules(t *testing.T) {
	td := t.TempDir()

	tests := []struct {
		name       string
		oldSpec    string
		newSpec    string
		expectAny  []string // substrings expected in any change message
		expectType string   // "breaking" or "safe"
	}{
		{
			name: "endpoint removal",
			oldSpec: `openapi: 3.0.0
info:
  title: old
  version: "1.0"
paths:
  /pets:
    get:
      responses:
        '200':
          description: ok
          content:
            application/json:
              schema:
                type: object
                properties:
                  id:
                    type: integer
`,
			newSpec: `openapi: 3.0.0
info:
  title: new
  version: "1.0"
paths: {}
`,
			expectAny:  []string{"removed"},
			expectType: "breaking",
		},
		{
			name: "parameter tightening",
			oldSpec: `openapi: 3.0.0
info:
  title: old
  version: "1.0"
paths:
  /items:
    get:
      parameters:
        - name: q
          in: query
          required: false
          schema:
            type: string
      responses:
        '200':
          description: ok
`,
			newSpec: `openapi: 3.0.0
info:
  title: new
  version: "1.0"
paths:
  /items:
    get:
      parameters:
        - name: q
          in: query
          required: true
          schema:
            type: string
      responses:
        '200':
          description: ok
`,
			expectAny:  []string{"required"},
			expectType: "breaking",
		},
		{
			name: "response type change and field removal",
			oldSpec: `openapi: 3.0.0
info:
  title: old
  version: "1.0"
paths:
  /users:
    get:
      responses:
        '200':
          description: ok
          content:
            application/json:
              schema:
                type: object
                properties:
                  id:
                    type: integer
                  name:
                    type: string
`,
			newSpec: `openapi: 3.0.0
info:
  title: new
  version: "1.0"
paths:
  /users:
    get:
      responses:
        '200':
          description: ok
          content:
            application/json:
              schema:
                type: object
                properties:
                  id:
                    type: string
`,
			expectAny:  []string{"type changed", "field removed"},
			expectType: "breaking",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			safeName := strings.ReplaceAll(tc.name, " ", "_")
			oldPath := writeTempSpec(t, td, "old_"+safeName+".yaml", tc.oldSpec)
			newPath := writeTempSpec(t, td, "new_"+safeName+".yaml", tc.newSpec)

			oldDoc, err := loader.LoadSpec(oldPath)
			if err != nil {
				t.Fatalf("failed to load old spec: %v", err)
			}
			newDoc, err := loader.LoadSpec(newPath)
			if err != nil {
				t.Fatalf("failed to load new spec: %v", err)
			}

			report := Compare(oldDoc, newDoc)
			if report == nil {
				t.Fatalf("expected non-nil report")
			}

			// Ensure at least one change message contains each expected substring
			msgs := []string{}
			for _, c := range report.Changes {
				msgs = append(msgs, c.Message)
			}

			for _, want := range tc.expectAny {
				found := false
				for _, m := range msgs {
					if strings.Contains(strings.ToLower(m), strings.ToLower(want)) {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("expected to find substring %q in any change messages; got: %v", want, msgs)
				}
			}
		})
	}
}
